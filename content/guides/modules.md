# Find a package in Go

Look up the first function or type to use in each module, with links to the full reference.

## Add a dependency {#modules}

[Find a module by feature](https://trogonengine.github.io/docs/modules/), then add the engine to the Go module that contains your game with `go get github.com/trogonengine/trogon@latest`. Each engine module is a folder of it, so Physics is `github.com/trogonengine/trogon/simulation/physics`. Check the [exceptions for platform libraries](#forks) before choosing a tag.

## Worlds and systems

### Core {#core}

Start the app with `core.NewApp`. Create a world of entities with `world.New()` from [Core](https://github.com/TrogonEngine/trogon/tree/main/foundation/core) and use `core/contracts` for types shared by plugins.

### Assets {#assets}

Load sources with `bake.Open` in development and packs with `assets.OpenPakFile` in a release. [Assets](https://github.com/TrogonEngine/trogon/tree/main/content/assets) stores each stable ID in a `.meta` file beside the source.

### Diagnostics {#diagnostics}

Use `diagnostics.New` to [measure frame times](https://github.com/TrogonEngine/trogon/tree/main/foundation/diagnostics). Enable `Config.FlightTrace` for a Go execution trace.

### Procedural {#procedural}

Compile a [seeded graph](https://github.com/TrogonEngine/trogon/tree/main/environment/procedural) with `procedural.Compile` for a field or `procedural.CompileLayout` for points and instances.

### Worlds {#worlds}

Generate terrain, roads and solvable interiors with `worlds.New`. Run `go run ./cmd/worlds -seed 42` in a [Trogon checkout](https://github.com/TrogonEngine/trogon/tree/main/environment/worlds) to try a fixed seed.

### Mods {#mods}

Use `mods/manager` to discover and load data packs. The game controls which records and handlers it exposes. [Mods guide](https://github.com/TrogonEngine/trogon/blob/main/content/mods/GUIDE.md)

### Process plugins {#plugin}

Register `plugin.Process` to run a service in a child process. [Process plugins guide](https://github.com/TrogonEngine/trogon/blob/main/content/plugin/GUIDE.md)

## Motion and characters

### Physics {#physics}

Simulate [rigid bodies, joints and colliders](https://github.com/TrogonEngine/trogon/tree/main/simulation/physics) with `physics.New()` in 3D. Use `flat.Space` from `physics/flat` for 2D.

### Navigation {#navigation}

Bake a [navigation grid](https://github.com/TrogonEngine/trogon/tree/main/simulation/navigation) with `nav.Bake`, then call `Grid.Find`. Inspect `Path.Failure` if a route falls short.

### AI {#ai}

Register actions and conditions in `behave.NewLibrary` and run the behavior tree once per tick. [AI guide](https://github.com/TrogonEngine/trogon/blob/main/simulation/ai/GUIDE.md)

### Animation {#animation}

Build a [state machine](https://github.com/TrogonEngine/trogon/tree/main/actors/animation) with `anim.GraphSpec`. Use `retarget.Auto` to map common humanoid skeletons.

### Characters {#characters}

Import parts with `characters.ImportGLTF` and combine them with `characters.Assemble`. [Characters](https://github.com/TrogonEngine/trogon/tree/main/actors/characters) also drives facial expressions and speech.

### Posegraph {#posegraph}

Use `posegraph.Compile` to prepare a shared pose table for characters that use the same rig. [Posegraph guide](https://github.com/TrogonEngine/trogon/blob/main/actors/posegraph/GUIDE.md)

### Effects {#effects}

Choose a [particle effect](https://github.com/TrogonEngine/trogon/tree/main/graphics/effects) with `effects.Preset` or vary one with `effects.Generate`. Use the same seed to reproduce it in a replay.

## Graphics, interfaces and sound

### Render {#render}

Use `render/scenerender` with `render/window` to [draw the world](https://github.com/TrogonEngine/trogon/tree/main/graphics/render). Use `render/scene2d` for sprites or `render/worldui` for a panel in the scene.

### Scene3D {#scene3d}

Create a scene with `scene3d.New`. Run `go run ./examples/viewer` from the SDK root to see a complete scene. [Scene3D guide](https://github.com/TrogonEngine/trogon/blob/main/graphics/scene3d/GUIDE.md)

### Motion {#motion}

Compile a `motion.Document` for a title card or overlay, then create a player for each clock. [Motion guide](https://github.com/TrogonEngine/trogon/blob/main/presentation/motion/GUIDE.md)

### UI {#ui}

Build widgets or load [screen files](https://github.com/TrogonEngine/trogon/blob/main/presentation/ui/docs/SCREENS.md) from the SDK. Run `go run ./cmd/uiscreen docs` in the SDK checkout to see the widget reference.

### Text {#text}

Use `text.Load` for [translations](https://github.com/TrogonEngine/trogon/tree/main/presentation/text) and `shape.Shaper` to lay out glyphs. Supply a system font for CJK text.

### Mixer {#mixer}

Create a [mixer](https://github.com/TrogonEngine/trogon/tree/main/audio/mixer) with `mixer.New`. Play through `mixer/gogpu` or use `mixer/null` offline.

### Audio {#audio}

Use the [device drivers](https://github.com/TrogonEngine/trogon/tree/main/audio/drivers) for PCM playback and capture. The package name is `audio`.

### Audio3D {#audio3d}

Position mono sounds around a [listener](https://github.com/TrogonEngine/trogon/tree/main/audio/audio3d) with `Listener.Locate` and `audio3d.NewVoice`.

## Authoring and testing

### Studio {#editor}

Call `studio.Run` to start [the editor](https://github.com/TrogonEngine/trogon/tree/main/authoring/editor) with your game’s plugins.

### Agents {#agents}

Use the [MCP bridge](https://github.com/TrogonEngine/trogon/tree/main/authoring/agents) to connect an agent or [review a proposal](https://trogonengine.github.io/docs/guides/agents/) in Waterworks.

### Playtest {#playtest}

Implement `playtest.Suite` to [run scenarios](https://github.com/TrogonEngine/trogon/tree/main/testing/playtest) and report the first failing step, tick and state hash.

### Headless

Run `go run ./cmd/headless -backend software -out frame.png` from the SDK root to capture a frame without a window. [Headless guide](https://github.com/TrogonEngine/trogon/blob/main/testing/headless/GUIDE.md)

### Trogon test helpers {#trogontest}

Use `trogontest.FrameUntil` to wait for asynchronous work in a test. [Trogon test helpers guide](https://github.com/TrogonEngine/trogon/blob/main/testing/trogontest/GUIDE.md)

## Networking and services

### Netcode {#netcode}

Use `netcode.NewNetwork` to test command delivery against repeatable packet loss and delays. [Netcode guide](https://github.com/TrogonEngine/trogon/blob/main/network/netcode/GUIDE.md)

### Steam {#steam}

Call `steam.Open` to connect an optional Steam client. Review the platform requirements before shipping. [Steam guide](https://github.com/TrogonEngine/trogon/blob/main/network/steam/GUIDE.md)

## Platform libraries {#forks}

The forks keep their upstream package names. Import them from `github.com/trogonengine` throughout your program. Go treats types from the original and fork as different.

Use `@main` for [Platform](#platform), [Shader](#shader), [Audio](#audio) and [goffi](#goffi) because their older tags belong to the upstream projects.

### Platform {#platform}

Windows, input and frame presentation. Package `gogpu`. Fork of [gogpu/gogpu](https://github.com/gogpu/gogpu). [Documentation](https://github.com/TrogonEngine/platform)

### GPU {#gpu}

WebGPU on Vulkan, Metal, DirectX 12, OpenGL ES and a software renderer. Package `wgpu`. Fork of [gogpu/wgpu](https://github.com/gogpu/wgpu). [Documentation](https://github.com/TrogonEngine/gpu)

### Shader {#shader}

Compiles WGSL to SPIR-V, MSL, HLSL, GLSL and experimental DXIL. Package `naga`. Fork of [gogpu/naga](https://github.com/gogpu/naga). [Documentation](https://github.com/TrogonEngine/shader)

### Canvas {#canvas}

Draws shapes, paths, text and SVG in 2D. Package `gg`. Fork of [gogpu/gg](https://github.com/gogpu/gg). [Documentation](https://github.com/TrogonEngine/canvas)

### goffi {#goffi}

Calls native libraries without a C compiler. Fork of [go-webgpu/goffi](https://github.com/go-webgpu/goffi). [Documentation](https://github.com/TrogonEngine/goffi)
