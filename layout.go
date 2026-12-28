package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// tidied tells how the checkout of trogon is laid out. The commit that tidied
// its folders moved audio3d, the demo guide and most of docs. Links to either
// layout work with both, and pages keep their addresses.
var tidied = true

func readLayout(dir string) {
	_, err := os.Stat(filepath.Join(dir, "trogon", "audio3d"))
	tidied = err != nil
}

// movedDocs are the documents of trogon/docs by their new folder.
var movedDocs = map[string]string{
	"agent-guards": "guides", "agent-lite": "guides", "asset-checks": "guides", "engine-performance": "guides", "modules": "guides",
	"multiplayer": "guides", "platforms": "guides", "repositories": "guides", "scene-merge": "guides", "versions": "guides",
	"authoring": "plans", "graphics-implementation": "plans", "graphics-roadmap": "plans", "playtest-lab": "plans",
	"rendering-progress": "plans", "roadmap": "plans", "settings-roadmap": "plans",
}

// folder is where trogon has the files of one of its modules.
func folder(id string) string {
	if id == "audio3d" && tidied {
		return "mixer/audio3d"
	}
	return id
}

// current finds a file of trogon by its name in either layout.
func current(file string) string {
	switch file {
	case "GETTING_STARTED.md", "examples/README.md":
		if tidied {
			return "examples/README.md"
		}
		return "GETTING_STARTED.md"
	}
	rest, ok := strings.CutPrefix(file, "docs/")
	base := path.Base(rest)
	to := movedDocs[strings.TrimSuffix(base, path.Ext(base))]
	if !ok || to == "" || rest != base && rest != to+"/"+base {
		return file
	}
	if tidied {
		return "docs/" + to + "/" + base
	}
	return "docs/" + base
}
