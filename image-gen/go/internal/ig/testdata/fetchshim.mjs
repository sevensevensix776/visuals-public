// Test shim: redirects the video scripts' hard-coded API hosts to a local fake,
// so the TS can run with no network and no spend. Loaded via `node --import`.
const fake = process.env.FAKE_BASE;
const real = globalThis.fetch;
globalThis.fetch = (url, opts) => {
  const u = String(url);
  const m = u.match(/^https:\/\/(api\.openai\.com|generativelanguage\.googleapis\.com)(\/.*)$/);
  return real(m ? fake + m[2] : u, opts);
};
