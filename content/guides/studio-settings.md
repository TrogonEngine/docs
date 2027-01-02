# Configure Studio and your project

Set autosave and update intervals, share defaults and test a window profile.

## Choose where a change belongs

| Change | Open | Saved in |
| --- | --- | --- |
| Your theme, shortcuts, autosave or updates | **Ctrl+,** or the gear | `Trogon/Studio/settings.json` in your user configuration directory |
| The team’s startup scenes, game window or rendering defaults | **Ctrl+.** or the folder beside the gear | `trogon.project.json` in the project root |

For a setting available in both panels, **Inherit** uses your personal value. An explicit project override takes priority. Use the reset arrow next to the override to restore inheritance.

## Set your save interval

Open **Settings → Saving & recovery**. Autosave defaults to five minutes after the first unsaved change. Choose an interval from 15 seconds to 30 minutes. Studio waits for a pause in input. **Save before Play** and **Save on focus loss** work independently of this timer.

## Control updates and restarts

In an [installed copy of Studio](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/GUIDE.md#install-studio-with-automatic-updates), open **Settings → Studio updates**. Source builds launched with `go run` skip automatic updates.

- With **Automatic updates** enabled, Studio checks at startup and hourly by default. Choose 15 minutes to 24 hours between checks.
- **Live reload** applies eligible color and scripted extension changes in the same window.
- Turn off **Restart when idle** to use a prepared build on your next launch. Before an automatic restart, Studio saves edited views even with autosave disabled. If saving fails, Studio stays open.

## Save a small-window profile

1. Open **Project settings → Player window** and reduce the window dimensions.
2. Open **Profiles**, enter `Small window` and choose **Save copy**.
3. In **Review**, revert the dimension changes but keep the new profile. Choose **Apply**. The default window stays unchanged.
4. From your project root, run `editor -project . -profile "Small window"`. Check the profile name in the settings footer.

Commit `trogon.project.json` to [share the profile](https://github.com/TrogonEngine/trogon/blob/main/authoring/editor/docs/project-settings.md#save-and-compare-setups).
