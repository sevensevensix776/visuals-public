package ig

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func f(x float64) *float64 { return &x }

// One case per way the cost is derived (or refused).
func TestImageCost(t *testing.T) {
	use := func(textIn, imgIn, out int) *imageUsage {
		u := &imageUsage{InputTokens: textIn + imgIn, OutputTokens: out, TotalTokens: textIn + imgIn + out}
		u.InputTokensDetails.TextTokens, u.InputTokensDetails.ImageTokens = textIn, imgIn
		return u
	}
	cases := []struct {
		name           string
		model, q, size string
		n              int
		u              *imageUsage
		want           *float64
		basis          string
	}{
		// 1000 text in x $5/M + 4160 out x $40/M = 0.005 + 0.1664
		{"usage, known model", "gpt-image-1", "high", "1024x1024", 1, use(1000, 0, 4160), f(0.1714), basisUsage},
		// 1.5 rates: 1000x5 + 500 img x 8 + 4160 x 32, per 1M = 0.005+0.004+0.13312
		{"usage, 1.5 with image input", "gpt-image-1.5", "high", "1024x1024", 1, use(1000, 500, 4160), f(0.14212), basisUsage},
		{"usage, new model borrows 1.5 rates", "gpt-image-2", "high", "1024x1024", 1, use(1000, 0, 4160), f(0.138120), basisUsageEst},
		{"usage, Flare has its own rates", "gpt-image-2.5-flare", "high", "1024x1024", 1, use(1000, 0, 4160), f(0.129800), basisUsage},
		{"no usage: table square", "gpt-image-1", "medium", "1024x1024", 1, nil, f(0.042), basisTable},
		{"no usage: table non-square x2", "gpt-image-1", "high", "1536x1024", 2, nil, f(0.5), basisTable},
		{"no usage, quality not in table", "gpt-image-2.5", "xhigh", "1024x1024", 1, nil, nil, basisUnknown},
		{"no usage, auto size", "gpt-image-1", "high", "auto", 1, nil, nil, basisUnknown},
	}
	for _, c := range cases {
		got, basis := imageCost(c.model, c.q, c.size, c.n, c.u)
		if basis != c.basis || (got == nil) != (c.want == nil) || (got != nil && math.Abs(*got-*c.want) > 1e-9) {
			t.Errorf("%s: got %v/%s want %v/%s", c.name, deref(got), basis, deref(c.want), c.basis)
		}
	}
	if got, b := videoCost("sora-2", 4); b != basisTable || *got != 0.4 {
		t.Errorf("video sora-2 4s: %v %s", deref(got), b)
	}
	if got, b := videoCost("mystery", 4); got != nil || b != basisUnknown {
		t.Errorf("video unknown model must be unpriced, got %v %s", deref(got), b)
	}
}

func deref(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func readRows(t *testing.T, path string) []Row {
	t.Helper()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var rows []Row
	for _, ln := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if ln == "" {
			continue
		}
		var r Row
		if err := json.Unmarshal([]byte(ln), &r); err != nil {
			t.Fatalf("bad ledger line %q: %v", ln, err)
		}
		rows = append(rows, r)
	}
	return rows
}

