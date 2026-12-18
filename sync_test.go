package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A refresh should leave a developer's branch and local edits intact.
func TestRefreshCheckout(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		data, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, data, err)
		}
		return strings.TrimSpace(string(data))
	}
	save := func(body string) {
		if err := write(filepath.Join(dir, "README.md"), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "--initial-branch=main")
	save("Published")
	git("add", "README.md")
	git("commit", "-m", "Published")
	sha := git("rev-parse", "HEAD")
	git("remote", "add", "origin", dir)
	git("switch", "-c", "local")
	save("Local")
	git("commit", "-am", "Local work")
	local := git("rev-parse", "HEAD")
	save("Unsaved")
	if err := fetchOne(dir, "example", sha); err == nil || !strings.Contains(err.Error(), "local changes") {
		t.Fatalf("expected local change warning: %v", err)
	}
	if read(t, dir, "README.md") != "Unsaved" || git("branch", "--show-current") != "local" {
		t.Fatal("changed a dirty checkout")
	}
	save("Local")
	if err := fetchOne(dir, "example", sha); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "README.md") != "Published" || git("rev-parse", "local") != local || git("rev-parse", "HEAD") != sha {
		t.Fatal("wrong revision or moved branch")
	}
}

func TestFetchRevisionRetriesOnlyTimeouts(t *testing.T) {
	for message, want := range map[string]int{
		"fatal: SSL connection timeout": 2,
		"Operation too slow":            2,
		"SSL certificate problem":       1,
		"Authentication failed":         1,
	} {
		calls := 0
		_, err := fetchRevision(func() ([]byte, error) {
			calls++
			return []byte(message), exec.ErrNotFound
		})
		if err == nil || calls != want {
			t.Errorf("%q got %d attempts, error %v", message, calls, err)
		}
	}
}
