package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrimmedHistorySurvivesCleanBuilds(t *testing.T) {
	dir := fixture(t, map[string]string{
		"core/CHANGELOG.md":         "## v1.0.0 - 2026-03-02\n\nThe old [guide](README.md).\n\n## v0.9.0\n\nWithdrew this.",
		"core/changelogs/v1.1.0.md": "Original.",
	})
	out := t.TempDir()
	before := map[string]source{
		"core":    {Head: snapshotSHA},
		"physics": {Releases: []release{{Tag: "v1.2.3", Body: "Published only on GitHub."}}},
	}
	if _, err := build(out, dir, "/old/", before); err != nil {
		t.Fatal(err)
	}
	previous := read(t, out, "changelogs/history.json")
	if err := write(filepath.Join(dir, "trogon/core/CHANGELOG.md"), []byte("## v2.0.0\n\nNew.")); err != nil {
		t.Fatal(err)
	}
	if err := write(filepath.Join(dir, "trogon/core/changelogs/v1.1.0.md"), []byte("Corrected.")); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		current := map[string]source{"core": {Head: strings.Repeat("f", 40), Tags: map[string]string{"v1.0.0": snapshotSHA}}, "physics": {}}
		if err := readPrevious([]byte(previous), []byte("core/v0.9.0\n"), current); err != nil {
			t.Fatal(err)
		}
		out = t.TempDir()
		if _, err := build(out, dir, "/new/", current); err != nil {
			t.Fatal(err)
		}
		previous = read(t, out, "changelogs/history.json")
		for file, want := range map[string]string{
			"changelogs/core/v1.0.0.md":            github + "trogon/blob/" + snapshotSHA + "/core/README.md",
			"changelogs/core/v1.0.0/index.html":    "Archived notes",
			"changelogs/core/v1.1.0.md":            "Corrected.",
			"changelogs/physics/v1.2.3/index.html": "Published only on GitHub.",
			"changelogs/core/v2.0.0/index.html":    `href="` + github + "trogon/blob/" + strings.Repeat("f", 40) + `/core/CHANGELOG.md"`,
			"search.json":                          "changelogs/physics/v1.2.3/",
		} {
			if !strings.Contains(read(t, out, file), want) {
				t.Errorf("build %d: %s missing %s", i, file, want)
			}
		}
		if _, err := os.Stat(filepath.Join(out, "changelogs/core/v0.9.0.md")); !os.IsNotExist(err) {
			t.Error("withdrawn entry still published")
		}
		if strings.Contains(previous, "Withdrew this.") || strings.Contains(previous, "Original.") {
			t.Error("stale data in the next archive")
		}
	}
}

func TestInvalidPreviousArchive(t *testing.T) {
	for _, bad := range []string{`<html>`, `null`, `{}`, `{"core":[]}`, `{"core":[{"version":"../../v2.0.0"}]}`, `{"core":[{"version":"v1.0.0","file":"../README.md"}]}`, `{"core":[{"version":"v1.0.0","revision":"../main"}]}`, `{"core":[{"version":"v1.0.0","date":"yesterday"}]}`, `{"core":[{"version":"v1.0.0","from":"other"}]}`, `{"core":[{"version":"v1.0.0"},{"version":"v1.0.0"}]}`} {
		if err := readPrevious([]byte(bad), nil, map[string]source{"core": {}}); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestGitHubNotesKeepTaggedLinks(t *testing.T) {
	// The tagged guide and picture disappeared from main. A version file
	// without text should not become the base directory of GitHub's notes.
	dir := fixture(t, map[string]string{"core/changelogs/v1.2.3.md": ""})
	const body = "[Old guide](docs/guide.md#start) ![Diagram](img/map.png)"
	current := map[string]source{"core": {
		Head:     strings.Repeat("f", 40),
		Tags:     map[string]string{"1.2.3": snapshotSHA, "v1.2.3": strings.Repeat("a", 40)},
		Releases: []release{{Tag: "1.2.3", URL: "https://example.org/release", Body: body}},
	}}
	for i := range 2 {
		out := t.TempDir()
		if _, err := build(out, dir, "/preview/", current); err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{"changelogs/core/v1.2.3.md", "changelogs/core/v1.2.3/index.html"} {
			for _, want := range []string{
				github + "core/blob/" + snapshotSHA + "/docs/guide.md#start",
				"https://raw.githubusercontent.com/TrogonEngine/core/" + snapshotSHA + "/img/map.png",
			} {
				if !strings.Contains(read(t, out, file), want) {
					t.Errorf("build %d: %s missing %s", i, file, want)
				}
			}
		}
		current = map[string]source{"core": {}}
		if err := readPrevious([]byte(read(t, out, "changelogs/history.json")), nil, current); err != nil {
			t.Fatal(err)
		}
	}
}
