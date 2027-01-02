package main

import (
	"path"
	"slices"
	"strings"
)

// Module is one part of the engine. Its ID is also its folder on the website
// and either its repository or, for most modules, its folder in trogon.
type Module struct{ ID, Name, About string }

// Area groups modules. Its Key picks the colour of their pages.
type Area struct {
	Key, Name string
	Modules   []Module
}

// project holds the SDK itself and the example game.
var project = Area{"project", "Engine and examples", []Module{
	{"trogon", "Trogon SDK", "One Go module with every engine folder, command-line tools and the project's records"},
	{"waterworks", "Waterworks", "A puzzle game in six rooms, made with the engine"},
}}

var areas = []Area{
	{"foundation", "Foundation", []Module{
		{"core", "Core", "Plugins, clock, worlds, scripts and replay"},
		{"assets", "Assets", "Import, bake, load and hot reload"},
		{"mods", "Mods", "Data packs, load order and gameplay scripts"},
		{"plugin", "Process plugins", "Host extensions and reload Go workers"},
		{"diagnostics", "Diagnostics", "Frame times, hitches and crash reports"},
	}},
	{"simulation", "Simulation", []Module{
		{"physics", "Physics", "Collision, characters, bodies and joints, in 3D and 2D"},
		{"navigation", "Navigation", "Pathfinding and crowds"},
		{"ai", "AI", "Behavior trees, sensing and actions"},
		{"animation", "Animation", "Blending, state machines, IK and retargeting"},
		{"characters", "Characters", "Interchangeable parts and facial animation"},
		{"posegraph", "Posegraph", "Share animation tables across a crowd"},
		{"effects", "Effects", "Particles that replay the same way"},
	}},
	{"picture", "Graphics and interfaces", []Module{
		{"render", "Render", "The 3D and 2D renderer"},
		{"scene3d", "Scene3D", "Interactive models, cameras and picking"},
		{"ui", "UI", "Widgets, menus and screen files for UI Design"},
		{"motion", "Motion", "Keyframed overlays and title cards"},
		{"text", "Text", "Translation, layout in any direction, fonts"},
	}},
	{"sound", "Sound", []Module{
		{"mixer", "Mixer", "Voices, buses, effects, reverb and streaming"},
		{"audio", "Audio drivers", "Device playback, capture and PCM streams"},
		{"audio3d", "Audio3D", "Stereo, headphone and surround placement"},
	}},
	{"generation", "Generation", []Module{
		{"procedural", "Procedural", "Seeded graphs for fields, points and instances"},
		{"worlds", "Worlds", "Terrain, roads and solvable interiors"},
	}},
	{"tools", "Tools", []Module{
		{"editor", "Studio", "Editor for scenes, maps, game screens and characters"},
		{"playtest", "Playtest", "Scenarios, sweeps and failures you can share"},
		{"headless", "Headless", "Run a game or capture a frame without a window"},
		{"trogontest", "Trogon test helpers", "Drive frames until asynchronous work finishes"},
		{"agents", "Agents", "Reviewed proposals from Codex and Claude Code, and an MCP bridge"},
	}},
	{"network", "Networking and services", []Module{
		{"netcode", "Netcode", "Lockstep commands, network simulation and rollback"},
		{"steam", "Steam", "Steam services and workshop content"},
	}},
	{"forks", "Platform libraries", []Module{
		{"platform", "Platform", "Windows, input and presentation, from gogpu/gogpu"},
		{"gpu", "GPU", "WebGPU on native backends, from gogpu/wgpu"},
		{"shader", "Shader", "WGSL compiler, from gogpu/naga"},
		{"canvas", "Canvas", "2D drawing, from gogpu/gg"},
		{"goffi", "goffi", "Native calls without a C compiler, from go-webgpu/goffi"},
	}},
}

func allAreas() []Area { return append([]Area{project}, areas...) }

// inSDK tells whether a module is a folder of trogon. The others, trogon
// itself, the game and the forks, have a repository of their own.
func inSDK(id string) bool {
	for _, a := range areas {
		if a.Key != "forks" && slices.ContainsFunc(a.Modules, func(m Module) bool { return m.ID == id }) {
			return true
		}
	}
	return false
}

// repositories lists what to fetch.
func repositories() []Module {
	var out []Module
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			if !inSDK(m.ID) {
				out = append(out, m)
			}
		}
	}
	return out
}

// place maps a website module and file to a checkout-relative path.
func place(id, file string) string {
	if inSDK(id) {
		return path.Join("trogon", folder(id), file)
	}
	return path.Join(id, file)
}

// placeKey is place for a module and file joined by a slash.
func placeKey(key string) string {
	id, file, _ := strings.Cut(key, "/")
	return place(id, file)
}

// owner finds the module of a file. It undoes place, and follows a path that
// leaves a module's folder for another part of trogon.
func owner(id, file string) (string, string) {
	if strings.HasPrefix(file, "../") && inSDK(id) {
		id, file = "trogon", path.Join(folder(id), file)
	}
	if id != "trogon" && id != "mixer" {
		return id, file
	}
	inner := file
	if id == "trogon" {
		first, rest, _ := strings.Cut(file, "/")
		second, leaf, _ := strings.Cut(rest, "/")
		if module := areaModule(first + "/" + second); module != "" {
			return module, leaf
		}
		if !inSDK(first) {
			return id, current(file)
		}
		id, inner = first, rest
	}
	if id == "mixer" {
		first, rest, _ := strings.Cut(inner, "/")
		switch first {
		case "audio3d":
			return "audio3d", rest
		case "drivers":
			return "audio", rest
		}
	}
	return id, inner
}

// onSource is the address of a file on GitHub. Notes from before the modules
// moved into trogon keep pointing to the old repositories.
func onSource(id, kind, revision, file string) string {
	repo, file, _ := strings.Cut(place(id, file), "/")
	return strings.TrimSuffix(github+repo+"/"+kind+"/"+revision+"/"+file, "/")
}
