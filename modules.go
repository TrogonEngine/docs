package main

// Module is one repository of the engine. Its ID is also its repository, its
// import path below github.com/trogonengine and its folder on the website.
type Module struct{ ID, Name, About string }

// Area groups modules. Its Key picks the colour of their pages.
type Area struct {
	Key, Name string
	Modules   []Module
}

// project holds the repositories that are not modules.
var project = Area{"project", "Engine and examples", []Module{
	{"trogon", "Trogon SDK", "Tested module versions, command-line tools and the project's records"},
	{"waterworks", "Waterworks", "A puzzle game in six rooms, made with the engine"},
}}

var areas = []Area{
	{"foundation", "Foundation", []Module{
		{"core", "Core", "Plugins, clock, worlds, scripts and replay"},
		{"assets", "Assets", "Import, bake, load and hot reload"},
		{"diagnostics", "Diagnostics", "Frame times, hitches and crash reports"},
	}},
	{"simulation", "Simulation", []Module{
		{"physics", "Physics", "Collision, characters, bodies and joints, in 3D and 2D"},
		{"navigation", "Navigation", "Pathfinding and crowds"},
		{"animation", "Animation", "Blending, state machines, IK and retargeting"},
		{"characters", "Characters", "Interchangeable parts and facial animation"},
		{"effects", "Effects", "Particles that replay the same way"},
	}},
	{"picture", "Graphics and interfaces", []Module{
		{"render", "Render", "The 3D and 2D renderer"},
		{"text", "Text", "Translation, layout in any direction, fonts"},
		{"gameui", "Game UI", "HUD and menu layout for games without a window"},
	}},
	{"sound", "Sound", []Module{
		{"mixer", "Mixer", "Voices, buses, effects, reverb and streaming"},
		{"audio3d", "Audio3D", "Stereo, headphone and surround placement"},
	}},
	{"generation", "Generation", []Module{
		{"procedural", "Procedural", "Seeded graphs for fields, points and instances"},
		{"worlds", "Worlds", "Terrain, roads and solvable interiors"},
	}},
	{"tools", "Tools", []Module{
		{"editor", "Studio", "Editor for scenes, maps, game screens and characters"},
		{"playtest", "Playtest", "Scenarios, sweeps and failures you can share"},
		{"agents", "Agents", "Reviewed proposals from Codex and Claude Code, and an MCP bridge"},
	}},
	{"forks", "Platform libraries", []Module{
		{"platform", "Platform", "Windows, input and presentation, from gogpu/gogpu"},
		{"gpu", "GPU", "WebGPU on native backends, from gogpu/wgpu"},
		{"shader", "Shader", "WGSL compiler, from gogpu/naga"},
		{"canvas", "Canvas", "2D drawing, from gogpu/gg"},
		{"ui", "UI", "Widgets, menus and .screen files for UI Design"},
		{"audio", "Audio", "Sound devices, from gogpu/audio"},
		{"goffi", "goffi", "Native calls without a C compiler, from go-webgpu/goffi"},
	}},
}

func allAreas() []Area { return append([]Area{project}, areas...) }
