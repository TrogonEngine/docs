# Photograph a flight over the rainforest

Fly through Brazil’s Serra do Mar, then capture the trogon from the side as it crosses the coast.

[Play Canopy Flight in your browser](https://trogonengine.github.io/docs/play/canopy-flight/) with WebGPU and a keyboard. The game downloads about 39 MiB and uses bundled terrain. For a high-resolution PNG, follow the desktop steps below.

## Start in the forest

Use the [Canopy Flight project](https://github.com/TrogonEngine/canopy-flight) with a Vulkan driver. From the extracted Linux x86-64 binary archive, run `./canopy-flight -offline`. If you build from source, follow the repository’s workspace instructions and use `go run .` in place of `./canopy-flight`.

![A trogon flying toward sunlight streaming through the rainforest canopy](https://trogonengine.github.io/docs/img/canopy.webp)

Leave the controls alone for the first climb. Press **C** to switch between the chase camera and the side views. Press **V** to compare the light between the trees with and without mist.

## Capture the coast

Quit with **Esc**. From the same directory, render one frame at 0.35 seconds into the coastal flight. Choose a new output name if the file already exists.

```sh
./canopy-flight -offline -coast -profile -time .35 -width 1920 -height 1080 -supersample -png trogon.png
```

![Side view of the trogon above breaking waves, with a flock crossing the palm-lined beach](https://trogonengine.github.io/docs/img/coastal-flight.webp)

Open `trogon.png` at full size. Look at the wing tips against the water and the thin palm fronds along the beach. Supersampling shades four samples per output pixel. Repeat the command without `-supersample` and change the filename to `native.png` to compare the edges.

For a closer look at how the renderer draws [wind and foliage](https://github.com/TrogonEngine/trogon/blob/main/graphics/render/docs/atmosphere.md#wind-and-foliage), try the same camera at a different time.
