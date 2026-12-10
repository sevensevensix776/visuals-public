package ig

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// rec is one request the fake saw. Parity = the Go and JS runs produce equal rec lists.
type rec struct{ Method, Path, Auth, CType, Goog, Body string }

type fake struct {
	srv  *httptest.Server
	mu   sync.Mutex
	recs []rec
}

// newFake serves handler(n, r, body) where n is the 0-based request index.
func newFake(t *testing.T, h func(n int, w http.ResponseWriter, r *http.Request)) *fake {
	f := &fake{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(b))
		f.mu.Lock()
		n := len(f.recs)
		f.recs = append(f.recs, rec{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type"), r.Header.Get("x-goog-api-key"), string(b)})
		f.mu.Unlock()
		h(n, w, r)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fake) take() []rec {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := f.recs
	f.recs = nil
	return r
}

var pngBytes = bytes.Repeat([]byte{0x89, 'P', 'N', 'G', 1, 2, 3, 4}, 400) // 3200 bytes -> "3 KB"

func imageOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"created":1,"data":[{"b64_json":%q}]}`, base64.StdEncoding.EncodeToString(pngBytes))
}

// testLedger keeps every Go run in these tests off the real spend ledger.
var testLedger string

func TestMain(m *testing.M) {
	d, _ := os.MkdirTemp("", "ig-ledger")
	testLedger = filepath.Join(d, "spend.jsonl")
	code := m.Run()
	os.RemoveAll(d)
	os.Exit(code)
}

func envFn(m map[string]string) Env {
	return func(k string) string {
		if v, ok := m[k]; ok {
			return v
		}
		if k == "IMAGE_GEN_LEDGER" {
			return testLedger
		}
		return ""
	}
}

type result struct {
	code        int
	stdout, err string
}

func runGo(fn func([]string, *IO) int, args []string, env map[string]string) result {
	var o, e bytes.Buffer
	code := fn(args, &IO{Stdout: &o, Stderr: &e, Env: envFn(env), Sleep: func(time.Duration) {}})
	return result{code, o.String(), e.String()}
}

func repoDir(t *testing.T) string {
	d, _ := filepath.Abs("../../..")
	if _, err := os.Stat(filepath.Join(d, "generate.mjs")); err != nil {
		t.Skip("JS originals not found")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	return d
}

func runJS(t *testing.T, script string, args []string, env map[string]string, shim bool) result {
	dir := repoDir(t)
	argv := []string{}
	if shim {
		sh, _ := filepath.Abs("testdata/fetchshim.mjs")
		argv = append(argv, "--import", sh)
	}
	argv = append(argv, filepath.Join(dir, script))
	argv = append(argv, args...)
	cmd := exec.Command("node", argv...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME")}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return result{code, o.String(), e.String()}
}

var timing = regexp.MustCompile(`(done in |after )[0-9.]+s`)

func norm(s string) string { return timing.ReplaceAllString(s, "${1}Ns") }

func same(t *testing.T, name string, goR, jsR result, goRecs, jsRecs []rec) {
	t.Helper()
	if goR.code != jsR.code {
		t.Errorf("%s: exit code go=%d js=%d\njs stderr: %s\ngo stderr: %s", name, goR.code, jsR.code, jsR.err, goR.err)
	}
	if norm(goR.stdout) != norm(jsR.stdout) {
		t.Errorf("%s: stdout differs\n--- js\n%q\n--- go\n%q", name, norm(jsR.stdout), norm(goR.stdout))
	}
	if norm(goR.err) != norm(jsR.err) {
		t.Errorf("%s: stderr differs\n--- js\n%q\n--- go\n%q", name, norm(jsR.err), norm(goR.err))
	}
	if fmt.Sprint(goRecs) != fmt.Sprint(jsRecs) {
		t.Errorf("%s: requests differ\n--- js\n%v\n--- go\n%v", name, jsRecs, goRecs)
	}
}

func TestHelpMatchesJS(t *testing.T) {
	for _, c := range []struct {
		script string
		fn     func([]string, *IO) int
	}{{"generate.mjs", RunImage}, {"generate-video.mjs", RunVideo}, {"generate-video-veo.mjs", RunVeo}} {
		g := runGo(c.fn, []string{"--help"}, nil)
		j := runJS(t, c.script, []string{"--help"}, nil, false)
		if g.code != 0 || g.stdout != j.stdout {
			t.Errorf("%s help differs\njs: %q\ngo: %q", c.script, j.stdout, g.stdout)
		}
	}
}

// Image: every scenario runs the real JS (OpenAI SDK) and the Go port against the
// same fake via OPENAI_BASE_URL; requests, stdout, stderr, exit code and file must match.
func TestImageParity(t *testing.T) {
	scenarios := map[string]func(n int, w http.ResponseWriter, r *http.Request){
		"ok": func(n int, w http.ResponseWriter, r *http.Request) { imageOK(w) },
		"first-model-404-falls-through": func(n int, w http.ResponseWriter, r *http.Request) {
			if n == 0 {
				w.WriteHeader(404)
				fmt.Fprint(w, `{"error":{"message":"The model does not exist","type":"invalid_request_error"}}`)
				return
			}
			imageOK(w)
		},
		"500-then-ok-sdk-retry": func(n int, w http.ResponseWriter, r *http.Request) {
			if n == 0 {
				w.WriteHeader(500)
				fmt.Fprint(w, `{"error":{"message":"boom"}}`)
				return
			}
			imageOK(w)
		},
		"all-models-400": func(n int, w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"message":"bad size"}}`)
		},
	}
	argsets := map[string][]string{
		"ok":                            {"a red fox", "--size", "1536x1024", "-q", "low"},
		"first-model-404-falls-through": {"a red fox", "-m", "m-one,m-two", "-f", "m-two,m-three"},
		"500-then-ok-sdk-retry":         {"a red fox", "-m", "only-model"},
		"all-models-400":                {"a red fox", "-m", "m-one,m-two", "-r", "0"},
	}
	for name, h := range scenarios {
		t.Run(name, func(t *testing.T) {
			repoDir(t)
			f := newFake(t, h)
			tmp := t.TempDir()
			jsOut, goOut := filepath.Join(tmp, "js", "out.png"), filepath.Join(tmp, "go", "out.png")
			env := map[string]string{"OPENAI_API_KEY": "test-key", "OPENAI_BASE_URL": f.srv.URL + "/v1"}
			js := runJS(t, "generate.mjs", append(append([]string{}, argsets[name]...), "-o", jsOut), env, false)
			jsRecs := f.take()
			g := runGo(RunImage, append(append([]string{}, argsets[name]...), "-o", goOut), env)
			goRecs := f.take()
			js.stdout = strings.ReplaceAll(js.stdout, jsOut, "OUT")
			g.stdout = strings.ReplaceAll(g.stdout, goOut, "OUT")
			same(t, name, g, js, goRecs, jsRecs)
			jb, jerr := os.ReadFile(jsOut)
			gb, gerr := os.ReadFile(goOut)
			if (jerr == nil) != (gerr == nil) || !bytes.Equal(jb, gb) {
				t.Errorf("output file differs: js err=%v len=%d, go err=%v len=%d", jerr, len(jb), gerr, len(gb))
			}
			if g.code == 0 && !bytes.Equal(gb, pngBytes) {
				t.Errorf("saved file is not the decoded b64 payload")
			}
		})
	}
}

