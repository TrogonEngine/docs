# Add a fixed-step plugin

Give a shield five energy points per simulation tick and test its recharge rate without opening a window.

## Set up a module

Use Go 1.27.1 in an empty directory outside any Go workspace.

```sh
go mod init example.com/recharge
go get github.com/trogonengine/trogon@latest
```

## Register the system

Save this as `main.go`. The [plugin](https://github.com/TrogonEngine/trogon/blob/main/foundation/core/plugin.go) owns the shield’s energy. During startup, `Build` registers a system in `FixedUpdate`, the stage that runs once per simulation tick. Give each plugin a unique ID and each system a unique name.

```go
package main

import (
	"fmt"

	"github.com/trogonengine/trogon/foundation/core"
)

type Shield struct {
	core.BasePlugin
	energy int
}

func (*Shield) ID() string { return "game.shield" }

func (s *Shield) Build(app *core.App) error {
	return app.AddSystem(core.FixedUpdate, core.System{
		Name: "shield.recharge",
		Run: func(*core.SystemCtx) {
			s.energy = min(100, s.energy+5)
		},
	})
}

func main() {
	shield := &Shield{energy: 85}
	app := core.NewApp(shield)
	if err := app.Start(); err != nil {
		panic(err)
	}
	defer app.Shutdown()
	app.Clock().SetPaused(true)
	app.Clock().RequestTicks(3)
	if err := app.Frame(0); err != nil {
		panic(err)
	}
	fmt.Println("energy", shield.energy)
}
```

## Check the recharge rate

Run `go run .`. The paused clock processes exactly three requested ticks in one frame. Starting at 85, the shield reaches `energy 100`.

Change `RequestTicks(3)` to `RequestTicks(2)` and run again. Expect `energy 95`. This second check catches a system that fills the shield immediately.

## Fix a timing mismatch

If three ticks give you `energy 90`, check the [stage](https://github.com/TrogonEngine/trogon/blob/main/foundation/core/system.go). A system registered in `Update` runs once per frame, even when that frame contains several ticks.

For longer tests, keep calling `app.Frame(0)` until `app.Clock().RequestedTicks()` reaches zero. The default [clock](https://github.com/TrogonEngine/trogon/blob/main/foundation/core/clock.go) processes at most four ticks per frame.
