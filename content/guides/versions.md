# Update a module

Check the versions your game uses, update one dependency and verify that replays still pass.

## Check installed versions {#versions}

These docs follow each repository’s `main` branch. From your game’s Go module, run `go list -m all` and compare the selected versions with the [changelogs](https://trogonengine.github.io/docs/changelogs/). Before 1.0, releases can change APIs and file formats.

## Update one dependency

Each module has its own tags. For example, to try the latest tagged version of Physics in a clean checkout, run these commands.

```sh
go get github.com/trogonengine/physics@latest
go mod tidy
git diff -- go.mod go.sum
```

Check for changes to other dependencies too. Some [platform libraries](https://trogonengine.github.io/docs/guides/modules/#forks) use different tagging conventions.

## Verify the result

Run your tests and [replay your scenarios](https://trogonengine.github.io/docs/tutorials/replay/). If a state hash changed, inspect the first changed tick before accepting the new baseline.

The SDK adopts a module version only after its tests and the Waterworks routes pass. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md) or [configure updates for Studio](https://trogonengine.github.io/docs/guides/studio-settings/).
