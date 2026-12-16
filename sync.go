package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// fetch brings the main branch of every repository into dir.
func fetch(dir string, sources map[string]source) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	slots := make(chan struct{}, 6)
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			wg.Go(func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				if err := fetchOne(filepath.Join(dir, m.ID), m.ID, sources[m.ID].Head); err != nil {
					mu.Lock()
					defer mu.Unlock()
					if first == nil {
						first = err
					}
				}
			})
		}
	}
	wg.Wait()
	return first
}

func fetchOne(dir, repo, revision string) error {
	url := "https://github.com/TrogonEngine/" + repo + ".git"
	if revision == "" {
		revision = "main"
	}
	var steps [][]string
	if _, err := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(err) {
		// Never initialize a repository over an existing directory of user files.
		if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return err
		}
		if err := os.Mkdir(dir, 0755); err != nil {
			return err
		}
		steps = append(steps, []string{"init", "-q", "--initial-branch=main", dir}, []string{"-C", dir, "remote", "add", "origin", url})
	} else if err != nil {
		return err
	} else {
		status, err := exec.Command("git", "-C", dir, "status", "--porcelain", "--untracked-files=normal").CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s: %w: %s", repo, err, status)
		}
		if len(status) > 0 {
			return fmt.Errorf("%s has local changes. Preview the checkouts without -sync", dir)
		}
	}
	// A push during the build must not change the inputs recorded in the digest.
	// Detach so a refresh never moves a developer's branch or discards
	// ignored files that conflict with the fetched tree.
	steps = append(steps, []string{"-C", dir, "fetch", "-q", "--depth", "1", "--no-tags", "origin", revision},
		[]string{"-C", dir, "checkout", "-q", "--detach", "--no-overwrite-ignore", "FETCH_HEAD"})
	for _, args := range steps {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %w: %s", repo, err, out)
		}
	}
	return nil
}
