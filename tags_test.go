package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTagWithoutRelease(t *testing.T) {
	dir := fixture(t, map[string]string{"canvas/CHANGELOG.md": "## [5.0.0]\n\nUpstream.\n\n## [0.1.0-alpha.1]\n\nFrom a tag."})
	out := t.TempDir()
	sources := map[string]source{"canvas": {
		Head: snapshotSHA,
		Tags: map[string]string{"v0.1.0-alpha.1": snapshotSHA, "v0.1.0-alpha.2": snapshotSHA, "../v7.0.0": snapshotSHA},
	}}
	if _, err := build(out, dir, "/preview/", sources); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, out, "changelogs/index.html"), "/preview/changelogs/canvas/v0.1.0-alpha.2/") {
		t.Error("an untagged upstream entry hid the module tag")
	}
	page := read(t, out, "changelogs/canvas/v0.1.0-alpha.1/index.html")
	if !strings.Contains(page, "From a tag.") || !strings.Contains(page, "/tree/v0.1.0-alpha.1") {
		t.Error("tag lost its notes or source link")
	}
	if !strings.Contains(read(t, out, "changelogs/canvas/v0.1.0-alpha.2.md"), "https://github.com/TrogonEngine/canvas/tree/v0.1.0-alpha.2") {
		t.Error("missing tag-only download link")
	}
	var records map[string][]note
	if err := json.Unmarshal([]byte(read(t, out, "changelogs/history.json")), &records); err != nil {
		t.Fatal(err)
	}
	notes := records["canvas"]
	if len(notes) != 3 || notes[0].Revision != snapshotSHA || notes[0].Body != "Upstream." || notes[1].Body != "" || notes[2].Body != "From a tag." {
		t.Fatalf("unexpected archive records: %+v", notes)
	}
}
