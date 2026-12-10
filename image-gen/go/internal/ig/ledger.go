package ig

// Spend ledger: one JSON line per paid call that returned a result.
//
// Why a JSONL file and not cost-tracker's data/cost.db: that DB holds one row per
// vendor per MONTH (OpenAI's invoice total, synced from the billing API) and has
// one writer (the TS tool). A per-call row there would count the same dollars twice
// and give it a second writer. This ledger is per call; its fields map onto the
// cost-tracker row shape (vendor=provider, period_month=ts[:7], amount=cost_usd,
// source="image-gen-go", raw_json=response) if a later job wants to roll it up.
//
// Only calls that returned a result are recorded. A 4xx/5xx or a timeout returns no
// usage and is not known to be billed.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Row is one ledger line.
type Row struct {
	TS           string          `json:"ts"`
	Tool         string          `json:"tool"`
	Provider     string          `json:"provider"`
	Model        string          `json:"model"`
	Kind         string          `json:"kind"` // image | video
	Quality      string          `json:"quality,omitempty"`
	Size         string          `json:"size,omitempty"`
	Count        int             `json:"count"`             // images returned
	Seconds      float64         `json:"seconds,omitempty"` // video length asked for
	InputTokens  int             `json:"input_tokens,omitempty"`
	OutputTokens int             `json:"output_tokens,omitempty"`
	TotalTokens  int             `json:"total_tokens,omitempty"`
	CostUSD      *float64        `json:"cost_usd"` // null = no price known; see CostBasis
	CostBasis    string          `json:"cost_basis"`
	Output       string          `json:"output"`
	Response     json.RawMessage `json:"response,omitempty"` // API response with media bytes removed
}

// Cost bases.
const (
	basisUsage    = "usage"         // tokens the API returned x known rates for that model
	basisUsageEst = "usage_est"     // tokens the API returned x rates borrowed from a sibling model
	basisTable    = "table"         // per-image / per-second table below
	basisUnknown  = "unknown_price" // no price: cost_usd is null
)

// ---- THE price tables. Edit prices here and nowhere else. ----
// Check against the provider pricing pages when a model changes; last checked from
// memory of the public list prices, 2026-10-21 (not re-fetched).

// tokenRate is USD per 1M tokens.
type tokenRate struct{ textIn, imageIn, imageOut float64 }

var imageTokenRates = map[string]tokenRate{
	"gpt-image-1":   {5, 10, 40},
	"gpt-image-1.5": {5, 8, 32},
	// Derived from OpenAI's /v1/organization/costs line items against the tokens the API
	// returned, 2026-11-05. Both Flare models bill the same per token; 2.6 just emits more.
	"gpt-image-2.5-flare": {5, 8, 30},
	"gpt-image-2.6-flare": {5, 8, 30},
}

// Models not listed above (gpt-image-2, for one) borrow this family's rates.
const fallbackRateModel = "gpt-image-1.5"

// imagePerImage is USD per image by quality: [square, non-square] (gpt-image-1 list).
var imagePerImage = map[string][2]float64{
	"low":    {0.011, 0.016},
	"medium": {0.042, 0.063},
	"high":   {0.167, 0.25},
}

// videoPerSecond is USD per output second.
var videoPerSecond = map[string]float64{
	"sora-2":                        0.10,
	"sora-2-pro":                    0.30,
	"veo-3.1-lite":                  0.05,
	"veo-3.1-fast":                  0.15,
	"veo-3.1":                       0.40,
	"veo-3.1-lite-generate-preview": 0.05,
}

// imageUsage is the usage block of an images response.
type imageUsage struct {
	InputTokens        int `json:"input_tokens"`
	OutputTokens       int `json:"output_tokens"`
	TotalTokens        int `json:"total_tokens"`
	InputTokensDetails struct {
		TextTokens  int `json:"text_tokens"`
		ImageTokens int `json:"image_tokens"`
	} `json:"input_tokens_details"`
}

func round6(f float64) float64 { return math.Round(f*1e6) / 1e6 }

func rateFor(model string) (tokenRate, bool) {
	// longest family prefix first: "gpt-image-1.5" before "gpt-image-1"
	for _, fam := range []string{"gpt-image-2.6-flare", "gpt-image-2.5-flare", "gpt-image-1.5", "gpt-image-1"} {
		if model == fam || strings.HasPrefix(model, fam+"-") {
			return imageTokenRates[fam], true
		}
	}
	return imageTokenRates[fallbackRateModel], false
}

// imageCost prices one image call. usage may be nil (API returned none).
func imageCost(model, quality, size string, n int, u *imageUsage) (*float64, string) {
	if u != nil && u.OutputTokens > 0 {
		r, known := rateFor(model)
		textIn, imgIn := u.InputTokensDetails.TextTokens, u.InputTokensDetails.ImageTokens
		if textIn+imgIn == 0 {
			textIn = u.InputTokens // no breakdown: price all input as text
		}
		c := round6((float64(textIn)*r.textIn + float64(imgIn)*r.imageIn + float64(u.OutputTokens)*r.imageOut) / 1e6)
		if known {
			return &c, basisUsage
		}
		return &c, basisUsageEst
	}
	row, ok := imagePerImage[quality]
	if !ok {
		return nil, basisUnknown
	}
	idx := 1
	switch size {
	case "1024x1024":
		idx = 0
	case "1536x1024", "1024x1536":
	default:
		return nil, basisUnknown // "auto" or unseen size
	}
	c := round6(row[idx] * float64(n))
	return &c, basisTable
}

