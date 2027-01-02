package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// fixture writes a README for every module, and these files.
func fixture(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	put := func(name, body string) {
		if err := write(filepath.Join(dir, placeKey(name)), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			put(m.ID+"/README.md", "# Trogon "+m.Name+"\n\nAbout it.\n")
		}
	}
	for name, body := range files {
		put(name, body)
	}
	return dir
}

func read(t *testing.T, out, name string) string {
	b, err := os.ReadFile(filepath.Join(out, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Check local links, including all original bookmarks in the single-page guide.
func TestOwnPages(t *testing.T) {
	out := t.TempDir()
	if _, err := build(out, fixture(t, nil), "/docs/", nil); err != nil {
		t.Fatal(err)
	}
	// The fixture only has READMEs. Check source links separately below.
	bad, err := check(os.DirFS(out), nil, "/docs/")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range bad {
		// The READMEs of the fixture do not have the sections of the real ones.
		if p.Why != "has no such anchor" || strings.HasPrefix(p.Link, "#") || strings.HasPrefix(p.Link, "/docs/guide/") || strings.HasPrefix(p.Link, "/docs/guides/") ||
			strings.HasPrefix(p.Link, "/docs/tutorials/") || strings.HasPrefix(p.Link, "/docs/faq/") {
			t.Error(p)
		}
	}
	guide := read(t, out, "guide/index.html")
	for _, id := range strings.Fields("run play open-editor studio first-program headless structure test reproduce baseline ticks work-with-an-agent ship platforms versions modules forks contribute licenses") {
		if strings.Count(guide, ` id="`+id+`"`) != 1 {
			t.Errorf("missing or duplicate bookmark #%s", id)
		}
	}
	for _, a := range areas {
		for _, m := range a.Modules {
			// The original #headless bookmark belongs to the rendering
			// tutorial. The package guide has its own local heading.
			if m.ID == "headless" {
				if !strings.Contains(guide, `id="headless" href="/docs/tutorials/headless/#headless"`) || !strings.Contains(read(t, out, "guides/modules/index.html"), `id="headless"`) {
					t.Error("missing headless tutorial bookmark or package heading")
				}
				continue
			}
			if !strings.Contains(guide, ` id="`+m.ID+`" href="/docs/guides/modules/#`+m.ID+`"`) {
				t.Errorf("the guide has no section for %s", m.ID)
			}
		}
	}
}

func TestRepositoryPages(t *testing.T) {
	out := t.TempDir()
	dir := fixture(t, map[string]string{
		"physics/README.md": `# Trogon Physics

Collisions.

[Guide](https://trogonengine.github.io/docs/guide/#physics) · [All modules](https://trogonengine.github.io/docs/#modules)

[![CI](https://img.shields.io/x.svg)](https://example.com/ci)

[joints](docs/JOINTS.md#hinge-motors) [code](joint.go) [folder](flat) [core](https://github.com/TrogonEngine/core) [web](https://example.com/a?b=1&c=2)

![A hinge](docs/hinge.png)
`,
		"physics/docs/JOINTS.md": "# Joints\n\n## Hinge `motors`!\n\nOne.\n\n## Hinge motors\n\n[back](../README.md)\n\n<script>alert(1)</script>\n",
		"physics/docs/hinge.png": "png",
		"physics/joint.go":       "package physics",
		"physics/flat/a.go":      "package flat",
		"physics/AGENTS.md":      "# Agents",
	})
	if _, err := build(out, dir, "/docs/", nil); err != nil {
		t.Fatal(err)
	}
	readme := read(t, out, "physics/index.html")
	for _, want := range []string{
		`href="/docs/physics/joints/#hinge-motors"`,
		`href="https://github.com/TrogonEngine/trogon/blob/main/physics/joint.go"`,
		`href="https://github.com/TrogonEngine/trogon/tree/main/physics/flat"`,
		`href="/docs/core/"`,
		`href="https://example.com/a?b=1&amp;c=2"`,
		`src="/docs/files/physics/docs/hinge.png"`,
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("the README page lacks %s", want)
		}
	}
	for _, not := range []string{"shields.io", "All modules</a> ·", "· <a"} {
		if strings.Contains(readme, not) {
			t.Errorf("the README page still has %s", not)
		}
	}
	if read(t, out, "files/physics/docs/hinge.png") != "png" {
		t.Error("the picture was not copied")
	}
	joints := read(t, out, "physics/joints/index.html")
	for _, want := range []string{`id="hinge-motors"`, `id="hinge-motors-1"`, `href="/docs/physics/"`} {
		if !strings.Contains(joints, want) {
			t.Errorf("the joints page lacks %s", want)
		}
	}
	if strings.Contains(joints, "alert(1)") {
		t.Error("a script came through")
	}
	if _, err := os.Stat(filepath.Join(out, "physics/agents")); err == nil {
		t.Error("AGENTS.md has a page")
	}
	if !strings.Contains(read(t, out, "search.json"), `["Hinge motors!","hinge-motors"]`) {
		t.Error("the search does not know the heading")
	}
	bad, err := check(os.DirFS(out), os.DirFS(dir), "/docs/")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range bad {
		if strings.HasPrefix(p.Page, "physics/") {
			t.Error(p)
		}
	}
}

func TestCheckLinks(t *testing.T) {
	site := fstest.MapFS{
		"index.html": {Data: []byte(`
<a href="/preview/core/?ref=home#caf%C3%A9">Core</a>
<a href="https://github.com/TrogonEngine/core/blob/main/file%20name.go?plain=1#L1">Source</a>
<a href="https://github.com/TrogonEngine/core/tree/main/contracts/">Contracts</a>
<a href="https://github.com/TrogonEngine/core/blob/other/other.go">Other branch</a>
<a href="https://github.com/TrogonEngine/other/blob/main/other.go">Other repo</a>
<a href="https://github.com/TrogonEngine/core/blob/main/gone.go">Gone</a>`)},
		"core/index.html": {Data: []byte(`
<h1 id="café">Core</h1>
<a href="/preview/#missing">Back</a>
<a href="https://github.com/TrogonEngine/core/tree/main/moved">Moved</a>
<img src="/preview/missing.png">
<a href="#%zz">Bad escape</a>`)},
	}
	repos := fstest.MapFS{"trogon/core/file name.go": {}, "trogon/core/contracts/types.go": {}}
	bad, err := check(site, repos, "/preview/")
	if err != nil {
		t.Fatal(err)
	}
	want := []problem{
		{"core/index.html", "/preview/#missing", "has no such anchor"},
		{"core/index.html", github + "core/tree/main/moved", "is missing from the source checkout"},
		{"core/index.html", "/preview/missing.png", "leads nowhere"},
		{"core/index.html", "#%zz", "is not a valid URL"},
		{"index.html", github + "core/blob/main/gone.go", "is missing from the source checkout"},
	}
	if !slices.Equal(bad, want) {
		t.Fatalf("got %v, want %v", bad, want)
	}
	if bad[0].own() || !bad[4].own() {
		t.Error("only the broken link on the home page should stop the build")
	}
}

func TestCheckMissingSite(t *testing.T) {
	if _, err := check(os.DirFS(filepath.Join(t.TempDir(), "missing")), nil, "/docs/"); err == nil {
		t.Fatal("an unreadable site passed the link check")
	}
}

func TestDocumentationNavigation(t *testing.T) {
	dir := fixture(t, map[string]string{
		"editor/README.md":                  "# Trogon Studio\n\n## Open the example project\n",
		"editor/docs/screens.md":            "# Screens\n\n![Example](images/expedition.png)\n\n### Reorder menu entries and list items\n",
		"editor/docs/images/expedition.png": "image",
		"editor/docs/layout.md":             "# Layouts\n\n## In Studio\n",
		"editor/docs/2d.md":                 "# 2D maps\n",
		"editor/docs/project-settings.md":   "# Project settings\n",
		"editor/examples/new/README.md":     "# Extra example\n",
	})
	out := t.TempDir()
	if _, err := build(out, dir, "/preview/", nil); err != nil {
		t.Fatal(err)
	}
	home := read(t, out, "index.html")
	for _, link := range []string{
		`id="modules"`, `href="/preview/modules/"`,
		`href="/preview/editor/#open-the-example-project"`,
		`href="/preview/editor/layout/#in-studio"`,
		`src="/preview/img/expedition.webp"`,
	} {
		if !strings.Contains(home, link) {
			t.Errorf("missing shortcut %s", link)
		}
	}
	if strings.Contains(home, "editor/screens/#relative-layout-and-spacing") {
		t.Fatal("shortcut to a missing heading")
	}
	overview := read(t, out, "editor/index.html")
	if !strings.Contains(overview, `rel="next" href="/preview/editor/screens/"`) {
		t.Fatal("overview must precede the UI guide")
	}
	screen := read(t, out, "editor/screens/index.html")
	for _, link := range []string{
		`href="/preview/editor/screens/" aria-current="page"`,
		`rel="prev" href="/preview/editor/"`,
		`rel="next" href="/preview/editor/project-settings/"`,
		`href="/preview/editor/examples/new/"`,
		`href="#reorder-menu-entries-and-list-items"`,
		`src="/preview/files/editor/docs/images/expedition.png"`,
	} {
		if !strings.Contains(screen, link) {
			t.Errorf("missing navigation %s", link)
		}
	}
	catalog := read(t, out, "modules/index.html")
	for _, area := range allAreas() {
		if !strings.Contains(catalog, `id="`+area.Key+`"`) {
			t.Error("missing directory group", area.Key)
		}
		for _, module := range area.Modules {
			if !strings.Contains(catalog, `href="/preview/`+module.ID+`/"`) {
				t.Error("missing directory entry", module.ID)
			}
		}
	}
	if !strings.Contains(read(t, out, "search.json"), `"u":"modules/"`) {
		t.Fatal("missing directory in search")
	}
}

// Every published lesson has a directory entry, a source link and a search
// result. New files should never disappear because a reading group missed one.
func TestLearningLibrary(t *testing.T) {
	out := t.TempDir()
	if _, err := build(out, fixture(t, nil), "/preview/", nil); err != nil {
		t.Fatal(err)
	}
	index := read(t, out, "search.json")
	for _, dir := range []string{"tutorials", "guides"} {
		list := read(t, out, dir+"/index.html")
		files, err := filepath.Glob("content/" + dir + "/*.md")
		if err != nil || len(files) == 0 {
			t.Fatalf("listing %s: %v", dir, err)
		}
		for _, file := range files {
			url := dir + "/" + strings.TrimSuffix(filepath.Base(file), ".md") + "/"
			if !strings.Contains(list, `href="/preview/`+url+`"`) || strings.Count(index, `"u":"`+url+`"`) != 1 {
				t.Errorf("missing or duplicate lesson %s in directory or search", url)
			}
			body := read(t, out, url+"index.html")
			if strings.Contains(body, "{{") || !strings.Contains(body, "/docs/blob/main/"+filepath.ToSlash(file)) ||
				!strings.Contains(body, `href="/preview/`+url+`" aria-current="page"`) {
				t.Errorf("invalid lesson body, source link or current location for %s", url)
			}
			if !(problem{Page: url + "index.html"}).own() {
				t.Errorf("links on %s must be checked", url)
			}
		}
	}
	for file, want := range map[string]string{
		"tutorials/studio/":        `rel="next" href="/preview/tutorials/waterworks/"`,
		"tutorials/waterworks/":    `rel="prev" href="/preview/tutorials/studio/"`,
		"tutorials/first-program/": "RequestTicks",
		"guides/architecture/":     `<figure class="stack">`,
		"faq/":                     `id="how-do-i-recover-edits-after-a-crash"`,
		"guide/":                   `id="baseline" href="/preview/tutorials/replay/#baseline"`,
	} {
		if !strings.Contains(read(t, out, file+"index.html"), want) {
			t.Errorf("%s missing %s", file, want)
		}
	}
}

func TestReadingControls(t *testing.T) {
	out := t.TempDir()
	// Reference pages get an outline without removing the content when scripts are off.
	body := "# Studio\n\nLearn to edit a scene.\n"
	for _, name := range []string{"Open", "Edit", "Play", "Save"} {
		body += "\n## " + name + "\n\n" + strings.Repeat("Example sentence. ", 220) + "\n"
	}
	dir := fixture(t, map[string]string{"editor/README.md": body})
	if _, err := build(out, dir, "/test/", nil); err != nil {
		t.Fatal(err)
	}
	manual := read(t, out, "editor/index.html")
	for _, part := range []string{`data-chapters`, `id="save"`, "Example sentence.", "/test/site.css?v=", "/test/site.js?v="} {
		if !strings.Contains(manual, part) {
			t.Errorf("missing %s in generated reference", part)
		}
	}
	if strings.Contains(read(t, out, "core/index.html"), "data-chapters") {
		t.Error("short pages should not get a manual outline")
	}
}

// A guide and its references can ship in either order across repositories.
func TestGuideSectionAcrossSnapshots(t *testing.T) {
	const target = github + "editor/blob/main/docs/getting-started.md#play"
	l := &library{base: "/docs/", docs: map[string]*Doc{
		"editor/README.md": {URL: "editor/", rendered: rendered{Headings: []Entry{{ID: "play"}}}},
	}}
	if got := l.link(nil, target); got != "/docs/editor/#play" {
		t.Errorf("section still in the README resolved to %s", got)
	}
	if got := l.link(nil, target+"-missing"); got != github+"trogon/blob/main/editor/docs/getting-started.md#play-missing" {
		t.Errorf("missing section was hidden by %s", got)
	}
	l.docs["editor/docs/getting-started.md"] = &Doc{URL: "editor/getting-started/"}
	if got := l.link(nil, target); got != "/docs/editor/getting-started/#play" {
		t.Errorf("published guide resolved to %s", got)
	}
}

func TestSplitGuides(t *testing.T) {
	dir := fixture(t, map[string]string{
		"trogon/GETTING_STARTED.md":           "# SDK demos\n\n## Walk together\n",
		"trogon/docs/getting-started.md":      "# Make a game\n",
		"trogon/workspace/README.md":          "# Workspace\n",
		"trogon/workspace/template/README.md": "# Exported template\n",
		"editor/README.md":                    "# Studio\n\n## Install\n",
		"editor/docs/getting-started.md":      "# Studio guide\n\n## Install\n\n## Keys\n",
		"core/README.md":                      "# Core\n\n[Keyboard](https://github.com/TrogonEngine/editor#keys)\n",
	})
	lib, err := load(dir, "/preview/", nil)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"trogon/GETTING_STARTED.md":      "trogon/demos/",
		"trogon/docs/getting-started.md": "trogon/getting-started/",
		"trogon/workspace/README.md":     "trogon/workspace/",
		"editor/README.md#install":       "editor/#install",
		"editor/README.md#keys":          "editor/getting-started/#keys",
	} {
		if got := lib.topic(key); got != "/preview/"+want {
			t.Errorf("%s: got %s, want /preview/%s", key, got, want)
		}
	}
	if lib.docs["trogon/workspace/template/README.md"] != nil {
		t.Error("indexed an unexported workspace template")
	}
	if !strings.Contains(lib.docs["core/README.md"].HTML, `href="/preview/editor/getting-started/#keys"`) {
		t.Error("missed cross-repository link to moved section")
	}
	if got := lib.link(nil, github+"editor#missing"); got != "/preview/editor/#missing" {
		t.Errorf("lost a broken anchor before validation: %s", got)
	}
}
