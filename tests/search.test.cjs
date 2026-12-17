// Run after building public/ with Playwright and its Chromium installed:
// node --test tests/search.test.cjs
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const test = require("node:test");
const { chromium } = require("playwright");

async function preview(t) {
  const root = join(__dirname, "..");
  const built = process.env.DOCS_PUBLIC || join(root, "public");
  const index = JSON.parse(readFileSync(join(built, "search.json"), "utf8"));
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
    return route.fulfill({ path: join(file === "site.js" ? join(root, "static") : built, file) });
  });
  page.setDefaultTimeout(5000);
  await page.goto("https://docs.test/docs/");
  return { page, index, errors };
}

test("suggestions, task searches and version lookup", async (t) => {
  const { page, index, errors } = await preview(t);
  await page.keyboard.press("/");
  const input = page.getByRole("combobox");
  const links = page.locator("#hits a");
  const search = async (text) => {
    await input.fill(text);
    return links.evaluateAll((items) => items.map((a) => a.pathname.slice(6) + a.hash));
  };
  await links.first().waitFor();
  const starters = ["guide/", "editor/", "editor/screens/", "modules/", "editor/project-settings/", "changelogs/"];
  assert.deepEqual(await search(""), starters.filter((url) => index.some((p) => p.u === url)));
  assert.equal(await input.getAttribute("aria-activedescendant"), "hit0");
  await input.press("ArrowUp");
  assert.equal(await input.getAttribute("aria-activedescendant"), "hit" + (await links.count() - 1));
  for (const [query, expected] of [
    ["getting started", "guide/"],
    ["guide", "guide/"],
    ["tutorials", "tutorials/"],
    ["guides", "guides/"],
    ["faq", "faq/"],
    ["first program", "tutorials/first-program/"],
    ["menu tutorial", "tutorials/menu/"],
    ["headless render", "tutorials/headless/"],
    ["ui", "ui/"],
    ["studio settings", "editor/#settings"],
    ["project settings", "editor/project-settings/"],
    ["editor preferences", "editor/#settings"],
    ["hot reload", "editor/#try-live-reload"],
    ["assets hot reload", "assets/#load-during-play"],
    ["unsaved work", "editor/#window-controls-and-unsaved-work"],
    ["close confirmation", "editor/#window-controls-and-unsaved-work"],
    ["drag and drop", "editor/screens/#reorder-menu-entries-and-list-items"],
    ["reorder list", "editor/screens/#reorder-menu-entries-and-list-items"],
    ["screen scaling", "editor/screens/#auto-layout-and-dpi"],
    ["DPI", "editor/screens/#auto-layout-and-dpi"],
  ]) {
    assert.equal((await search(query))[0], expected, query);
    const labels = await links.allTextContents();
    assert.equal(new Set(labels).size, labels.length);
  }
  assert.deepEqual(await search("no-such-thing[+"), []);
  assert.equal(await input.getAttribute("aria-expanded"), "false");
  assert.equal(await input.getAttribute("aria-activedescendant"), null);
  const physics = await search("physics");
  assert.equal(physics[0], "physics/");
  assert.ok(physics.includes("changelogs/physics/"));
  assert.ok(physics.some((link) => link.startsWith("physics/#")));
  assert.ok(!physics.some((link) => link.startsWith("changelogs/physics/v")));
  assert.equal((await search("gameui"))[0], "gameui/");
  assert.equal((await search("editor"))[0], "editor/");
  assert.equal((await search("editor versions"))[0], "changelogs/editor/");
  assert.equal((await search("ui versions"))[0], "changelogs/ui/");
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
  await links.first().waitFor();
  await input.fill("drag/drop");
  await input.press("Enter");
  await page.waitForURL("https://docs.test/docs/editor/screens/#reorder-menu-entries-and-list-items");
  await page.locator("#reorder-menu-entries-and-list-items").waitFor();
  await page.keyboard.press("Control+k");
  await input.waitFor();
  await input.press("Escape");
  assert.equal(await page.getByRole("dialog").count(), 0);
  assert.deepEqual(errors, []);
});

