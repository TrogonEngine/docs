package main

import (
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"
)

var (
	ids   = regexp.MustCompile(`\s(?:id|name)="([^"]+)"`)
	links = regexp.MustCompile(`<[a-z]+\s[^>]*?\b(?:href|src)="([^"]+)"`)
)

// problem is a link inside the site that leads nowhere.
type problem struct{ Page, Link, Why string }

func (p problem) String() string { return fmt.Sprintf("%s: %s %s", p.Page, p.Link, p.Why) }

// own tells whether the page is written in this repository.
func (p problem) own() bool {
	return p.Page == "index.html" || p.Page == "404.html" || p.Page == "guide/index.html"
}

// check follows every link between the pages of a built site.
func check(site fs.FS, base string) []problem {
	var bad []problem
	pages, anchors := map[string]string{}, map[string]map[string]bool{}
	_ = fs.WalkDir(site, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || path.Ext(name) != ".html" {
			return err
		}
		b, err := fs.ReadFile(site, name)
		pages[name], anchors[name] = string(b), map[string]bool{}
		for _, m := range ids.FindAllStringSubmatch(string(b), -1) {
			anchors[name][html.UnescapeString(m[1])] = true
		}
		return err
	})
	for name, body := range pages {
		for _, m := range links.FindAllStringSubmatch(body, -1) {
			to := html.UnescapeString(m[1])
			target, anchor, _ := strings.Cut(to, "#")
			anchor, _ = url.PathUnescape(anchor)
			file := name
			if rest, ok := strings.CutPrefix(target, base); ok {
				file = path.Clean("./" + rest)
				if i, err := fs.Stat(site, file); err == nil && i.IsDir() {
					file = path.Join(file, "index.html")
				}
			} else if target != "" {
				if !strings.Contains(target, ":") {
					bad = append(bad, problem{name, to, "is not an address of the site"})
				}
				continue
			}
			if _, err := fs.Stat(site, file); err != nil {
				bad = append(bad, problem{name, to, "leads nowhere"})
			} else if anchor != "" && !anchors[file][anchor] {
				bad = append(bad, problem{name, to, "has no such anchor"})
			}
		}
	}
	return bad
}
