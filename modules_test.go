package main

import "testing"

// Modules keep their pages when their files live in trogon, whichever way a
// document names them.
func TestModuleFolders(t *testing.T) {
	dir := fixture(t, map[string]string{
		"core/docs/api.md":              "# API\n",
		"core/README.md":                "# Core\n\n[Render](../render/docs/fog.md) [SDK](../docs/modules.md) [Tool](../tools/check.sh) [Issues](../../issues)\n",
		"render/docs/fog.md":            "# Fog\n",
		"trogon/docs/guides/modules.md": "# Modules\n\n[API](../../core/docs/api.md) [Core](../../core) [Code](../../core/app.go)\n",
		"trogon/tools/check.sh":         "",
		"trogon/core/app.go":            "package core",
	})
	lib, err := load(dir, "/docs/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if lib.docs["trogon/core/README.md"] != nil {
		t.Error("core has a second page below trogon")
	}
	core, sdk := lib.docs["core/README.md"], lib.docs["trogon/docs/guides/modules.md"]
	for _, c := range []struct {
		from     *Doc
		to, want string
	}{
		{core, "../render/docs/fog.md", "/docs/render/fog/"},
		{core, "../docs/modules.md", "/docs/trogon/modules/"},
		{core, "../tools/check.sh", github + "trogon/blob/main/tools/check.sh"},
		{core, "../../issues", "../../issues"},
		{core, "docs", github + "trogon/tree/main/core/docs"},
		{sdk, "../../core/docs/api.md", "/docs/core/api/"},
		{sdk, "../../core", "/docs/core/"},
		{sdk, "../../core/app.go", github + "trogon/blob/main/core/app.go"},
		{sdk, github + "trogon/blob/main/core/docs/api.md", "/docs/core/api/"},
		{sdk, github + "core/blob/main/docs/api.md", "/docs/core/api/"},
		{sdk, github + "trogon/tree/main/core", "/docs/core/"},
	} {
		if got := lib.link(c.from, c.to); got != c.want {
			t.Errorf("%s links %s to %s, want %s", c.from.File, c.to, got, c.want)
		}
	}
	if got := core.Source(); got != github+"trogon/blob/main/core/README.md" {
		t.Error("source of core: ", got)
	}
	if got := core.Folder(); got != github+"trogon/tree/main/core" {
		t.Error("folder of core: ", got)
	}
}
