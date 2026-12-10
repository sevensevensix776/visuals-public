package ig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const veoHelp = `Usage: node generate-video-veo.mjs <prompt> [options]
  --seconds N        clip length: 4, 6, or 8 (default 8)
  -r, --resolution   720p | 1080p | 4k (default 720p)
  -a, --aspect       16:9 | 9:16 (default 16:9)
      --negative     negative prompt (things to keep OUT of the shot)
  -o, --output       output .mp4 path (default output/<slug>-<ts>.mp4)
  -m, --model        model chain (default lite → fast → standard; override VEO_MODEL_CHAIN)
  -t, --timeout      total poll budget seconds (default 600)`

// findVideoUri returns the first http .uri found, walking objects in key order
// (node.uri first, then each value in insertion order) like the JS.
func findVideoUri(dec *json.Decoder) (string, bool) {
	var walk func() (string, bool, error)
	walk = func() (string, bool, error) {
		tok, err := dec.Token()
		if err != nil {
			return "", false, err
		}
		d, ok := tok.(json.Delim)
		if !ok {
			return "", false, nil
		}
		if d == '[' {
			for dec.More() {
				if u, f, err := walk(); f || err != nil {
					return u, f, err
				}
			}
			dec.Token()
			return "", false, nil
		}
		// object: collect (key, sub-result) in order; a direct string "uri" wins over children.
		direct := ""
		firstChild := ""
		for dec.More() {
			kt, _ := dec.Token()
			key, _ := kt.(string)
			// peek the value: strings are handled here, containers recurse
			if key == "uri" {
				var raw json.RawMessage
				if err := dec.Decode(&raw); err != nil {
					return "", false, err
				}
				var s string
				if json.Unmarshal(raw, &s) == nil && strings.HasPrefix(s, "http") && direct == "" {
					direct = s
				} else if firstChild == "" {
					if u, f := findVideoUri(json.NewDecoder(bytes.NewReader(raw))); f {
						firstChild = u
					}
				}
				continue
			}
			var raw json.RawMessage
			if err := dec.Decode(&raw); err != nil {
				return "", false, err
			}
			if firstChild == "" {
				if u, f := findVideoUri(json.NewDecoder(bytes.NewReader(raw))); f {
					firstChild = u
				}
			}
		}
		dec.Token()
		if direct != "" {
			return direct, true, nil
		}
		return firstChild, firstChild != "", nil
	}
	u, f, _ := walk()
	return u, f
}

