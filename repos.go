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

// Doc is one Markdown file of a module and its page on the website.
type Doc struct {
	Repo, File string // physics, docs/joints.md
	URL        string // physics/joints/
	Nav        string // its name in the navigation
	rendered
}

// Source and Folder are the addresses of the file and its module on GitHub.
func (d *Doc) Source() string { return onSource(d.Repo, "blob", "main", d.File) }
func (d *Doc) Folder() string {
	if inSDK(d.Repo) {
		return onSource(d.Repo, "tree", "main", "")
	}
	return github + d.Repo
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
	readLayout(dir)
	l := &library{dir: dir, base: base, docs: map[string]*Doc{}, byRepo: map[string][]*Doc{}, logs: map[string]*changelog{}, assets: map[string]bool{}}
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			root := os.DirFS(filepath.Join(dir, filepath.FromSlash(place(m.ID, ""))))
			src := sources[m.ID]
			if inSDK(m.ID) {
				src.from = "trogon"
			}
			notes, err := history(root, src)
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
					// The SDK workspace includes development logs and a template
					// whose relative links only work after exporting the workspace.
					if m.ID == "trogon" && (name == "workspace/original" || name == "workspace/plano-trogon" || name == "workspace/template") {
						return fs.SkipDir
					}
					// Index a subsystem under its own module only. In the grouped
					// layout audio/ contains three siblings, including the mixer.
					if grouped && m.ID == "trogon" && areaModule(name) != "" {
						return fs.SkipDir
					}
					if !grouped && (m.ID == "trogon" && inSDK(name) || m.ID == "mixer" && (name == "audio3d" || name == "drivers")) {
						return fs.SkipDir
					}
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
		src, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(placeKey(key))))
		if err != nil {
			return nil, err
		}
		if d.rendered, err = render(src, nil); err != nil {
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
	// Resolve moved README sections only after every heading is known.
	for _, d := range l.docs {
		d.HTML = rewriteLinks(d.HTML, func(to string) string { return l.link(d, to) })
	}
	return l, nil
}

// address is the page of a file: docs/joints.md of physics is physics/joints/.
func address(repo, file string) string {
	// A feature folder inside a subsystem does not change published URLs.
	first, rest, _ := strings.Cut(file, "/")
	switch repo + "/" + first {
	case "mods/gameplay", "netcode/transport", "netcode/services", "render/lighting", "render/media", "render/resources":
		file = rest
	}
	if previous := previousFiles[repo+"/"+file]; previous != "" {
		file = previous
	}
	// The demos have an address of their own in both layouts of trogon.
	if repo == "trogon" && (file == "GETTING_STARTED.md" || file == "examples/README.md") {
		return "trogon/demos/"
	}
	if repo == "trogon" {
		for _, dir := range []string{"docs/guides/", "docs/plans/"} {
			if rest, ok := strings.CutPrefix(file, dir); ok {
				file = "docs/" + rest
			}
		}
	}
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
		repo, file = owner(repo, file)
		if strings.HasPrefix(file, "../") { // another page of the repository, such as ../../issues
			return to
		}
	}
	repo, file = owner(repo, strings.TrimSuffix(file, "/"))
	file = l.currentFile(repo, file)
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
	if d == nil && anchor != "" && l.docs[repo+"/"+file] == nil && slices.Contains(guideFiles, file) {
		overview := l.docs[repo+"/README.md"]
		if overview != nil && slices.ContainsFunc(overview.Headings, func(h Entry) bool { return "#"+h.ID == anchor }) {
			return l.base + overview.URL + anchor
		}
	}
	for _, f := range []string{file, path.Join(file, "README.md")} {
		if p := l.docs[repo+"/"+f]; p != nil {
			return l.base + l.section(p, strings.TrimPrefix(anchor, "#")).URL + anchor
		}
	}
	if !onlyKnown(repo) {
		return to
	}
	info, err := os.Stat(filepath.Join(l.dir, filepath.FromSlash(place(repo, file))))
	if err == nil && !info.IsDir() && slices.Contains([]string{".png", ".jpg", ".jpeg", ".svg", ".webp", ".gif"}, path.Ext(file)) {
		l.assets[repo+"/"+file] = true
		return l.base + "files/" + repo + "/" + file
	}
	kind := "blob"
	if err == nil && info.IsDir() {
		kind = "tree"
	}
	return onSource(repo, kind, "main", file) + anchor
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

// A repository may split its README into a short overview and a guide.
// Keep the overview authoritative and leave unknown anchors for check.
func (l *library) section(d *Doc, id string) *Doc {
	if id == "" || d.File != "README.md" {
		return d
	}
	has := func(h Entry) bool { return h.ID == id }
	if slices.ContainsFunc(d.Headings, has) {
		return d
	}
	for _, file := range guideFiles {
		if g := l.docs[d.Repo+"/"+file]; g != nil && slices.ContainsFunc(g.Headings, has) {
			return g
		}
	}
	return d
}

var guideFiles = []string{"docs/getting-started.md", "GETTING_STARTED.md", "docs/GETTING_STARTED.md", "GUIDE.md", "docs/GUIDE.md"}

// Front-page shortcuts follow the files imported in this build. If a guide
// is renamed upstream, keep a working route to the repository overview.
func (l *library) topic(target string) string {
	key, anchor, _ := strings.Cut(target, "#")
	if d := l.docs[key]; d != nil {
		d = l.section(d, anchor)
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
	pinned := []string{"readme.md", "docs/getting-started.md", "getting_started.md", "docs/getting_started.md", "guide.md", "docs/guide.md", "docs/screens.md", "docs/project-settings.md", "docs/2d.md", "docs/characters.md", "docs/layout.md"}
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
