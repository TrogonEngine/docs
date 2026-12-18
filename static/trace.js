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
  let worker;
  function stop(message) {
    worker?.terminate();
    worker = null;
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
  form.onsubmit = event => {
    event.preventDefault();
    if (worker) return stop("Stopped");
    const { camera, softness, bounces, quality } = form.elements;
    const width = Number(quality.value);
    const samples = width === 320 ? 16 : width === 640 ? 48 : 96;
    const opts = { scene, width, samples, camera: +camera.value, softness: +softness.value, bounces: +bounces.value };
    const fail = () => stop("Could not run WebAssembly. Try the command below.");
    try {
      reset();
      settings.disabled = true;
      status.textContent = "Loading WebAssembly…";
      run.textContent = "Stop";
      const task = worker = new Worker(document.body.dataset.base + "trace-worker.js");
      task.onerror = () => { if (task === worker) fail(); };
      task.onmessage = ({ data }) => {
        if (task !== worker) return;
        if (data.error) return fail();
        const { pixels, i } = data;
        if (i === 1) {
          canvas.width = width;
          canvas.height = width * 9 / 16;
          poster.hidden = true;
          canvas.hidden = save.hidden = false;
        }
        canvas.getContext("2d").putImageData(new ImageData(new Uint8ClampedArray(pixels.buffer), width), 0, 0);
        const progress = width + " × " + canvas.height + " · " + i + "/" + samples + " samples";
        if (i === samples) stop(progress);
        else status.textContent = progress;
      };
      task.postMessage(opts);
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
  window.addEventListener("pagehide", () => { if (worker) stop("Stopped"); });
}
