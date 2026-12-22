// Loads the demo outside the page thread, so that typing stays smooth.
let ready;
async function start(f) {
  importScripts(f.glue);
  const go = new Go();
  const [code, words] = await Promise.all([f.wasm, f.words].map(async (u) => {
    const r = await fetch(u, { signal: AbortSignal.timeout(60000) });
    if (!r.ok) throw new Error(u + ': ' + r.status);
    return r.arrayBuffer();
  }));
  go.run((await WebAssembly.instantiate(code, go.importObject)).instance);
  const err = kyrgyz.load(new Uint8Array(words));
  if (err) throw new Error(err);
}
onmessage = async ({ data: { files, tool, text } }) => {
  try {
    await (ready ??= start(files));
    postMessage({ tool, text, result: tool === 0 ? JSON.parse(kyrgyz.check(text)) : tool === 1 ? kyrgyz.number(text) : kyrgyz.latin(text) });
  } catch (e) {
    ready = undefined;
    postMessage({ error: String(e) });
  }
};
