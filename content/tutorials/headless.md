# Render a PNG without a window

Use the SDK’s software renderer to draw a scene on the CPU. A server without a graphics card works too.

## Draw the cubes {#headless}

[Install Git and Go](https://trogonengine.github.io/docs/guide/#run) and start in a folder outside your Go workspace.

```sh
git clone https://github.com/TrogonEngine/trogon.git
cd trogon
CGO_ENABLED=0 go run ./cmd/headless -backend software -width 320 -height 180 -out cubes.png
```

## Check the image

The software driver warning is expected. Open `cubes.png` in the `trogon` folder. The 320 × 180 image should look like this.

![A white sphere surrounded by rows of colored cubes](https://trogonengine.github.io/docs/img/cubes.png)

Run the command again with `-width 640 -height 360 -out large.png`. The new image should have twice the width and height. Keep the original for [packaging a game](https://trogonengine.github.io/docs/guides/packaging/).
