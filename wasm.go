package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Pin the executable separately from the imported Markdown checkouts.
// Only compile the published game module at the reviewed checksum.
const canopyModule = "github.com/trogonengine/canopy-flight@v0.0.0-20261218183447-510d1ed1ddc0"
const canopySum = "h1:2ktxfzVCuMp7h6iTtZC+0SMsJRpHtFqwzvbf5vB85sM="

func buildDemos(out string) error {
	root := runtime.GOROOT()
	goBin := filepath.Join(root, "bin", "go")
	dir, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	download := exec.Command(goBin, "mod", "download", "-json", canopyModule)
	download.Env = append(os.Environ(), "GOWORK=off")
	data, err := download.Output()
	if err != nil {
		return fmt.Errorf("download Canopy Flight: %w: %s", err, data)
	}
	var game struct{ Dir, Sum string }
	if err = json.Unmarshal(data, &game); err != nil {
		return err
	}
	if game.Sum != canopySum || game.Dir == "" {
		return fmt.Errorf("unexpected Canopy Flight module checksum %q", game.Sum)
	}
	for _, demo := range []struct{ name, src string }{{"trace", "raydemo"}, {"canopy", game.Dir}} {
		cmd := exec.Command(goBin, "build", "-mod=readonly", "-buildvcs=false", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(dir, demo.name+".wasm"), ".")
		cmd.Dir = demo.src
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0", "GOWORK=off")
		if log, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("build %s: %w: %s", demo.name, err, log)
		}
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
