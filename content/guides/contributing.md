# Contribute to the engine

Test two local repositories together, then check each against its published dependencies.

## Set up a workspace {#contribute}

Find the module that [owns the behaviour](https://github.com/TrogonEngine/trogon/blob/main/docs/repositories.md). Write a test that reproduces the problem before changing the implementation.

To work on a shared contract and its consumer, clone the two repositories side by side. For example, test Physics against your local Core checkout in a Go workspace.

```sh
unset GOWORK
mkdir trogon-dev && cd trogon-dev
git clone https://github.com/TrogonEngine/core.git
git clone https://github.com/TrogonEngine/physics.git
go work init ./core ./physics
CGO_ENABLED=0 go test -short ./core/... ./physics/...
```

## Test each module on its own

Before opening a pull request, run each module against its own dependency versions. A workspace can hide a missing requirement.

```sh
(cd core && GOWORK=off CGO_ENABLED=0 go test -short ./...)
(cd physics && GOWORK=off CGO_ENABLED=0 go test -short ./...)
```

If Physics passes only in the workspace, check the Core revision in `physics/go.mod`. Link the two pull requests and update the consumer once its dependency is available. See [Working with the modules](https://github.com/TrogonEngine/trogon/blob/main/docs/modules.md) for a larger workspace.

The [roadmap](https://github.com/TrogonEngine/trogon/blob/main/docs/roadmap.md) lists open work. There is also a [plan for the authoring tools in Portuguese](https://github.com/TrogonEngine/trogon/blob/main/docs/authoring.pt-BR.md).

## Licenses {#licenses}

The forks, Audio3D, Characters, Game UI, Procedural and Worlds are MIT. The other modules, the SDK and Waterworks have no license yet, so ask before you reuse their code.

The fonts are under the SIL Open Font License. The trogon illustration was made with OpenAI Imagegen.
