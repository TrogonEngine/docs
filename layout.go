package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// tidied tells how the checkout of trogon is laid out. The commit that tidied
// its folders moved audio3d, the demo guide and most of docs. Links to either
// layout work with both, and pages keep their addresses.
var tidied = true

// The public module IDs are independent of SDK directories. The same
// checkout may be used for a release snapshot or the development tree.
var grouped bool

var areaPaths = map[string]string{
	"agents":      "authoring/agents",
	"ai":          "simulation/ai",
	"animation":   "actors/animation",
	"assets":      "content/assets",
	"audio":       "audio/drivers",
	"audio3d":     "audio/audio3d",
	"characters":  "actors/characters",
	"core":        "foundation/core",
	"diagnostics": "foundation/diagnostics",
	"editor":      "authoring/editor",
	"effects":     "graphics/effects",
	"headless":    "testing/headless",
	"mixer":       "audio/mixer",
	"mods":        "content/mods",
	"motion":      "presentation/motion",
	"navigation":  "simulation/navigation",
	"netcode":     "network/netcode",
	"physics":     "simulation/physics",
	"playtest":    "testing/playtest",
	"plugin":      "content/plugin",
	"posegraph":   "actors/posegraph",
	"procedural":  "environment/procedural",
	"render":      "graphics/render",
	"scene3d":     "graphics/scene3d",
	"steam":       "network/steam",
	"text":        "presentation/text",
	"trogontest":  "testing/trogontest",
	"ui":          "presentation/ui",
	"worlds":      "environment/worlds",
}

func areaModule(dir string) string {
	for id, base := range areaPaths {
		if base == dir {
			return id
		}
	}
	return ""
}

func readLayout(dir string) {
	_, err := os.Stat(filepath.Join(dir, "trogon", "audio3d"))
	tidied = err != nil
	_, err = os.Stat(filepath.Join(dir, "trogon", "foundation", "core"))
	grouped = err == nil
}

// movedDocs are the documents of trogon/docs by their new folder.
var movedDocs = map[string]string{
	"conventions": "guides", "agent-guards": "guides", "agent-lite": "guides", "asset-checks": "guides", "engine-performance": "guides", "modules": "guides",
	"multiplayer": "guides", "platforms": "guides", "repositories": "guides", "scene-merge": "guides", "versions": "guides",
	"authoring": "plans", "graphics-implementation": "plans", "graphics-roadmap": "plans", "playtest-lab": "plans",
	"rendering-progress": "plans", "roadmap": "plans", "settings-roadmap": "plans",
}

// folder is where trogon has the files of one of its modules.
func folder(id string) string {
	if grouped && areaPaths[id] != "" {
		return areaPaths[id]
	}
	if id == "audio" {
		return "mixer/drivers"
	}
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

// Keep published guide addresses when the SDK changes a source filename.
// Keys use the site module ID, including the two nested audio packages.
var previousFiles = map[string]string{
	"agents/GUIDE.md":           "GETTING_STARTED.md",
	"audio/GUIDE.md":            "GETTING_STARTED.md",
	"audio3d/GUIDE.md":          "GETTING_STARTED.md",
	"core/GUIDE.md":             "GETTING_STARTED.md",
	"diagnostics/GUIDE.md":      "GETTING_STARTED.md",
	"editor/GUIDE.md":           "docs/getting-started.md",
	"effects/GUIDE.md":          "GETTING_STARTED.md",
	"mixer/GUIDE.md":            "GETTING_STARTED.md",
	"physics/GUIDE.md":          "GETTING_STARTED.md",
	"render/GUIDE.md":           "GETTING_STARTED.md",
	"text/GUIDE.md":             "GETTING_STARTED.md",
	"ui/GUIDE.md":               "QUICKSTART.md",
	"ui/docs/widgets.md":        "docs/GETTING_STARTED.md",
	"assets/docs/mods.md":       "MODS.md",
	"render/docs/atmosphere.md": "ATMOSPHERE.md",
	"render/docs/lens.md":       "LENS.md",
	"render/docs/objects.md":    "OBJECTS.md",
	"mixer/docs/effects.md":     "EFFECTS.md",
	"mods/GUIDE.md":             "AUTHORING.md",
}

// Resolve cross-repository links written against either SDK layout.
func (l *library) currentFile(repo, file string) string {
	if l.docs[repo+"/"+file] != nil {
		return file
	}
	if old := previousFiles[repo+"/"+file]; old != "" && l.docs[repo+"/"+old] != nil {
		return old
	}
	for key, old := range previousFiles {
		if old == file && l.docs[key] != nil {
			if name, ok := strings.CutPrefix(key, repo+"/"); ok {
				return name
			}
		}
	}
	return file
}

// Keep bookmarks to pages that used to live under the SDK index or in
// individual example trees. Only real documents get redirects.
func (d *Doc) previousURL() string {
	switch d.Repo {
	case "ai", "mods", "netcode", "plugin", "posegraph", "scene3d", "steam":
		return "trogon/" + d.URL
	}
	switch d.URL {
	case "trogon/examples/ui/hud/":
		return "ui/examples/hud/"
	case "trogon/examples/playtest/cave/":
		return "playtest/example/cave/"
	}
	return ""
}

// Preserve heading fragments when following a bookmark. A refresh and a
// regular link also work for visitors with JavaScript disabled.
var movedPage = template.Must(template.New("moved").Parse(`<!doctype html>
<meta charset="utf-8">
<title>Page moved</title>
<link rel="canonical" href="{{.}}">
<meta http-equiv="refresh" content="0;url={{.}}">
<a href="{{.}}">Open the new page</a>
<script>location.replace(document.querySelector('a').href + location.search + location.hash)</script>
`))

func (l *library) writeRedirects(out string, seen map[string]string) error {
	for _, d := range l.docs {
		old := d.previousURL()
		if old == "" {
			continue
		}
		if name, ok := seen[old]; ok {
			return fmt.Errorf("old address %s for %s belongs to %s", old, d.URL, name)
		}
		var b bytes.Buffer
		if err := movedPage.Execute(&b, l.base+d.URL); err != nil {
			return err
		}
		if err := write(filepath.Join(out, filepath.FromSlash(old), "index.html"), b.Bytes()); err != nil {
			return err
		}
		seen[old] = d.URL
	}
	return nil
}