test("follow a task from a phone, switch to desktop, and filter reference pages", async (t) => {
  const { page, errors } = await preview(t);
  const checkWidth = async () => assert.equal(await page.evaluate(() =>
    document.documentElement.scrollWidth > innerWidth), false, page.url());
  for (const width of [320, 390, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 800 });
    await checkWidth();
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await page.locator(".shortcuts a").first().click();
  const anchor = "reorder-menu-entries-and-list-items";
  await page.waitForURL("https://docs.test/docs/editor/screens/#" + anchor);
  const heading = page.locator("#" + anchor);
  const aboveBar = () => heading.evaluate(h => {
    const y = h.getBoundingClientRect().top;
    return y >= document.querySelector(".bar").getBoundingClientRect().bottom && y < innerHeight;
  });
  assert.ok(await aboveBar());
  await checkWidth();
  await page.evaluate(() => scrollTo(0, 0));
  await page.locator(".toc > summary").click();
  await page.locator('.toc a[href="#auto-layout-and-dpi"]').click();
  await page.waitForURL("**/screens/#auto-layout-and-dpi");
  assert.equal(await page.locator(".toc").getAttribute("open"), null);
  await page.locator(".side > summary").click();
  await page.locator('.side a[aria-current="page"]').waitFor();
  await page.setViewportSize({ width: 1360, height: 800 });
  await page.locator(".toc nav").waitFor();
  assert.equal(await page.locator(".side nav a").first().textContent(), "Overview");
  await page.setViewportSize({ width: 375, height: 800 });
  await page.locator(".menu summary").click();
  await page.locator(".menu a", {hasText: "Modules"}).click();
  await page.waitForURL("**/modules/");
  const field = page.locator(".filter input");
  await field.fill("editor");
  assert.ok(await page.locator('main a[href="/docs/editor/"]').isVisible());
  await field.fill("nothing-[matches]");
  assert.ok(await page.locator(".empty").isVisible());
  await field.fill("");
  assert.ok(await page.locator("[data-group]:visible").count() >= 7);
  await checkWidth();
  await page.locator(".menu summary").click();
  await page.locator(".menu a", {hasText: "Changelogs"}).click();
  await field.fill("physics");
  await page.locator('td a[href="/docs/changelogs/physics/"]').click();
  await field.fill("alpha");
  assert.ok(await page.locator(".releases li:visible").count() > 0);
  await checkWidth();
  assert.deepEqual(errors, []);
});

test("tutorial navigation, guide filters, answer links and old bookmarks", async (t) => {
  const { page, errors } = await preview(t);
  const base = "https://docs.test/docs/";
  await page.setViewportSize({ width: 390, height: 800 });
  await page.locator('.launch a[href="/docs/tutorials/"]').click();
  await page.locator('.paths a[href="/docs/tutorials/studio/"]').click();
  await page.locator('a[rel="next"]').click();
  await page.waitForURL(base + "tutorials/menu/");
  await page.locator(".side > summary").click();
  assert.equal(await page.locator('.side [aria-current="page"]').textContent(), "Build and reorder a game menu");
  await page.locator(".menu summary").click();
  await page.locator('.menu a[href="/docs/guides/"]').click();
  const filter = page.getByRole("searchbox");
  await filter.fill("DPI");
  assert.equal(await page.locator("[data-row]:visible a").getAttribute("href"), "/docs/guides/responsive-ui/");
  await filter.fill("no such guide");
  assert.ok(await page.locator(".empty").isVisible());

  await page.goto(base + "faq/#why-does-my-grid-lose-columns-at-higher-dpi");
  assert.match(await page.locator("[data-faq] details[open] p").innerText(), /AutoGrid/);
  await filter.fill("GOWORK");
  assert.equal(await page.locator("[data-faq] [data-group]:visible").count(), 1);
  const question = page.locator("[data-faq] details:visible");
  await question.locator("summary").press("Enter");
  assert.equal(await question.locator("a").last().getAttribute("href"), "#why-is-go-using-a-different-checkout");
  await question.locator("a").last().click();
  await filter.fill("no such question");
  assert.ok(await page.locator(".empty").isVisible());
  await page.keyboard.press("Tab");
  await page.locator(".find").click();
  const input = page.getByRole("combobox");
  await input.fill("how do I recover edits after a crash");
  await page.locator("#hits a").first().click();
  await page.waitForURL(base + "faq/#how-do-i-recover-edits-after-a-crash");
  await page.locator("[data-faq] details[open]:has(#how-do-i-recover-edits-after-a-crash) p").waitFor();
  assert.equal(await filter.inputValue(), "");
  assert.match(await page.locator("[data-faq] details:has(#how-do-i-recover-edits-after-a-crash)").innerText(), /-recover/);

  await page.goto(base + "guide/#physics");
  await page.waitForURL(base + "guides/modules/#physics");
  await page.goto(base + "guide/");
  await page.evaluate(() => { location.hash = "play"; });
  await page.waitForURL(base + "tutorials/waterworks/#play");
  assert.deepEqual(errors, []);
});

