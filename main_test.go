package main

import (
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
)

var (
	ids   = regexp.MustCompile(`\sid="([^"]+)"`)
	links = regexp.MustCompile(`\s(?:href|src)="([^"]+)"`)
)

// Every link inside the site leads to a file and an anchor that exist, and
// every module has its place in the guide.
func TestLinks(t *testing.T) {
	out := t.TempDir()
	if err := build(out); err != nil {
		t.Fatal(err)
	}
	site := os.DirFS(out)
	pages, anchors := map[string]string{}, map[string]map[string]bool{}
	err := fs.WalkDir(site, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || path.Ext(name) != ".html" {
			return err
		}
		b, err := fs.ReadFile(site, name)
		pages[name], anchors[name] = string(b), map[string]bool{}
		for _, m := range ids.FindAllStringSubmatch(string(b), -1) {
			if anchors[name][m[1]] {
				t.Errorf("%s: the id %q appears twice", name, m[1])
			}
			anchors[name][m[1]] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range pages {
		if strings.Contains(body, "{{") {
			t.Errorf("%s: a placeholder is left", name)
		}
		for _, m := range links.FindAllStringSubmatch(body, -1) {
			if strings.Contains(m[1], ":") {
				continue
			}
			target, anchor, _ := strings.Cut(m[1], "#")
			file := name
			if strings.HasPrefix(target, "/") {
				file = strings.TrimPrefix(target, "/")
			} else if target != "" {
				file = path.Join(path.Dir(name), target)
			}
			if i, err := fs.Stat(site, path.Clean("./"+file)); err == nil && i.IsDir() {
				file = path.Join(file, "index.html")
			}
			if _, err := fs.Stat(site, file); err != nil {
				t.Errorf("%s: %s leads nowhere", name, m[1])
			} else if anchor != "" && !anchors[file][anchor] {
				t.Errorf("%s: %s has no such anchor", name, m[1])
			}
		}
	}
	for _, a := range areas {
		for _, m := range a.Modules {
			if !anchors["guide/index.html"][m.ID] {
				t.Errorf("the guide has no section for %s", m.ID)
			}
		}
	}
}