// Sora: the JS has no base-URL override, so a fetch shim redirects its hard-coded host to the fake.
func TestSoraParity(t *testing.T) {
	repoDir(t)
	mp4 := bytes.Repeat([]byte{'v'}, 2048)
	f := newFake(t, func(n int, w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST":
			fmt.Fprint(w, `{"id":"vid_1","status":"queued"}`)
		case strings.HasSuffix(r.URL.Path, "/content"):
			w.Write(mp4)
		default:
			fmt.Fprint(w, `{"id":"vid_1","status":"completed","progress":100}`)
		}
	})
	tmp := t.TempDir()
	jsOut, goOut := filepath.Join(tmp, "js", "o.mp4"), filepath.Join(tmp, "go", "o.mp4")
	base := []string{"a news anchor", "--seconds", "8", "-s", "720x1280", "-m", "sora-2"}
	js := runJS(t, "generate-video.mjs", append(append([]string{}, base...), "-o", jsOut), map[string]string{"OPENAI_API_KEY": "k", "FAKE_BASE": f.srv.URL}, true)
	jsRecs := f.take()
	g := runGo(RunVideo, append(append([]string{}, base...), "-o", goOut), map[string]string{"OPENAI_API_KEY": "k", "IMAGE_GEN_VIDEO_BASE_URL": f.srv.URL + "/v1/videos"})
	goRecs := f.take()
	js.stdout = strings.ReplaceAll(js.stdout, jsOut, "OUT")
	g.stdout = strings.ReplaceAll(g.stdout, goOut, "OUT")
	same(t, "sora", g, js, goRecs, jsRecs)
	if len(goRecs) != 3 || goRecs[0].Body != `{"model":"sora-2","prompt":"a news anchor","seconds":"8","size":"720x1280"}` {
		t.Errorf("unexpected sora create request: %+v", goRecs)
	}
	if b, _ := os.ReadFile(goOut); !bytes.Equal(b, mp4) {
		t.Errorf("sora output not saved")
	}
}

