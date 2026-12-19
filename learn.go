package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"strings"
)

// Each collection drives its own index, navigation, and reading order. Derive
// labels and descriptions from the same Markdown as the article and search.
type collection struct {
	Path, Title, About string
	Groups             []Section
}

type bookmark struct {
	ID, URL, Title string
}

type lessonGroup struct {
	name  string
	slugs []string
}

var catalogs = []struct {
	path, title, about string
	groups             []lessonGroup
}{
	{"tutorials/", "Tutorials", "Follow a working example from setup to a result you can check.", []lessonGroup{
		{"In Studio", []string{"studio"}},
		{"In Waterworks", []string{"waterworks", "replay"}},
		{"Without a display", []string{"first-program", "headless"}},
		{"In Canopy Flight", []string{"canopy-flight"}},
	}},
	{"guides/", "Guides", "Choose a task in Studio, work with Go modules or prepare a game for release.", []lessonGroup{
		{"Studio and UI", []string{"studio", "responsive-ui", "studio-settings", "agents"}},
		{"Engine and Go", []string{"architecture", "modules", "plugins", "assets", "performance"}},
		{"Releases and contributions", []string{"platforms", "packaging", "versions", "contributing"}},
	}},
}

func learningPages(lib *library) ([]page, []found, error) {
	var pages []page
	var index []found
	var moved []bookmark
	guideIDs := map[string]bool{}
	crate, err := os.ReadFile("content/crate.go.txt")
	if err != nil {
		return nil, nil, err
	}
	stack, err := os.ReadFile("templates/stack.html")
	if err != nil {
		return nil, nil, err
	}
	load := func(slug string) (*Doc, error) {
		d := &Doc{Repo: "docs", File: "content/" + slug + ".md", URL: slug + "/"}
		src, err := os.ReadFile(d.File)
		if err != nil {
			return nil, err
		}
		src = bytes.Replace(src, []byte("{{crate}}"), bytes.TrimSpace(crate), 1)
		d.rendered, err = render(src, func(to string) string { return lib.link(nil, to) })
		if err != nil {
			return nil, err
		}
		d.HTML = strings.Replace(d.HTML, "<p>{{stack}}</p>", string(stack), 1)
		if d.Title == "" || d.Lead == "" {
			return nil, fmt.Errorf("%s needs a title and introduction", d.File)
		}
		d.Nav = d.Title
		return d, nil
	}
	add := func(d *Doc, c *collection) {
		p := page{Path: d.URL, Title: d.Title, About: short(d.Lead, 160), Template: "page.html", Key: "project",
			Lesson: d, Collection: c, Contents: d.Contents, Body: template.HTML(d.HTML)}
		label := ""
		if c != nil {
			label = c.Title
		}
		pages = append(pages, p)
		index = append(index, found{d.Title, label, d.URL, d.Headings})
	}
	for _, slug := range []string{"guide", "faq"} {
		d, err := load(slug)
		if err != nil {
			return nil, nil, err
		}
		if slug == "guide" {
			for _, h := range d.Headings {
				guideIDs[h.ID] = true
			}
		}
		add(d, nil)
	}
	for _, catalog := range catalogs {
		c := &collection{Path: catalog.path, Title: catalog.title, About: catalog.about}
		var headings []Entry
		var previous *Doc
		for _, group := range catalog.groups {
			section := Section{Name: group.name}
			headings = append(headings, Entry{ID: slug(group.name), Title: group.name})
			for _, name := range group.slugs {
				d, err := load(c.Path + name)
				if err != nil {
					return nil, nil, err
				}
				if previous != nil {
					pages[len(pages)-1].Next = d
				}
				add(d, c)
				pages[len(pages)-1].Previous = previous
				previous = d
				section.Docs = append(section.Docs, d)
				// Keep explicit section IDs from the original one-page guide.
				for _, h := range d.Headings {
					if h.Explicit {
						if guideIDs[h.ID] {
							return nil, nil, fmt.Errorf("%s duplicates guide bookmark #%s", d.File, h.ID)
						}
						guideIDs[h.ID] = true
						moved = append(moved, bookmark{h.ID, d.URL + "#" + h.ID, h.Title})
					}
				}
			}
			c.Groups = append(c.Groups, section)
		}
		pages = append(pages, page{Path: c.Path, Title: c.Title, About: c.About, Key: "project", Template: "collection.html", Collection: c})
		index = append(index, found{c.Title, "", c.Path, headings})
	}
	for i := range pages {
		if pages[i].Path == "guide/" {
			pages[i].Moved = moved
		}
	}
	return pages, index, nil
}
