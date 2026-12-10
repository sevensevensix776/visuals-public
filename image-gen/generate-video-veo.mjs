#!/usr/bin/env node

/**
 * generate-video-veo.mjs — Generate short videos via Google's Veo on the Gemini API
 * (submit long-running op → poll → download).
 *
 * Sibling of generate-video.mjs (OpenAI Sora). Same flag surface and self-healing model chain,
 * different wire protocol: Veo is a long-running operation, not a job object.
 *
 * Usage:
 *   node generate-video-veo.mjs "a puppet turning to look at other puppets" --seconds 6
 *   node generate-video-veo.mjs "..." --resolution 1080p --aspect 9:16 -o /path/out.mp4
 *
 * Env: GEMINI_API_KEY
 *
 * Cost note: METERED per second of OUTPUT, billed even on a clip you throw away.
 *   veo-3.1-lite  $0.05/s   (6s = $0.30)  <- default; use for iteration
 *   veo-3.1-fast  $0.10/s   (6s = $0.60)
 *   veo-3.1       $0.40/s   (6s = $2.40)  720p/1080p; 4k is $0.60/s
 * All three are -preview models: Google can retire them, hence the chain + VEO_MODEL_CHAIN.
 */

import { writeFileSync, mkdirSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";

const __dirname = dirname(fileURLToPath(import.meta.url));
const outputDir = join(__dirname, "output");
const BASE = "https://generativelanguage.googleapis.com/v1beta";

const { values, positionals } = parseArgs({
  allowPositionals: true,
  options: {
    seconds: { type: "string", default: "8" },
    resolution: { type: "string", short: "r", default: "720p" },
    aspect: { type: "string", short: "a", default: "16:9" },
    negative: { type: "string" },
    output: { type: "string", short: "o" },
    // newest → oldest; first that accepts the request wins (mirrors generate-video.mjs)
    model: {
      type: "string",
      short: "m",
      default: process.env.VEO_MODEL_CHAIN ||
        "veo-3.1-lite-generate-preview,veo-3.1-fast-generate-preview,veo-3.1-generate-preview",
    },
    timeout: { type: "string", short: "t", default: "600" }, // total poll budget (seconds)
    help: { type: "boolean", short: "h", default: false },
  },
});

if (values.help || positionals.length === 0) {
  console.log(`Usage: node generate-video-veo.mjs <prompt> [options]
  --seconds N        clip length: 4, 6, or 8 (default 8)
  -r, --resolution   720p | 1080p | 4k (default 720p)
  -a, --aspect       16:9 | 9:16 (default 16:9)
      --negative     negative prompt (things to keep OUT of the shot)
  -o, --output       output .mp4 path (default output/<slug>-<ts>.mp4)
  -m, --model        model chain (default lite → fast → standard; override VEO_MODEL_CHAIN)
  -t, --timeout      total poll budget seconds (default 600)`);
  process.exit(0);
}

const key = process.env.GEMINI_API_KEY;
if (!key) { console.error("Error: GEMINI_API_KEY is required"); process.exit(1); }

const prompt = positionals.join(" ");
const models = [...new Set(values.model.split(",").map((s) => s.trim()).filter(Boolean))];
const totalBudgetMs = Math.max(60, parseInt(values.timeout, 10)) * 1000;

const slug = prompt.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "").slice(0, 50);
const ts = new Date().toISOString().replace(/[:.]/g, "-").slice(0, 19);
const outPath = values.output?.includes("/") ? values.output : join(outputDir, values.output || `${slug}-${ts}.mp4`);

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const authHeaders = { "x-goog-api-key": key };

// The exact URI path has moved between Veo revisions, so find the first .uri anywhere in the
// response rather than hardcoding response.generateVideoResponse.generatedSamples[0].video.uri.
function findVideoUri(node) {
  if (!node || typeof node !== "object") return null;
  if (typeof node.uri === "string" && node.uri.startsWith("http")) return node.uri;
  for (const v of Object.values(node)) {
    const hit = findVideoUri(v);
    if (hit) return hit;
  }
  return null;
}

async function submit(model) {
  const res = await fetch(`${BASE}/models/${model}:predictLongRunning`, {
    method: "POST",
    headers: { ...authHeaders, "Content-Type": "application/json" },
    body: JSON.stringify({
      instances: [{ prompt }],
      parameters: {
        aspectRatio: values.aspect,
        resolution: values.resolution,
        // Must be a NUMBER — the public docs show a quoted string, and the API 400s on it.
        durationSeconds: Number(values.seconds),
        ...(values.negative ? { negativePrompt: values.negative } : {}),
      },
    }),
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    const e = new Error(body?.error?.message || JSON.stringify(body).slice(0, 200));
    e.status = res.status;
    throw e;
  }
  return body; // { name: "models/…/operations/…" }
}

console.log(`Prompt:  ${prompt.slice(0, 100)}${prompt.length > 100 ? "…" : ""}`);
console.log(`Length:  ${values.seconds}s  ${values.resolution} ${values.aspect}  Models: ${models.join(" → ")}\n`);

let op, usedModel;
for (const model of models) {
  try {
    console.log(`[${model}] submitting…`);
    op = await submit(model); usedModel = model;
    console.log(`  operation ${op.name}`);
    break;
  } catch (e) {
    console.error(`  ${e.status || ""} ${e.message}`);
    if (e.status && e.status >= 400 && e.status < 500 && e.status !== 429) continue; // try next model
    process.exit(1);
  }
}
if (!op) { console.error("\nNo model in the chain accepted the request."); process.exit(1); }

const start = Date.now();
while (!op.done) {
  if (Date.now() - start > totalBudgetMs) {
    console.error(`\nTimed out after ${totalBudgetMs / 1000}s (operation still running).`);
    process.exit(1);
  }
  await sleep(5000);
  const res = await fetch(`${BASE}/${op.name}`, { headers: authHeaders });
  op = await res.json().catch(() => op);
  process.stdout.write(`\r  elapsed ${Math.round((Date.now() - start) / 1000)}s — done: ${!!op.done}   `);
}
if (op.error) { console.error(`\nGeneration failed: ${op.error.message || JSON.stringify(op.error)}`); process.exit(1); }

const uri = findVideoUri(op.response);
if (!uri) {
  console.error(`\nCompleted but no video URI found. Response:\n${JSON.stringify(op.response).slice(0, 600)}`);
  process.exit(1);
}
console.log(`\n  completed with ${usedModel}, downloading…`);

const dl = await fetch(uri, { headers: authHeaders, redirect: "follow" });
if (!dl.ok) { console.error(`Download failed: ${dl.status} ${await dl.text().catch(() => "")}`); process.exit(1); }
const buf = Buffer.from(await dl.arrayBuffer());
if (buf.length < 10_000) { console.error(`Download suspiciously small (${buf.length}B) — refusing to save.`); process.exit(1); }

const dir = dirname(outPath);
if (!existsSync(dir)) mkdirSync(dir, { recursive: true });
writeFileSync(outPath, buf);
console.log(`\n✓ Saved ${outPath} (${(buf.length / 1024).toFixed(0)} KB, ${values.seconds}s)`);
