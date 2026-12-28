# Frequently asked questions

Find answers about setup, editing, updates, testing and releases.

## Setup and first launch

### What do I need to install?

Install Git and Go 1.27.1 for the [examples](https://trogonengine.github.io/docs/guide/#run). Set `CGO_ENABLED=0` to build them without a C compiler. On Linux, desktop windows need X11 or Wayland and a Vulkan driver.

### Why is Go using a different checkout?

Run `go env GOWORK` from your project directory. If it points to a parent workspace, run `GOWORK=off go list -m all` to check the dependencies your project selects on its own.

### How do I start Waterworks?

From the [Waterworks checkout](https://trogonengine.github.io/docs/tutorials/waterworks/#play), run `CGO_ENABLED=0 go run ./cmd/game` and press **Enter**. If the game runs slowly, add `-preset=Low` after `./cmd/game`.

### Can I render without a display or GPU?

From the `trogon` SDK checkout, run `CGO_ENABLED=0 go run ./cmd/headless -backend software -width 320 -height 180 -out cubes.png`. The [CPU renderer](https://trogonengine.github.io/docs/tutorials/headless/#check-the-image) writes the image to your current directory. A software driver warning is expected.

## Editing in Studio

### How do I open my own project?

Run `editor -project /path/to/project` with [Studio installed](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#install-studio-with-automatic-updates). Add `-screen ui/menu.screen` to open a specific screen for this launch. Studio resolves the screen path from the project root.

### Why did my changes disappear after Play?

**F5** runs a copy of the active scene or screen. Stop [Play](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#play) with **F5**, make the changes in the editor and press **Ctrl+S** to keep them.

### How do I reorder menu entries without moving the widget?

Press **U** for **UI Design**, open the dropdown if needed and [drag an entry](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/screens.md#reorder-menu-entries-and-list-items) to the insertion line. Holding **Shift** at the start moves the whole widget. For a bound `items` collection or a repeating **List**, reorder the source data.

### Why does my grid lose columns at higher DPI?

At 200% DPI, a 1280 × 720 preview gives the layout 640 × 360 points. **AutoGrid** fits as many columns as the minimum cell width, gaps and padding allow. Change the [preview DPI](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/screens.md#auto-layout-and-dpi) to test reflow, or use **Fit** to change only the canvas zoom.

## Settings, saving and recovery

### Which settings do I share with my team?

Use **Ctrl+,** for personal preferences such as the Studio theme. Open [Project settings](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#project-settings) with **Ctrl+.**, choose **Apply** and commit `trogon.project.json` to share defaults. Your game can [read the player settings in Go](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/project-settings.md#read-player-defaults-in-go).

### Does Save include inactive scenes?

**Ctrl+S** [saves all open views](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#save-your-work), including inactive scenes, the screen and the character preset. Inside **Project settings**, the same shortcut applies that panel’s draft.

### What happens if I close Studio with unsaved edits?

Choose **Save and close** to save pending edits or **Cancel** to keep working. If saving fails, Studio stays open. [Discard](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#window-controls-and-unsaved-work) archives pending journal entries so they won’t replay on the next launch.

### How do I recover edits after a crash?

Reopen the same project and scene list. If automatic restore is off, run `editor -project /path/to/project -recover` to [restore the saved session](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#recover) and replay journaled edits.

## Studio updates and module versions

### Why isn’t Studio checking for updates?

Automatic checks run in the installed `editor` command. Development builds and embedded Studio sessions skip them. In [Settings → Studio updates](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#manage-updates), enable **Automatic updates** and set the interval, which defaults to one hour.

### Can Studio update while I keep working?

[Live reload](https://github.com/TrogonEngine/trogon/blob/main/editor/docs/getting-started.md#try-live-reload) can apply color and scripted extension changes in the same window. Compiled changes need a restart, and Studio saves edited views before an automatic restart even with autosave off. Turn off **Restart when idle** to use the new build on your next launch.

### Does updating Studio upgrade my game?

Studio updates leave your game’s Go dependencies unchanged. Run `go list -m all` in your game directory and compare the versions with the [changelogs](https://trogonengine.github.io/docs/changelogs/).

### Can I upgrade one module on its own? {#can-i-upgrade-one-module-before-the-next-sdk-release}

No. The engine modules are folders of Trogon and share [one version](https://github.com/TrogonEngine/trogon/blob/main/docs/guides/versions.md). Run `go get github.com/trogonengine/trogon@latest` in your game, review changes to `go.mod` and `go.sum`, then rerun your scenarios.

## Testing and packaging

### Can I test a room before saving it?

In the Waterworks editor, press **Ctrl+G** and choose **Run suite** to include unsaved edits. To [run the suite without a window](https://trogonengine.github.io/docs/tutorials/replay/#test), save first and run `CGO_ENABLED=0 go run ./cmd/playtest` from the Waterworks checkout.

### How do I replay a failed test?

Add `-report failure.json` to the Waterworks playtest command, then run `CGO_ENABLED=0 go run ./cmd/playtest -reproduce failure.json`. A zero exit status means the [recorded failure](https://github.com/TrogonEngine/waterworks/blob/main/cmd/playtest/README.md#report-and-reproduce-a-failure) happened again.

### How do I find where a replay went wrong?

Use `-baseline` with a passing route to find the first tick where the simulation changed. In the [missing fuse example](https://trogonengine.github.io/docs/tutorials/replay/#baseline), the player skips the fuse at tick 529 and the pumps fail 200 ticks later.

### What do I ship with my executable?

Build your game’s `main` package and [pack its assets](https://trogonengine.github.io/docs/guides/packaging/#ship) with the SDK’s `assetbake pak` command. Embed the pack in the game or ship `game.pak` beside the executable, depending on where your game reads it.
