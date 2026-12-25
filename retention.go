package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// Restore only Markdown, never pre-rendered HTML or a URL from a previous build.
// All names used as output paths must still be canonical version names.
func readPrevious(data, withdrawn []byte, sources map[string]source) error {
	var records map[string][]note
	if err := json.Unmarshal(data, &records); err != nil {
		return fmt.Errorf("read previous changelogs: %w", err)
	}
	if len(records) == 0 {
		return fmt.Errorf("previous changelog archive is empty")
	}
	omit := map[string]bool{}
	for _, line := range strings.Split(string(withdrawn), "\n") {
		key := strings.TrimSpace(line)
		if key == "" || strings.HasPrefix(key, "#") {
			continue
		}
		repo, v, _ := strings.Cut(key, "/")
		if !onlyKnown(repo) || v == "" || version(v) != v {
			return fmt.Errorf("invalid withdrawn version %q", key)
		}
		omit[key] = true
	}
	count := 0
	for repo, notes := range records {
		src, known := sources[repo]
		if !known { // Removed repositories are outside the current site.
			continue
		}
		seen := map[string]bool{}
		for _, n := range notes {
			v := n.Version
			if v == "" || version(v) != v || seen[v] {
				return fmt.Errorf("%s: invalid or duplicate archived version %q", repo, v)
			}
			seen[v] = true
			if n.Revision != "" && !validHead(n.Revision) {
				return fmt.Errorf("%s %s: invalid archived revision", repo, v)
			}
			if n.Date != "" {
				if _, err := time.Parse(time.DateOnly, n.Date); err != nil {
					return fmt.Errorf("%s %s: invalid archived date", repo, v)
				}
			}
			if n.From != "" && (n.From != "trogon" || !inSDK(repo)) {
				return fmt.Errorf("%s %s: invalid archived repository", repo, v)
			}
			switch n.File {
			case "", "CHANGELOG.md", "changelogs/" + v + ".md", "changelogs/" + strings.TrimPrefix(v, "v") + ".md":
			default:
				return fmt.Errorf("%s %s: invalid archived filename", repo, v)
			}
			count++
			if n.Body != "" && !omit[repo+"/"+v] {
				src.previous = append(src.previous, n)
			}
		}
		sources[repo] = src
	}
	if count == 0 {
		return fmt.Errorf("no recognized entries in previous changelog archive")
	}
	return nil
}

func restorePrevious(name string, sources map[string]source) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	withdrawn, err := os.ReadFile("changelogs/withdrawn.txt")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return readPrevious(data, withdrawn, sources)
}
