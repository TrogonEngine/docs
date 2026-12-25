# Find a package in Go

Look up the first function or type to use in each module, with links to the full reference.

## Add a dependency {#modules}

[Find a module by feature](https://trogonengine.github.io/docs/modules/), then add the engine to the Go module that contains your game with `go get github.com/trogonengine/trogon@latest`. Each engine module is a folder of it, so Physics is `github.com/trogonengine/trogon/physics`. Check the [exceptions for platform libraries](#forks) before choosing a tag.

## Worlds and systems

### Core {#core}

Start the app with `core.NewApp`. Create a world of entities with `world.New()` from [Core](https://github.com/TrogonEngine/trogon/tree/main/core) and use `core/contracts` for types shared by plugins.

### Assets {#assets}

Load sources with `bake.Open` in development and packs with `assets.OpenPakFile` in a release. [Assets](https://github.com/TrogonEngine/trogon/tree/main/assets) stores each stable ID in a `.meta` file beside the source.

### Diagnostics {#diagnostics}

Use `diagnostics.New` to [measure frame times](https://github.com/TrogonEngine/trogon/tree/main/diagnostics). Enable `Config.FlightTrace` for a Go execution trace.

### Procedural {#procedural}

Compile a [seeded graph](https://github.com/TrogonEngine/trogon/tree/main/procedural) with `procedural.Compile` for a field or `procedural.CompileLayout` for points and instances.

### Worlds {#worlds}

Generate terrain, roads and solvable interiors with `worlds.New`. Run `go run ./worlds/cmd/worlds -seed 42` in a [Trogon checkout](https://github.com/TrogonEngine/trogon/tree/main/worlds) to try a fixed seed.

## Motion and characters

### Physics {#physics}

Simulate [rigid bodies, joints and colliders](https://github.com/TrogonEngine/trogon/tree/main/physics) with `physics.New()` in 3D. Use `flat.Space` from `physics/flat` for 2D.

### Navigation {#navigation}

Bake a [navigation grid](https://github.com/TrogonEngine/trogon/tree/main/navigation) with `nav.Bake`, then call `Grid.Find`. Inspect `Path.Failure` if a route falls short.

### Animation {#animation}

Build a [state machine](https://github.com/TrogonEngine/trogon/tree/main/animation) with `anim.GraphSpec`. Use `retarget.Auto` to map common humanoid skeletons.

### Characters {#characters}

Import parts with `characters.ImportGLTF` and combine them with `characters.Assemble`. [Characters](https://github.com/TrogonEngine/trogon/tree/main/characters) also drives facial expressions and speech.

### Effects {#effects}

Choose a [particle effect](https://github.com/TrogonEngine/trogon/tree/main/effects) with `effects.Preset` or vary one with `effects.Generate`. Use the same seed to reproduce it in a replay.

## Graphics, interfaces and sound

### Render {#render}

Use `render/scenerender` with `render/window` to [draw the world](https://github.com/TrogonEngine/trogon/tree/main/render). Use `render/scene2d` for sprites or `render/worldui` for a panel in the scene.

### Text {#text}

Use `text.Load` for [translations](https://github.com/TrogonEngine/trogon/tree/main/text) and `shape.Shaper` to lay out glyphs. Supply a system font for CJK text.

### Game UI {#gameui}

Compile [HUDs and menus](https://github.com/TrogonEngine/trogon/tree/main/gameui) with `gameui.Compile`. To author layouts in Studio, use [screen files](#ui).

### Mixer {#mixer}

Create a [mixer](https://github.com/TrogonEngine/trogon/tree/main/mixer) with `mixer.New`. Play through `mixer/gogpu` or use `mixer/null` offline.

### Audio3D {#audio3d}

Position mono sounds around a [listener](https://github.com/TrogonEngine/trogon/tree/main/audio3d) with `Listener.Locate` and `audio3d.NewVoice`.

## Authoring and testing

### Studio {#editor}

Call `studio.Run` to start [the editor](https://github.com/TrogonEngine/trogon/tree/main/editor) with your game’s plugins.

### Agents {#agents}

Use the [MCP bridge](https://github.com/TrogonEngine/trogon/tree/main/agents) to connect an agent or [review a proposal](https://trogonengine.github.io/docs/guides/agents/) in Waterworks.

### Playtest {#playtest}

Implement `playtest.Suite` to [run scenarios](https://github.com/TrogonEngine/trogon/tree/main/playtest) and report the first failing step, tick and state hash.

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

### UI {#ui}

Desktop widgets and [screen files](https://github.com/TrogonEngine/ui/blob/main/docs/SCREENS.md). These text layouts reload on save and open in a visual editor. Fork of [gogpu/ui](https://github.com/gogpu/ui). [Documentation](https://github.com/TrogonEngine/ui)

### Audio {#audio}

Sound devices on Windows, macOS, Linux, Android and the browser. Fork of [gogpu/audio](https://github.com/gogpu/audio). [Documentation](https://github.com/TrogonEngine/audio)

### goffi {#goffi}

Calls native libraries without a C compiler. Fork of [go-webgpu/goffi](https://github.com/go-webgpu/goffi). [Documentation](https://github.com/TrogonEngine/goffi)
