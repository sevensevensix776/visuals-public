# image-gen

CLI wrappers around OpenAI's image (`gpt-image-*`) and video (`sora-2`) APIs. Both try a **model chain** newest → oldest and take the first model that returns, so a retired model self-heals instead of erroring. Output lands in `output/` (gitignored). This is what backs the `/image-gen` Claude skill. The doodles in this repo came out of here.

## Status
| | |
|---|---|
| **State** | **active** — the Go binaries are the only caller path. The `/image-gen` skill and `infographic` call `image-gen-go`. The `.mjs` scripts are kept only as the parity reference for `go test`; do not call them. |
| **Last touched** | 2026-07-05 (`generate-video.mjs`); code first written 2026-02-09, images generated through 2026-07-10 |
| **Wired to** | Claude skill `~/.claude/skills/image-gen/SKILL.md` → `image-gen-go "$ARGUMENTS"`; `infographic` → `image-gen-go`. No background jobs. |

## Run
```bash
# images (needs OPENAI_API_KEY in env)
image-gen-go "a minimalist deploy-notification icon"
image-gen-go "icon" --size 1536x1024 --quality high -o my-icon.png
image-gen-go --help
image-gen-go spend --since 2026-11-01      # what the calls cost

# video (Sora; METERED ~$0.10–0.50/sec — keep --seconds small)
image-gen-video-go "a news anchor speaking to camera" --seconds 4

# video (Veo on Gemini; METERED $0.05–0.60/sec — lite is the cheapest of either provider)
image-gen-veo-go "a news anchor speaking" --seconds 6
```

**Which video backend?** Prefer Veo. OpenAI has the Sora API scheduled to shut down **2026-09-24**
with no announced successor, and `veo-3.1-lite` ($0.05/sec) is half the price of `sora-2` ($0.10/sec).
Veo also does 4/6/8s clips where Sora only does 4/8/12.

Defaults: size `1024x1024`, quality `high`, 90s per-attempt timeout, 2 same-model retries on 429/5xx.
Model chain defaults to `gpt-image-2.5-flare,gpt-image-2.6-flare,gpt-image-2,gpt-image-1.5,gpt-image-1`.
Override it globally with the `IMAGE_MODEL_CHAIN` env var (or `VIDEO_MODEL_CHAIN` for Sora) when a
model is retired, so it's a one-line change rather than a code edit.

**Why 2.5 comes before 2.6, the newer model (measured):** 2.5 is "cheaper and not much worse."
The test was seven versions of one pencil-sketch image (four on 2.6, three on 2.5) at medium quality,
1536x1024: 2.6 returned 1,132 output tokens per image, 2.5 returned 343. Both models bill the same
rate ($30 per 1M image output tokens, $5 text in, $8 image in, derived from OpenAI's
`/v1/organization/costs` line items), so the token gap is the whole price gap: about $0.035 against
$0.012 an image, 3x. Ledger rows before 2026-11-05 keep their old estimates, about 7% high.
2.6 stays second in the chain, so it runs only when 2.5 fails. Use `--model gpt-image-2.6-flare`
to ask for it on one image.

## Files
| File | What it is |
|------|-----------|
| `generate.mjs` | Image generator. Model chain + AbortController **and** `Promise.race` timeout (the SDK has historically ignored the abort signal), retry-after-aware 429 handling, 4xx/timeout → skip to next model. |
| `generate-video.mjs` | Sora video generator (create → poll → download `.mp4`). Same self-healing chain shape. Written as a real audio-bearing fixture source for the transcription pipeline. |
| `generate-video-veo.mjs` | Veo video generator on the Gemini API (submit long-running op → poll → download). Same flag surface as `generate-video.mjs`, different wire protocol. Chain `VEO_MODEL_CHAIN`, key `GEMINI_API_KEY`. **Gotcha:** Google's public docs show `durationSeconds` as a quoted string — the API 400s on that and requires a number. |
| `output/` | Generated PNGs/MP4s (~41 entries). Gitignored, not a canonical asset store — copy anything you ship into its real home. |
| `package.json` | One dep: `openai`. No scripts. |

## Related
- `~/.claude/skills/image-gen/SKILL.md` — the skill wrapper (documents the flags; keep it in sync with `--help`).
- `memory/lessons-image-gen.md` — the accumulated gotchas (hung models, timeout behavior).

## ⚠️ Notes
- No secrets in the repo. Both scripts read `OPENAI_API_KEY` from the environment and exit 1 if unset.
- Sora is billed per second of output. `generate-video.mjs` has no spend guard beyond `--seconds`.

## Go port (the caller path since 2026-11-03)
`go/` holds a Go port of all three scripts: `image-gen-go` (generate.mjs), `image-gen-video-go` (generate-video.mjs), `image-gen-veo-go` (generate-video-veo.mjs). Same flags, output text, exit codes and `output/` location. Build: `cd go && for d in image-gen-go image-gen-video-go image-gen-veo-go; do go build -o bin/$d ./cmd/$d; done`. Launchers sit in `~/.local/bin`. Tests (`go test ./...`) run the real JS and the Go port against a local fake API and diff the requests, stdout, stderr, exit code and saved file; nothing is billed.
Go-only env hooks for tests: `IMAGE_GEN_OUTPUT_DIR`, `IMAGE_GEN_VIDEO_BASE_URL`, `IMAGE_GEN_VEO_BASE_URL`. Image uses `OPENAI_BASE_URL`, as the JS SDK does.
**Spend tracking: the Go version is the one that has it; the TS/JS scripts have none and stay as they are.** Every call that returns a result in `image-gen-go`, `image-gen-video-go` and `image-gen-veo-go` appends one JSON line to `data/spend.jsonl` (gitignored; override with `IMAGE_GEN_LEDGER`): time, provider, model, quality, size, image count, tokens when the API returns them, `cost_usd`, `cost_basis`, output file path, and the API response with the image bytes removed. Rejected or timed-out calls return no usage and write no row. If the row cannot be written the run prints `SPEND LEDGER WRITE FAILED` and exits 1.
- `image-gen-go spend [--since YYYY-MM-DD] [--json]` sums the ledger by provider/model. Rows with no known price are counted apart, never as $0.
- `cost_basis`: `usage` (API tokens x that model's rates), `usage_est` (API tokens x borrowed rates, for models not in the table), `table` (per-image or per-second list price), `unknown_price` (`cost_usd` null).
- All prices live in `go/internal/ig/ledger.go` (`imageTokenRates`, `imagePerImage`, `videoPerSecond`). They were entered from memory of public list prices, not re-fetched: check them on the first live run.
- Why not cost-tracker's `cost.db`: it holds one row per vendor per month (the synced invoice total) and has one writer. A per-call row there would count the same dollars twice. The row fields map onto its shape if a roll-up job is added later.
- A first run of 31 calls cost $0.90, all `gpt-image-2.5-flare` (via `infographic`), read back with `image-gen-go spend`.
