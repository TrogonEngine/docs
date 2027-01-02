# Adapt a screen to different displays

Test AutoGrid, relative placement, margin and padding at different DPI settings.

## Preview a screen at three DPI settings

[Open the example project](https://trogonengine.github.io/docs/tutorials/studio/), press **U** for **UI Design** and select **trail.screen**. Set the resolution to **1280 × 720**. In **Auto DPI**, choose each percentage and count the cards across the first row.

Switch between the three previews below. Follow the **Rope** card as the grid changes from five columns to three, then two. At 200% it moves to the second row.

<fieldset class="dpi-preview">
<legend>Display scale</legend>
<input type="radio" name="dpi" id="dpi100" checked><label for="dpi100">100%</label>
<input type="radio" name="dpi" id="dpi150"><label for="dpi150">150%</label>
<input type="radio" name="dpi" id="dpi200"><label for="dpi200">200%</label>
<p class="scale100"><img src="https://trogonengine.github.io/docs/img/trail-1280x720.webp" alt="100% scale. Five columns show all 15 supplies in three rows."></p>
<p class="scale150"><img src="https://trogonengine.github.io/docs/img/trail-853x480.webp" alt="150% scale. Map, Compass and Rope fill the first row."></p>
<p class="scale200"><img src="https://trogonengine.github.io/docs/img/trail-640x360.webp" alt="200% scale. Map and Compass sit above Rope and Boots."></p>
</fieldset>

Resolution counts pixels. At 200%, the layout has 640 × 360 points. This triggers the screen’s `when width < 720` rule, which shrinks the heading. **Fit** and zoom only change canvas magnification.

## Fit cards to the available width

Select **gear** in **Structure**. Its **AutoGrid** fits up to five equal columns with a minimum cell width of 204 points and a 12-point gap. Press **F5** at 200% and scroll to reach the remaining cards. Press **Esc** to return.

To reuse this layout, select a container and choose **Add → Auto layout → AutoGrid**. Set `width` to `fill`, then adjust `minCellWidth`, `gap` and `maxColumns`.

## Align the title with a sibling

Open **waypoint.screen** and select **name**. Under **Relative placement**, `xTarget` and `yTarget` both point to **camp**. With `xAlign` set to `left` and `yAlign` to `below`, **Moon Bay** stays under **CAMP 02** with their left edges aligned.

![The Moon Bay title aligned under CAMP 02 beside a tent icon at sunset](https://trogonengine.github.io/docs/img/waypoint.webp)

To use this pattern, choose **Add → Auto layout → Relative**. Give the container a size and its children unique IDs. Select the child to position and pick a sibling for each target.

In the example, select **waypoint** and open **Spacing**. The panel’s `margin` leaves room outside. Its `padding` reserves room inside the fixed dimensions. Enter `12, 6` for 12 points horizontally and 6 vertically. Four values run left, top, right, bottom.

For the same behavior in a game, [pass the window to the UI](https://github.com/TrogonEngine/trogon/blob/main/presentation/ui/docs/SCREENS.md#display-scale).
