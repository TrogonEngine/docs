// Command docs builds the Trogon website from this repository and from the
// documentation in trogon, its forks and Waterworks.
//
//	go run . -sync                      # fetch the repositories and build
//	go run . -serve localhost:8000      # build again and look at it
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func main() {
	out := flag.String("out", "public", "directory to write")
	src := flag.String("repos", ".repos", "directory with a clone of each repository")
	sync := flag.Bool("sync", false, "fetch the repositories first")
	serve := flag.String("serve", "", "also serve the site at this address")
	base := flag.String("base", "/docs/", "path of the site on its host")
	probe := flag.Bool("snapshot", false, "print main commits and GitHub releases as JSON, then exit")
	sourceFile := flag.String("sources", "", "snapshot JSON with published releases")
	previous := flag.String("previous", "", "history.json from the last successful deployment")
	flag.Parse()
	if *probe {
		data, err := snapshot()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(string(data))
		return
	}
	var sources map[string]source
	if *sourceFile != "" {
		data, err := os.ReadFile(*sourceFile)
		if err != nil {
			log.Fatal(err)
		}
		if err = json.Unmarshal(data, &sources); err != nil {
			log.Fatal(err)
		}
		for _, m := range repositories() {
			if !validHead(sources[m.ID].Head) {
				log.Fatalf("invalid or missing snapshot for %s", m.ID)
			}
		}
		addFolders(sources)
	}
	if *previous != "" {
		if sources == nil {
			sources = map[string]source{}
			for _, a := range allAreas() {
				for _, m := range a.Modules {
					sources[m.ID] = source{}
				}
			}
		}
		if err := restorePrevious(*previous, sources); err != nil {
			log.Fatal(err)
		}
	}
	if *sync {
		if err := fetch(*src, sources); err != nil {
			log.Fatal(err)
		}
	}
	pages, err := build(*out, *src, *base, sources)
	if err != nil {
		log.Fatal(err)
	}
	if err := buildDemos(*out); err != nil {
		log.Fatal(err)
	}
	// A broken link in another repository is that repository's to fix. One in
	// this repository stops the build.
	bad, err := check(os.DirFS(*out), os.DirFS(*src), *base)
	if err != nil {
		log.Fatal(err)
	}
	own := 0
	for _, p := range bad {
		fmt.Fprintln(os.Stderr, p)
		if p.own() {
			own++
		}
	}
	fmt.Println(pages, "pages")
	if own > 0 {
		log.Fatalf("%d broken links in this repository", own)
	}
	if *serve != "" {
		fmt.Println("http://" + *serve + *base)
		log.Fatal(http.ListenAndServe(*serve, http.StripPrefix(strings.TrimSuffix(*base, "/"), http.FileServer(http.Dir(*out)))))
	}
}

// addFolders gives the modules inside trogon its commit. Trogon's releases and
// tags are not theirs: versions from before the move come from the archive.
func addFolders(sources map[string]source) {
	for _, a := range areas {
		for _, m := range a.Modules {
			if inSDK(m.ID) {
				sources[m.ID] = source{Head: sources["trogon"].Head}
			}
		}
	}
}

// Section is a folder of a repository in the navigation.
type Section struct {
	Name string
	Docs []*Doc
	Open bool
}

type page struct {
	Title, About, Base, Path, Template string
	Key                                string // the area, for the colour
	Areas                              []Area
	Area                               Area
	Previous, Next                     *Doc
	Doc                                *Doc
	Module                             Module
	Sections                           []Section
	Contents                           []Entry
	Body                               template.HTML
	Logs                               []*changelog
	Log                                *changelog
	Note                               *note
	Lesson                             *Doc
	Collection                         *collection
	Moved                              []bookmark
}

