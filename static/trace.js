const traceWorkerURL = document.currentScript.dataset.worker;

for (const demo of document.querySelectorAll(".ray-demo")) {
  const scene = demo.dataset.scene;
  const poster = demo.querySelector("img");
  const canvas = document.createElement("canvas");
  canvas.hidden = true;
  canvas.setAttribute("aria-label", poster.alt);
  const form = document.createElement("form");
  form.innerHTML = `
    <fieldset>
      <legend>Ray tracing · WebAssembly</legend>
      <label>Camera<select name="camera">
        <option value="-1">Left</option><option value="0" selected>Center</option><option value="1">Right</option>
      </select></label>
      <label>Light size<select name="softness">
        <option value="0">Point</option><option value=".09" selected>Soft</option><option value=".18">Wide</option>
      </select></label>
      <label>Bounces<select name="bounces">
        <option value="0">0 · Direct</option><option value="1">1</option><option value="4" selected>4</option>
      </select></label>
      <label>Quality<select name="quality">
        <option value="320">Preview</option><option value="640">Fine</option><option value="1280">HD</option>
      </select></label>
    </fieldset>
    <div class="trace-actions">
      <button type="submit">Run in browser</button>
      <button type="button" hidden>Save PNG</button>
      <output role="status">Reference render</output>
    </div>`;
  demo.append(canvas, form);
  const [run, save] = form.querySelectorAll("button");
  const status = form.querySelector("output");
  const settings = form.querySelector("fieldset");
  let job;
  function stop(message) {
    job?.abort();
    job = null;
    settings.disabled = false;
    run.textContent = "Run in browser";
    status.textContent = message;
  }
  function reset() {
    canvas.hidden = save.hidden = true;
    poster.hidden = false;
    status.textContent = "Reference render";
  }
  form.onchange = reset;
  form.onsubmit = async event => {
    event.preventDefault();
    if (job) return stop("Stopped");
    const { camera, softness, bounces, quality } = form.elements;
    const width = Number(quality.value);
    const samples = width === 320 ? 16 : width === 640 ? 48 : 96;
    const opts = { scene, width, camera: +camera.value, softness: +softness.value, bounces: +bounces.value };
    job = new AbortController();
    const { signal } = job;
    const fail = () => {
      if (!signal.aborted) stop("Could not run WebAssembly. Try the command below.");
    };
    reset();
    settings.disabled = true;
    status.textContent = "Loading WebAssembly…";
    run.textContent = "Stop";
    try {
      const base = document.body.dataset.base;
      const response = await fetch(base + "trace.wasm", { signal, cache: "no-cache" });
      if (!response.ok) return fail();
      // Local servers may send a generic MIME type, which streaming rejects.
      const stream = WebAssembly.compileStreaming && response.headers.get("content-type") === "application/wasm";
      const module = stream ? await WebAssembly.compileStreaming(response) : await WebAssembly.compile(await response.arrayBuffer());
      if (signal.aborted) return;

      traceBands(module, opts, samples, signal, fail, (bands, completed, height) => {
        if (canvas.hidden) {
          canvas.width = width;
          canvas.height = height;
          poster.hidden = true;
          canvas.hidden = save.hidden = false;
        }
        const ctx = canvas.getContext("2d");
        for (const band of bands) ctx.putImageData(band.image, 0, band.start);
        const progress = width + " × " + height + " · " + completed + "/" + samples + " samples";
        if (completed === samples) return stop(progress);
        status.textContent = progress;
      });
    } catch { fail(); }
  };
  // Encode asynchronously so exporting an HD frame does not stall the page.
  save.onclick = () => canvas.toBlob(blob => {
    if (!blob) return;
    const a = document.createElement("a");
    a.download = scene + "-traced.png";
    a.href = URL.createObjectURL(blob);
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  });
  window.addEventListener("pagehide", () => { if (job) stop("Stopped"); });
}

function traceBands(module, opts, samples, signal, fail, show) {
  const { width } = opts;
  const height = width * 9 / 16;
  const count = Math.min(4, Math.max(1, (navigator.hardwareConcurrency || 2) - 1));
  const workers = [];
  const bands = new Array(count);
  let ready = 0, completed = 0, batch = 1, started = performance.now();
  for (let i = 0; i < count; i++) {
    const start = Math.floor(i * height / count);
    const end = Math.floor((i + 1) * height / count);
    const task = new Worker(traceWorkerURL, { name: "trace-" + i });
    workers.push(task);
    signal.addEventListener("abort", () => task.terminate(), { once: true });
    task.onerror = fail;
    task.onmessage = ({ data }) => {
      if (signal.aborted) return;
      if (data.error) return fail();
      bands[i] = { image: new ImageData(new Uint8ClampedArray(data.pixels.buffer), width), start };
      if (++ready !== count) return;

      // Show only complete frames. Saving mid-render never mixes samples.
      completed += batch;
      show(bands, completed, height);
      if (completed === samples) return;

      // Aim for a preview every 300 ms without resolving every sample.
      const elapsed = Math.max(1, performance.now() - started);
      batch = Math.min(samples - completed, Math.max(1, Math.round(300 * batch / elapsed)));
      ready = 0;
      started = performance.now();
      for (const worker of workers) worker.postMessage({ count: batch });
    };
    task.postMessage({ ...opts, module, start, end, count: batch });
  }
}
