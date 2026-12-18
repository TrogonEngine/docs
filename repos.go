package main

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const github = "https://github.com/TrogonEngine/"

// Doc is one Markdown file of a repository and its page on the website.
type Doc struct {
	Repo, File string // physics, docs/joints.md
	URL        string // physics/joints/
	Nav        string // its name in the navigation
	rendered
}

// skipped are files for GitHub or for coding agents, not for readers.
var skipped = []string{"AGENTS.md", "CLAUDE.md", "CHANGELOG.md", "CODE_OF_CONDUCT.md", "SPONSORS.md", "PULL_REQUEST_TEMPLATE.md"}

// library holds the documents of all repositories.
type library struct {
	dir, base string
	docs      map[string]*Doc // by repo/file
	byRepo    map[string][]*Doc
	logs      map[string]*changelog
	assets    map[string]bool // pictures to publish, as repo/file
}

// load finds and renders every document below dir.
func load(dir, base string, sources map[string]source) (*library, error) {
	l := &library{dir: dir, base: base, docs: map[string]*Doc{}, byRepo: map[string][]*Doc{}, logs: map[string]*changelog{}, assets: map[string]bool{}}
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			root := os.DirFS(filepath.Join(dir, m.ID))
			notes, err := history(root, sources[m.ID])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", m.ID, err)
			}
			if len(notes) > 0 {
				l.logs[m.ID] = &changelog{m, notes}
			}
			err = fs.WalkDir(root, ".", func(name string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					if name != "." && strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || d.Name() == "node_modules" {
						return fs.SkipDir
					}
					return nil
				}
				if path.Dir(name) == "changelogs" && version(strings.TrimSuffix(d.Name(), ".md")) != "" {
					return nil
				}
				if path.Ext(name) != ".md" || slices.Contains(skipped, d.Name()) {
					return nil
				}
				doc := &Doc{Repo: m.ID, File: name, URL: address(m.ID, name)}
				l.docs[m.ID+"/"+name] = doc
				l.byRepo[m.ID] = append(l.byRepo[m.ID], doc)
				return nil
			})
			if err != nil {
				return nil, err
			}
			slices.SortFunc(l.byRepo[m.ID], func(a, b *Doc) int { return strings.Compare(order(a.File), order(b.File)) })
		}
	}
	for key, d := range l.docs {
		src, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(key)))
		if err != nil {
			return nil, err
		}
		if d.rendered, err = render(src, func(to string) string { return l.link(d, to) }); err != nil {
			return nil, err
		}
		if d.Title == "" {
			d.Title = strings.TrimSuffix(path.Base(d.File), ".md")
		}
		d.Nav = d.Title
		switch {
		case d.File == "README.md":
			d.Nav = "Overview"
		case d.URL == "editor/screens/":
			d.Nav, d.Title = "UI Design", "Design a game screen"
		case d.URL == "editor/characters/":
			d.Nav = "Characters"
		case d.URL == "ui/screens/":
			d.Nav, d.Title = "Screen file reference", "Screen file reference"
		}
	}
	return l, nil
}

// address is the page of a file: docs/joints.md of physics is physics/joints/.
func address(repo, file string) string {
	p := strings.TrimSuffix(file, ".md")
	p = strings.TrimSuffix(strings.TrimSuffix(p, "README"), "/")
	p = strings.TrimPrefix(p, "docs/")
	return strings.ToLower(path.Join(repo, strings.ReplaceAll(p, "_", "-"))) + "/"
}

// order puts the README first, then the top, then docs, then other folders.
func order(file string) string {
	switch dir := path.Dir(file); {
	case file == "README.md":
		return "0"
	case dir == "docs":
		return "1" + file
	case dir == ".":
		return "2" + file
	default:
		return "3" + file
	}
}

var onGitHub = regexp.MustCompile(`^https://github\.com/TrogonEngine/([\w.-]+?)(?:\.git)?/?(?:(?:blob|tree)/main/([^#?]*))?(#.*)?$`)

