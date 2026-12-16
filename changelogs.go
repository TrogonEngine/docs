package main

import (
	"bytes"

	"html/template"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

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
	Version, Date, File, Release string
	body                         string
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
			current.body = strings.TrimSpace(current.body + "\n\n" + strings.TrimSpace(string(src[start:end])))
		}
	}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok || h.Level != 2 || h.Lines().Len() == 0 {
			continue
		}
		line := h.Lines().At(0)
		flush(bytes.LastIndexByte(src[:line.Start], '\n') + 1)
		current = nil
		title := plain(h, src)
		fields := strings.Fields(title)
		if len(fields) == 0 {
			continue
		}
		v := version(strings.Trim(fields[0], "[]"))
		if v == "" {
			continue
		}
		if notes[v] == nil {
			notes[v] = &note{Version: v, Date: datePattern.FindString(title), File: "CHANGELOG.md"}
		}
		current = notes[v]
		start = line.Stop
	}
	flush(len(src))
	return notes
}

// Prefer a version file over an aggregate entry. GitHub releases can fill
// gaps, including older versions removed from the repository's changelog.
func history(root fs.FS, releases []release) ([]*note, error) {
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
		notes[v] = &note{Version: v, File: name, body: strings.TrimSpace(string(b))}
	}
	for _, r := range releases {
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
		if n.body == "" {
			n.body = strings.TrimSpace(r.Body)
		}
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

// Release text can come from outside the checkout. Keep raw HTML disabled.
var releaseMarkdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

func (l *library) archives(out string) ([]page, []found, error) {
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
				body, err := renderWith(releaseMarkdown, []byte(n.body), func(to string) string { return l.link(d, to) })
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
				if err := write(filepath.Join(out, dir, n.Version+".md"), []byte(heading+"\n\n"+n.body+"\n")); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	pages = append(pages, page{Path: "changelogs/", Template: "changelogs.html", Key: "project", Title: "Changelogs", About: "Browse release notes by repository and version.", Logs: logs})
	index = append(index, found{"Changelogs", "", "changelogs/", nil})
	return pages, index, nil
}
