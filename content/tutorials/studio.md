# Preview your first scene

Move a marker, try a change in Play and save your scene.

## Open the example project

Use a desktop with Git and Go 1.27.1. On Linux, Studio needs a Vulkan driver and an X11 or Wayland session. Run these commands in a Unix shell.

```sh
git clone https://github.com/TrogonEngine/trogon.git
cd trogon/authoring/editor
CGO_ENABLED=0 go run ./cmd/studio
```

Studio opens `examples/minimal`. In **3D**, look for **Marker** in **Hierarchy**. To open this scene explicitly, run the last command again with `-scene scenes/marker.scene`.

## Move the marker

1. Select **Marker** in **Hierarchy**. Check its position in the inspector.
2. Press **Right** once. Watch the marker move one step.
3. Press **Ctrl+Z** to undo the move, then **Ctrl+Y** to restore it. Remember this position.

## Try a different position in Play

Press **F5** to run a copy of the scene. Move the marker several more steps. Press **F5** again to stop.

The marker returns to the position you kept before Play. To keep a change you tried during Play, repeat it in **3D** after stopping.

## Verify the saved scene

Press **Ctrl+S** to save all open views. In another terminal, run this from the `editor` directory.

```sh
git diff -- examples/minimal/scenes/marker.scene
```

The change to `world.transform.position` should reflect your edit before Play. The extra preview moves should be gone.

Next, [open a Waterworks room](https://trogonengine.github.io/docs/tutorials/waterworks/) or [choose how Studio saves your work](https://trogonengine.github.io/docs/guides/studio-settings/).
