// Run after building public/ with Playwright and its Chromium installed:
// node --test tests/search.test.cjs
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const test = require("node:test");
const { chromium } = require("playwright");

test("module, changelog and version searches", async (t) => {
  const root = join(__dirname, "..");
  const index = JSON.parse(readFileSync(join(root, "public/search.json"), "utf8"));
  const browser = await chromium.launch();
  t.after(() => browser.close());
  const page = await browser.newPage();
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  // Use the actual built index and pages, but exercise the source JS even
  // when a local edit has not yet been copied to public/.
  await page.route("**/*", (route) => {
    const url = new URL(route.request().url());
    if (url.origin !== "https://docs.test" || !url.pathname.startsWith("/docs/")) return route.abort();
    const file = url.pathname.slice(6) + (url.pathname.endsWith("/") ? "index.html" : "");
    return route.fulfill({ path: join(root, file === "site.js" ? "static" : "public", file) });
  });
  await page.goto("https://docs.test/docs/");
  await page.keyboard.press("/");
  const input = page.getByRole("combobox");
  const links = page.locator("#hits a");
  const search = async (text) => {
    await input.fill(text);
    return links.evaluateAll((items) => items.map((a) => a.pathname.slice(6) + a.hash));
  };
  await input.fill("physics");
  await links.first().waitFor();
  const physics = await search("physics");
  assert.equal(physics[0], "physics/");
  assert.ok(physics.includes("changelogs/physics/"));
  assert.ok(physics.some((link) => link.startsWith("physics/#")));
  assert.ok(!physics.some((link) => link.startsWith("changelogs/physics/v")));
  assert.equal((await search("gameui"))[0], "gameui/");
  assert.equal((await search("editor"))[0], "editor/");
  assert.equal((await search("editor versions"))[0], "changelogs/editor/");
  assert.equal((await search("release notes"))[0], "changelogs/");
  assert.equal((await search("physics versions"))[0], "changelogs/physics/");
  const alpha = index.find((p) => p.u.startsWith("changelogs/physics/") && p.t.includes("-alpha."));
  assert.equal((await search("physics " + alpha.t))[0], alpha.u);

  // Archive entries are already ordered by semantic version, newest first.
  const releases = index.filter((p) => p.u.startsWith("changelogs/ui/v0.1."));
  assert.ok(releases.length > 12);
  assert.deepEqual(await search("ui 0.1"), releases.slice(0, 12).map((p) => p.u));
  // An exact tag must beat a newer tag with the same prefix.
  const target = releases.find((p, i) => releases.slice(0, i).some((q) => q.t.startsWith(p.t)));
  assert.ok(target);
  assert.equal((await search("ui " + target.t))[0], target.u);
  assert.equal((await search("ui " + target.t.slice(1)))[0], target.u);
  assert.equal(await input.getAttribute("aria-activedescendant"), "hit0");
  await input.press("ArrowDown");
  assert.equal(await input.getAttribute("aria-activedescendant"), "hit1");
  await input.press("ArrowUp");
  await input.press("Enter");
  await page.waitForURL("https://docs.test/docs/" + target.u);
  await page.keyboard.press("Control+k");
  await input.waitFor();
  await input.press("Escape");
  assert.equal(await page.getByRole("dialog").count(), 0);
  assert.deepEqual(errors, []);
});
