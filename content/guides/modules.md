# Find a package in Go

Look up the first function or type to use in each module, with links to the full reference.

## Add a dependency {#modules}

[Find a module by feature](https://trogonengine.github.io/docs/modules/), then add it to the Go module that contains your game. For example, run `go get github.com/trogonengine/physics@latest` to install Physics. Check the [exceptions for platform libraries](#forks) before choosing a tag.

## Worlds and systems

### Core {#core}

Start the app with `core.NewApp`. Create a world of entities with `world.New()` from [Core](https://github.com/TrogonEngine/core) and use `core/contracts` for types shared by plugins.

### Assets {#assets}

Load sources with `bake.Open` in development and packs with `assets.OpenPakFile` in a release. [Assets](https://github.com/TrogonEngine/assets) stores each stable ID in a `.meta` file beside the source.

### Diagnostics {#diagnostics}

Use `diagnostics.New` to [measure frame times](https://github.com/TrogonEngine/diagnostics). Enable `Config.FlightTrace` for a Go execution trace.

### Procedural {#procedural}

Compile a [seeded graph](https://github.com/TrogonEngine/procedural) with `procedural.Compile` for a field or `procedural.CompileLayout` for points and instances.

### Worlds {#worlds}

Generate terrain, roads and solvable interiors with `worlds.New`. Run `go run ./cmd/worlds -seed 42` in the [Worlds repository](https://github.com/TrogonEngine/worlds) to try a fixed seed.

## Motion and characters

### Physics {#physics}

Simulate [rigid bodies, joints and colliders](https://github.com/TrogonEngine/physics) with `physics.New()` in 3D. Use `flat.Space` from `physics/flat` for 2D.

### Navigation {#navigation}

Bake a [navigation grid](https://github.com/TrogonEngine/navigation) with `nav.Bake`, then call `Grid.Find`. Inspect `Path.Failure` if a route falls short.

### Animation {#animation}

Build a [state machine](https://github.com/TrogonEngine/animation) with `anim.GraphSpec`. Use `retarget.Auto` to map common humanoid skeletons.

### Characters {#characters}

Import parts with `characters.ImportGLTF` and combine them with `characters.Assemble`. [Characters](https://github.com/TrogonEngine/characters) also drives facial expressions and speech.

### Effects {#effects}

Choose a [particle effect](https://github.com/TrogonEngine/effects) with `effects.Preset` or vary one with `effects.Generate`. Use the same seed to reproduce it in a replay.

## Graphics, interfaces and sound

### Render {#render}

Use `render/scenerender` with `render/window` to [draw the world](https://github.com/TrogonEngine/render). Use `render/scene2d` for sprites or `render/worldui` for a panel in the scene.

### Text {#text}

Use `text.Load` for [translations](https://github.com/TrogonEngine/text) and `shape.Shaper` to lay out glyphs. Supply a system font for CJK text.

### Game UI {#gameui}

Compile [HUDs and menus](https://github.com/TrogonEngine/gameui) with `gameui.Compile`. To author layouts in Studio, use [screen files](#ui).

### Mixer {#mixer}

Create a [mixer](https://github.com/TrogonEngine/mixer) with `mixer.New`. Play through `mixer/gogpu` or use `mixer/null` offline.

### Audio3D {#audio3d}

Position mono sounds around a [listener](https://github.com/TrogonEngine/audio3d) with `Listener.Locate` and `audio3d.NewVoice`.

## Authoring and testing

### Studio {#editor}

Call `studio.Run` to start [the editor](https://github.com/TrogonEngine/editor) with your game’s plugins.

### Agents {#agents}

Use the [MCP bridge](https://github.com/TrogonEngine/agents) to connect an agent or [review a proposal](https://trogonengine.github.io/docs/guides/agents/) in Waterworks.

### Playtest {#playtest}

Implement `playtest.Suite` to [run scenarios](https://github.com/TrogonEngine/playtest) and report the first failing step, tick and state hash.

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
