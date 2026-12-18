// The entire Go runtime lives in this worker. Terminating it also frees the film.
importScripts("wasm_exec.js");
onmessage = async ({ data }) => {
  try {
    const go = new Go();
    const response = await fetch("trace.wasm");
    if (!response.ok) throw Error(response.statusText);
    // Compile during download on Pages. Local preview servers may send
    // application/octet-stream, which streaming compilation rejects.
    const stream = WebAssembly.instantiateStreaming && response.headers.get("content-type") === "application/wasm";
    const { instance } = stream
      ? await WebAssembly.instantiateStreaming(response, go.importObject)
      : await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    go.run(instance);
    const { scene, width, camera, softness, samples, bounces } = data;
    traceStart(scene, width, camera, softness, bounces);
    let last = 0;
    for (let i = 1; i <= samples; i++) {
      const show = i === 1 || i === samples || performance.now() - last >= 300;
      const pixels = tracePass(show);
      if (show) {
        postMessage({ pixels, i }, [pixels.buffer]);
        last = performance.now();
      }
    }
  } catch (err) {
    postMessage({ error: String(err) });
  }
};
