# Update the engine

Check the version your game uses, update it and verify that replays still pass.

## Check installed versions {#versions}

These docs follow each repository’s `main` branch. From your game’s Go module, run `go list -m all` and compare the selected versions with the [changelogs](https://trogonengine.github.io/docs/changelogs/). Before 1.0, releases can change APIs and file formats.

## Update one dependency

The engine modules are folders of Trogon and share its version. To try the latest tagged version in a clean checkout, run these commands.

```sh
go get github.com/trogonengine/trogon@latest
go mod tidy
git diff -- go.mod go.sum
```

Check for changes to other dependencies too. Some [platform libraries](https://trogonengine.github.io/docs/guides/modules/#forks) use different tagging conventions.

## Verify the result

Run your tests and [replay your scenarios](https://trogonengine.github.io/docs/tutorials/replay/). If a state hash changed, inspect the first changed tick before accepting the new baseline.

If your game still imports the separate modules, such as `github.com/trogonengine/core`, change those paths to `github.com/trogonengine/trogon/foundation/core` and run `go mod tidy`.

Trogon adopts a new version of a fork only after its tests and the Waterworks routes pass. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/guides/versions.md) or [configure updates for Studio](https://trogonengine.github.io/docs/guides/studio-settings/).
