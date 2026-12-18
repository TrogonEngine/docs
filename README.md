# Trogon documentation

**[Trogon documentation](https://trogonengine.github.io/docs/)** brings the [engine’s repositories](https://github.com/TrogonEngine) together in one searchable site.

- [Check your setup](https://trogonengine.github.io/docs/guide/) and [follow a tutorial](https://trogonengine.github.io/docs/tutorials/) in Studio, Waterworks or Go.
- [Browse guides](https://trogonengine.github.io/docs/guides/) or [find a quick answer](https://trogonengine.github.io/docs/faq/).
- [Open Studio](https://trogonengine.github.io/docs/editor/) and [preview your first scene](https://trogonengine.github.io/docs/tutorials/studio/).
- [Find a module by feature](https://trogonengine.github.io/docs/modules/) or [look up release notes](https://trogonengine.github.io/docs/changelogs/).
- [Preview a documentation change](#build-and-preview).

## Repositories

### Engine and examples

| Documentation | About | Repository |
| --- | --- | --- |
| [Trogon SDK](https://trogonengine.github.io/docs/trogon/) | Tested module versions, command-line tools and the project's records | [trogon](https://github.com/TrogonEngine/trogon) |
| [Waterworks](https://trogonengine.github.io/docs/waterworks/) | A puzzle game in six rooms, made with the engine | [waterworks](https://github.com/TrogonEngine/waterworks) |

### Foundation

| Documentation | About | Repository |
| --- | --- | --- |
| [Core](https://trogonengine.github.io/docs/core/) | Plugins, clock, worlds, scripts and replay | [core](https://github.com/TrogonEngine/core) |
| [Assets](https://trogonengine.github.io/docs/assets/) | Import, bake, load and hot reload | [assets](https://github.com/TrogonEngine/assets) |
| [Diagnostics](https://trogonengine.github.io/docs/diagnostics/) | Frame times, hitches and crash reports | [diagnostics](https://github.com/TrogonEngine/diagnostics) |

### Simulation

| Documentation | About | Repository |
| --- | --- | --- |
| [Physics](https://trogonengine.github.io/docs/physics/) | Collision, characters, bodies and joints, in 3D and 2D | [physics](https://github.com/TrogonEngine/physics) |
| [Navigation](https://trogonengine.github.io/docs/navigation/) | Pathfinding and crowds | [navigation](https://github.com/TrogonEngine/navigation) |
| [Animation](https://trogonengine.github.io/docs/animation/) | Blending, state machines, IK and retargeting | [animation](https://github.com/TrogonEngine/animation) |
| [Characters](https://trogonengine.github.io/docs/characters/) | Interchangeable parts and facial animation | [characters](https://github.com/TrogonEngine/characters) |
| [Effects](https://trogonengine.github.io/docs/effects/) | Particles that replay the same way | [effects](https://github.com/TrogonEngine/effects) |

### Graphics and interfaces

| Documentation | About | Repository |
| --- | --- | --- |
| [Render](https://trogonengine.github.io/docs/render/) | The 3D and 2D renderer | [render](https://github.com/TrogonEngine/render) |
| [Text](https://trogonengine.github.io/docs/text/) | Translation, layout in any direction, fonts | [text](https://github.com/TrogonEngine/text) |
| [Game UI](https://trogonengine.github.io/docs/gameui/) | HUD and menu layout for games without a window | [gameui](https://github.com/TrogonEngine/gameui) |

### Sound

| Documentation | About | Repository |
| --- | --- | --- |
| [Mixer](https://trogonengine.github.io/docs/mixer/) | Voices, buses, effects, reverb and streaming | [mixer](https://github.com/TrogonEngine/mixer) |
| [Audio3D](https://trogonengine.github.io/docs/audio3d/) | Stereo, headphone and surround placement | [audio3d](https://github.com/TrogonEngine/audio3d) |

### Generation

| Documentation | About | Repository |
| --- | --- | --- |
| [Procedural](https://trogonengine.github.io/docs/procedural/) | Seeded graphs for fields, points and instances | [procedural](https://github.com/TrogonEngine/procedural) |
| [Worlds](https://trogonengine.github.io/docs/worlds/) | Terrain, roads and solvable interiors | [worlds](https://github.com/TrogonEngine/worlds) |

### Tools

| Documentation | About | Repository |
| --- | --- | --- |
| [Studio](https://trogonengine.github.io/docs/editor/) | Editor for scenes, maps, game screens and characters | [editor](https://github.com/TrogonEngine/editor) |
| [Playtest](https://trogonengine.github.io/docs/playtest/) | Scenarios, sweeps and failures you can share | [playtest](https://github.com/TrogonEngine/playtest) |
| [Agents](https://trogonengine.github.io/docs/agents/) | Reviewed proposals from Codex and Claude Code, and an MCP bridge | [agents](https://github.com/TrogonEngine/agents) |

### Platform libraries

| Documentation | About | Repository |
| --- | --- | --- |
| [Platform](https://trogonengine.github.io/docs/platform/) | Windows, input and presentation, from gogpu/gogpu | [platform](https://github.com/TrogonEngine/platform) |
| [GPU](https://trogonengine.github.io/docs/gpu/) | WebGPU on native backends, from gogpu/wgpu | [gpu](https://github.com/TrogonEngine/gpu) |
| [Shader](https://trogonengine.github.io/docs/shader/) | WGSL compiler, from gogpu/naga | [shader](https://github.com/TrogonEngine/shader) |
| [Canvas](https://trogonengine.github.io/docs/canvas/) | 2D drawing, from gogpu/gg | [canvas](https://github.com/TrogonEngine/canvas) |
| [UI](https://trogonengine.github.io/docs/ui/) | Widgets, menus and `.screen` files for UI Design | [ui](https://github.com/TrogonEngine/ui) |
| [Audio](https://trogonengine.github.io/docs/audio/) | Sound devices, from gogpu/audio | [audio](https://github.com/TrogonEngine/audio) |
| [goffi](https://trogonengine.github.io/docs/goffi/) | Native calls without a C compiler, from go-webgpu/goffi | [goffi](https://github.com/TrogonEngine/goffi) |

## Where to change a page

| Page | File |
| --- | --- |
| A repository's pages | `README.md` and the other Markdown files **in that repository**. Each page links to its source. |
| Get started | [content/guide.md](content/guide.md) |
| Tutorials and guides | [content/tutorials/](content/tutorials/) and [content/guides/](content/guides/). Set the reading order in [learn.go](learn.go). |
| Frequently asked questions | [content/faq.md](content/faq.md). Use level-two headings for groups and level-three headings for questions. |
| The first Go program | [content/crate.go.txt](content/crate.go.txt). Run it after changing it. |
| The home page and the module directory | [templates/home.html](templates/home.html), [templates/modules.html](templates/modules.html) and [modules.go](modules.go) |

### Add a tutorial or guide

1. Create a Markdown file in `content/tutorials/` for a complete exercise or `content/guides/` for a specific task.
2. Start with a single `#` title and one sentence describing the result. The generator uses these in the directory and page metadata. Use `##` headings for steps and show how to check the result.
3. Add the filename without `.md` to a group in [learn.go](learn.go). This adds the page to search, the sidebar, the directory and previous/next navigation.
4. Link to other lessons with their full `https://trogonengine.github.io/docs/` URL. The generator rewrites it for preview builds. Link to repository files on GitHub to follow the imported version.
5. Keep existing explicit heading IDs such as `{#play}`. They also route bookmarks from the old single-page guide. Ordinary headings get local anchors automatically.

### How reading controls work

Large imported manuals with at least four sections use the Markdown headings to create a collapsible outline. Links to headings open the matching section. Choose **Expand all sections** for continuous reading. With JavaScript disabled, all articles and examples remain readable, and the interactive controls stay hidden.

[Site scripts](static/site.js) also handle full-size screenshots, code wrapping and the light or dark theme. Only the theme preference is stored locally by these controls. [The generator](main.go) includes a content hash in each script and stylesheet URL to refresh cached assets when a build changes them.

## Automatic updates

Merging to `main` here publishes the site. The [Site workflow](https://github.com/TrogonEngine/docs/actions/workflows/pages.yml) also checks each listed repository’s `main` commit, semantic version tags and all published GitHub releases every 15 minutes. GitHub may delay scheduled runs. New commits, tags, releases and release edits trigger a build. The docs follow `main`, and [changelogs](changelogs/README.md) keep a page and a Markdown file for each version.

The workflow compares a digest of the site revision and all sources with the one on the live site. It fetches the exact commits it checked and imports any missing notes from the previous deployment’s [history file](https://trogonengine.github.io/docs/changelogs/history.json). Unchanged scheduled runs skip the build and deployment. A failed fetch, invalid history file, failed build or failed deployment leaves the previous site and digest in place so the next check retries.

Run the workflow manually to rebuild immediately. Select **Compare with the live site and skip unchanged sources** to use the scheduled check instead. An authorized publisher can also send a `repository_dispatch` event to `TrogonEngine/docs` with type `documentation-updated` or `release-published`. The scheduled checks use the built-in read-only GitHub token and work without changes to any publishing repository.

## Build and preview

Install Git and Go 1.27.1. From this repository’s root, run the same checks as the Site workflow. The tests use temporary fixtures, so they need no engine checkout.

```sh
export GOWORK=off
go vet ./...
go test ./...
go run . -sync
go run . -serve localhost:8000
```

Open [localhost:8000/docs/](http://localhost:8000/docs/). Each run rebuilds `public/` before serving. Stop with Ctrl+C and rerun the last command after editing a page.

**Keep your edits outside `.repos/`.** The `-sync` flag fetches each repository’s `main` branch and checks out a detached revision in that directory. It stops if a checkout has local edits or untracked files. To preview a set of working copies, pass their parent directory without `-sync`. It must contain all the repositories listed above, each under its GitHub name.

```sh
go run . -repos /path/to/checkouts -serve localhost:8000
```

The build checks local pages, anchors, images and links to files and folders on the checked-out `main` branches. It reports broken links from imported pages so you can fix them at the source. Broken links on the home page, module directory, tutorials, guides, FAQ, 404 page or changelog indexes stop the build. Other external links need a manual check.

When adding a repository, update [modules.go](modules.go), the list above and the [package reference](content/guides/modules.md). Give the module section the repository ID, such as `{#physics}`. The document tree skips `AGENTS.md` and codes of conduct. Changelogs appear in [their own archive](https://trogonengine.github.io/docs/changelogs/).

### Check navigation and search

After a full build, run `node --test tests/search.test.cjs` with Playwright and Chromium installed. The tests open the built pages offline. They cover mobile navigation, filters, bookmarks, search, keyboard controls, chapter links, theme changes, screenshots and code wrapping. Set `DOCS_PUBLIC` to the build directory if you used a custom `-out` path.

### Check the first program

After editing [the crate example](content/crate.go.txt), run it in a fresh module. This keeps its dependencies separate from the site generator’s.

```sh
(
  set -e
  example=$(mktemp -d)
  cp content/crate.go.txt "$example/main.go"
  cd "$example"
  export GOWORK=off CGO_ENABLED=0
  go mod init example.com/crate
  go get github.com/trogonengine/core@v0.1.0-alpha.4 github.com/trogonengine/physics@v0.1.0-alpha.4
  go mod tidy
  go run .
)
```

Expect `0.76 m`. If the example needs new module versions, update the commands here and in the [tutorial](content/tutorials/first-program.md) together.

### Build the WebAssembly examples

The site command compiles [raydemo](raydemo/) with the installed Go toolchain and copies the matching Go runtime and license into the output directory. Serve the site over HTTP. The browser compiles the module once per run and shares it across up to four workers. Each renders overlapping rows so filtering matches a single full-frame render. The reference images remain available with scripting disabled.

Generate new reference frames with `GOWORK=off go run ./raydemo -scene room -width 1280 -samples 192 -out room.png` and repeat with `-scene lighting -samples 192 -out lighting.png`. Encode the outputs as `static/img/trace-room.webp` and `static/img/trace-lighting.webp`. The native SDK captures below each example are separate renders.

## Licenses

Chakra Petch, Sofia Sans and JetBrains Mono are under the [SIL Open Font License](static/fonts). The trogon illustration was made with OpenAI Imagegen. No license has been chosen for the rest yet.
