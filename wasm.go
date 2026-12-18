package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Build from this repository only. Imported documentation is never compiled.
func buildRayDemo(out string) error {
	root := runtime.GOROOT()
	cmd := exec.Command(filepath.Join(root, "bin", "go"), "build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(out, "trace.wasm"), "./raydemo")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0", "GOWORK=off")
	if log, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build ray demo: %w: %s", err, log)
	}
	for _, file := range []string{"lib/wasm/wasm_exec.js", "LICENSE"} {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			return err
		}
		name := filepath.Base(file)
		if name == "LICENSE" {
			name = "go-LICENSE.txt"
		}
		if err = write(filepath.Join(out, name), data); err != nil {
			return err
		}
	}
	return nil
}
