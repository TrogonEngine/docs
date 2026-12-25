package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSplitLog(t *testing.T) {
	raw := "# Changelog\r\n\r\n## [Unreleased]\r\n\r\nDraft.\r\n\r\n" +
		"## [1.0.0] - 2026-11-16\n\nFirst.\n\n```md\n## v3.0.0\n```\n\n" +
		"## v1.0.0\n\nSecond.\n\n## Migration guide\n\nLater.\n\n## v0.4.0-rc.1\n\nPreview."
	notes := splitLog([]byte(raw))
	if len(notes) != 2 || notes["v0.4.0-rc.1"] == nil {
		t.Fatalf("versions %v", notes)
	}
	n := notes["v1.0.0"]
	if n == nil || n.Date != "2026-11-16" || n.Body != "First.\n\n```md\n## v3.0.0\n```\n\nSecond." {
		t.Errorf("unexpected entry %+v", n)
	}
}

func TestHistory(t *testing.T) {
	root := fstest.MapFS{
		"CHANGELOG.md":                  {Data: []byte("## v1.0.0-alpha.2\n\nEarly.\n\n## v1.0.0-alpha.10\n\nSummary.")},
		"changelogs/v1.0.0-alpha.10.md": {Data: []byte("Full details.")},
	}
	releases := []release{
		{Tag: "v1.0.0", Body: "Release only.", URL: "https://example.org/release"},
		{Tag: "v1.0.0-alpha.10", Body: "Duplicate.", Published: "2026-11-20T11:30:00Z", URL: "https://example.org/preview"},
		{Tag: "../v3.0.0"}, {Tag: "v1.2.3/../../v2.0.0"}, {Tag: "dev"}, {Tag: "v1.2"},
	}
	notes, err := history(root, source{Releases: releases})
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 3 || notes[0].Body != "Release only." || notes[1].Body != "Full details." || notes[1].Date != "2026-11-20" || notes[1].Release != releases[1].URL || notes[2].Body != "Early." {
		t.Fatalf("bad source priority or order: %v", notes)
	}
}

func TestChangelogs(t *testing.T) {
	dir := fixture(t, map[string]string{
		"core/README.md":            "# Core\n\n[Changes](CHANGELOG.md) [File](changelogs/v1.0.0.md)\n",
		"core/CHANGELOG.md":         "## v0.9.0\n\nOld notes.",
		"core/changelogs/v1.0.0.md": "[See Core](../README.md)",
	})
	sources := map[string]source{"physics": {Releases: []release{{Tag: "v1.2.3", URL: "https://example.org/notes", Body: "# Release notes\n\nFixed.\n\n<img src=x onerror=alert(1)>"}}}}
	out := t.TempDir()
	if _, err := build(out, dir, "/preview/", sources); err != nil {
		t.Fatal(err)
	}
	for name, part := range map[string]string{
		"changelogs/index.html":                "/preview/changelogs/core/",
		"changelogs/core/index.html":           "/preview/changelogs/core/v0.9.0/",
		"changelogs/core/v1.0.0/index.html":    `href="/preview/core/"`,
		"changelogs/core/v0.9.0.md":            "Old notes.",
		"changelogs/physics/v1.2.3/index.html": "Fixed.",
		"core/index.html":                      "/preview/changelogs/core/v1.0.0/",
		"search.json":                          "changelogs/core/v1.0.0/",
	} {
		if !strings.Contains(read(t, out, name), part) {
			t.Errorf("%s lacks %s", name, part)
		}
	}
	if strings.Contains(read(t, out, "changelogs/physics/v1.2.3/index.html"), "onerror=") {
		t.Error("release enabled raw HTML")
	}
	if err := write(filepath.Join(dir, "trogon", "core", "changelogs", "v1.1.0.md"), []byte("Next.")); err != nil {
		t.Fatal(err)
	}
	if _, err := build(out, dir, "/preview/", sources); err != nil {
		t.Fatal(err)
	}
	read(t, out, "changelogs/core/v0.9.0.md")
	read(t, out, "changelogs/core/v1.0.0.md")
	read(t, out, "changelogs/core/v1.1.0.md")
	bad, err := check(os.DirFS(out), nil, "/preview/")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range bad {
		if strings.HasPrefix(p.Page, "changelogs/") {
			t.Error(p)
		}
	}
}

func TestSyncRefusesNonRepository(t *testing.T) {
	dir := t.TempDir()
	if err := write(filepath.Join(dir, "README.md"), []byte("user file")); err != nil {
		t.Fatal(err)
	}
	if err := fetchOne(dir, "canvas", ""); err == nil {
		t.Fatal("initialized an existing directory")
	}
	if read(t, dir, "README.md") != "user file" {
		t.Fatal("changed existing content")
	}
}
