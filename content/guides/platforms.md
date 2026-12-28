# Check platform support

See where the SDK builds and which configurations have run a game or a rendering test.

## Desktop and browser support {#platforms}

| System | State |
| --- | --- |
| Linux amd64 | Measured on Wayland and X11, with Vulkan on NVIDIA and in software. GNOME needs Wayland. |
| Windows | Builds. Several amd64 drivers are tested in CI. The game is untested. |
| macOS | Builds. Metal was measured on a hosted machine. The game is untested. |
| Linux arm64 | Builds. Runtime behavior is untested. |
| Browser | The SDK builds for WebAssembly. Browser WebGPU is untested. |

## Run without a desktop

Use [the CPU renderer](https://trogonengine.github.io/docs/tutorials/headless/) for an image or [playtest](https://trogonengine.github.io/docs/tutorials/replay/) for game rules. Neither needs a window.

Check the [platform test results](https://github.com/TrogonEngine/trogon/blob/main/docs/guides/platforms.md) and [known Waterworks issues](https://github.com/TrogonEngine/waterworks/blob/main/docs/release/known-issues.md) before choosing a release target.
