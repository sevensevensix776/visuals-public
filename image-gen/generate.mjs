#!/usr/bin/env node

/**
 * generate.mjs — Generate images via OpenAI's image API.
 *
 * Resilient version with timeout, retries, and optional fallback model.
 *
 * Usage:
 *   node generate.mjs "a cerebro brain logo, minimalist, dark background"
 *   node generate.mjs "icon" --size 1024x1024 --quality high
 *   node generate.mjs "icon" -o notify-icon.png --timeout 120 --retries 3
 *   node generate.mjs "icon" --model gpt-image-2 --fallback gpt-image-1.5
 *
 * Env: OPENAI_API_KEY
 */

import { writeFileSync, mkdirSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";

const __dirname = dirname(fileURLToPath(import.meta.url));
const outputDir = join(__dirname, "output");

const { values, positionals } = parseArgs({
  allowPositionals: true,
  options: {
    size: { type: "string", short: "s", default: "1024x1024" },
    quality: { type: "string", short: "q", default: "high" },
    output: { type: "string", short: "o" },
    model: {
      type: "string",
      short: "m",
      // 2.5 leads over the newer 2.6 on purpose: cheaper and not much worse. See README.md.
      // Preference chain, newest → oldest, tried in order. Override the whole chain via the
      // IMAGE_MODEL_CHAIN env var so a model retirement/launch is a one-line change, not a code edit.
      default:
        process.env.IMAGE_MODEL_CHAIN ||
        "gpt-image-2.5-flare,gpt-image-2.6-flare,gpt-image-2,gpt-image-1.5,gpt-image-1",
    },
    fallback: { type: "string", short: "f" },
    timeout: { type: "string", short: "t", default: "90" },
    retries: { type: "string", short: "r", default: "2" },
    help: { type: "boolean", short: "h", default: false },
  },
});

if (values.help || positionals.length === 0) {
  console.log(`Usage: node generate.mjs <prompt> [options]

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
  - Logs elapsed time per attempt so you can see whether the API is responding.`);
  process.exit(0);
}

const prompt = positionals.join(" ");
const timeoutMs = Math.max(10, parseInt(values.timeout, 10)) * 1000;
const maxRetries = Math.max(0, parseInt(values.retries, 10));
const models = [
  ...new Set(
    [values.model, values.fallback]
      .filter(Boolean)
      .flatMap((s) => s.split(","))
      .map((s) => s.trim())
      .filter(Boolean),
  ),
];

if (!process.env.OPENAI_API_KEY) {
  console.error("Error: OPENAI_API_KEY environment variable is required");
  process.exit(1);
}

let OpenAI;
try {
  OpenAI = (await import("openai")).default;
} catch {
  console.error("Missing dependency. Run: npm install openai");
  process.exit(1);
}

const openai = new OpenAI();

function slugify(text) {
  return text
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "")
    .slice(0, 50);
}

const timestamp = new Date().toISOString().replace(/[:.]/g, "-").slice(0, 19);
const outputFilename = values.output || `${slugify(prompt)}-${timestamp}.png`;
const outputPath = values.output?.includes("/")
  ? values.output
  : join(outputDir, outputFilename);

console.log(`Prompt:   ${prompt.slice(0, 100)}${prompt.length > 100 ? "..." : ""}`);
console.log(`Size:     ${values.size}`);
console.log(`Quality:  ${values.quality}`);
console.log(`Timeout:  ${timeoutMs / 1000}s per attempt`);
console.log(`Models:   ${models.join(" → ")}`);
console.log(`Retries:  ${maxRetries} per model (timeout / unknown-model skips to next)`);
console.log();

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function tryGenerate(model) {
  const start = Date.now();
  // Belt-and-suspenders timeout. AbortController *tries* to cancel the underlying HTTP request;
  // Promise.race GUARANTEES we stop waiting even if the SDK ignores the signal (it has,
  // historically — see image-gen lessons), so a hung model can never wedge the whole run.
  const controller = new AbortController();
  let timer;
  const timeout = new Promise((_, reject) => {
    timer = setTimeout(() => {
      controller.abort();
      reject(Object.assign(new Error("timeout"), { name: "TimeoutError" }));
    }, timeoutMs);
  });
  try {
    const request = openai.images.generate(
      { model, prompt, size: values.size, quality: values.quality },
      { signal: controller.signal },
    );
    const result = await Promise.race([request, timeout]);
    const elapsed = ((Date.now() - start) / 1000).toFixed(1);
    return { result, elapsed };
  } finally {
    clearTimeout(timer);
  }
}

async function generateWithChain(chain) {
  let lastErr;
  for (const model of chain) {
    for (let attempt = 1; attempt <= maxRetries + 1; attempt++) {
      const start = Date.now();
      try {
        console.log(`[${model}] attempt ${attempt}/${maxRetries + 1}…`);
        const { result, elapsed } = await tryGenerate(model);
        console.log(`  done in ${elapsed}s`);
        return result;
      } catch (err) {
        lastErr = err;
        const elapsed = ((Date.now() - start) / 1000).toFixed(1);
        const isAbort =
          err.name === "AbortError" ||
          err.name === "TimeoutError" ||
          err.message?.includes("aborted") ||
          err.message === "timeout";
        const status = err.status || err.response?.status;

        if (isAbort) {
          // A hung model won't un-hang on retry — skip the rest of its budget, try the next model.
          console.error(`  timed out after ${elapsed}s — skipping to next model`);
          break;
        }
        if (status === 429) {
          const retryAfter = parseInt(err.response?.headers?.get?.("retry-after") || "15", 10);
          console.error(`  429 rate limited; sleeping ${retryAfter}s before retry`);
          await sleep(retryAfter * 1000);
          continue;
        }
        if (status && status >= 400 && status < 500 && status !== 408) {
          // Unknown / deprecated / invalid model (or bad request) — no point retrying; next model.
          console.error(`  ${status} ${err.message} — model unavailable, skipping to next`);
          break;
        }
        console.error(`  error after ${elapsed}s: ${err.message}${status ? ` (status ${status})` : ""}`);
        if (attempt <= maxRetries) {
          await sleep(Math.min(2 ** (attempt - 1) * 1000, 8000));
        }
      }
    }
  }
  throw lastErr || new Error("all models failed");
}

let result;
try {
  result = await generateWithChain(models);
} catch (err) {
  console.error(`\nEvery model in the chain failed (${models.join(", ")}): ${err.message}`);
  process.exit(1);
}

const b64 = result.data[0].b64_json;
const buffer = Buffer.from(b64, "base64");

const dir = dirname(outputPath);
if (!existsSync(dir)) {
  mkdirSync(dir, { recursive: true });
}

writeFileSync(outputPath, buffer);
console.log(`\n✓ Saved to ${outputPath} (${(buffer.length / 1024).toFixed(0)} KB)`);
