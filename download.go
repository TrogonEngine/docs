package main

import (
	"net/url"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Goldmark removes backslash escapes from URLs. A literal ')' would then
// terminate an inline destination early when the download is read again.
var markdownParens = strings.NewReplacer("(", "%28", ")", "%29")

// downloadBody makes inline links usable after the Markdown file leaves the
// repository. Keep the original Markdown, including link labels and titles.
func downloadBody(repo, file, revision, body string) string {
	src := []byte(body)
	doc := releaseMarkdown.Parser().Parse(text.NewReader(src))
	base := url.URL{Path: "/" + file}
	var out strings.Builder
	last := 0
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		// Visit a linked image before the enclosing link's destination.
		if entering {
			return ast.WalkContinue, nil
		}
		var dest []byte
		var prefix string
		switch n := n.(type) {
		case *ast.Link:
			if n.Reference == nil {
				dest = n.Destination
				prefix = github + repo + "/blob/" + revision
			}
		case *ast.Image:
			if n.Reference == nil {
				dest = n.Destination
				prefix = "https://raw.githubusercontent.com/TrogonEngine/" + repo + "/" + revision
			}
		}
		if len(dest) == 0 {
			return ast.WalkContinue, nil
		}
		u, err := url.Parse(string(util.URLEscape(dest, true)))
		if err != nil || u.IsAbs() || u.Host != "" || u.Path == "" {
			return ast.WalkContinue, nil
		}
		// Goldmark slices inline destinations directly from src. Match the
		// slice itself so identical text in the label or a code span is safe.
		for i := max(last, n.Pos()); i < len(src); i++ {
			if &src[i] == &dest[0] {
				out.WriteString(body[last:i])
				out.WriteString(prefix)
				out.WriteString(markdownParens.Replace(base.ResolveReference(u).String()))
				last = i + len(dest)
				break
			}
		}
		return ast.WalkContinue, nil
	})
	if last == 0 {
		return body
	}
	out.WriteString(body[last:])
	return out.String()
}
