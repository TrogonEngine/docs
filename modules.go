package main

// Module is one repository of the engine. Its ID is also its repository, its
// import path below github.com/trogonengine and its anchor in the guide.
type Module struct{ ID, Name, About string }

// Area groups modules on the home page.
type Area struct {
	Name    string
	Modules []Module
}

var areas = []Area{
	{"Foundation", []Module{
		{"core", "Core", "Plugins, clock, worlds, scripts and replay"},
		{"assets", "Assets", "Import, bake, load and hot reload"},
		{"diagnostics", "Diagnostics", "Frame times, hitches and crash reports"},
	}},
	{"Simulation", []Module{
		{"physics", "Physics", "Collision, characters, bodies and joints, in 3D and 2D"},
		{"navigation", "Navigation", "Pathfinding and crowds"},
		{"animation", "Animation", "Blending, state machines, IK and retargeting"},
		{"characters", "Characters", "Interchangeable parts and facial animation"},
		{"effects", "Effects", "Particles that replay the same way"},
	}},
	{"Picture and interface", []Module{
		{"render", "Render", "The 3D and 2D renderer"},
		{"text", "Text", "Translation, layout in any direction, fonts"},
		{"gameui", "Game UI", "HUD and menu layout without a window"},
	}},
	{"Sound", []Module{
		{"mixer", "Mixer", "Voices, buses, effects, reverb and streaming"},
		{"audio3d", "Audio3D", "Stereo, headphone and surround placement"},
	}},
	{"Generation", []Module{
		{"procedural", "Procedural", "Seeded graphs for fields, points and instances"},
		{"worlds", "Worlds", "Terrain, roads and solvable interiors"},
	}},
	{"Tools", []Module{
		{"editor", "Studio", "The scene, map, screen and character editor"},
		{"playtest", "Playtest", "Scenarios, sweeps and failures you can share"},
		{"agents", "Agents", "Reviewed proposals from Codex and Claude Code, and an MCP bridge"},
	}},
	{"Forks", []Module{
		{"platform", "Platform", "Windows, input and presentation, from gogpu/gogpu"},
		{"gpu", "GPU", "WebGPU on native backends, from gogpu/wgpu"},
		{"shader", "Shader", "WGSL compiler, from gogpu/naga"},
		{"canvas", "Canvas", "2D drawing, from gogpu/gg"},
		{"ui", "UI", "Widgets and screen files, from gogpu/ui"},
		{"audio", "Audio", "Sound devices, from gogpu/audio"},
		{"goffi", "goffi", "Native calls without a C compiler, from go-webgpu/goffi"},
	}},
}
