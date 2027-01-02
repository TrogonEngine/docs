# Diagnose a slow frame

Use Trogon Diagnostics to tell whether a frame missed its timing target during an update or a draw.

## Set up a test

Use Go 1.27.1 in an empty directory outside any Go workspace.

```sh
go mod init example.com/hitch
go get github.com/trogonengine/trogon@latest
```

## Delay one update

Save this as `main.go`. The second update waits 40 milliseconds, twice the threshold for flagging a slow frame as a hitch.

```go
package main

import (
	"fmt"
	"time"

	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/diagnostics"
)

func main() {
	d := diagnostics.New(diagnostics.Config{
		HitchThreshold: 20 * time.Millisecond,
	})
	app := core.NewApp(d)
	n := 0
	err := app.AddSystem(core.Update, core.System{
		Name: "demo.delay",
		Run: func(*core.SystemCtx) {
			n++
			if n == 2 {
				time.Sleep(40 * time.Millisecond)
			}
		},
	})
	if err != nil {
		panic(err)
	}
	if err := app.Start(); err != nil {
		panic(err)
	}
	defer app.Shutdown()
	for range 4 {
		if err := app.Frame(0); err != nil {
			panic(err)
		}
	}
	for _, f := range d.Frames(nil) {
		fmt.Println(f.Frame, f.Update, f.Draw, f.Hitch)
	}
}
```

## Read the timings

Run `go run .`. Each row shows the frame number, update time, draw time and hitch flag. Frame 2 should show at least 40 ms in the update column and `true` at the end.

Change `core.Update` to `core.Render` and run again. The delay moves to the draw column. In your game, compare the slow frame with its neighbors. If update time spikes, inspect the simulation and game logic first. If draw time spikes, start with rendering.

## Find a missing frame

Four calls produce three rows because [Diagnostics](https://github.com/TrogonEngine/trogon/blob/main/foundation/diagnostics/collect.go) finishes each measurement when the next update begins. Run one more frame to capture the last measurement.

If a long [frame period](https://github.com/TrogonEngine/trogon/blob/main/foundation/core/contracts/perf/perf.go) has no hitch flag, check the gap between updates. The threshold applies to `Update + Draw`, which excludes time spent waiting between frames.
