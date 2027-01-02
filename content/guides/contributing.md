# Contribute to the engine

Build the engine from one checkout, and use a workspace when a change reaches a fork.

## Set up a checkout {#contribute}

Find the folder that [owns the behaviour](https://github.com/TrogonEngine/trogon/blob/main/docs/guides/repositories.md). Write a test that reproduces the problem before changing the implementation.

Every engine module is a folder of Trogon, so one checkout and one pull request can change a contract and its consumers.

```sh
unset GOWORK
git clone https://github.com/TrogonEngine/trogon.git
cd trogon
CGO_ENABLED=0 go test -short ./foundation/core/... ./simulation/physics/...
```

## Change a fork {#test-each-module-on-its-own}

The forks have their own repositories. To test the engine against your local copy of one, clone it beside Trogon and make a workspace in the folder above.

```sh
cd ..
git clone https://github.com/TrogonEngine/canvas.git
go work init ./trogon ./canvas
(cd trogon && CGO_ENABLED=0 go test -short ./authoring/editor/...)
```

Before opening a pull request, run each repository against its published dependencies with `GOWORK=off`. A workspace can hide a missing requirement. Merge the fork first, then update its version in Trogon's `go.mod`. See [Working with the modules](https://github.com/TrogonEngine/trogon/blob/main/docs/guides/modules.md).

The [roadmap](https://github.com/TrogonEngine/trogon/blob/main/docs/plans/roadmap.md) lists open work. There is also a [plan for the authoring tools](https://github.com/TrogonEngine/trogon/blob/main/docs/plans/authoring.md).

## Licenses {#licenses}

The forks, Audio3D, Characters, Procedural and Worlds are MIT. The other modules, the SDK and Waterworks have no license yet, so ask before you reuse their code.

The fonts are under the SIL Open Font License. The trogon illustration was made with OpenAI Imagegen.
