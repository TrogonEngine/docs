# Build and reorder a game menu

Move Pine Ridge from first to fourth in the Expedition menu. It should stay selected when the list changes.

<div class="practice" hidden>
<strong>Try it here</strong>
<p>Drag Pine Ridge below Fox Hollow or use the arrow buttons.</p>
<ol aria-label="Practice destinations">
<li>Pine Ridge</li>
<li>Moon Bay</li>
<li>High Pass</li>
<li>Fox Hollow</li>
</ol>
<div><output aria-live="polite"></output><button type="button">Reset</button></div>
</div>

## Open Expedition in Studio

[Set up Git and Go](https://trogonengine.github.io/docs/guide/#run). If you already have the editor checkout, run just the last command from its root.

```sh
git clone https://github.com/TrogonEngine/editor.git
cd editor
CGO_ENABLED=0 go run ./cmd/editor -screen screens/lists.screen
```

Press **U** for **UI Design**. The **Destination** list in `lists.screen` starts with the same four places and continues below them.

## Drag a row on the canvas

1. Drag **Pine Ridge** down the list. Release when the insertion line appears below **Fox Hollow**.
2. Select **places** in **Structure**. In the inspector, check that `selected` changed from `0` to `3`. The first row has index zero.
3. Press **Ctrl+Z** to undo, then **Ctrl+Y** to redo. To cancel a drag in progress, press **Esc**.

![Moving Pine Ridge below Fox Hollow in the Expedition example](https://github.com/TrogonEngine/editor/blob/main/docs/images/reorder.png)

**Using the keyboard?** Select the list, focus the canvas and press **Enter**. Choose a row with **Up** or **Down**. Move it with **Alt+Up** or **Alt+Down**.

## Play the menu

Press **F5** and choose **Moon Bay**. Press **Esc** to leave Play. **Pine Ridge** should still be selected in the editor. Press **Ctrl+S** to keep the edit or **Ctrl+Z** to restore the original order before saving.

## Start a new screen

To build your own list, close Studio and run this command from the `editor` directory.

```sh
CGO_ENABLED=0 go run ./cmd/editor -screen screens/route.screen
```

Press **U**. Studio starts a missing screen with an empty **Column**. Select it in **Structure**, then choose **Add → Lists → ListView**.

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

Repeat the drag. All four rows should fit and **Pine Ridge** should still be selected in fourth place. Press **Ctrl+S** to save `examples/minimal/screens/route.screen`.

If your menu uses an `items` binding, reorder the data in your game. See [list bindings](https://github.com/TrogonEngine/ui/blob/main/docs/SCREENS.md#lists-and-grids) or [test different display sizes](https://trogonengine.github.io/docs/guides/responsive-ui/).
