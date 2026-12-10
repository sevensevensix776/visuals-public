package ig

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const imageHelp = `Usage: node generate.mjs <prompt> [options]

Options:
  -s, --size      Image size: 1024x1024 (default), 1536x1024 (landscape), 1024x1536 (portrait), auto
  -q, --quality   Quality: low, medium, high (default), xhigh, max  (xhigh/max: gpt-image-2.5 and 2.6 only)
  -o, --output    Output filename  [default: auto-generated from prompt]
  -m, --model     Model preference chain, comma-separated, tried in order
                  [default: gpt-image-2.5-flare,gpt-image-2.6-flare,gpt-image-2,gpt-image-1.5,gpt-image-1; override via IMAGE_MODEL_CHAIN]
                  For premium precision (slower): --model gpt-image-2.6-sunburst
  -f, --fallback  Extra model(s) appended to the chain (comma-separated)
      --ref       Existing image(s) to edit, comma-separated. Keep what the prompt does not change
  -t, --timeout   Per-attempt timeout in seconds  [default: 90]
  -r, --retries   Same-model retries on transient errors (429/5xx)  [default: 2]
  -h, --help      Show this help

Behavior:
  - Tries each model in the chain in order; the first that returns an image wins.
  - Aborts a hung request after --timeout seconds (real AbortController cancel). A timeout OR an
    "unknown model" (4xx) skips straight to the NEXT model — no wasted retries on a dead/hung model.
  - Retries the SAME model only on transient errors (429 / 5xx), honoring retry-after on 429.
  - Deprecation-proof: newest first, oldest last; a retired model is skipped automatically.
  - Logs elapsed time per attempt so you can see whether the API is responding.`

// apiError models the OpenAI SDK's APIError / APIConnectionError.
// status 0 means a connection error (no HTTP status).
type apiError struct {
	status int
	msg    string
}

func (e *apiError) Error() string { return e.msg }

var errTimeout = errors.New("timeout")

// sdkMessage mirrors APIError.makeMessage.
func sdkMessage(status int, body []byte) string {
	var top struct {
		Error json.RawMessage `json:"error"`
	}
	var msg string
	if json.Unmarshal(body, &top) == nil && len(top.Error) > 0 && string(top.Error) != "null" {
		var em struct {
			Message json.RawMessage `json:"message"`
		}
		_ = json.Unmarshal(top.Error, &em)
		var ms string
		if len(em.Message) > 0 && string(em.Message) != "null" && string(em.Message) != `""` {
			if json.Unmarshal(em.Message, &ms) == nil {
				msg = ms
			} else {
				msg = string(em.Message)
			}
		} else {
			var c bytes.Buffer
			_ = json.Compact(&c, top.Error)
			msg = c.String()
		}
	} else if t := strings.TrimSpace(string(body)); t != "" && !json.Valid(body) {
		msg = string(body)
	}
	if msg != "" {
		return fmt.Sprintf("%d %s", status, msg)
	}
	return fmt.Sprintf("%d status code (no body)", status)
}

// sdkPost does one POST with the SDK's default behaviour: 2 retries on
// 408/409/429/5xx and connection errors, retry-after(-ms) honoured when
// under 60s, else 0.5s*2^n (cap 8s) with up to 25% jitter. x-should-retry wins.
func sdkPost(ctx context.Context, io_ *IO, url, key string, body []byte) ([]byte, error) {
	return sdkPostCT(ctx, io_, url, key, body, "application/json")
}

