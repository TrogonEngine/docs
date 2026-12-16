package main

import (
	"testing"
	"testing/fstest"
)

func TestHistoryVersionFilePreservesMetadata(t *testing.T) {
	root := fstest.MapFS{
		"CHANGELOG.md":         {Data: []byte("## v1.2.3 - 2026-03-02\n\nShort.\n\n## v1.0.0\n\nOriginal.")},
		"changelogs/v1.2.3.md": {Data: []byte("Full notes.")},
		"changelogs/v1.0.0.md": {Data: []byte(" \n")},
	}
	releases := []release{{Tag: "1.2.3", Body: "Published later.", Published: "2026-03-04T11:30:00Z", URL: "https://example.org/release"}}
	got, err := history(root, source{Releases: releases})
	if err != nil || len(got) != 2 {
		t.Fatalf("history: %v, %v", got, err)
	}
	if n := got[0]; n.File != "changelogs/v1.2.3.md" || n.Body != "Full notes." || n.Date != "2026-03-02" || n.Release != releases[0].URL {
		t.Errorf("version file lost metadata: %+v", n)
	}
	if n := got[1]; n.File != "CHANGELOG.md" || n.Body != "Original." {
		t.Errorf("empty file replaced usable notes: %+v", n)
	}
}

func TestSplitLogHeadingBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, heading, boundary string
	}{
		{"closing hashes", "## v1.2.3 ##", "## Next"},
		{"attributes", "  ## [1.2.3](https://example.org) {#release}", "## Next"},
		{"setext", "v1.2.3\r\n------------", "Next\n---"},
		{"multi-line setext", "v1.2.3\nPreview\n------------", "## Next"},
		{"empty heading", "## v1.2.3", "##"},
		{"new top-level section", "## v1.2.3", "# Appendix"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := tc.heading + "\r\n### Fixed\n\nNotes.\n\n" + tc.boundary + "\n\nOther content."
			n := splitLog([]byte(raw))["v1.2.3"]
			if n == nil || n.Body != "### Fixed\n\nNotes." {
				t.Fatalf("wrong section: %+v", n)
			}
		})
	}
}

func TestSplitLogDatesAndMalformedHeadings(t *testing.T) {
	const raw = "## v1.0.0-2026-01-02\n\nFirst.\n\n" +
		"## [v1.0.0-2026-01-02] - 2026-01-10\n\nSecond.\n\n" +
		"## [1.2.3\n\nBroken.\n\n## 2.0.0]\n\nBroken.\n\n" +
		"## v3.0.0 - 2026-02-30\n\nUndated."
	got := splitLog([]byte(raw))
	if len(got) != 2 {
		t.Errorf("accepted unmatched brackets: %v", got)
	}
	if n := got["v1.0.0-2026-01-02"]; n == nil || n.Body != "First.\n\nSecond." || n.Date != "2026-01-10" {
		t.Errorf("repeated heading: %+v", n)
	}
	if n := got["v3.0.0"]; n == nil || n.Date != "" {
		t.Errorf("invalid calendar date: %+v", n)
	}
}
