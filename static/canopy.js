(async () => {
  const game = document.querySelector(".flight-game");
  const canvas = game.querySelector("canvas");
  const poster = game.querySelector("img");
  const status = game.querySelector("[role=status]");
  const quality = new URLSearchParams(location.search).get("quality");
  const mode = quality === "fast" || quality === "temporal" ? quality : "native";
  game.querySelector('nav a[href="?quality=' + mode + '"]').setAttribute("aria-current", "page");
  const base = document.body.dataset.base;
  try {
    status.textContent = "Checking WebGPU support…";
    const adapter = await navigator.gpu?.requestAdapter();
    if (!adapter || adapter.info?.isFallbackAdapter || adapter.isFallbackAdapter) {
      status.textContent = "This game needs WebGPU. Enable hardware acceleration in a supported browser or try the desktop version.";
      return;
    }
    status.textContent = "Loading Canopy Flight (39 MiB)…";
    await import(base + "wasm_exec.js");
    const go = new Go();
    const preset = mode === "fast" ? ["-fast"] : ["-aa", mode === "native" ? "taa4x" : "taa"];
    if (mode === "temporal") preset.push("-upscale", "fsr1");
    go.argv = ["canopy-flight", "-offline", ...preset, "-width", "800", "-height", "450"];
    go.exit = code => {
      poster.hidden = false;
      status.textContent = code ? "Flight stopped. Try Fast mode or the desktop version." : "Flight ended. Reload to fly again.";
    };
    const response = await fetch(base + "canopy.wasm?v=" + encodeURIComponent(game.dataset.version));
    if (!response.ok) throw Error("Game download failed (" + response.status + ")");
    const { instance } = response.headers.get("content-type") === "application/wasm"
      ? await WebAssembly.instantiateStreaming(response, go.importObject)
      : await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    canvas.addEventListener("keydown", event => {
      if (event.code === "Space" || event.code.startsWith("Arrow")) event.preventDefault();
    });
    status.textContent = "Preparing the first frame…";
    window.addEventListener("canopy-ready", () => {
      poster.hidden = true;
      canvas.focus({ preventScroll: true });
      status.textContent = "Click the game to focus the keyboard. Switching graphics modes restarts the flight.";
    }, { once: true });
    await go.run(instance);
  } catch (error) {
    console.error(error);
    poster.hidden = false;
    status.textContent = "Couldn’t start Canopy Flight. Check your connection and WebGPU support, then reload.";
  }
})();
