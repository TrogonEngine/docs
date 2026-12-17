# Build and reorder a game menu

Drag a destination to a new position and check that it stays selected.

## Start a new screen

After [opening your first scene](https://trogonengine.github.io/docs/tutorials/studio/), close Studio and run this from the `editor` directory.

```sh
CGO_ENABLED=0 go run ./cmd/editor -screen screens/route.screen
```

Press **U** for **UI Design**. Studio starts a missing screen with an empty **Column**. Select it in **Structure**, then choose **Add → Lists → ListView**.

## Add four destinations

Select the new **ListView** and enter these values in the inspector.

| Property | Value |
| --- | --- |
| `label` | `Destination` |
| `width` | `274` |
| `height` | `200` |
| `rowHeight` | `50` |
| `items` | `Pine Ridge, Moon Bay, High Pass, Fox Hollow` |
| `selected` | `0` |

All four rows should fit. Selection starts at zero, so **Pine Ridge** is the default.

## Drag a row on the canvas

Drag **Pine Ridge** down until a line appears below **Fox Hollow**. Release there. **Pine Ridge** stays selected and its index changes to `3`. Press **Ctrl+Z** to undo a drop or **Esc** to cancel a drag.

![The same drop in the Expedition example, with the insertion line below Fox Hollow](https://github.com/TrogonEngine/editor/blob/main/docs/images/reorder.png)

To use the keyboard, select the list, focus the canvas and press **Enter**. Choose a row with **Up** or **Down**, then move it with **Alt+Up** or **Alt+Down**.

## Play the menu

Press **F5** and choose **Moon Bay**. Press **Esc** to return to your design. **Pine Ridge** should still be selected. Press **Ctrl+S** to save `examples/minimal/screens/route.screen`.

To try tiles, open **lists.screen** and drag a supply. Its icon moves with it. Then [test the layout at different display scales](https://trogonengine.github.io/docs/guides/responsive-ui/).

For a menu populated by game data, reorder the collection in your game. The [list binding example](https://github.com/TrogonEngine/ui/blob/main/docs/SCREENS.md#lists-and-grids) shows how to connect labels, selection and `onChange`.