test("switch examples and themes, open a manual section and enlarge its screenshot", async (t) => {
  const { page, errors } = await preview(t);
  const base = "https://docs.test/docs/";
  const tabs = page.getByRole("tab");
  await tabs.first().press("ArrowRight");
  const start = page.locator(".track:visible .start");
  assert.equal(await start.getAttribute("href"), "/docs/tutorials/waterworks/");
  await tabs.nth(1).press("End");
  assert.equal(await start.getAttribute("href"), "/docs/tutorials/headless/");
  await tabs.last().press("ArrowRight");
  assert.equal(await start.getAttribute("href"), "/docs/tutorials/menu/");
  await page.emulateMedia({ colorScheme: "light" });
  await page.locator(".theme").click();
  await page.goto(base + "editor/");
  assert.equal(await page.locator("html").getAttribute("data-theme"), "dark");
  const chapters = page.locator("details.chapter");
  assert.ok(await chapters.count() > 3);
  await page.locator(".expand-all").click();
  assert.equal(await page.locator("details.chapter[open]").count(), await chapters.count());
  await page.getByRole("button", {name: "Collapse all sections"}).click();
  assert.equal(await page.locator("details.chapter[open]").count(), 0);
  await page.locator('.toc a[href="#manage-updates"]').click();
  await page.locator(".chapter[open] #manage-updates").waitFor();
  await page.setViewportSize({ width: 375, height: 840 });
  await page.goto(base + "editor/screens/#reorder-menu-entries-and-list-items");
  const image = page.locator(".zoom:has(img[src$='reorder.png'])");
  await image.click();
  const fullSize = page.locator(".viewer img");
  assert.ok(await fullSize.evaluate(img => img.offsetWidth > innerWidth));
  await page.keyboard.press("Escape");
  await fullSize.waitFor({state: "detached"});
  await page.goto(base + "tutorials/headless/");
  const wrap = page.locator(".wrap:visible").first();
  await wrap.click();
  assert.ok(await page.locator(".wrapped").evaluate(el => el.scrollWidth <= el.clientWidth + 1));
  await page.locator('.wrap[aria-pressed="true"]').click();
  assert.equal(await page.locator(".wrapped").count(), 0);
  assert.deepEqual(errors, []);
});

test("reorder the practice list by drag, keyboard or one step at a time", async (t) => {
  const { page, errors } = await preview(t);
  await page.setViewportSize({ width: 390, height: 850 });
  await page.locator(".track:visible .start").click();
  const demo = page.locator(".practice");
  const pine = demo.locator(".chosen .grip");
  const position = () => demo.locator(".grip").evaluateAll(items => items.findIndex(item => item.textContent === "Pine Ridge"));
  assert.equal(await position(), 0);
  await pine.press("Alt+ArrowDown");
  assert.equal(await position(), 1);
  await demo.getByRole("button", {name:"Move Pine Ridge up"}).click();
  assert.equal(await position(), 0);
  await page.evaluate(() => document.fonts.ready);
  const from = await pine.boundingBox();
  const to = await demo.locator(".grip").last().boundingBox();
  await page.mouse.move(from.x + 30, from.y + 15);
  await page.mouse.down();
  await page.mouse.move(to.x + 30, to.y + to.height - 6, {steps: 6});
  await page.mouse.up();
  assert.equal(await position(), 3);
  assert.match(await demo.locator("output").innerText(), /Done!.*index 3/);
  await demo.getByRole("button", {name:"Reset"}).click();
  assert.equal(await position(), 0);
  await page.mouse.move(from.x + 30, from.y + 15);
  await page.mouse.down();
  await page.mouse.move(to.x + 30, to.y + to.height - 6, {steps: 4});
  await page.keyboard.press("Escape");
  await page.mouse.up();
  assert.equal(await position(), 0);
  assert.deepEqual(errors, []);
});