// A call that returns writes exactly one row; a call that is rejected writes none;
// the image bytes never reach the ledger.
func TestOneCallOneRow(t *testing.T) {
	dir := t.TempDir()
	ledger := filepath.Join(dir, "led", "spend.jsonl")
	n := 0
	srv := newFake(t, func(i int, w http.ResponseWriter, r *http.Request) {
		n++
		var body struct{ Model string }
		_ = json.Unmarshal([]byte(strings.TrimSpace(readBody(r))), &body)
		if body.Model == "retired" {
			w.WriteHeader(404)
			fmt.Fprint(w, `{"error":{"message":"model not found"}}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"created":1,"data":[{"b64_json":%q}],"usage":{"input_tokens":1000,"output_tokens":4160,"total_tokens":5160,"input_tokens_details":{"text_tokens":1000,"image_tokens":0}}}`,
			b64(pngBytes))
	})
	env := map[string]string{"OPENAI_API_KEY": "k", "OPENAI_BASE_URL": srv.srv.URL + "/v1", "IMAGE_GEN_OUTPUT_DIR": dir, "IMAGE_GEN_LEDGER": ledger}

	// first model is rejected (404, no usage), second returns: two requests, one row.
	r := runGo(RunImage, []string{"a red fox", "-m", "retired,gpt-image-1", "-q", "high"}, env)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	if n != 2 {
		t.Fatalf("expected 2 HTTP requests, got %d", n)
	}
	rows := readRows(t, ledger)
	if len(rows) != 1 {
		t.Fatalf("want exactly 1 ledger row, got %d", len(rows))
	}
	row := rows[0]
	files, _ := filepath.Glob(filepath.Join(dir, "a-red-fox-*.png"))
	if len(files) != 1 || row.Output != files[0] {
		t.Errorf("row.output %q does not name the saved file %v", row.Output, files)
	}
	if row.Provider != "openai" || row.Model != "gpt-image-1" || row.Quality != "high" || row.Size != "1024x1024" ||
		row.Count != 1 || row.InputTokens != 1000 || row.OutputTokens != 4160 || row.CostBasis != basisUsage ||
		row.CostUSD == nil || math.Abs(*row.CostUSD-0.1714) > 1e-9 {
		t.Errorf("row wrong: %+v", row)
	}
	if strings.Contains(string(row.Response), "b64_json") || !strings.Contains(string(row.Response), `"usage"`) {
		t.Errorf("response metadata should keep usage and drop image bytes: %s", row.Response)
	}
	line, _ := os.ReadFile(ledger)
	t.Logf("LEDGER %s\nSAMPLE ROW: %s", ledger, strings.TrimSpace(string(line)))

	// all models rejected: the run fails and adds no row.
	r = runGo(RunImage, []string{"x", "-m", "retired"}, env)
	if r.code != 1 || len(readRows(t, ledger)) != 1 {
		t.Errorf("rejected call must not add a row: code=%d rows=%d", r.code, len(readRows(t, ledger)))
	}

	// spend sums the ledger and honours --since.
	s := runGo(RunSpend, nil, env)
	if s.code != 0 || !strings.Contains(s.stdout, "$0.17 over 1 calls") || !strings.Contains(s.stdout, "openai / gpt-image-1") {
		t.Errorf("spend output: %+v", s)
	}
	if s := runGo(RunSpend, []string{"--since", "2999-01-01"}, env); !strings.Contains(s.stdout, "$0.00 over 0 calls") {
		t.Errorf("spend --since future: %+v", s)
	}
	if s := runGo(RunSpend, []string{"--since", "2000-01-01", "--json"}, env); !strings.Contains(s.stdout, `"calls": 1`) {
		t.Errorf("spend --json: %+v", s)
	}
}

// A ledger that cannot be written fails the run loudly (the paid call already happened).
func TestLedgerWriteFailureIsLoud(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	os.WriteFile(blocker, []byte("x"), 0o644)
	srv := newFake(t, func(i int, w http.ResponseWriter, r *http.Request) { imageOK(w) })
	env := map[string]string{"OPENAI_API_KEY": "k", "OPENAI_BASE_URL": srv.srv.URL + "/v1", "IMAGE_GEN_OUTPUT_DIR": dir,
		"IMAGE_GEN_LEDGER": filepath.Join(blocker, "spend.jsonl")}
	r := runGo(RunImage, []string{"x", "-m", "gpt-image-1"}, env)
	if r.code != 1 || !strings.Contains(r.err, "SPEND LEDGER WRITE FAILED") {
		t.Errorf("want loud failure, got %+v", r)
	}
}

func readBody(r *http.Request) string {
	b := make([]byte, 0, 512)
	buf := make([]byte, 512)
	for {
		n, err := r.Body.Read(buf)
		b = append(b, buf[:n]...)
		if err != nil {
			return string(b)
		}
	}
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
