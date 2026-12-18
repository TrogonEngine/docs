// Each worker owns one band and its Go runtime. The compiled module is
// shared by structured clone, so a render needs just one download.
importScripts("wasm_exec.js");
onmessage = async ({ data }) => {
  try {
    if (data.module) {
      const go = new Go();
      const instance = await WebAssembly.instantiate(data.module, go.importObject);
      go.run(instance);
      const { scene, width, camera, softness, bounces, start, end } = data;
      traceStart(scene, width, camera, softness, bounces, start, end);
    }
    const pixels = tracePass(data.count);
    postMessage({ pixels }, [pixels.buffer]);
  } catch (err) {
    postMessage({ error: String(err) });
  }
};