// sdkPostCT is sdkPost with an explicit Content-Type (multipart for /images/edits).
func sdkPostCT(ctx context.Context, io_ *IO, url, key string, body []byte, contentType string) ([]byte, error) {
	const maxRetries = 2
	for retriesLeft := maxRetries; ; retriesLeft-- {
		req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Accept", "application/json")
		resp, err := http.DefaultClient.Do(req)
		var hdr http.Header
		if err != nil {
			if ctx.Err() != nil {
				return nil, errTimeout
			}
			if retriesLeft == 0 {
				return nil, &apiError{0, "Connection error."}
			}
		} else {
			data, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return data, nil
			}
			hdr = resp.Header
			if retriesLeft == 0 || !shouldRetry(resp.StatusCode, hdr) {
				return nil, &apiError{resp.StatusCode, sdkMessage(resp.StatusCode, data)}
			}
		}
		d := retryDelay(hdr, maxRetries-retriesLeft)
		if err := sleepCtx(ctx, io_, d); err != nil {
			return nil, errTimeout
		}
	}
}

func shouldRetry(status int, h http.Header) bool {
	switch h.Get("x-should-retry") {
	case "true":
		return true
	case "false":
		return false
	}
	return status == 408 || status == 409 || status == 429 || status >= 500
}

func retryDelay(h http.Header, numRetries int) time.Duration {
	var ms float64
	have := false
	if v := h.Get("retry-after-ms"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			ms, have = f, true
		}
	}
	if v := h.Get("retry-after"); v != "" && (!have || ms == 0) {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			ms, have = f*1000, true
		} else if t, err := http.ParseTime(v); err == nil {
			ms, have = float64(time.Until(t).Milliseconds()), true
		}
	}
	if !(have && ms > 0 && ms < 60000) {
		secs := math.Min(0.5*math.Pow(2, float64(numRetries)), 8)
		ms = secs * (1 - rand.Float64()*0.25) * 1000
	}
	return time.Duration(ms * float64(time.Millisecond))
}