// RunVeo is generate-video-veo.mjs (Gemini Veo: submit, poll, download).
// IMAGE_GEN_VEO_BASE_URL is a Go-only override so tests never hit the paid API.
func RunVeo(args []string, io_ *IO) int {
	p, err := parseArgs(args, []optSpec{
		{name: "seconds", def: "8"},
		{name: "resolution", short: "r", def: "720p"},
		{name: "aspect", short: "a", def: "16:9"},
		{name: "negative"},
		{name: "output", short: "o"},
		{name: "model", short: "m", def: firstNonEmpty(io_.Env("VEO_MODEL_CHAIN"),
			"veo-3.1-lite-generate-preview,veo-3.1-fast-generate-preview,veo-3.1-generate-preview")},
		{name: "timeout", short: "t", def: "600"},
		{name: "help", short: "h", boolean: true},
	})
	if err != nil {
		io_.err("TypeError [ERR_PARSE_ARGS_UNKNOWN_OPTION]: %s\n", err)
		return 1
	}
	if p.has("help") || len(p.pos) == 0 {
		io_.println(veoHelp)
		return 0
	}
	key := io_.Env("GEMINI_API_KEY")
	if key == "" {
		io_.eprintln("Error: GEMINI_API_KEY is required")
		return 1
	}
	base := firstNonEmpty(io_.Env("IMAGE_GEN_VEO_BASE_URL"), "https://generativelanguage.googleapis.com/v1beta")
	prompt := strings.Join(p.pos, " ")
	models := dedupModels(p.get("model"))
	to, ok := jsParseInt(p.get("timeout"))
	if !ok {
		to = 600
	}
	budget := time.Duration(max(60, to)) * time.Second
	outPath := resolveOutput(p.get("output"), fmt.Sprintf("%s-%s.mp4", slugify(prompt), timestamp(time.Now())), io_.Env)
	auth := map[string]string{"x-goog-api-key": key}
	seconds := p.get("seconds")

	ell := ""
	if jsLen(prompt) > 100 {
		ell = "…"
	}
	io_.println(fmt.Sprintf("Prompt:  %s%s", jsSlice(prompt, 100), ell))
	io_.println(fmt.Sprintf("Length:  %ss  %s %s  Models: %s\n", seconds, p.get("resolution"), p.get("aspect"), strings.Join(models, " → ")))

	type params struct {
		AspectRatio     string `json:"aspectRatio"`
		Resolution      string `json:"resolution"`
		DurationSeconds any    `json:"durationSeconds"`
		NegativePrompt  string `json:"negativePrompt,omitempty"`
	}
	type instance struct {
		Prompt string `json:"prompt"`
	}
	var op map[string]any
	var used string
	for _, model := range models {
		io_.println(fmt.Sprintf("[%s] submitting…", model))
		body, _ := json.Marshal(struct {
			Instances  []instance `json:"instances"`
			Parameters params     `json:"parameters"`
		}{[]instance{{prompt}}, params{p.get("aspect"), p.get("resolution"), jsNumber(seconds), p.get("negative")}})
		h := map[string]string{"x-goog-api-key": key, "Content-Type": "application/json"}
		status, raw, ferr := fetchJSON("POST", fmt.Sprintf("%s/models/%s:predictLongRunning", base, model), h, body)
		if ferr != nil {
			io_.eprintln("  " + ferr.Error())
			return 1
		}
		var parsedOp map[string]any
		if json.Unmarshal(raw, &parsedOp) != nil {
			parsedOp = map[string]any{}
		}
		if status < 200 || status > 299 {
			io_.eprintln(fmt.Sprintf("  %d %s", status, apiMessage(raw)))
			if status >= 400 && status < 500 && status != 429 {
				continue
			}
			return 1
		}
		op, used = parsedOp, model
		io_.println(fmt.Sprintf("  operation %v", nilStr(op["name"])))
		break
	}
	if op == nil {
		io_.eprintln("\nNo model in the chain accepted the request.")
		return 1
	}

	opName, _ := op["name"].(string)
	start := time.Now()
	truthy := func(m map[string]any) bool { b, _ := m["done"].(bool); return b }
	for !truthy(op) {
		if time.Since(start) > budget {
			io_.eprintln(fmt.Sprintf("\nTimed out after %gs (operation still running).", budget.Seconds()))
			return 1
		}
		io_.sleep(5 * time.Second)
		_, raw, ferr := fetchBytes(base+"/"+opName, auth)
		if ferr != nil {
			io_.eprintln(ferr.Error())
			return 1
		}
		var next map[string]any
		if json.Unmarshal(raw, &next) == nil && next != nil {
			op = next
		}
		io_.out("\r  elapsed %.0fs — done: %v   ", math.Round(time.Since(start).Seconds()), truthy(op))
	}
	if e, ok := op["error"]; ok && e != nil {
		m := ""
		if em, ok := e.(map[string]any); ok {
			m, _ = em["message"].(string)
		}
		if m == "" {
			b, _ := json.Marshal(e)
			m = string(b)
		}
		io_.eprintln("\nGeneration failed: " + m)
		return 1
	}

	respRaw, _ := json.Marshal(op["response"])
	uri, found := "", false
	if op["response"] != nil {
		uri, found = findVideoUri(json.NewDecoder(bytes.NewReader(respRaw)))
	}
	if !found {
		io_.eprintln(fmt.Sprintf("\nCompleted but no video URI found. Response:\n%s", jsSlice(string(respRaw), 600)))
		return 1
	}
	io_.println(fmt.Sprintf("\n  completed with %s, downloading…", used))
	// Billed at completion, so the row is written before the download can fail.
	secsF, _ := strconv.ParseFloat(strings.TrimSpace(seconds), 64)
	vcost, vbasis := videoCost(used, secsF)
	ob, _ := json.Marshal(op)
	if !recordSpend(io_, Row{Provider: "google", Model: used, Kind: "video", Size: p.get("resolution") + " " + p.get("aspect"), Count: 1,
		Seconds: secsF, CostUSD: vcost, CostBasis: vbasis, Output: outPath, Response: stripMedia(ob)}) {
		return 1
	}

	req, _ := http.NewRequest("GET", uri, nil)
	req.Header.Set("x-goog-api-key", key)
	resp, derr := http.DefaultClient.Do(req)
	if derr != nil {
		io_.eprintln("fetch failed")
		return 1
	}
	defer resp.Body.Close()
	buf, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		io_.eprintln(fmt.Sprintf("Download failed: %d %s", resp.StatusCode, string(buf)))
		return 1
	}
	if len(buf) < 10_000 {
		io_.eprintln(fmt.Sprintf("Download suspiciously small (%dB) — refusing to save.", len(buf)))
		return 1
	}
	if err := writeOutput(outPath, buf); err != nil {
		io_.eprintln("Error: " + err.Error())
		return 1
	}
	io_.println(fmt.Sprintf("\n✓ Saved %s (%s KB, %ss)", outPath, kb(len(buf)), seconds))
	return 0
}
