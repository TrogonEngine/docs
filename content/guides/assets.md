# Bake a shader into a release pack

Build a `game.pak` file and verify that editing a shader keeps its asset ID intact.

## Create a shader

Start in an empty directory with Go 1.27.1 and a Unix shell. Keep the pack and the build cache outside the source folder.

```sh
mkdir shaders
printf 'fn glow() -> f32 { return 0.5; }\n' > shaders/glow.wgsl
```

## Bake the first version

The SDK’s [assetbake command](https://github.com/TrogonEngine/trogon/blob/main/cmd/assetbake/pak.go) scans the folder, writes a pack and verifies it before replacing the output file.

```sh
baker=github.com/trogonengine/trogon/cmd/assetbake@v0.1.0-alpha.15
go run "$baker" pak -root shaders -out game.pak -cache .bake
cat shaders/glow.wgsl.meta
cksum game.pak
```

Expect one entry. The new `.meta` file contains a `guid` that identifies this shader. Note the GUID and the first number from `cksum`, the pack’s checksum.

## Rebuild after an edit

In the same shell, change the return value and bake again. Reusing `.bake` lets the tool skip unchanged assets in larger projects.

```sh
printf 'fn glow() -> f32 { return 1.0; }\n' > shaders/glow.wgsl
go run "$baker" pak -root shaders -out game.pak -cache .bake
cat shaders/glow.wgsl.meta
cksum game.pak
```

The checksum should change while the GUID stays the same. Commit the shader and its `.meta` file together. Ship `game.pak` beside the executable and load it with [OpenPakFile](https://github.com/TrogonEngine/trogon/blob/main/content/assets/source.go).

## Fix a changed ID

If you renamed the shader, restore the original `.meta` file from version control and rename it to match the source, including both extensions. Bake again and check the GUID before shipping.
