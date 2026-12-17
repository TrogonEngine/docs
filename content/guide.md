Start with a game or a scene on your desktop. If you’re working without a display, try the crate simulation or the CPU renderer.

- [Play Waterworks](#play) and explore a puzzle room in the editor.
- [Open Studio](#studio) to edit a scene or design a menu.
- [Write a Go program](#first-program) that drops a crate and measures its height.
- [Render an image on the CPU](#headless) and save it as a PNG.

## Set up your tools {#run}

Install Git and [Go 1.27.1](https://go.dev/dl/). The examples build without a C compiler. On Linux, a window needs X11 or Wayland and a Vulkan driver.

These commands use a Unix shell. Start each clone in a directory outside any Go workspace. Run `go env GOWORK` to see whether a parent directory supplies a `go.work` file.

## Play Waterworks {#play}

Waterworks is the engine’s example game. Solve puzzles in six rooms, then open one of the rooms in the editor.

```sh
git clone https://github.com/TrogonEngine/waterworks.git
cd waterworks
export CGO_ENABLED=0
go run ./cmd/game
```

Press Enter to start. Walk with WASD, run with Shift, look with the mouse and pause with Escape. On a small integrated GPU, add `-preset=Low`.

![The keeper at a lectern facing three glowing dials in Waterworks](https://trogonengine.github.io/docs/img/lectern.webp)

### Open a room in the editor {#open-editor}

Close the game and stay in the `waterworks` directory.

```sh
go run ./cmd/editor
```

Press F5 to play the open room. Press Ctrl+G and choose **Run suite** to test it, unsaved changes included.

## Open Studio {#studio}

To try Studio with a small project, start in the directory where you keep your repositories. The editor opens the example automatically.

```sh
git clone https://github.com/TrogonEngine/editor.git
cd editor
CGO_ENABLED=0 go run ./cmd/editor
```

In **3D**, select the marker, move it with an arrow key and press **Ctrl+Z** to undo. Press **U** to open **UI Design** and [reorder a menu entry](https://github.com/TrogonEngine/editor/blob/main/docs/screens.md#reorder-menu-entries-and-list-items).

To open your own game, pass `-project /path/to/project`. See [Studio startup options](https://github.com/TrogonEngine/editor#open-your-project) for choosing a scene, screen or character.

![A generated interior in Studio's 2D view, with its rooms, doors and keys](https://trogonengine.github.io/docs/img/studio-map.webp)

| View | What you edit | Guide |
| --- | --- | --- |
| 3D | Entities in a scene, and the output of a procedural graph | [Keyboard shortcuts](https://github.com/TrogonEngine/editor#keys) |
| 2D | Side-view and top-down maps | [2D maps](https://github.com/TrogonEngine/editor/blob/main/docs/2d.md) |
| UI Design | HUDs, menus, lists and grids | [Screen design](https://github.com/TrogonEngine/editor/blob/main/docs/screens.md) |
| Character | Parts, morphs and dialogue | [Characters](https://github.com/TrogonEngine/editor/blob/main/docs/characters.md) |

- **Play never changes your scene.** F5 runs a copy, and stopping discards it.
- **Recover after a crash.** Start with [`-recover`](https://github.com/TrogonEngine/editor#recover) to replay journaled edits.
- **Undo works across scenes.** In the [Waterworks editor](https://github.com/TrogonEngine/waterworks#work-beside-an-agent), Ctrl+Z undoes your own edits. An agent uses `history.undo` for its own batch.

Studio alone does not know your game's rules. To play them in the editor, build your own with `studio.Run` and your plugins, as the [distribute example](https://github.com/TrogonEngine/editor/tree/main/examples/distribute) does.

## Write your first Go program {#first-program}

This program drops a crate from two metres and prints the height of its centre after half a second. [Install Go](#run) and start outside any Go workspace.

```sh
mkdir crate && cd crate
go mod init example.com/crate
```

Save this as `main.go` in the new `crate` directory.

```go
{{crate}}
```

```sh
go get github.com/trogonengine/core@v0.1.0-alpha.4 github.com/trogonengine/physics@v0.1.0-alpha.4
go mod tidy
CGO_ENABLED=0 go run .
```

It prints `0.76 m`. With the clock paused, `RequestTicks(1)` asks the next frame to run exactly one tick. The 30 ticks take half a second of simulation time even though the code passes one millisecond to `Frame`.

Change `range 30` to `range 15` and run it again. At a quarter of a second the crate is still at `1.69 m`.

- Put your rules in a plugin. The [Core guide](https://github.com/TrogonEngine/core#write-a-plugin) has a complete one.
- Draw the world with [Render](#render).
- Read how [Waterworks](https://github.com/TrogonEngine/waterworks) does it: rules in `game/`, the window in `cmd/game`, the editor in `cmd/editor`.

The crate uses Core and Physics directly. If you import the SDK instead, check its [go.mod](https://github.com/TrogonEngine/trogon/blob/main/go.mod) at the revision you use. Go ignores `replace` directives in dependencies, so any required replacements must appear in your application’s own `go.mod`.

## Render without a window {#headless}

The SDK draws a test scene to a PNG on the CPU. It works on a server and without a graphics card.

```sh
git clone https://github.com/TrogonEngine/trogon.git
cd trogon
CGO_ENABLED=0 go run ./cmd/headless -backend software -width 320 -height 180 -out cubes.png
```

Look for `cubes.png` in the current directory. The software driver warning is expected. Keep the image for the [asset pack example](#ship).

## How it fits together {#structure}

{{stack}}

- **An app is a list of plugins.** Physics, rendering and your own rules are all plugins. Each one says what it provides and what it needs, and the app starts them in the right order.
- **The world holds entities.** An entity has a stable ID and components, such as a transform, a collider or a light. Scenes are JSON files of entities.
- **Rules run in ticks.** The default is 60 ticks per second, independent of the frame rate. Set `FrameConfig.TickRate` to change it. The same inputs give the same state after each tick, which is what makes replays and tests possible.
- **Systems declare what they touch.** When two systems write the same component, you say which runs first. If you don't, the app refuses to start.
- **Modules meet in contracts.** Physics never imports the renderer. Both import the small packages in `core/contracts`, so a game can leave out or replace either one.

## Test a game {#test}

A scenario is a JSON file of actions and checks. The runner replays it without a window and reports the result as JSON. From the directory containing the [Waterworks checkout](#play), run the suite or choose one scenario.

```sh
cd waterworks
export CGO_ENABLED=0
go run ./cmd/playtest                                  # every scenario
go run ./cmd/playtest -scenario slice -seeds 1-8,42    # one, with several seeds
go run ./cmd/playtest -scenario maps -check-faults     # does the test notice a broken step?
```

### Reproduce a failure {#reproduce}

Run these commands separately in `waterworks`. The first uses `-fault` to break a step on purpose. It writes `failure.json` and exits with status 1. The second should return zero and print `"reproduced":true` in the JSON result.

```sh
go run ./cmd/playtest -scenario slice -fault -report failure.json
go run ./cmd/playtest -reproduce failure.json
```

The bundle holds the scenario, the level and the first mismatch. It leaves out credentials and home paths. Copy it to another checkout and run the second command there to compare results.

### Find the first changed tick {#baseline}

A failed check can come long after the mistake. Compare the route that leaves a fuse behind with the passing `slice` route.

```sh
go run ./cmd/playtest -scenario testdata/lab/slice-without-fuse.json -baseline slice
```

<a id="ticks"></a>

The pumps fail at tick 729. The first difference is at tick 529, when the player waits instead of picking up the fuse. The [playtest command guide](https://github.com/TrogonEngine/waterworks/tree/main/cmd/playtest) explains the output fields and how to save the comparison.

For your own game, write the parser and the simulator of a [`playtest.Suite`](https://github.com/TrogonEngine/playtest#run-a-scenario).

## Work with an agent {#work-with-an-agent}

Use a proposal to review a change before applying it. An MCP client with edit permission can change a scene directly.

**From the editor.** In the Waterworks editor, **Ask Codex** or **Ask Claude Code** sends the selected test result to the CLI you are signed in to. **Propose** asks for a change to the selected entity. You compare the preview, then apply or discard it. Choose **Copy brief** first to see what would be sent. Requests can use your account's quota.

**Over MCP.** A host built with `-tags agentapi` serves an API on a local socket, and `mcp-bridge` connects an MCP client to it. Tokens have scopes, such as reading or editing one scene. Use a read-only token for inspection. Normal builds do not contain the API.

See the [Agents README](https://github.com/TrogonEngine/agents#connect-an-agent) and the [method reference](https://github.com/TrogonEngine/agents/blob/main/docs/agent-api.md).

## Ship a game {#ship}

Build from the directory that contains your game’s `main` package.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mygame .
```

To try the SDK’s asset packer, return to the `trogon` directory where you [rendered the cubes](#headless). Pack just that image first.

```sh
mkdir -p demo-assets
cp cubes.png demo-assets/
CGO_ENABLED=0 go run ./cmd/assetbake pak -root demo-assets -out game.pak
```

Expect one entry in `game.pak`. The packer treats importer warnings as errors. The example uses 320 × 180 pixels so both dimensions are multiples of four for texture compression. For your game, set `-root` to your asset directory and embed the pack or put it beside the binary.

Waterworks' [release command](https://github.com/TrogonEngine/waterworks/tree/main/cmd/release) writes a Linux archive with a desktop entry and an icon. The same commit gives the same bytes.

## Platforms {#platforms}

| System | State |
| --- | --- |
| Linux amd64 | Measured on Wayland and X11, with Vulkan on NVIDIA and in software. GNOME needs Wayland. |
| Windows | Builds. The libraries are tested in CI. The game is untested. |
| macOS | Builds. Metal was measured on a hosted machine. The game is untested. |
| Linux arm64 | Builds, untested |
| Browser | Waterworks' rooms 1 to 3 build. The demo still needs two unreleased fixes to the forks. |

The [platform record](https://github.com/TrogonEngine/trogon/blob/main/docs/platforms.md) has the evidence for each claim, and [known issues](https://github.com/TrogonEngine/waterworks/blob/main/docs/release/known-issues.md) lists what players can meet.

## Versions {#versions}

This guide follows each repository’s `main` branch. Compare your installed versions with the [changelogs](https://trogonengine.github.io/docs/changelogs/). Before 1.0, releases can change APIs and file formats without providing converters.

- Each module has its own tags, such as `v0.1.0-alpha.4`. `go list -m all` shows the ones your game uses.
- Read a module's `CHANGELOG.md` before you update. Look for breaking changes first.
- After an update, run your scenarios. If a state hash changed, the simulation changed.
- The SDK adopts a module version only after its tests and the Waterworks routes pass. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

## Module reference {#modules}

[Filter modules by feature](https://trogonengine.github.io/docs/modules/) or use the sections below to find the first package or function to try. Each module has its own version and tests. To add Physics to a Go project, run the following command.

```sh
go get github.com/trogonengine/physics@latest
```

For [platform](#platform), [shader](#shader), [audio](#audio) and [goffi](#goffi), use `@main` instead. Their older tags come from the upstream projects.

### Core {#core}

The app, plugins, clock, input, events, worlds, scripts and replay. Everything else builds on it.

- Start at `core.NewApp`, with `world.New()` from `core/world` for entities.
- The shared types are in `core/contracts`.
- [Documentation](https://github.com/TrogonEngine/core)

### Assets {#assets}

Imports textures, glTF models, materials, shaders and sounds, and loads them by a stable ID. Saved files reload in the running game.

- Start at `bake.Open` in development and `assets.OpenPakFile` in a release.
- Commit the `.meta` file that appears beside each source. It holds the ID.
- [Documentation](https://github.com/TrogonEngine/assets)

### Diagnostics {#diagnostics}

Times frames, detects hangs and writes crash reports. Slow frames trigger rate-limited JSON reports. Enable `Config.FlightTrace` to include a Go execution trace.

- Start at `diagnostics.New`.
- [Documentation](https://github.com/TrogonEngine/diagnostics)

### Physics {#physics}

Colliders, characters, rigid bodies and joints in 3D. The package `physics/flat` is a separate 2D library with its own bodies, joints and characters.

- Start at `physics.New()` in 3D and `flat.Space` in 2D.
- Joints are fixed, ball, hinge, slider and distance, with limits, motors and springs.
- [Documentation](https://github.com/TrogonEngine/physics)

### Navigation {#navigation}

Finds paths on grids and moves crowds along them. Ground can cost more for some agents, doors open and close, and links cover jumps, ladders and teleports.

- Start at `nav.Bake`, then `Grid.Find`. The package name is `nav`.
- `Path.Failure` says why a path falls short.
- [Documentation](https://github.com/TrogonEngine/navigation)

### Animation {#animation}

Skeletal clips, blend spaces, state machines, layers, IK, foot placement, morph targets and retargeting between humanoid rigs.

- Start at `anim.GraphSpec` for a state machine. The package name is `anim`.
- `retarget.Auto` knows Mixamo, Unreal, Rigify, VRM and common glTF bone names.
- [Documentation](https://github.com/TrogonEngine/animation)

### Characters {#characters}

Builds a character from interchangeable parts and plays its face: expressions, blinks, gaze and speech, at the audio cursor.

- Start at `characters.ImportGLTF` and `characters.Assemble`.
- [Documentation](https://github.com/TrogonEngine/characters)

### Effects {#effects}

Particles for 3D and 2D that follow the simulation clock, so a replay shows the same smoke. There are 16 presets, and a recipe with a seed varies them.

- Start at `effects.Preset` or `effects.Generate`.
- [Documentation](https://github.com/TrogonEngine/effects)

### Render {#render}

Draws worlds in a window or to a picture: shadows, materials, clustered lights, fog, decals, depth of field and anti-aliasing. `render/scene2d` draws sprites, and `render/worldui` puts a screen on a panel in the scene.

- Start at `render/scenerender` with `render/window`, or with `render/null` to draw nothing.
- [Documentation](https://github.com/TrogonEngine/render)

### Text {#text}

Translates messages and lays out text in Latin, Arabic, Hebrew, Devanagari and CJK. Inter and three Noto fonts come with it. CJK uses a font of the system.

- Start at `text.Load` and `shape.Shaper`.
- [Documentation](https://github.com/TrogonEngine/text)

### Game UI {#gameui}

Lays out HUDs and menus and routes pointer, keyboard and gamepad to them, without a window. For layouts in files with a visual editor, use [screen files](#ui) instead.

- Start at `gameui.Compile`.
- [Documentation](https://github.com/TrogonEngine/gameui)

### Mixer {#mixer}

Mixes clips and Ogg Vorbis streams, with buses, ducking, filters, compressor, limiter and reverb per room.

- Start at `mixer.New`. `mixer/gogpu` plays to a device and `mixer/null` runs offline.
- [Documentation](https://github.com/TrogonEngine/mixer)

### Audio3D {#audio3d}

Places mono sounds around the listener for stereo, headphones or surround, with Doppler.

- Start at `Listener.Locate` and `audio3d.NewVoice`.
- [Documentation](https://github.com/TrogonEngine/audio3d)

### Procedural {#procedural}

Runs graphs of small functions over a grid, or lays out points and instances. After a change it regenerates only the cells that depend on it.

- Start at `procedural.Compile` or `procedural.CompileLayout`.
- [Documentation](https://github.com/TrogonEngine/procedural)

### Worlds {#worlds}

Generates terrain, roads that reach every landmark, and interiors whose locks and keys can be solved.

- Start at `worlds.New`, or try `go run ./cmd/worlds -seed 42`.
- [Documentation](https://github.com/TrogonEngine/worlds)

### Editor {#editor}

Trogon Studio and the packages it is made of. See [Studio](#studio) below.

- `studio.Run` starts Studio with your own plugins.
- [Documentation](https://github.com/TrogonEngine/editor)

### Agents {#agents}

Connects Codex, Claude Code or any MCP client to a project. See [Work with an agent](#work-with-an-agent) below.

- [Documentation](https://github.com/TrogonEngine/agents)

### Playtest {#playtest}

Runs scenarios against a game and reports the first step, tick and state hash where one fails. It works without the engine. See [Test a game](#test) below.

- Start at `playtest.Suite`.
- [Documentation](https://github.com/TrogonEngine/playtest)

### Forks of GoGPU and goffi {#forks}

The graphics, interface and sound devices come from forks of the [GoGPU](https://github.com/gogpu) projects and [goffi](https://github.com/go-webgpu/goffi). They have `trogonengine` import paths but keep the package names of the originals. Do not mix a fork with its original in one program: Go treats their types as different.

#### Platform {#platform}

Windows, input and frame presentation. Package `gogpu`. Fork of [gogpu/gogpu](https://github.com/gogpu/gogpu). [Documentation](https://github.com/TrogonEngine/platform)

#### GPU {#gpu}

WebGPU on Vulkan, Metal, DirectX 12, OpenGL ES and a software renderer. Package `wgpu`. Fork of [gogpu/wgpu](https://github.com/gogpu/wgpu). [Documentation](https://github.com/TrogonEngine/gpu)

#### Shader {#shader}

Compiles WGSL to SPIR-V, MSL, HLSL, GLSL and experimental DXIL. Package `naga`. Fork of [gogpu/naga](https://github.com/gogpu/naga). [Documentation](https://github.com/TrogonEngine/shader)

#### Canvas {#canvas}

Draws shapes, paths, text and SVG in 2D. Package `gg`. Fork of [gogpu/gg](https://github.com/gogpu/gg). [Documentation](https://github.com/TrogonEngine/canvas)

#### UI {#ui}

Desktop widgets and [screen files](https://github.com/TrogonEngine/ui/blob/main/docs/SCREENS.md): layouts in text that reload on save and open in a visual editor. Fork of [gogpu/ui](https://github.com/gogpu/ui). [Documentation](https://github.com/TrogonEngine/ui)

#### Audio {#audio}

Sound devices on Windows, macOS, Linux, Android and the browser. Fork of [gogpu/audio](https://github.com/gogpu/audio). [Documentation](https://github.com/TrogonEngine/audio)

#### goffi {#goffi}

Calls native libraries without a C compiler. Fork of [go-webgpu/goffi](https://github.com/go-webgpu/goffi). [Documentation](https://github.com/TrogonEngine/goffi)

## Work on the engine {#contribute}

Find the module that [owns the behaviour](https://github.com/TrogonEngine/trogon/blob/main/docs/repositories.md). Write a test that reproduces the problem before changing the implementation.

To work on a shared contract and its consumer, clone the two repositories side by side. For example, test Physics against your local Core checkout in a Go workspace.

```sh
mkdir trogon-dev && cd trogon-dev
git clone https://github.com/TrogonEngine/core.git
git clone https://github.com/TrogonEngine/physics.git
go work init ./core ./physics
CGO_ENABLED=0 go test -short ./core/... ./physics/...
```

Before opening a pull request, run each module against its own dependency versions. A workspace can hide a missing requirement.

```sh
(cd core && GOWORK=off CGO_ENABLED=0 go test -short ./...)
(cd physics && GOWORK=off CGO_ENABLED=0 go test -short ./...)
```

If Physics passes only in the workspace, check the Core revision in `physics/go.mod`. Link the two pull requests and update the consumer once its dependency is available. See [Working with the modules](https://github.com/TrogonEngine/trogon/blob/main/docs/modules.md) for a larger workspace.

The [roadmap](https://github.com/TrogonEngine/trogon/blob/main/docs/roadmap.md) lists open work. There is also a [plan for the authoring tools in Portuguese](https://github.com/TrogonEngine/trogon/blob/main/docs/authoring.pt-BR.md).

## Licenses {#licenses}

The forks, Audio3D, Characters, Game UI, Procedural and Worlds are MIT. The other modules, the SDK and Waterworks have no license yet, so ask before you reuse their code.

The fonts are under the SIL Open Font License. The trogon illustration was made with OpenAI Imagegen.
