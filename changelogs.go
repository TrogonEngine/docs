package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"golang.org/x/mod/semver"
)

type changelog struct {
	Module Module
	Notes  []*note
}

type note struct {
	Version  string `json:"version"`
	Date     string `json:"date,omitempty"`
	File     string `json:"file,omitempty"`
	Revision string `json:"revision,omitempty"`
	From     string `json:"from,omitempty"` // trogon, for a file read from its folder there
	Body     string `json:"body"`
	Release  string `json:"-"`
	Tag      string `json:"-"`
	Archived bool   `json:"-"`
}

var fullVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+`)
var datePattern = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}`)

// Use full semantic versions as filenames. A tag is otherwise arbitrary text.
func version(s string) string {
	v := "v" + strings.TrimPrefix(s, "v")
	if len(v) > 200 || !fullVersion.MatchString(v) || !semver.IsValid(v) {
		return ""
	}
	return v
}

// Split at actual level-two headings, including unversioned sections as
// boundaries. A fenced example can itself contain lines starting with ##.
func splitLog(src []byte) map[string]*note {
	notes := map[string]*note{}
	doc := markdown.Parser().Parse(text.NewReader(src))
	var current *note
	start := 0
	flush := func(end int) {
		if current != nil {
			current.Body = strings.TrimSpace(current.Body + "\n\n" + strings.TrimSpace(string(src[start:end])))
		}
	}
	afterLine := func(pos int) int {
		if i := bytes.IndexByte(src[pos:], '\n'); i >= 0 {
			return pos + i + 1
		}
		return len(src)
	}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok || h.Level > 2 {
			continue
		}
		flush(h.Pos())
		current = nil
		if h.Level != 2 || h.Lines().Len() == 0 {
			continue
		}
		title := plain(h, src)
		fields := strings.Fields(title)
		if len(fields) == 0 {
			continue
		}
		tag := fields[0]
		if strings.HasPrefix(tag, "[") && strings.HasSuffix(tag, "]") {
			tag = tag[1 : len(tag)-1]
		}
		v := version(tag)
		if v == "" {
			continue
		}
		if notes[v] == nil {
			notes[v] = &note{Version: v, File: "CHANGELOG.md"}
		}
		current = notes[v]
		if current.Date == "" {
			// The version itself can contain a date in its prerelease suffix.
			date := datePattern.FindString(title[len(fields[0]):])
			if _, err := time.Parse(time.DateOnly, date); err == nil {
				current.Date = date
			}
		}
		// Goldmark's lines contain the heading text, excluding closing
		// hashes, attributes and the underline of a Setext heading.
		start = afterLine(h.Lines().At(h.Lines().Len() - 1).Start)
		if src[h.Pos()] != '#' {
			start = afterLine(start)
		}
	}
	flush(len(src))
	return notes
}

// Prefer a version file over an aggregate entry. GitHub releases can fill
// gaps, including older versions removed from the repository's changelog.
func history(root fs.FS, src source) ([]*note, error) {
	b, err := fs.ReadFile(root, "CHANGELOG.md")
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	notes := splitLog(b)
	files, err := fs.Glob(root, "changelogs/*.md")
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		v := version(strings.TrimSuffix(strings.TrimPrefix(name, "changelogs/"), ".md"))
		if v == "" {
			continue
		}
		b, err := fs.ReadFile(root, name)
		if err != nil {
			return nil, err
		}
		if notes[v] == nil {
			notes[v] = &note{Version: v}
		}
		if body := strings.TrimSpace(string(b)); body != "" || notes[v].Body == "" {
			notes[v].File, notes[v].Body = name, body
		}
	}
	for _, r := range src.Releases {
		v := version(r.Tag)
		if v == "" {
			continue
		}
		if notes[v] == nil {
			notes[v] = &note{Version: v}
		}
		n := notes[v]
		if n.Release != "" {
			continue
		}
		n.Release = r.URL
		if n.Date == "" {
			n.Date = datePattern.FindString(r.Published)
		}
		if body := strings.TrimSpace(r.Body); n.Body == "" && body != "" {
			// GitHub notes are relative to the tagged repository root, even
			// when an empty file exists under changelogs/. Use the release's
			// exact tag since v1.2.3 and 1.2.3 may point to different commits.
			n.File, n.Body = "", body
			if sha := src.Tags[r.Tag]; validHead(sha) {
				n.Revision = sha
			}
		}
	}
	// A tag can exist without a GitHub release or changelog heading. Keep
	// that version discoverable, and link to the exact tagged source.
	for tag, sha := range src.Tags {
		v := version(tag)
		if v == "" || !validHead(sha) {
			continue
		}
		if notes[v] == nil {
			notes[v] = &note{Version: v}
		}
		n := notes[v]
		if n.Tag == "" || tag == v {
			n.Tag = tag
		}
	}
	for _, n := range notes {
		if n.File != "" {
			n.Revision, n.From = src.Head, src.from
		}
	}
	// A trimmed changelog or deleted release must not turn an existing
	// version page into a 404. A current correction always wins.
	for _, old := range src.previous {
		n := notes[old.Version]
		if n != nil && n.Body != "" {
			continue
		}
		if n != nil {
			old.Tag, old.Release = n.Tag, n.Release
		}
		old.Archived = true
		notes[old.Version] = &old
	}
	result := slices.Collect(maps.Values(notes))
	slices.SortFunc(result, func(a, b *note) int {
		if c := semver.Compare(b.Version, a.Version); c != 0 {
			return c
		}
		return strings.Compare(a.Version, b.Version)
	})
	return result, nil
}

