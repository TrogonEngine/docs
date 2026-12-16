// Command site writes the Trogon website to a directory of static files.
//
//	go run . [-out public] [-serve localhost:8000]
package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	ghtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

func main() {
	out := flag.String("out", "public", "directory to write")
	serve := flag.String("serve", "", "also serve the site at this address")
	flag.Parse()
	if err := build(*out); err != nil {
		log.Fatal(err)
	}
	if *serve != "" {
		fmt.Println("http://" + *serve)
		log.Fatal(http.ListenAndServe(*serve, http.FileServer(http.Dir(*out))))
	}
}

// Entry is a heading of the guide, for its table of contents.
type Entry struct {
	ID, Title string
	Children  []Entry
}

type page struct {
	Title, About, Root, Path string
	Areas                    []Area
	Contents                 []Entry
	Body                     template.HTML
}

func build(out string) error {
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.CopyFS(out, os.DirFS("static")); err != nil {
		return err
	}
	body, contents, err := guide()
	if err != nil {
		return err
	}
	pages := []struct {
		file, template string
		page
	}{
		{"index.html", "home.html", page{
			Title: "Trogon, a game engine in Go",
			About: "A game engine in Go for 3D and 2D, with an editor and replayable tests. No C compiler.",
			Root:  "./", Areas: areas,
		}},
		{"guide/index.html", "guide.html", page{
			Title: "Trogon guide", Path: "guide/",
			About: "Run Trogon, write a first program and find the module you need, on one page.",
			Root:  "../", Contents: contents, Body: body,
		}},
		{"404.html", "404.html", page{Title: "Page not found", About: "This page does not exist.", Root: "/"}},
	}
	for _, p := range pages {
		t, err := template.ParseFiles("templates/layout.html", "templates/"+p.template)
		if err != nil {
			return err
		}
		var b bytes.Buffer
		if err := t.ExecuteTemplate(&b, "layout", p.page); err != nil {
			return err
		}
		name := filepath.Join(out, p.file)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, b.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// guide renders content/guide.md. {{crate}} and {{stack}} stand for a tested
// program and a figure that Markdown cannot draw.
func guide() (template.HTML, []Entry, error) {
	src, err := fs.ReadFile(os.DirFS("content"), "guide.md")
	if err != nil {
		return "", nil, err
	}
	crate, err := os.ReadFile("content/crate.go.txt")
	if err != nil {
		return "", nil, err
	}
	stack, err := os.ReadFile("templates/stack.html")
	if err != nil {
		return "", nil, err
	}
	src = bytes.Replace(src, []byte("{{crate}}"), bytes.TrimSpace(crate), 1)
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, highlighting.NewHighlighting(
			highlighting.WithFormatOptions(html.WithClasses(true)))),
		goldmark.WithParserOptions(parser.WithAttribute()),
		goldmark.WithRendererOptions(ghtml.WithUnsafe()),
	)
	doc := md.Parser().Parse(text.NewReader(src))
	var contents []Entry
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		h, ok := n.(*ast.Heading)
		if !ok {
			continue
		}
		id, ok := h.AttributeString("id")
		title := string(h.Lines().Value(src))
		if !ok {
			return "", nil, fmt.Errorf("the heading %q has no {#id}", title)
		}
		e := Entry{ID: string(id.([]byte)), Title: strings.TrimSpace(title)}
		switch {
		case h.Level == 2:
			contents = append(contents, e)
		case len(contents) == 0:
			return "", nil, fmt.Errorf("the heading %q comes before any section", title)
		default:
			s := &contents[len(contents)-1]
			s.Children = append(s.Children, e)
		}
	}
	var b bytes.Buffer
	if err := md.Renderer().Render(&b, src, doc); err != nil {
		return "", nil, err
	}
	s := strings.Replace(b.String(), "<p>{{stack}}</p>", string(stack), 1)
	// Wide tables scroll by themselves instead of widening the page.
	s = strings.ReplaceAll(s, "<table>", `<div class="scroll"><table>`)
	s = strings.ReplaceAll(s, "</table>", "</table></div>")
	return template.HTML(s), contents, nil
}
