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

// fetchJSON mirrors `fetch(...)` + `res.json().catch(...)`. A network failure
// returns err (the JS TypeError "fetch failed"). A non-JSON body gives raw=nil.
func fetchJSON(method, url string, hdr map[string]string, body []byte) (status int, raw []byte, err error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, _ := http.NewRequest(method, url, rd)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, e := http.DefaultClient.Do(req)
	if e != nil {
		return 0, nil, fmt.Errorf("fetch failed")
	}
	defer resp.Body.Close()
	raw, _ = io.ReadAll(resp.Body)
	return resp.StatusCode, raw, nil
}

func fetchBytes(url string, hdr map[string]string) (int, []byte, error) {
	return fetchJSON("GET", url, hdr, nil)
}

const videoHelp = `Usage: node generate-video.mjs <prompt> [options]
  --seconds N     clip length (default 4; Sora supports ~4/8/12)
  -s, --size      WxH (default 1280x720; also 720x1280, 1024x1792, 1792x1024)
  -o, --output    output .mp4 path (default output/<slug>-<ts>.mp4)
  -m, --model     model chain (default sora-2,sora-2-pro; override VIDEO_MODEL_CHAIN)
  -t, --timeout   total poll budget seconds (default 600)`

// RunVideo is generate-video.mjs (Sora: create, poll, download).
// IMAGE_GEN_VIDEO_BASE_URL is a Go-only override so tests never hit the paid API.
func RunVideo(args []string, io_ *IO) int {
	p, err := parseArgs(args, []optSpec{
		{name: "seconds", def: "4"},
		{name: "size", short: "s", def: "1280x720"},
		{name: "output", short: "o"},
		{name: "model", short: "m", def: firstNonEmpty(io_.Env("VIDEO_MODEL_CHAIN"), "sora-2,sora-2-pro")},
		{name: "timeout", short: "t", def: "600"},
		{name: "help", short: "h", boolean: true},
	})
	if err != nil {
		io_.err("TypeError [ERR_PARSE_ARGS_UNKNOWN_OPTION]: %s\n", err)
		return 1
	}
	if p.has("help") || len(p.pos) == 0 {
		io_.println(videoHelp)
		return 0
	}
	key := io_.Env("OPENAI_API_KEY")
	if key == "" {
		io_.eprintln("Error: OPENAI_API_KEY is required")
		return 1
	}
	api := firstNonEmpty(io_.Env("IMAGE_GEN_VIDEO_BASE_URL"), "https://api.openai.com/v1/videos")
	prompt := strings.Join(p.pos, " ")
	models := dedupModels(p.get("model"))
	to, ok := jsParseInt(p.get("timeout"))
	if !ok {
		to = 600
	}
	budget := time.Duration(max(60, to)) * time.Second
	outPath := resolveOutput(p.get("output"), fmt.Sprintf("%s-%s.mp4", slugify(prompt), timestamp(time.Now())), io_.Env)
	auth := map[string]string{"Authorization": "Bearer " + key}
	seconds := p.get("seconds")

	ell := ""
	if jsLen(prompt) > 100 {
		ell = "…"
	}
	io_.println(fmt.Sprintf("Prompt:  %s%s", jsSlice(prompt, 100), ell))
	io_.println(fmt.Sprintf("Length:  %ss  Size: %s  Models: %s\n", seconds, p.get("size"), strings.Join(models, " → ")))

	var job map[string]any
	var jobID, used string
	for _, model := range models {
		io_.println(fmt.Sprintf("[%s] creating video job…", model))
		// Field order matches the JS: model, prompt, seconds (string), size.
		body, _ := json.Marshal(struct {
			Model   string `json:"model"`
			Prompt  string `json:"prompt"`
			Seconds string `json:"seconds"`
			Size    string `json:"size"`
		}{model, prompt, seconds, p.get("size")})
		h := map[string]string{"Authorization": auth["Authorization"], "Content-Type": "application/json"}
		status, raw, ferr := fetchJSON("POST", api, h, body)
		if ferr != nil {
			io_.eprintln("  " + ferr.Error())
			return 1
		}
		var parsedJob map[string]any
		if json.Unmarshal(raw, &parsedJob) != nil {
			parsedJob = map[string]any{}
		}
		if status < 200 || status > 299 {
			io_.eprintln(fmt.Sprintf("  %d %s", status, apiMessage(raw)))
			if status >= 400 && status < 500 && status != 429 {
				continue
			}
			return 1
		}
		job, used = parsedJob, model
		jobID, _ = job["id"].(string)
		io_.println(fmt.Sprintf("  job %s — status %v", jobID, nilStr(job["status"])))
		break
	}
	if job == nil {
		io_.eprintln("\nNo model in the chain accepted the request.")
		return 1
	}

	start := time.Now()
	for {
		if time.Since(start) > budget {
			io_.eprintln(fmt.Sprintf("\nTimed out after %g%s (still %v).", budget.Seconds(), "s", nilStr(job["status"])))
			return 1
		}
		_, raw, ferr := fetchBytes(api+"/"+jobID, auth)
		if ferr != nil {
			io_.eprintln(ferr.Error())
			return 1
		}
		var next map[string]any
		if json.Unmarshal(raw, &next) == nil && next != nil {
			job = next
		}
		pct := ""
		if v, ok := job["progress"]; ok && v != nil {
			pct = fmt.Sprintf(" %v%%", v)
		}
		io_.out("\r  status: %v%s   ", nilStr(job["status"]), pct)
		st, _ := job["status"].(string)
		if st == "completed" {
			break
		}
		if st == "failed" {
			m := "unknown"
			if e, ok := job["error"].(map[string]any); ok {
				if s, ok := e["message"].(string); ok && s != "" {
					m = s
				}
			}
			io_.eprintln("\nGeneration failed: " + m)
			return 1
		}
		io_.sleep(5 * time.Second)
	}
	io_.println(fmt.Sprintf("\n  completed with %s, downloading…", used))
	// Billed at completion, so the row is written before the download can fail.
	secsF, _ := strconv.ParseFloat(strings.TrimSpace(seconds), 64)
	vcost, vbasis := videoCost(used, secsF)
	jb, _ := json.Marshal(job)
	if !recordSpend(io_, Row{Provider: "openai", Model: used, Kind: "video", Size: p.get("size"), Count: 1, Seconds: secsF,
		CostUSD: vcost, CostBasis: vbasis, Output: outPath, Response: stripMedia(jb)}) {
		return 1
	}

	status, buf, ferr := fetchBytes(api+"/"+jobID+"/content", auth)
	if ferr != nil {
		io_.eprintln(ferr.Error())
		return 1
	}
	if status < 200 || status > 299 {
		io_.eprintln(fmt.Sprintf("Download failed: %d %s", status, string(buf)))
		return 1
	}
	if err := writeOutput(outPath, buf); err != nil {
		io_.eprintln("Error: " + err.Error())
		return 1
	}
	io_.println(fmt.Sprintf("\n✓ Saved %s (%s KB, %ss)", outPath, kb(len(buf)), seconds))
	return 0
}

// nilStr prints a JSON value the way a JS template literal would (undefined for absent).
func nilStr(v any) any {
	if v == nil {
		return "undefined"
	}
	return v
}

// jsNumber mirrors Number(s) for the Veo durationSeconds field; NaN marshals to null.
func jsNumber(s string) any {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsInf(f, 0) {
		return nil
	}
	return f
}
