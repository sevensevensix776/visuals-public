#!/usr/bin/env node

/**
 * generate-video.mjs — Generate short videos via OpenAI's Sora video API (create → poll → download).
 *
 * Companion to generate.mjs (images). Sora 2 renders video WITH synchronized audio/dialogue, so a
 * clip of someone talking is a real test fixture for a transcription pipeline (not just silent frames).
 *
 * Usage:
 *   node generate-video.mjs "a news anchor speaking to camera about technology" --seconds 4
 *   node generate-video.mjs "..." -o /path/to/out.mp4 --size 1280x720 --model sora-2
 *
 * Env: OPENAI_API_KEY
 *
 * Cost note: Sora is METERED (~$0.10–0.50/sec depending on model). Keep --seconds small for tests.
 */

import { writeFileSync, mkdirSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";

const __dirname = dirname(fileURLToPath(import.meta.url));
const outputDir = join(__dirname, "output");
const API = "https://api.openai.com/v1/videos";

const { values, positionals } = parseArgs({
  allowPositionals: true,
  options: {
    seconds: { type: "string", default: "4" },
    size: { type: "string", short: "s", default: "1280x720" },
    output: { type: "string", short: "o" },
    // newest → oldest; first that accepts the request wins (mirrors the image skill's self-healing chain)
    model: { type: "string", short: "m", default: process.env.VIDEO_MODEL_CHAIN || "sora-2,sora-2-pro" },
    timeout: { type: "string", short: "t", default: "600" }, // total poll budget (seconds)
    help: { type: "boolean", short: "h", default: false },
  },
});

if (values.help || positionals.length === 0) {
  console.log(`Usage: node generate-video.mjs <prompt> [options]
  --seconds N     clip length (default 4; Sora supports ~4/8/12)
  -s, --size      WxH (default 1280x720; also 720x1280, 1024x1792, 1792x1024)
  -o, --output    output .mp4 path (default output/<slug>-<ts>.mp4)
  -m, --model     model chain (default sora-2,sora-2-pro; override VIDEO_MODEL_CHAIN)
  -t, --timeout   total poll budget seconds (default 600)`);
  process.exit(0);
}

const key = process.env.OPENAI_API_KEY;
if (!key) { console.error("Error: OPENAI_API_KEY is required"); process.exit(1); }

const prompt = positionals.join(" ");
const models = [...new Set(values.model.split(",").map((s) => s.trim()).filter(Boolean))];
const totalBudgetMs = Math.max(60, parseInt(values.timeout, 10)) * 1000;

const slug = prompt.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "").slice(0, 50);
const ts = new Date().toISOString().replace(/[:.]/g, "-").slice(0, 19);
const outPath = values.output?.includes("/") ? values.output : join(outputDir, values.output || `${slug}-${ts}.mp4`);

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const authHeaders = { Authorization: `Bearer ${key}` };

async function createJob(model) {
  const res = await fetch(API, {
    method: "POST",
    headers: { ...authHeaders, "Content-Type": "application/json" },
    body: JSON.stringify({ model, prompt, seconds: String(values.seconds), size: values.size }),
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    const msg = body?.error?.message || JSON.stringify(body).slice(0, 200);
    const e = new Error(msg); e.status = res.status; throw e;
  }
  return body; // { id, status, ... }
}

console.log(`Prompt:  ${prompt.slice(0, 100)}${prompt.length > 100 ? "…" : ""}`);
console.log(`Length:  ${values.seconds}s  Size: ${values.size}  Models: ${models.join(" → ")}\n`);

// create (try the model chain — skip to next on 4xx "model unavailable")
let job, usedModel;
for (const model of models) {
  try {
    console.log(`[${model}] creating video job…`);
    job = await createJob(model); usedModel = model;
    console.log(`  job ${job.id} — status ${job.status}`);
    break;
  } catch (e) {
    console.error(`  ${e.status || ""} ${e.message}`);
    if (e.status && e.status >= 400 && e.status < 500 && e.status !== 429) continue; // try next model
    process.exit(1);
  }
}
if (!job) { console.error("\nNo model in the chain accepted the request."); process.exit(1); }

// poll
const start = Date.now();
while (true) {
  if (Date.now() - start > totalBudgetMs) { console.error(`\nTimed out after ${totalBudgetMs / 1000}s (still ${job.status}).`); process.exit(1); }
  const res = await fetch(`${API}/${job.id}`, { headers: authHeaders });
  job = await res.json().catch(() => job);
  const pct = job.progress != null ? ` ${job.progress}%` : "";
  process.stdout.write(`\r  status: ${job.status}${pct}   `);
  if (job.status === "completed") break;
  if (job.status === "failed") { console.error(`\nGeneration failed: ${job?.error?.message || "unknown"}`); process.exit(1); }
  await sleep(5000);
}
console.log(`\n  completed with ${usedModel}, downloading…`);

// download the mp4
const dl = await fetch(`${API}/${job.id}/content`, { headers: authHeaders });
if (!dl.ok) { console.error(`Download failed: ${dl.status} ${await dl.text().catch(() => "")}`); process.exit(1); }
const buf = Buffer.from(await dl.arrayBuffer());
const dir = dirname(outPath);
if (!existsSync(dir)) mkdirSync(dir, { recursive: true });
writeFileSync(outPath, buf);
console.log(`\n✓ Saved ${outPath} (${(buf.length / 1024).toFixed(0)} KB, ${values.seconds}s)`);