func build(out, repos, base string, sources map[string]source) (int, error) {
	if err := os.RemoveAll(out); err != nil {
		return 0, err
	}
	if err := os.CopyFS(out, os.DirFS("static")); err != nil {
		return 0, err
	}
	// Keep cached scripts and styles in sync with the generated markup.
	staticURLs := make(map[string]string)
	for _, file := range []string{"site.css", "site.js", "trace.js", "trace-worker.js", "canopy.js"} {
		content, err := os.ReadFile(filepath.Join(out, file))
		if err != nil {
			return 0, err
		}
		staticURLs[file] = fmt.Sprintf("%s%s?v=%.12x", base, file, sha256.Sum256(content))
	}
	lib, err := load(repos, base, sources)
	if err != nil {
		return 0, err
	}
	archive, versions, err := lib.archives(out)
	if err != nil {
		return 0, err
	}
	learn, index, err := learningPages(lib)
	if err != nil {
		return 0, err
	}
	pages := []page{
		{Path: "", Template: "home.html", Title: "Trogon documentation",
			About: "Learn Trogon, build game screens in Studio, browse Go modules and find release notes."},
		{Path: "play/canopy-flight/", Template: "canopy.html", Title: "Play Canopy Flight", About: "Fly a trogon across the Serra do Mar in your browser with WebAssembly and WebGPU."},
		{Path: "modules/", Template: "modules.html", Title: "Modules", About: "Find Trogon modules by name, feature or area."},
		{Path: "404.html", Template: "404.html", Title: "Page not found", Key: "project", About: "This page does not exist."},
	}
	pages = append(pages, learn...)
	index = append(index, found{"Modules", "", "modules/", nil}, found{"Play Canopy Flight", "WebAssembly game", "play/canopy-flight/", nil})
	seen := map[string]string{"modules/": "the module directory", "files/": "pictures", "img/": "pictures", "fonts/": "fonts"}
	for _, p := range learn {
		if was, exists := seen[p.Path]; exists {
			return 0, fmt.Errorf("%s and %s have the same address", was, p.Title)
		}
		seen[p.Path] = p.Title
	}
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			docs := lib.byRepo[m.ID]
			if len(docs) == 0 || docs[0].File != "README.md" {
				return 0, fmt.Errorf("%s has no README.md", m.ID)
			}
			docs = readingOrder(docs)
			for i, d := range docs {
				if was, ok := seen[d.URL]; ok {
					return 0, fmt.Errorf("%s and %s/%s have the same address", was, d.Repo, d.File)
				}
				seen[d.URL] = d.Repo + "/" + d.File
				title := d.Title
				if d.File == "README.md" {
					title = m.Name
				}
				p := page{Path: d.URL, Template: "page.html", Title: title, About: short(d.Lead, 160), Key: a.Key,
					Area: a, Doc: d, Module: m, Log: lib.logs[m.ID], Sections: sections(docs, d), Contents: d.Contents, Body: template.HTML(d.HTML)}
				if i > 0 {
					p.Previous = docs[i-1]
				}
				if i+1 < len(docs) {
					p.Next = docs[i+1]
				}
				pages = append(pages, p)
				index = append(index, found{title, m.Name, d.URL, d.Headings})
			}
		}
	}
	pages = append(pages, archive...)
	index = append(index, versions...)
	for key := range lib.assets {
		to := filepath.Join(out, "files", filepath.FromSlash(key))
		b, err := os.ReadFile(filepath.Join(repos, filepath.FromSlash(placeKey(key))))
		if err != nil {
			return 0, err
		}
		if err := write(to, b); err != nil {
			return 0, err
		}
	}
	for _, p := range pages {
		p.Base, p.Areas = base, areas
		if p.Template == "modules.html" {
			p.Areas = allAreas()
		}
		t, err := template.New("").Funcs(template.FuncMap{
			"topic":         lib.topic,
			"staticURL":     func(name string) string { return staticURLs[name] },
			"canopyVersion": func() string { return fmt.Sprintf("%.12x", sha256.Sum256([]byte(canopySum))) },
			"slug":          slug,
		}).ParseFiles("templates/layout.html", "templates/"+p.Template)
		if err != nil {
			return 0, err
		}
		var b bytes.Buffer
		if err := t.ExecuteTemplate(&b, "layout", p); err != nil {
			return 0, fmt.Errorf("%s: %w", p.Path, err)
		}
		name := p.Path
		if path.Ext(name) != ".html" {
			name = path.Join(name, "index.html")
		}
		if err := write(filepath.Join(out, filepath.FromSlash(name)), b.Bytes()); err != nil {
			return 0, err
		}
	}
	if err := lib.writeRedirects(out, seen); err != nil {
		return 0, err
	}
	b, err := json.Marshal(index)
	if err != nil {
		return 0, err
	}
	return len(pages), write(filepath.Join(out, "search.json"), b)
}

// found is what the search knows of a page.
type found struct {
	Title    string  `json:"t"`
	Repo     string  `json:"r"`
	URL      string  `json:"u"`
	Headings []Entry `json:"h"`
}

// MarshalJSON writes a heading as a pair, to keep the index small.
func (e Entry) MarshalJSON() ([]byte, error) { return json.Marshal([2]string{e.Title, e.ID}) }

func sections(docs []*Doc, now *Doc) []Section {
	var s []Section
	for _, d := range docs {
		name := ""
		if dir := path.Dir(d.File); dir != "." && dir != "docs" {
			name = strings.SplitN(strings.TrimPrefix(dir, "docs/"), "/", 2)[0]
			name = strings.NewReplacer("-", " ", "_", " ").Replace(name)
			if name == "ui" {
				name = "UI resources"
			}
		}
		if len(s) == 0 || s[len(s)-1].Name != name {
			s = append(s, Section{Name: name})
		}
		last := &s[len(s)-1]
		last.Docs = append(last.Docs, d)
		last.Open = last.Open || d == now
	}
	return s
}

func short(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if i := strings.LastIndex(s[:n], " "); i > 0 {
		return s[:i] + "…"
	}
	return s[:n]
}

func write(name string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, b, 0o644)
}
