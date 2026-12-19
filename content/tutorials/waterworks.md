# Play Waterworks

Explore a puzzle room and test it in the game’s editor.

## Start the game {#play}

[Set up your desktop](https://trogonengine.github.io/docs/guide/#run), then clone Waterworks.

```sh
git clone https://github.com/TrogonEngine/waterworks.git
cd waterworks
export CGO_ENABLED=0
go run ./cmd/game
```

Press **Enter** to start. Walk with **WASD**, hold **Shift** to run and use the mouse to look around. **Escape** pauses the game. If the game runs slowly, try `go run ./cmd/game -preset=Low`.

![The keeper at a lectern facing three glowing dials in Waterworks](https://trogonengine.github.io/docs/img/waterworks.webp)

## Open a room in the editor {#open-editor}

Close the game and stay in the `waterworks` directory.

```sh
go run ./cmd/editor
```

Press **F5** to play the open room. Stop Play, press **Ctrl+G** and choose **Run suite**. The tests include unsaved edits.

To repeat a test without opening a window, [run the playtest scenarios](https://trogonengine.github.io/docs/tutorials/replay/).
