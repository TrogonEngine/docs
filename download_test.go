package main

import "testing"

func TestDownloadBody(t *testing.T) {
	const sha = "c0da2c345aaa6584469b6f813b0961411a51ad6c"
	const blob = "https://github.com/TrogonEngine/goffi/blob/" + sha + "/"
	const raw = "https://raw.githubusercontent.com/TrogonEngine/goffi/" + sha + "/"
	for _, tc := range []struct{ name, file, input, want string }{
		{"goffi notes", "CHANGELOG.md",
			"- See [docs/PERFORMANCE.md](docs/PERFORMANCE.md) and [ROADMAP.md](ROADMAP.md).",
			"- See [docs/PERFORMANCE.md](" + blob + "docs/PERFORMANCE.md) and [ROADMAP.md](" + blob + "ROADMAP.md)."},
		{"version file", "changelogs/v1.0.0.md",
			"[**Start**](../docs/start.md?plain=1#install \"Setup\") and [local](./more.md)",
			"[**Start**](" + blob + "docs/start.md?plain=1#install \"Setup\") and [local](" + blob + "changelogs/more.md)"},
		{"image in link", "changelogs/v1.0.0.md",
			"[![chart](<../img/speed chart.png>)](/README.md#chart)",
			"[![chart](<" + raw + "img/speed%20chart.png>)](" + blob + "README.md#chart)"},
		{"multiline", "CHANGELOG.md",
			"[Read\nthis](\n  doc.md\n)",
			"[Read\nthis](\n  " + blob + "doc.md\n)"},
		{"escaped punctuation", "CHANGELOG.md",
			"[See](notes\\).md)",
			"[See](" + blob + "notes%29.md)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := downloadBody("goffi", tc.file, sha, tc.input); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDownloadBodyPreservesOtherMarkdown(t *testing.T) {
	const before = "`[see](file.md)`\n\n```md\n[see](file.md)\n```\n\n" +
		"[website](https://example.org) ![badge](//example.org/x) [mail](mailto:a@example.org) [here](#details) [empty]()\n\n" +
		"[reference][id]\n\n[id]: file.md\n\n"
	const link = "[see](file.md)"
	const want = before + "[see](https://github.com/TrogonEngine/core/blob/main/file.md)"
	if got := downloadBody("core", "CHANGELOG.md", "main", before+link); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
