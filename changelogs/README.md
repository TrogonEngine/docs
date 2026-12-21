# Changelogs

[Browse all versions](https://trogonengine.github.io/docs/changelogs/) or choose **Changelog** on a module page. Search for a module and a version together, such as `core v0.1.0-alpha.4`. Use `editor versions` to list Studio releases or `ui 0.1` to find UI tags with that prefix.

The site builds a separate directory for each repository under `public/changelogs/`. For example, Core’s notes for one release are available in two formats.

- [Read the version page](https://trogonengine.github.io/docs/changelogs/core/v0.1.0-alpha.4/).
- [Download the Markdown file](https://trogonengine.github.io/docs/changelogs/core/v0.1.0-alpha.4.md).

## Record a release

Keep the source in the module repository. For a module with independent files, add `changelogs/v1.2.3.md` in that repository. Use a full semantic version, including the prerelease suffix when applicable. Leave earlier files in place. Link to other files relative to the source file.

Modules using Trogon’s release automation should keep their cumulative `CHANGELOG.md` and `VERSION` files. The site splits the changelog at level-two version headings such as `## v1.2.3 - 2026-12-16` and `## [1.2.3] - 2026-12-16`. It skips unreleased sections and combines repeated headings for the same version.

A Git tag can precede the release announcement. The site lists full semantic version tags and links to the tagged source even before release notes arrive. A later changelog entry fills in the same page. The archive index favors tagged or published versions over higher numbers inherited from upstream.

Each build reads the full history. A version file takes priority over the cumulative entry. Published GitHub releases provide links and fill missing notes, including prereleases. Drafts stay private. The published files are regenerated on every deployment. The site also publishes the original Markdown and source metadata in [history.json](https://trogonengine.github.io/docs/changelogs/history.json).

Downloads resolve inline links and images against the source revision. In GitHub release notes, write these paths relative to the repository root. When the snapshot contains the release tag, both the page and the download link to files at that exact commit.

## Keep older notes online

The Site workflow restores an entry from the last successful deployment when the current sources no longer contain its text. You can still find the version in search and download its Markdown. An **Archived notes** label identifies restored entries. Links to files use the recorded source revision where available. Current notes take precedence, so correcting an entry in its repository updates the next build.

To withdraw notes intentionally, remove the text from the current sources and add a line such as `core/v1.2.3` to `changelogs/withdrawn.txt` in this repository. This prevents the previous copy from returning. A public Git tag still links to its source. A version with no remaining source or tag disappears from the archive. A failed history download or unreadable archive stops publication and leaves the previous site online.

## Preview with GitHub releases

For an offline preview, follow [Build and preview](../GETTING_STARTED.md#build-and-preview). To include tags and release metadata, run the following commands from the site checkout with GitHub CLI signed in. Use the default disposable `.repos/` directory for synchronization.

```sh
mkdir -p .repos
go run . -snapshot > .repos/sources.json
curl -fsS https://trogonengine.github.io/docs/changelogs/history.json -o .repos/history.json
go run . -sync -sources .repos/sources.json -previous .repos/history.json -serve localhost:8000
```

Open [the local changelogs](http://localhost:8000/docs/changelogs/). To reuse the snapshot while editing a checkout, pass `-sources .repos/sources.json` without `-sync`.
