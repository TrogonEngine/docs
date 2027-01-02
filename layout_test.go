package main

import (
	"strings"
	"testing"
)

// Pages keep their addresses, and links to old and new places work, whichever
// layout the checkout of trogon has.
func TestTrogonLayouts(t *testing.T) {
	t.Cleanup(func() { tidied = true })
	for name, files := range map[string]map[string]string{
		"old": {"trogon/GETTING_STARTED.md": "# Demos\n", "trogon/docs/versions.md": "# Versions\n", "trogon/docs/roadmap.md": "# Roadmap\n"},
		"new": {"trogon/examples/README.md": "# Demos\n", "trogon/docs/guides/versions.md": "# Versions\n", "trogon/docs/plans/roadmap.md": "# Roadmap\n"},
	} {
		t.Run(name, func(t *testing.T) {
			tidied = name == "new"
			lib, err := load(fixture(t, files), "/docs/", nil)
			if err != nil {
				t.Fatal(err)
			}
			if lib.docs["mixer/audio3d/README.md"] != nil || lib.docs["audio3d/README.md"] == nil {
				t.Error("audio3d is not a module of its own")
			}
			main := github + "trogon/blob/main/"
			for to, want := range map[string]string{
				main + "GETTING_STARTED.md": "trogon/demos/", main + "examples/README.md": "trogon/demos/",
				main + "docs/versions.md": "trogon/versions/", main + "docs/guides/versions.md": "trogon/versions/",
				main + "docs/roadmap.md": "trogon/roadmap/", main + "docs/plans/roadmap.md": "trogon/roadmap/",
				main + "audio3d/README.md": "audio3d/", main + "mixer/audio3d/README.md": "audio3d/", main + "mixer/README.md": "mixer/",
			} {
				if got := lib.link(nil, to); got != "/docs/"+want {
					t.Errorf("%s goes to %s, want /docs/%s", to, got, want)
				}
			}
			if got, want := lib.link(lib.docs["audio3d/README.md"], "../README.md"), map[string]string{"old": "/docs/trogon/", "new": "/docs/mixer/"}[name]; got != want {
				t.Errorf("the parent of audio3d is %s, want %s", got, want)
			}
		})
	}
}

func TestSDKGuidePaths(t *testing.T) {
	dir := fixture(t, map[string]string{
		"ui/GUIDE.md": "# UI\n", "ui/docs/widgets.md": "# A window\n", "audio/GUIDE.md": "# Playback\n",
		"editor/GUIDE.md": "# Studio\n", "physics/GUIDE.md": "# Physics\n", "agents/GUIDE.md": "# Agents\n\n## Connect an agent\n",
		"render/docs/lens.md": "# Lens\n", "trogon/docs/guides/conventions.md": "# Folders\n",
	})
	lib, err := load(dir, "/docs/", nil)
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"ui/GUIDE.md": "ui/quickstart/", "ui/docs/GETTING_STARTED.md": "ui/getting-started/",
		"mixer/drivers/GUIDE.md": "audio/getting-started/", "mixer/drivers": "audio/",
		"editor/docs/getting-started.md": "editor/getting-started/", "physics/GUIDE.md": "physics/getting-started/",
		"agents/GETTING_STARTED.md#connect-an-agent": "agents/getting-started/#connect-an-agent",
		"render/LENS.md": "render/lens/", "docs/guides/conventions.md": "trogon/conventions/",
	} {
		if got := lib.link(nil, github+"trogon/blob/main/"+file); got != "/docs/"+want {
			t.Errorf("%s: got %s, want %s", file, got, want)
		}
	}
	if lib.docs["mixer/drivers/README.md"] != nil || lib.docs["trogon/ui/README.md"] != nil {
		t.Fatal("duplicate UI or driver guide")
	}
	for _, id := range []string{"audio", "ui"} {
		if !inSDK(id) {
			t.Fatalf("%s still uses an independent repository", id)
		}
		if got := lib.docs[id+"/README.md"].Source(); got != github+"trogon/blob/main/"+folder(id)+"/README.md" {
			t.Errorf("unexpected source URL %s", got)
		}
	}
}

func TestMovedSDKBookmarks(t *testing.T) {
	dir := fixture(t, map[string]string{
		"mods/GUIDE.md": "# Mods\n", "netcode/lobby/README.md": "# Lobby\n",
		"trogon/examples/ui/hud/README.md": "# HUD\n", "trogon/examples/playtest/cave/README.md": "# Cave\n",
	})
	lib, err := load(dir, "/preview/", nil)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := lib.writeRedirects(out, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	for old, want := range map[string]string{
		"trogon/scene3d/": "scene3d/", "trogon/mods/authoring/": "mods/authoring/",
		"trogon/netcode/lobby/": "netcode/lobby/", "ui/examples/hud/": "trogon/examples/ui/hud/",
		"playtest/example/cave/": "trogon/examples/playtest/cave/",
	} {
		if !strings.Contains(read(t, out, old+"index.html"), `href="/preview/`+want+`"`) {
			t.Errorf("%s does not point to %s", old, want)
		}
	}
}

func TestAudioNoteSource(t *testing.T) {
	n := note{File: "CHANGELOG.md", Revision: "abc123"}
	if got := n.Source("audio"); got != github+"audio/blob/abc123/CHANGELOG.md" {
		t.Errorf("original note points to %s", got)
	}
	n.From = "trogon"
	if got := n.Source("audio"); got != github+"trogon/blob/abc123/mixer/drivers/CHANGELOG.md" {
		t.Errorf("SDK note points to %s", got)
	}
}

func TestGroupedSDK(t *testing.T) {
	grouped = true
	t.Cleanup(func() { grouped = false })
	for _, area := range areas {
		for _, m := range area.Modules {
			if inSDK(m.ID) != (areaPaths[m.ID] != "") {
				t.Errorf("wrong SDK classification for %s", m.ID)
			}
		}
	}
	dir := fixture(t, map[string]string{
		"editor/GUIDE.md": "# Studio\n", "render/media/film/README.md": "# Film\n",
		"mods/gameplay/quests/README.md": "# Quests\n", "netcode/services/lobby/README.md": "# Lobby\n",
	})
	lib, err := load(dir, "/docs/", nil)
	if err != nil {
		t.Fatal(err)
	}
	for id, base := range areaPaths {
		d := lib.docs[id+"/README.md"]
		if d == nil || d.Source() != github+"trogon/blob/main/"+base+"/README.md" || lib.docs["trogon/"+base+"/README.md"] != nil {
			t.Errorf("%s indexed incorrectly", id)
		}
	}
	for file, want := range map[string]string{
		"audio/drivers": "audio/", "audio/audio3d/README.md": "audio3d/", "audio/mixer/README.md": "mixer/",
		"authoring/editor/GUIDE.md": "editor/getting-started/", "graphics/render/media/film": "render/film/",
		"content/mods/gameplay/quests/README.md": "mods/quests/", "network/netcode/services/lobby": "netcode/lobby/",
	} {
		if got := lib.link(nil, github+"trogon/blob/main/"+file); got != "/docs/"+want {
			t.Errorf("%s goes to %s, want %s", file, got, want)
		}
	}
}