// sleepCtx sleeps via the injected hook but gives up when ctx ends.
func sleepCtx(ctx context.Context, io_ *IO, d time.Duration) error {
	if io_.Sleep != nil {
		io_.Sleep(d)
		return ctx.Err()
	}
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (io_ *IO) sleep(d time.Duration) {
	if io_.Sleep != nil {
		io_.Sleep(d)
		return
	}
	time.Sleep(d)
}

// RunImage is generate.mjs. It returns the process exit code.
func RunImage(args []string, io_ *IO) int {
	p, err := parseArgs(args, []optSpec{
		{name: "size", short: "s", def: "1024x1024"},
		{name: "quality", short: "q", def: "high"},
		{name: "output", short: "o"},
		// 2.5 leads over the newer 2.6 on purpose: cheaper and not much worse. See README.md.
		{name: "model", short: "m", def: firstNonEmpty(io_.Env("IMAGE_MODEL_CHAIN"), "gpt-image-2.5-flare,gpt-image-2.6-flare,gpt-image-2,gpt-image-1.5,gpt-image-1")},
		{name: "fallback", short: "f"},
		{name: "timeout", short: "t", def: "90"},
		{name: "retries", short: "r", def: "2"},
		{name: "ref"},
		{name: "help", short: "h", boolean: true},
	})
	if err != nil {
		io_.err("TypeError [ERR_PARSE_ARGS_UNKNOWN_OPTION]: %s\n", err)
		return 1
	}
	if p.has("help") || len(p.pos) == 0 {
		io_.println(imageHelp)
		return 0
	}
	prompt := strings.Join(p.pos, " ")
	to, ok := jsParseInt(p.get("timeout"))
	if !ok {
		to = 90 // JS would carry NaN into setTimeout (fires at once); a sane default is safer
	}
	timeout := time.Duration(max(10, to)) * time.Second
	retries, ok := jsParseInt(p.get("retries"))
	if !ok {
		retries = 2
	}
	retries = max(0, retries)
	models := dedupModels(p.get("model"), p.get("fallback"))

	key := io_.Env("OPENAI_API_KEY")
	if key == "" {
		io_.eprintln("Error: OPENAI_API_KEY environment variable is required")
		return 1
	}

	ts := timestamp(time.Now())
	outName := p.get("output")
	if outName == "" {
		outName = fmt.Sprintf("%s-%s.png", slugify(prompt), ts)
	}
	outPath := resolveOutput(p.get("output"), outName, io_.Env)

	ell := ""
	if jsLen(prompt) > 100 {
		ell = "..."
	}
	io_.println(fmt.Sprintf("Prompt:   %s%s", jsSlice(prompt, 100), ell))
	io_.println("Size:     " + p.get("size"))
	io_.println("Quality:  " + p.get("quality"))
	io_.println(fmt.Sprintf("Timeout:  %gs per attempt", timeout.Seconds()))
	io_.println("Models:   " + strings.Join(models, " → "))
	io_.println(fmt.Sprintf("Retries:  %d per model (timeout / unknown-model skips to next)", retries))
	io_.println("")

	base := firstNonEmpty(io_.Env("OPENAI_BASE_URL"), "https://api.openai.com/v1")
	url := strings.TrimSuffix(base, "/") + "/images/generations"
	var refs []string
	for _, r := range strings.Split(p.get("ref"), ",") {
		if r = strings.TrimSpace(r); r != "" {
			refs = append(refs, r)
		}
	}
	if len(refs) > 0 {
		url = strings.TrimSuffix(base, "/") + "/images/edits"
		io_.println("Refs:     " + strings.Join(refs, ", "))
	}

	data, usedModel, lastErr := generateWithChain(io_, models, retries, timeout, url, key, prompt, p.get("size"), p.get("quality"), refs)
	if data == nil {
		m := "all models failed"
		if lastErr != nil {
			m = lastErr.Error()
		}
		io_.eprintln(fmt.Sprintf("\nEvery model in the chain failed (%s): %s", strings.Join(models, ", "), m))
		return 1
	}

	// result.data[0].b64_json — a missing field is a TypeError crash in the JS (exit 1)
	var res struct {
		Data []struct {
			B64 string `json:"b64_json"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &res) != nil || len(res.Data) == 0 {
		io_.eprintln("TypeError: Cannot read properties of undefined (reading 'b64_json')")
		return 1
	}
	buf, err := base64.StdEncoding.DecodeString(res.Data[0].B64)
	if err != nil {
		// Node's Buffer.from(…, "base64") is lenient; fall back to the unpadded decoder
		buf, _ = base64.RawStdEncoding.DecodeString(strings.TrimRight(res.Data[0].B64, "="))
	}
	if err := writeOutput(outPath, buf); err != nil {
		io_.eprintln("Error: " + err.Error())
		return 1
	}
	// One ledger row per paid call that returned. Written after the image so the row
	// names a file that exists; a failed write is loud and exits 1.
	var us struct {
		Usage *imageUsage `json:"usage"`
	}
	_ = json.Unmarshal(data, &us)
	n := 0
	for _, d := range res.Data {
		if d.B64 != "" {
			n++
		}
	}
	cost, basis := imageCost(usedModel, p.get("quality"), p.get("size"), n, us.Usage)
	row := Row{Provider: "openai", Model: usedModel, Kind: "image", Quality: p.get("quality"), Size: p.get("size"),
		Count: n, CostUSD: cost, CostBasis: basis, Output: outPath, Response: stripMedia(data)}
	if us.Usage != nil {
		row.InputTokens, row.OutputTokens, row.TotalTokens = us.Usage.InputTokens, us.Usage.OutputTokens, us.Usage.TotalTokens
	}
	ok2 := recordSpend(io_, row)
	io_.println(fmt.Sprintf("\n✓ Saved to %s (%s KB)", outPath, kb(len(buf))))
	if !ok2 {
		return 1
	}
	return 0
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if s != "" {
			return s
		}
	}
	return ""
}

// dedupModels is [...new Set([model, fallback].filter(Boolean).flatMap(split(",")).map(trim).filter(Boolean))].
func dedupModels(parts ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, part := range parts {
		for _, m := range strings.Split(part, ",") {
			m = strings.TrimSpace(m)
			if m != "" && !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
	}
	return out
}

func tryGenerate(io_ *IO, model string, timeout time.Duration, url, key, prompt, size, quality string, refs []string) ([]byte, string, error) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if len(refs) > 0 {
		body, ct, err := editsBody(model, prompt, size, quality, refs)
		if err != nil {
			return nil, "", &apiError{400, err.Error()}
		}
		data, err := sdkPostCT(ctx, io_, url, key, body, ct)
		if err != nil {
			return nil, "", err
		}
		return data, fmt.Sprintf("%.1f", time.Since(start).Seconds()), nil
	}
	// Field order matches the JS: model, prompt, size, quality.
	body, _ := json.Marshal(struct {
		Model   string `json:"model"`
		Prompt  string `json:"prompt"`
		Size    string `json:"size"`
		Quality string `json:"quality"`
	}{model, prompt, size, quality})
	data, err := sdkPost(ctx, io_, url, key, body)
	if err != nil {
		return nil, "", err
	}
	return data, fmt.Sprintf("%.1f", time.Since(start).Seconds()), nil
}

// editsBody builds the multipart form for /images/edits: model, prompt, size, quality, image[] files.
func editsBody(model, prompt, size, quality string, refs []string) ([]byte, string, error) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for k, v := range map[string]string{"model": model, "prompt": prompt, "size": size, "quality": quality} {
		_ = w.WriteField(k, v)
	}
	for _, r := range refs {
		f, err := os.ReadFile(r)
		if err != nil {
			return nil, "", fmt.Errorf("reading ref %s: %w", r, err)
		}
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="image[]"; filename="%s"`, filepath.Base(r)))
		h.Set("Content-Type", mime.TypeByExtension(strings.ToLower(filepath.Ext(r))))
		part, err := w.CreatePart(h)
		if err != nil {
			return nil, "", err
		}
		_, _ = part.Write(f)
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return b.Bytes(), w.FormDataContentType(), nil
}

func generateWithChain(io_ *IO, chain []string, maxRetries int, timeout time.Duration, url, key, prompt, size, quality string, refs []string) ([]byte, string, error) {
	var lastErr error
	for _, model := range chain {
		for attempt := 1; attempt <= maxRetries+1; attempt++ {
			start := time.Now()
			io_.println(fmt.Sprintf("[%s] attempt %d/%d…", model, attempt, maxRetries+1))
			data, elapsed, err := tryGenerate(io_, model, timeout, url, key, prompt, size, quality, refs)
			if err == nil {
				io_.println(fmt.Sprintf("  done in %ss", elapsed))
				return data, model, nil
			}
			lastErr = err
			el := fmt.Sprintf("%.1f", time.Since(start).Seconds())
			var ae *apiError
			status := 0
			if errors.As(err, &ae) {
				status = ae.status
			}
			if errors.Is(err, errTimeout) || strings.Contains(err.Error(), "aborted") {
				io_.eprintln(fmt.Sprintf("  timed out after %ss — skipping to next model", el))
				break
			}
			if status == 429 {
				// The JS reads err.response.headers, which the SDK error does not carry,
				// so retry-after is always the 15s default. Kept as is.
				io_.eprintln("  429 rate limited; sleeping 15s before retry")
				io_.sleep(15 * time.Second)
				continue
			}
			if status >= 400 && status < 500 && status != 408 {
				io_.eprintln(fmt.Sprintf("  %d %s — model unavailable, skipping to next", status, err.Error()))
				break
			}
			st := ""
			if status != 0 {
				st = fmt.Sprintf(" (status %d)", status)
			}
			io_.eprintln(fmt.Sprintf("  error after %ss: %s%s", el, err.Error(), st))
			if attempt <= maxRetries {
				io_.sleep(time.Duration(math.Min(math.Pow(2, float64(attempt-1))*1000, 8000)) * time.Millisecond)
			}
		}
	}
	return nil, "", lastErr
}
