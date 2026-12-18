# Render a PNG without a window

Trace reflections and soft shadows in your browser, then compare the results with the SDK’s offscreen renderer.

The two live examples use a [small Go path tracer](https://github.com/TrogonEngine/docs/tree/main/raydemo) compiled to WebAssembly. They recreate the SDK scenes with simpler geometry and materials. Click **Run in browser** to replace each reference image with a fresh render on your CPU. **HD** can take several minutes. You can stop early and save the latest frame.

## Draw colored lights on the CPU {#headless}

<div class="ray-demo" data-scene="lighting">
<img src="https://trogonengine.github.io/docs/img/trace-lighting.webp" alt="Ray-traced blue and amber lights casting overlapping shadows across a reflective floor" width="1280" height="720">
</div>

Compare **Point** and **Wide** with the same camera. Watch the posts around the amber lamp. A larger emitter makes shadows softer as they stretch away from the posts.

### Run the SDK on the CPU

The SDK’s software renderer produces this view of the lighting scene.

![A glowing blue sphere and an arc of colored lights casting long shadows across the floor](https://trogonengine.github.io/docs/img/cpu-lighting.webp)

[Install Git and Go](https://trogonengine.github.io/docs/guide/#run). In a folder outside your Go workspace, get the SDK.

```sh
git clone https://github.com/TrogonEngine/trogon.git
cd trogon
```

For a quick check, start with [the small cube scene](#check-the-image). The full 1280 × 720 lighting scene can take more than a minute on the CPU.

```sh
CGO_ENABLED=0 go run ./cmd/headless -backend software -scene lighting -aa fxaa -width 1280 -height 720 -out lighting.png
```

The software driver warning is expected. Open `lighting.png` and look for the blue sphere near the center and the shadows spreading toward the camera. Try `-aa off -out unfiltered.png` to compare the edges of the posts.

## Check the image

To verify the SDK quickly, run the smaller example from the `trogon` directory.

```sh
CGO_ENABLED=0 go run ./cmd/headless -backend software -width 320 -height 180 -out cubes.png
```

Compare `cubes.png` with the [320 × 180 reference image](https://trogonengine.github.io/docs/img/cubes.png). You should see a white sphere among rows of colored cubes. Keep this file for [packaging a game](https://trogonengine.github.io/docs/guides/packaging/).

## Render a sunlit room

<div class="ray-demo" data-scene="room">
<img src="https://trogonengine.github.io/docs/img/trace-room.webp" alt="A chrome sphere reflecting a red wall and a bright strip of sky next to a block with soft shadows" width="1280" height="720">
</div>

Run the scene with **4** bounces, then select **0 · Direct** and run it again. The mirror sphere goes dark without a reflection ray. With multiple bounces, the red wall also tints the nearby floor. Change **Camera** to see the reflection move.

### Compare with the SDK’s Vulkan renderer

The SDK’s `room` scene uses a reflection probe for the sphere and ambient occlusion in the corners. Its 4× MSAA setting smooths geometry edges. The WebAssembly example above traces secondary rays instead.

From the [SDK checkout](#headless), use a Vulkan driver that supports 4× MSAA to draw this scene at 1920 × 1080. You can skip the CPU renders.

```sh
CGO_ENABLED=0 go run ./cmd/headless -backend vulkan -scene room -aa msaa4x -width 1920 -height 1080 -out room.png
```

![A reflective sphere and a cube in a shaft of sunlight beside a red wall](https://trogonengine.github.io/docs/img/sunlit-room.webp)

Check the diagonal edge of the sunlight and the reflection of the room in the sphere. To compare anti-aliasing modes, run the same command with `-aa off -out room-off.png`.