func videoCost(model string, seconds float64) (*float64, string) {
	p, ok := videoPerSecond[model]
	if !ok {
		return nil, basisUnknown
	}
	c := round6(p * seconds)
	return &c, basisTable
}

// stripMedia returns raw JSON with media bytes removed: b64_json / bytesBase64Encoded
// keys are dropped and any string over 4096 chars is replaced by a length note.
func stripMedia(raw []byte) json.RawMessage {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	var walk func(any) any
	walk = func(x any) any {
		switch t := x.(type) {
		case map[string]any:
			for k, e := range t {
				if k == "b64_json" || k == "bytesBase64Encoded" {
					delete(t, k)
					continue
				}
				t[k] = walk(e)
			}
		case []any:
			for i := range t {
				t[i] = walk(t[i])
			}
		case string:
			if len(t) > 4096 {
				return fmt.Sprintf("<%d chars>", len(t))
			}
		}
		return x
	}
	b, _ := json.Marshal(walk(v))
	return b
}

// ledgerPath: IMAGE_GEN_LEDGER, else <repo>/data/spend.jsonl (gitignored).
func ledgerPath(env Env) string {
	if p := env("IMAGE_GEN_LEDGER"); p != "" {
		return p
	}
	return filepath.Join(imageGenDir(), "data", "spend.jsonl")
}

// appendRow writes one line. A single O_APPEND write keeps concurrent runs from interleaving.
func appendRow(path string, r Row) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

// recordSpend appends a row and says so loudly on failure: a paid call with no row is the bug this file exists to prevent.
func recordSpend(io_ *IO, r Row) bool {
	if r.TS == "" {
		r.TS = time.Now().UTC().Format(time.RFC3339)
	}
	r.Tool = "image-gen-go"
	if err := appendRow(ledgerPath(io_.Env), r); err != nil {
		io_.eprintln("SPEND LEDGER WRITE FAILED (the paid call went through): " + err.Error())
		return false
	}
	return true
}

// ---- spend verb ----

const spendHelp = `Usage: image-gen-go spend [--since YYYY-MM-DD|RFC3339] [--json]

Sums the spend ledger (IMAGE_GEN_LEDGER, default <image-gen>/data/spend.jsonl).
Rows with no known price are counted separately, never as $0.`

func parseSince(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("--since %q: want YYYY-MM-DD or RFC3339", s)
}

// RunSpend is the `spend` verb.
func RunSpend(args []string, io_ *IO) int {
	p, err := parseArgs(args, []optSpec{
		{name: "since"},
		{name: "json", boolean: true},
		{name: "help", short: "h", boolean: true},
	})
	if err != nil {
		io_.eprintln("Error: " + err.Error())
		return 1
	}
	if p.has("help") {
		io_.println(spendHelp)
		return 0
	}
	var since time.Time
	if s := p.get("since"); s != "" {
		if since, err = parseSince(s); err != nil {
			io_.eprintln("Error: " + err.Error())
			return 1
		}
	}
	path := ledgerPath(io_.Env)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			io_.println("No ledger yet at " + path + ": $0.00 recorded.")
			return 0
		}
		io_.eprintln("Error: " + err.Error())
		return 1
	}
	defer f.Close()

	type agg struct {
		Calls, Images int
		USD           float64
	}
	by := map[string]*agg{}
	var total agg
	unpriced, bad := 0, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var r Row
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			bad++
			continue
		}
		if !since.IsZero() {
			if t, e := time.Parse(time.RFC3339, r.TS); e != nil || t.Before(since) {
				continue
			}
		}
		key := r.Provider + " / " + r.Model
		a := by[key]
		if a == nil {
			a = &agg{}
			by[key] = a
		}
		a.Calls++
		a.Images += r.Count
		total.Calls++
		total.Images += r.Count
		if r.CostUSD == nil {
			unpriced++
			continue
		}
		a.USD += *r.CostUSD
		total.USD += *r.CostUSD
	}
	if err := sc.Err(); err != nil {
		io_.eprintln("Error: " + err.Error())
		return 1
	}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	if p.has("json") {
		out := map[string]any{"ledger": path, "since": p.get("since"), "calls": total.Calls, "usd": round6(total.USD), "unpriced_calls": unpriced, "unreadable_lines": bad}
		bm := map[string]any{}
		for _, k := range keys {
			bm[k] = map[string]any{"calls": by[k].Calls, "images": by[k].Images, "usd": round6(by[k].USD)}
		}
		out["by_model"] = bm
		b, _ := json.MarshalIndent(out, "", "  ")
		io_.println(string(b))
		return 0
	}
	head := "All time"
	if !since.IsZero() {
		head = "Since " + p.get("since")
	}
	io_.println(fmt.Sprintf("%s: $%.2f over %d calls (ledger %s)", head, total.USD, total.Calls, path))
	for _, k := range keys {
		a := by[k]
		io_.println(fmt.Sprintf("  %-40s %4d calls  %4d images  $%.2f", k, a.Calls, a.Images, a.USD))
	}
	if unpriced > 0 {
		io_.println(fmt.Sprintf("  + %d call(s) with no known price (not in the total)", unpriced))
	}
	if bad > 0 {
		io_.eprintln(fmt.Sprintf("  warning: %d unreadable ledger line(s) skipped", bad))
	}
	return 0
}
