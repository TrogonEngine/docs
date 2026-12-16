package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// fetch brings the main branch of every repository into dir.
func fetch(dir string) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	slots := make(chan struct{}, 6)
	for _, a := range allAreas() {
		for _, m := range a.Modules {
			wg.Go(func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				if err := fetchOne(filepath.Join(dir, m.ID), m.ID); err != nil {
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

func fetchOne(dir, repo string) error {
	url := "https://github.com/TrogonEngine/" + repo + ".git"
	steps := [][]string{{"clone", "-q", "--depth", "1", "--branch", "main", url, dir}}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		steps = [][]string{
			{"-C", dir, "fetch", "-q", "--depth", "1", "origin", "main"},
			{"-C", dir, "reset", "-q", "--hard", "FETCH_HEAD"},
		}
	}
	for _, args := range steps {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %w: %s", repo, err, out)
		}
	}
	return nil
}