func TestVeoParity(t *testing.T) {
	repoDir(t)
	mp4 := bytes.Repeat([]byte{'v'}, 20000)
	var f *fake
	f = newFake(t, func(n int, w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			fmt.Fprintf(w, `{"name":"models/m/operations/op1","done":true,"response":{"generateVideoResponse":{"generatedSamples":[{"video":{"uri":"%s/dl/video.mp4"}}]}}}`, f.srv.URL)
			return
		}
		w.Write(mp4)
	})
	tmp := t.TempDir()
	jsOut, goOut := filepath.Join(tmp, "js", "o.mp4"), filepath.Join(tmp, "go", "o.mp4")
	base := []string{"a puppet", "--seconds", "6", "-r", "1080p", "-a", "9:16", "--negative", "text", "-m", "veo-x"}
	js := runJS(t, "generate-video-veo.mjs", append(append([]string{}, base...), "-o", jsOut), map[string]string{"GEMINI_API_KEY": "gk", "FAKE_BASE": f.srv.URL}, true)
	jsRecs := f.take()
	g := runGo(RunVeo, append(append([]string{}, base...), "-o", goOut), map[string]string{"GEMINI_API_KEY": "gk", "IMAGE_GEN_VEO_BASE_URL": f.srv.URL + "/v1beta"})
	goRecs := f.take()
	js.stdout = strings.ReplaceAll(js.stdout, jsOut, "OUT")
	g.stdout = strings.ReplaceAll(g.stdout, goOut, "OUT")
	same(t, "veo", g, js, goRecs, jsRecs)
	want := `{"instances":[{"prompt":"a puppet"}],"parameters":{"aspectRatio":"9:16","resolution":"1080p","durationSeconds":6,"negativePrompt":"text"}}`
	if len(goRecs) != 2 || goRecs[0].Body != want {
		t.Errorf("unexpected veo submit request: %+v", goRecs)
	}
	if b, _ := os.ReadFile(goOut); !bytes.Equal(b, mp4) {
		t.Errorf("veo output not saved")
	}
}

// Go-only: the paths the JS cannot reach without a real wait (15s 429 sleep, key check, default dir).
func TestImageEdges(t *testing.T) {
	// 429 on every call: SDK retries twice, then the script sleeps the fixed 15s (JS reads a header the SDK error lacks).
	f := newFake(t, func(n int, w http.ResponseWriter, r *http.Request) {
		if n >= 6 {
			imageOK(w)
			return
		}
		w.Header().Set("retry-after", "3")
		w.WriteHeader(429)
		fmt.Fprint(w, `{"error":{"message":"slow down"}}`)
	})
	var slept []time.Duration
	var o, e bytes.Buffer
	dir := t.TempDir()
	code := RunImage([]string{"x", "-m", "m1", "-r", "2"}, &IO{Stdout: &o, Stderr: &e, Sleep: func(d time.Duration) { slept = append(slept, d) },
		Env: envFn(map[string]string{"OPENAI_API_KEY": "k", "OPENAI_BASE_URL": f.srv.URL + "/v1", "IMAGE_GEN_OUTPUT_DIR": dir})})
	if code != 0 || !strings.Contains(e.String(), "429 rate limited; sleeping 15s") {
		t.Fatalf("code=%d stderr=%s", code, e.String())
	}
	if len(slept) < 3 || slept[2] != 15*time.Second || slept[0] != 3*time.Second {
		t.Errorf("sleeps = %v", slept)
	}
	// default output name lands in the output dir, slugged
	files, _ := filepath.Glob(filepath.Join(dir, "x-*.png"))
	if len(files) != 1 {
		t.Errorf("expected one slugged png in output dir, got %v", files)
	}
	// missing key: exit 1 before any request
	r := runGo(RunImage, []string{"x"}, map[string]string{})
	if r.code != 1 || r.err != "Error: OPENAI_API_KEY environment variable is required\n" {
		t.Errorf("missing key: %+v", r)
	}
	// no prompt: help, exit 0
	if r := runGo(RunImage, nil, nil); r.code != 0 || !strings.HasPrefix(r.stdout, "Usage: node generate.mjs") {
		t.Errorf("no-arg help: %+v", r)
	}
	// unknown flag: exit 1
	if r := runGo(RunImage, []string{"x", "--bogus"}, nil); r.code != 1 {
		t.Errorf("unknown flag exit = %d", r.code)
	}
}
