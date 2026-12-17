# Get started

You can run a game, edit a scene or write a simulation. Choose one project to start with.

## Set up your tools {#run}

Install Git and [Go 1.27.1](https://go.dev/dl/). In a Unix shell, check your setup from the folder where you keep projects.

```sh
git --version
go version
go env GOWORK
```

If the last command prints a path to a `go.work` file, start outside that workspace or run `export GOWORK=off`. The examples build without a C compiler.

## On a desktop

On Linux, use a Vulkan driver and an X11 or Wayland session. See [platform support](https://trogonengine.github.io/docs/guides/platforms/) for other systems.

- [Open Studio](https://trogonengine.github.io/docs/tutorials/studio/) to move a marker and save your scene.
- [Run Waterworks](https://trogonengine.github.io/docs/tutorials/waterworks/) to explore a puzzle room and open it in the editor.

## Without a display

- [Write a Go simulation](https://trogonengine.github.io/docs/tutorials/first-program/) to measure how far a crate falls.
- [Render a PNG](https://trogonengine.github.io/docs/tutorials/headless/) to draw a scene on the CPU.

If setup fails, check [first launch questions](https://trogonengine.github.io/docs/faq/#setup-and-first-launch).
