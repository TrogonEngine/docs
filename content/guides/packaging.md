# Package a game

Build a standalone executable and pack a test image into a file your game can load.

## Compile the executable {#ship}

Build from the directory that contains your game’s `main` package.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mygame .
```

## Pack the assets

To try the SDK’s asset packer, return to the `trogon` directory where you [rendered the cubes](https://trogonengine.github.io/docs/tutorials/headless/#check-the-image). Pack just that image first.

```sh
mkdir -p demo-assets
cp cubes.png demo-assets/
CGO_ENABLED=0 go run ./cmd/assetbake pak -root demo-assets -out game.pak
```

Expect one entry in `game.pak`. The packer treats importer warnings as errors. The example uses 320 × 180 pixels so both dimensions are multiples of four for texture compression. For your game, set `-root` to your asset directory and embed the pack or put it beside the binary.

## Test the release

Copy the binary and its pack into an empty folder. Run the game from there and check that it can load a scene without access to your source folder.

The Waterworks [release command](https://github.com/TrogonEngine/waterworks/tree/main/cmd/release) writes a Linux archive with a desktop entry and an icon. The same commit gives the same bytes.
