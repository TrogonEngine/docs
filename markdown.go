package main

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode"

	chroma "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	ghtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

// Entry is a heading, for the contents of a page.
type Entry struct {
	ID, Title string
	Explicit  bool
	Children  []Entry
}

// rendered is a Markdown document as HTML, without its first heading.
type rendered struct {
	Title, Lead, HTML string
	Contents          []Entry
	Headings          []Entry
}

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM, highlighting.NewHighlighting(
		highlighting.WithFormatOptions(chroma.WithClasses(true)))),
	goldmark.WithParserOptions(parser.WithAttribute()),
	goldmark.WithRendererOptions(ghtml.WithUnsafe()),
)

var (
	tag    = regexp.MustCompile(`<(?:a|img|source)\b[^>]*>`)
	attr   = regexp.MustCompile(`\b(href|src|srcset)="([^"]*)"`)
	badge  = regexp.MustCompile(`(?:<a [^>]*>\s*)?<img [^>]*(?:shields\.io|codecov\.io|/badge|badge\.svg)[^>]*>(?:\s*</a>)?`)
	empty  = regexp.MustCompile(`<p[^>]*>(?:\s|<br ?/?>)*</p>\n?`)
	alert  = regexp.MustCompile(`<blockquote>\s*<p>\[!(\w+)\]\s*(?:<br ?/?>)?`)
	script = regexp.MustCompile(`(?is)<(script|iframe|style)\b.*?(?:</(?:script|iframe|style)>|$)`)
)

// render turns Markdown into HTML. Headings get the anchors that GitHub gives
// them, and link maps the address of every link and picture.
func render(src []byte, link func(string) string) (rendered, error) {
	return renderWith(markdown, src, link)
}

func renderWith(md goldmark.Markdown, src []byte, link func(string) string) (rendered, error) {
	var r rendered
	doc := md.Parser().Parse(text.NewReader(src))
	used := map[string]int{}
	var drop []ast.Node
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch n := n.(type) {
		case *ast.Paragraph:
			words := plain(n, src)
			// The links below a README's title repeat the navigation.
			if strings.Contains(words, "All modules") && strings.Contains(words, "·") {
				drop = append(drop, n)
			} else if r.Lead == "" {
				r.Lead = words
			}
		case *ast.Heading:
			title := plain(n, src)
			id, ok := n.AttributeString("id")
			e := Entry{Title: title, Explicit: ok}
			if ok {
				e.ID = string(id.([]byte))
			} else {
				e.ID = slug(title)
				if c := used[e.ID]; c > 0 {
					used[e.ID]++
					e.ID = fmt.Sprintf("%s-%d", e.ID, c)
				} else {
					used[e.ID] = 1
				}
				n.SetAttributeString("id", []byte(e.ID))
			}
			if md == markdown && n.Level == 1 && r.Title == "" {
				r.Title = title
				drop = append(drop, n)
				continue
			}
			r.Headings = append(r.Headings, e)
			if n.Level <= 2 || len(r.Contents) == 0 {
				r.Contents = append(r.Contents, e)
			} else if n.Level == 3 || ok {
				s := &r.Contents[len(r.Contents)-1]
				s.Children = append(s.Children, e)
			}
		}
	}
	for _, n := range drop {
		doc.RemoveChild(doc, n)
	}
	var b bytes.Buffer
	if err := md.Renderer().Render(&b, src, doc); err != nil {
		return r, err
	}
	s := script.ReplaceAllString(b.String(), "")
	s = badge.ReplaceAllString(s, "")
	if link != nil {
		s = rewriteLinks(s, link)
	}
	s = empty.ReplaceAllString(s, "")
	s = alert.ReplaceAllStringFunc(s, func(a string) string {
		kind := alert.FindStringSubmatch(a)[1]
		return `<blockquote><p><strong>` + kind[:1] + strings.ToLower(kind[1:]) + `.</strong> `
	})
	// Wide tables scroll by themselves instead of widening the page.
	s = strings.ReplaceAll(s, "<table>", `<div class="scroll" tabindex="0"><table>`)
	s = strings.ReplaceAll(s, "</table>", "</table></div>")
	r.HTML = s
	return r, nil
}

func rewriteLinks(s string, link func(string) string) string {
	return tag.ReplaceAllStringFunc(s, func(t string) string {
		return attr.ReplaceAllStringFunc(t, func(a string) string {
			m := attr.FindStringSubmatch(a)
			return m[1] + `="` + html.EscapeString(link(html.UnescapeString(m[2]))) + `"`
		})
	})
}

// plain is the text of a node without its markup.
func plain(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(n ast.Node, in bool) (ast.WalkStatus, error) {
		if !in {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Text:
			b.Write(n.Segment.Value(src))
			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(n.Value)
		case *ast.AutoLink:
			b.Write(n.Label(src))
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(html.UnescapeString(b.String()))
}

// slug is the anchor that GitHub makes from a heading.
func slug(title string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r):
			return unicode.ToLower(r)
		}
		return -1
	}, title)
}
