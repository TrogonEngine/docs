package main

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

const snapshotSHA = "0123456789abcdef0123456789abcdef01234567"

func TestPublishedReleases(t *testing.T) {
	const stable = `{"tag_name":"v1","body":null,"published_at":"2026-01-01T00:00:00Z","updated_at":"2026-04-01T00:00:00Z","html_url":"https://example.org/v1"}`
	const preview = `{"tag_name":"v2-beta","prerelease":true,"body":"## Changes\n- fixed","published_at":"2026-02-01T00:00:00Z","updated_at":"2026-03-01T00:00:00Z","html_url":"https://example.org/v2-beta"}`
	want := []release{
		{"v2-beta", "## Changes\n- fixed", "2026-02-01T00:00:00Z", "2026-03-01T00:00:00Z", "https://example.org/v2-beta"},
		{"v1", "", "2026-01-01T00:00:00Z", "2026-04-01T00:00:00Z", "https://example.org/v1"},
	}
	for _, data := range []string{
		`[[` + stable + `,{"draft":true,"body":"private"}],[` + preview + `]]`,
		`[[` + preview + `,` + stable + `]]`,
	} {
		got, err := publishedReleases([]byte(data))
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("got %+v, %v, want %+v", got, err, want)
		}
	}
}

func TestSnapshotModules(t *testing.T) {
	data, err := snapshotFrom(func(args ...string) ([]byte, error) {
		switch {
		case strings.HasSuffix(args[0], "/git/ref/heads/main") && slices.Equal(args[1:], []string{"--jq", ".object.sha"}):
			return []byte(snapshotSHA + "\n"), nil
		case strings.HasSuffix(args[0], "/tags?per_page=100") && slices.Equal(args[1:], []string{"--paginate", "--slurp"}):
			return []byte(`[[{"name":"v1.2.3","commit":{"sha":"` + snapshotSHA + `"}}]]`), nil
		case strings.HasSuffix(args[0], "/releases?per_page=100") && slices.Equal(args[1:], []string{"--paginate", "--slurp"}):
			return []byte("[[]]"), nil
		default:
			t.Fatalf("unexpected gh api arguments %q", args)
			return nil, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]source
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	for _, m := range repositories() {
		s := got[m.ID]
		if s.Head != snapshotSHA || s.Tags["v1.2.3"] != snapshotSHA || s.Releases == nil || len(s.Releases) != 0 {
			t.Errorf("%s: %+v", m.ID, s)
		}
	}
	if _, asked := got["core"]; asked || len(got) != len(repositories()) {
		t.Error("asked for a repository that moved into trogon")
	}
	addFolders(got)
	if s := got["core"]; s.Head != snapshotSHA || len(s.Tags) != 0 {
		t.Errorf("core: %+v", s)
	}
}

func TestSnapshotErrors(t *testing.T) {
	for _, test := range []struct{ head, pages, want string }{
		{"", "", "main: API error"},
		{"null", "", "invalid commit SHA"},
		{snapshotSHA, "", "releases: API error"},
		{snapshotSHA, "{", "releases:"},
		{snapshotSHA, "null", "no pages"},
		{snapshotSHA, "[[{}]]", "incomplete release"},
	} {
		data, err := snapshotFrom(func(args ...string) ([]byte, error) {
			reply := test.head
			if strings.Contains(args[0], "/releases?") {
				reply = test.pages
			}
			if reply == "" {
				return nil, errors.New("API error")
			}
			return []byte(reply), nil
		})
		if data != nil || err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("got %s, %v, want error containing %q", data, err, test.want)
		}
	}
}

func TestVersionTags(t *testing.T) {
	data := `[[{"name":"v0.1.0-alpha.1","commit":{"sha":"` + snapshotSHA + `"}}],[{"name":"style/v2.0.0","commit":{"sha":"` + snapshotSHA + `"}},{"name":"1.0.0","commit":{"sha":"` + snapshotSHA + `"}}]]`
	tags, err := versionTags([]byte(data))
	if err != nil || len(tags) != 2 || tags["v0.1.0-alpha.1"] != snapshotSHA || tags["1.0.0"] != snapshotSHA {
		t.Fatalf("%v %v", tags, err)
	}
	for _, bad := range []string{"{}", "null", "[null]", "[[{}]]", `[[{"name":"v1.2.3","commit":{"sha":"bad"}}]]`} {
		if _, err := versionTags([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