// link maps an address in a document to a page, a published picture or GitHub.
func (l *library) link(d *Doc, to string) string {
	if strings.HasPrefix(to, "#") || to == "" {
		return to
	}
	if rest, ok := strings.CutPrefix(to, "https://trogonengine.github.io/docs/"); ok {
		return l.base + rest
	}
	repo, file, anchor := "", "", ""
	if m := onGitHub.FindStringSubmatch(to); m != nil {
		repo, file, anchor = m[1], m[2], m[3]
		if file == "" && !strings.Contains(to, "/main") {
			file = "README.md"
		}
	} else if u, err := url.Parse(to); err != nil || u.Scheme != "" || u.Host != "" || d == nil {
		return to
	} else {
		repo, file = d.Repo, path.Join(path.Dir(d.File), u.Path)
		if strings.HasPrefix(u.Path, "/") {
			file = strings.TrimPrefix(u.Path, "/")
		}
		if u.Fragment != "" {
			anchor = "#" + u.Fragment
		}
		if strings.HasPrefix(file, "../") { // another page of the repository, such as ../../issues
			return to
		}
	}
	file = strings.TrimSuffix(file, "/")
	if log := l.logs[repo]; log != nil {
		if file == "CHANGELOG.md" && anchor == "" {
			return l.base + "changelogs/" + repo + "/"
		}
		if path.Dir(file) == "changelogs" {
			for _, n := range log.Notes {
				if n.File == file {
					return l.base + "changelogs/" + repo + "/" + n.Version + "/" + anchor
				}
			}
		}
	}
	// The site builds from independent repository snapshots. A tutorial can
	// refer to a section that still lives in the module README while the
	// linked guide is awaiting publication. Preserve the section only when
	// it exists in that snapshot. Leave missing anchors for check to report.
	if d == nil && anchor != "" && l.docs[repo+"/"+file] == nil {
		switch file {
		case "docs/getting-started.md", "GETTING_STARTED.md", "GUIDE.md":
			if overview := l.docs[repo+"/README.md"]; overview != nil {
				for _, section := range overview.Headings {
					if "#"+section.ID == anchor {
						return l.base + overview.URL + anchor
					}
				}
			}
		}
	}
	for _, f := range []string{file, path.Join(file, "README.md")} {
		if p := l.docs[repo+"/"+f]; p != nil {
			return l.base + p.URL + anchor
		}
	}
	if !onlyKnown(repo) {
		return to
	}
	info, err := os.Stat(filepath.Join(l.dir, repo, filepath.FromSlash(file)))
	if err == nil && !info.IsDir() && slices.Contains([]string{".png", ".jpg", ".jpeg", ".svg", ".webp", ".gif"}, path.Ext(file)) {
		l.assets[repo+"/"+file] = true
		return l.base + "files/" + repo + "/" + file
	}
	kind := "blob"
	if err == nil && info.IsDir() {
		kind = "tree"
	}
	return github + repo + "/" + kind + "/main/" + file + anchor
}

func onlyKnown(repo string) bool {
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			if m.ID == repo {
				return true
			}
		}
	}
	return false
}

// Front-page shortcuts follow the files imported in this build. If a guide
// is renamed upstream, keep a working route to the repository overview.
func (l *library) topic(target string) string {
	key, anchor, _ := strings.Cut(target, "#")
	if d := l.docs[key]; d != nil {
		for _, h := range d.Headings {
			if anchor != "" && h.ID == anchor {
				return l.base + d.URL + "#" + anchor
			}
		}
		return l.base + d.URL
	}
	repo, _, _ := strings.Cut(key, "/")
	return l.base + repo + "/"
}

// Keep overviews and tutorials before reference and contributor material.
// Unlisted files still appear automatically in the imported folder order.
func readingOrder(docs []*Doc) []*Doc {
	pinned := []string{"readme.md", "docs/getting-started.md", "docs/screens.md", "docs/project-settings.md", "docs/2d.md", "docs/characters.md", "docs/layout.md"}
	rank := func(d *Doc) int {
		if i := slices.Index(pinned, strings.ToLower(d.File)); i >= 0 {
			return i
		}
		return len(pinned)
	}
	list := slices.Clone(docs)
	slices.SortStableFunc(list, func(a, b *Doc) int { return rank(a) - rank(b) })
	return list
}
