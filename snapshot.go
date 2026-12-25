package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

type source struct {
	Head     string            `json:"head"`
	Releases []release         `json:"releases"`
	Tags     map[string]string `json:"tags"` // full semantic version tag to commit
	previous []note
	from     string // the repository of a module that is one of its folders
}

type release struct {
	Tag       string `json:"tag_name"`
	Body      string `json:"body"`
	Published string `json:"published_at"`
	Updated   string `json:"updated_at"`
	URL       string `json:"html_url"`
}

// snapshot records the main commit and published releases of every repository.
// Query one repository at a time to limit requests and memory use.
func snapshot() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return snapshotFrom(func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "gh", append([]string{"api"}, args...)...)
		cmd.Stderr = os.Stderr
		return cmd.Output()
	})
}

func validHead(head string) bool {
	_, err := hex.DecodeString(head)
	return len(head) == 40 && err == nil
}

func snapshotFrom(api func(...string) ([]byte, error)) ([]byte, error) {
	sources := make(map[string]source)
	for _, m := range repositories() {
		base := "repos/TrogonEngine/" + m.ID
		ref, err := api(base+"/git/ref/heads/main", "--jq", ".object.sha")
		if err != nil {
			return nil, fmt.Errorf("%s main: %w", m.ID, err)
		}
		head := strings.TrimSpace(string(ref))
		if !validHead(head) {
			return nil, fmt.Errorf("%s main: invalid commit SHA %q", m.ID, head)
		}
		data, err := api(base+"/releases?per_page=100", "--paginate", "--slurp")
		if err != nil {
			return nil, fmt.Errorf("%s releases: %w", m.ID, err)
		}
		releases, err := publishedReleases(data)
		if err != nil {
			return nil, fmt.Errorf("%s releases: %w", m.ID, err)
		}
		data, err = api(base+"/tags?per_page=100", "--paginate", "--slurp")
		if err != nil {
			return nil, fmt.Errorf("%s tags: %w", m.ID, err)
		}
		tags, err := versionTags(data)
		if err != nil {
			return nil, fmt.Errorf("%s tags: %w", m.ID, err)
		}
		sources[m.ID] = source{Head: head, Releases: releases, Tags: tags}
	}
	return json.Marshal(sources)
}

// gh --slurp wraps the pages in an outer array. Keep prereleases and
// order by publication date, independent of pagination and API order.
func publishedReleases(data []byte) ([]release, error) {
	var pages [][]struct {
		release
		Draft bool `json:"draft"`
	}
	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("no pages returned")
	}
	out := []release{}
	for _, page := range pages {
		for _, r := range page {
			if r.Draft {
				continue
			}
			if r.Tag == "" || r.Published == "" || r.Updated == "" || r.URL == "" {
				return nil, fmt.Errorf("incomplete release %q", r.Tag)
			}
			out = append(out, r.release)
		}
	}
	slices.SortFunc(out, func(a, b release) int {
		if a.Published != b.Published {
			return strings.Compare(b.Published, a.Published)
		}
		return strings.Compare(a.Tag, b.Tag)
	})
	return out, nil
}

// Track Git tags separately. Many modules and forks tag commits without
// creating a GitHub release. Ignore unrelated build and submodule tags.
func versionTags(data []byte) (map[string]string, error) {
	var pages [][]struct {
		Name   string `json:"name"`
		Commit struct {
			SHA string `json:"sha"`
		} `json:"commit"`
	}
	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("no tag pages returned")
	}
	tags := map[string]string{}
	for _, page := range pages {
		if page == nil {
			return nil, fmt.Errorf("missing tag page")
		}
		for _, t := range page {
			if t.Name == "" || !validHead(t.Commit.SHA) {
				return nil, fmt.Errorf("incomplete tag %q", t.Name)
			}
			if version(t.Name) != "" {
				tags[t.Name] = t.Commit.SHA
			}
		}
	}
	return tags, nil
}
