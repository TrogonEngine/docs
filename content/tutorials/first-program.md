# Simulate a falling crate in Go

Drop a crate from two metres and check its height after half a second.

## Create a Go module {#first-program}

[Install Go](https://trogonengine.github.io/docs/guide/#run) and start outside any Go workspace.

```sh
mkdir crate && cd crate
go mod init example.com/crate
```

## Add the simulation

Save this as `main.go` in the new `crate` directory.

```go
{{crate}}
```

## Run 30 ticks

```sh
go get github.com/trogonengine/core@v0.1.0-alpha.4 github.com/trogonengine/physics@v0.1.0-alpha.4
go mod tidy
CGO_ENABLED=0 go run .
```

It prints `0.76 m`. With the clock paused, `RequestTicks(1)` asks the next frame to run exactly one tick. The 30 ticks take half a second of simulation time even though the code passes one millisecond to `Frame`.

## Change the duration

Change `range 30` to `range 15` and run it again. At a quarter of a second the crate is still at `1.69 m`.

## Extend the example

- [Write a plugin](https://trogonengine.github.io/docs/guides/plugins/) to run your own rules each tick.
- Draw the world with [Render](https://trogonengine.github.io/docs/guides/modules/#render).
- Read how [Waterworks](https://github.com/TrogonEngine/waterworks) separates game rules in `game/` from the window in `cmd/game` and the editor in `cmd/editor`.

The crate uses Core and Physics directly. If you import the SDK instead, check its [go.mod](https://github.com/TrogonEngine/trogon/blob/main/go.mod) at the revision you use. Go ignores `replace` directives in dependencies, so any required replacements must appear in your application’s own `go.mod`.