// Source is the address of the note's file at the commit it was read from.
func (n *note) Source(id string) string {
	repo, file, revision := id, n.File, n.Revision
	if n.From != "" {
		repo, file = n.From, folder(id)+"/"+file
	}
	if revision == "" {
		revision = "main"
	}
	return github + repo + "/blob/" + revision + "/" + file
}

// A fork can have hundreds of inherited notes newer in version order
// than its own module tag. Prefer an actual published or tagged version.
func (c *changelog) Featured() *note {
	for _, n := range c.Notes {
		if n.Release != "" || n.Tag != "" {
			return n
		}
	}
	return c.Notes[0]
}

// Release text can come from outside the checkout. Keep raw HTML disabled.
var releaseMarkdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

func (l *library) archives(out string) ([]page, []found, error) {
	records := map[string][]*note{}
	var logs []*changelog
	var pages []page
	var index []found
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			log := l.logs[m.ID]
			if log == nil {
				continue
			}
			logs = append(logs, log)
			records[m.ID] = log.Notes
			dir := "changelogs/" + m.ID + "/"
			p := page{Path: dir, Template: "changelogs.html", Key: a.Key, Module: m, Log: log, Title: m.Name + " changelog", About: "Release notes for every recorded version of " + m.Name + "."}
			pages = append(pages, p)
			index = append(index, found{p.Title, "", dir, nil})
			for _, n := range log.Notes {
				file := n.File
				if file == "" {
					file = "CHANGELOG.md"
				}
				d := &Doc{Repo: m.ID, File: file}
				content := n.Body
				if content == "" && n.Tag != "" {
					content = "No release notes were provided for [this tag](" + github + m.ID + "/tree/" + n.Tag + ")."
				}
				revision := n.Revision
				if revision == "" {
					revision = "main"
				}
				source, from := m.ID, file
				if n.From != "" {
					source, from = n.From, folder(m.ID)+"/"+file
				}
				download := downloadBody(source, from, revision, content)
				// Archived notes and GitHub releases can reference files
				// no longer present on main.
				if n.Archived || n.File == "" && n.Revision != "" {
					content = download
				}
				body, err := renderWith(releaseMarkdown, []byte(content), func(to string) string { return l.link(d, to) })
				if err != nil {
					return nil, nil, err
				}
				p.Title = n.Version
				p.Note = n
				p.Path = dir + n.Version + "/"
				p.About = m.Name + " " + n.Version + " release notes."
				p.Body = template.HTML(body.HTML)
				pages = append(pages, p)
				index = append(index, found{n.Version, m.Name + " changelog", p.Path, nil})
				heading := "# " + m.Name + " " + n.Version
				if n.Date != "" {
					heading += " - " + n.Date
				}
				if err := write(filepath.Join(out, dir, n.Version+".md"), []byte(heading+"\n\n"+download+"\n")); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	pages = append(pages, page{Path: "changelogs/", Template: "changelogs.html", Key: "project", Title: "Changelogs", About: "Browse release notes by repository and version.", Logs: logs})
	index = append(index, found{"Changelogs", "", "changelogs/", nil})
	// Save the original Markdown. Later builds can render it again under
	// a different site prefix, even if the upstream changelog is trimmed.
	data, err := json.Marshal(records)
	if err != nil {
		return nil, nil, err
	}
	return pages, index, write(filepath.Join(out, "changelogs", "history.json"), data)
}
