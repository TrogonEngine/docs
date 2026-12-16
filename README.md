# Trogon website

The source of [trogonengine.github.io](https://trogonengine.github.io): the home page and the guide to every Trogon module.

## Change it

```sh
go run . -serve localhost:8000
go test ./...
```

| File | What it holds |
| --- | --- |
| [content/guide.md](content/guide.md) | The guide. Every heading needs an `{#id}`. |
| [content/crate.go.txt](content/crate.go.txt) | The guide's first program. Run it after changing it. |
| [modules.go](modules.go) | The modules on the home page. Each one needs a section in the guide. |
| [templates](templates) | The pages |
| [static](static) | Styles, script, fonts and pictures |

The tests fail when a link inside the site is broken or a module has no section. A merge to `main` publishes the site.

Keep the details of a module in its own README, and link to them from here.

## Licenses

Inter is under the [SIL Open Font License](static/fonts/OFL.txt). No license has been chosen for the rest yet.
