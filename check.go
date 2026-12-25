package main

import (
	"fmt"
	"html"
	"io/fs"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	ids   = regexp.MustCompile(`\s(?:id|name)="([^"]+)"`)
	links = regexp.MustCompile(`<[a-z]+\s[^>]*?\b(?:href|src)="([^"]+)"`)
)

// problem is a link to a page, anchor or repository file that leads nowhere.
type problem struct{ Page, Link, Why string }

func (p problem) String() string { return fmt.Sprintf("%s: %s %s", p.Page, p.Link, p.Why) }

// own tells whether the page is written in this repository.
func (p problem) own() bool {
	if strings.HasPrefix(p.Page, "changelogs/") && strings.Count(p.Page, "/") <= 2 {
		return true
	}
	return p.Page == "index.html" || p.Page == "modules/index.html" || p.Page == "404.html" || p.Page == "guide/index.html" ||
		p.Page == "faq/index.html" || strings.HasPrefix(p.Page, "guides/") || strings.HasPrefix(p.Page, "tutorials/")
}

// check follows links within the built site and, when available, its source checkouts.
func check(site, repos fs.FS, base string) ([]problem, error) {
	var bad []problem
	pages, anchors := map[string]string{}, map[string]map[string]bool{}
	err := fs.WalkDir(site, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(name) != ".html" {
			return err
		}
		b, err := fs.ReadFile(site, name)
		if err != nil {
			return err
		}
		pages[name], anchors[name] = string(b), map[string]bool{}
		for _, m := range ids.FindAllStringSubmatch(pages[name], -1) {
			anchors[name][html.UnescapeString(m[1])] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		for _, m := range links.FindAllStringSubmatch(pages[name], -1) {
			to := html.UnescapeString(m[1])
			u, err := url.Parse(to)
			if err != nil {
				bad = append(bad, problem{name, to, "is not a valid URL"})
				continue
			}
			if u.IsAbs() || u.Host != "" {
				if repos != nil && missingSource(repos, u) {
					bad = append(bad, problem{name, to, "is missing from the source checkout"})
				}
				continue
			}
			file := name
			if rest, ok := strings.CutPrefix(u.Path, base); ok {
				file = path.Clean("./" + rest)
				if i, err := fs.Stat(site, file); err == nil && i.IsDir() {
					file = path.Join(file, "index.html")
				}
			} else if u.Path != "" {
				bad = append(bad, problem{name, to, "is not an address of the site"})
				continue
			}
			if _, err := fs.Stat(site, file); err != nil {
				bad = append(bad, problem{name, to, "leads nowhere"})
			} else if u.Fragment != "" && !anchors[file][u.Fragment] {
				bad = append(bad, problem{name, to, "has no such anchor"})
			}
		}
	}
	return bad, nil
}

// link sends files without a page to GitHub. Verify those paths against the
// same main branches as the build, without requesting external URLs.
func missingSource(repos fs.FS, u *url.URL) bool {
	if u.Scheme != "https" || u.Host != "github.com" {
		return false
	}
	m := onGitHub.FindStringSubmatch("https://github.com" + u.EscapedPath())
	if m == nil || m[2] == "" || !onlyKnown(m[1]) {
		return false
	}
	file, err := url.PathUnescape(strings.TrimSuffix(m[2], "/"))
	if err != nil || !fs.ValidPath(file) {
		return true
	}
	_, err = fs.Stat(repos, place(owner(m[1], file)))
	return err != nil
}
