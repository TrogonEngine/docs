package main

import "testing"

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
