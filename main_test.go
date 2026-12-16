package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture writes a README for every repository, and these files.
func fixture(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	put := func(name, body string) {
		if err := write(filepath.Join(dir, name), []byte(body)); err != nil {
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

// Every link of the home page and the guide works, and every module has its
// section in the guide.
func TestOwnPages(t *testing.T) {
	out := t.TempDir()
	if _, err := build(out, fixture(t, nil), "/docs/"); err != nil {
		t.Fatal(err)
	}
	for _, p := range check(os.DirFS(out), "/docs/") {
		// The READMEs of the fixture do not have the sections of the real ones.
		if p.Why != "has no such anchor" || strings.HasPrefix(p.Link, "#") || strings.HasPrefix(p.Link, "/docs/guide/") {
			t.Error(p)
		}
	}
	guide := read(t, out, "guide/index.html")
	if strings.Contains(guide, "{{") {
		t.Error("a placeholder is left in the guide")
	}
	for _, a := range areas {
		for _, m := range a.Modules {
			if !strings.Contains(guide, ` id="`+m.ID+`"`) {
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
	if _, err := build(out, dir, "/docs/"); err != nil {
		t.Fatal(err)
	}
	readme := read(t, out, "physics/index.html")
	for _, want := range []string{
		`href="/docs/physics/joints/#hinge-motors"`,
		`href="https://github.com/TrogonEngine/physics/blob/main/joint.go"`,
		`href="https://github.com/TrogonEngine/physics/tree/main/flat"`,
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
	for _, p := range check(os.DirFS(out), "/docs/") {
		if strings.HasPrefix(p.Page, "physics/") {
			t.Error(p)
		}
	}
}
