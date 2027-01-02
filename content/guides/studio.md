# Open a project in Studio

Choose a view for your game, preview a change and recover edits after a crash.

## Choose a view {#studio}

[Try the example scene](https://trogonengine.github.io/docs/tutorials/studio/) or run `editor -project /path/to/project` with [Studio installed](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/GUIDE.md#install-studio-with-automatic-updates). Pass `-scene` or `-screen` with a path relative to your project to open a specific file.

In the example project, press **U** and open **lists.screen** to edit the Expedition menu.

![Expedition in Studio’s UI Design view with its canvas and inspector](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/docs/images/expedition.png)

| View | What you edit | Guide |
| --- | --- | --- |
| 3D | Entities in a scene, and the output of a procedural graph | [Keyboard shortcuts](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/GUIDE.md#keys) |
| 2D | Side-view and top-down maps | [2D maps](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/docs/2d.md) |
| UI Design | HUDs, menus, lists and grids | [Screen design](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/docs/screens.md) |
| Character | Parts, morphs and dialogue | [Characters](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/docs/characters.md) |

## Preview and recover edits

- **Play never changes your scene.** F5 runs a copy, and stopping discards it.
- **Recover after a crash.** Start with [`-recover`](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/GUIDE.md#recover) to replay journaled edits.
- **Undo your own changes.** In the [Waterworks editor](https://github.com/TrogonEngine/waterworks/blob/main/docs/getting-started.md#work-beside-an-agent), Ctrl+Z undoes your own edits. An agent uses `history.undo` for its own batch.

## Include your game rules

Build your own editor with `studio.Run` and your plugins, as the [distribute example](https://github.com/TrogonEngine/trogon/tree/main/authoring/editor/examples/distribute) does.
