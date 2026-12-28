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
    ["headless render", "tutorials/headless/"],
    ["ui", "ui/"],
    ["studio settings", "editor/getting-started/#settings"],
    ["project settings", "editor/project-settings/"],
    ["editor preferences", "editor/getting-started/#settings"],
    ["hot reload", "editor/getting-started/#try-live-reload"],
    ["assets hot reload", index.some((p) => p.u === "assets/guide/") ? "assets/guide/#load-during-play" : "assets/#load-during-play"],
    ["unsaved work", "editor/getting-started/#window-controls-and-unsaved-work"],
    ["close confirmation", "editor/getting-started/#window-controls-and-unsaved-work"],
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
  assert.ok(physics.some((link) => link.startsWith("physics/getting-started/#")));
  assert.ok(!physics.some((link) => link.startsWith("changelogs/physics/v")));
  assert.equal((await search("audio3d"))[0], "audio3d/");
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
  const anchor = "relative-layout-and-spacing";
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
  await page.waitForURL(base + "tutorials/waterworks/");
  await page.locator(".side > summary").click();
  assert.equal(await page.locator('.side [aria-current="page"]').textContent(), "Play Waterworks");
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
  // Let the answer link finish revealing its target before hiding it with a new filter.
  await Promise.all([
    page.evaluate(() => new Promise(resolve => window.addEventListener("hashchange", () => resolve(), { once: true }))),
    question.locator("a").last().click(),
  ]);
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
  const start = page.locator(".track:visible .start");
  assert.equal(await start.getAttribute("href"), "/docs/play/canopy-flight/");
  await tabs.first().press("ArrowRight");
  assert.equal(await start.getAttribute("href"), "/docs/editor/screens/#lists-for-game-screens");
  await tabs.nth(1).press("ArrowRight");
  assert.equal(await start.getAttribute("href"), "/docs/tutorials/waterworks/");
  await tabs.nth(2).press("End");
  assert.equal(await start.getAttribute("href"), "/docs/tutorials/headless/#render-a-sunlit-room");
  await tabs.last().press("ArrowRight");
  assert.equal(await start.getAttribute("href"), "/docs/play/canopy-flight/");
  await page.emulateMedia({ colorScheme: "light" });
  await page.locator(".theme").click();
  await page.goto(base + "editor/getting-started/");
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

test("compare the Field guide at three display scales", async (t) => {
  const { page, errors } = await preview(t);
  await page.setViewportSize({ width: 320, height: 760 });
  await page.goto("https://docs.test/docs/guides/responsive-ui/");
  const previewer = page.getByRole("group", { name: "Display scale" });
  const active = previewer.locator("img:visible");
  const check = async (scale, width) => {
    assert.ok(await previewer.getByRole("radio", { name: scale }).isChecked());
    assert.equal(await active.count(), 1);
    assert.equal(await active.evaluate(async img => {
      await img.decode();
      return img.naturalWidth;
    }), width);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  };
  await check("100%", 2560);
  await previewer.getByRole("radio", { name: "100%" }).press("ArrowRight");
  await check("150%", 1706);
  await previewer.locator('label[for="dpi200"]').click();
  await check("200%", 1280);
  await previewer.getByRole("button", { name: /Enlarge image: 200%/ }).click();
  assert.equal(await page.locator(".viewer img").getAttribute("src"), "/docs/img/trail-640x360.webp");
  await page.keyboard.press("Escape");
  assert.deepEqual(errors, []);
});

test("trace both scenes with WebAssembly, save a frame and cancel a render", async (t) => {
  const { page, errors } = await preview(t);
  await page.goto("https://docs.test/docs/tutorials/headless/#render-a-sunlit-room");
  const room = page.locator('[data-scene="room"]');
  const lighting = page.locator('[data-scene="lighting"]');
  const render = async demo => {
    await demo.getByRole("button", {name: "Run in browser"}).click();
    await demo.getByText("320 × 180 · 16/16 samples").waitFor({ timeout: 60000 });
    return demo.locator("canvas").evaluate(canvas => {
      const pixels = canvas.getContext("2d").getImageData(0,0,320,180).data;
      return pixels.reduce((sum,c,i) => i%4 === 3 ? sum : sum+c, 0);
    });
  };
  const first = await render(room);
  assert.ok(first > 0);
  const download = page.waitForEvent("download");
  await room.getByText("Save PNG").click();
  const png = await download;
  assert.equal(png.suggestedFilename(), "room-traced.png");
  assert.equal(readFileSync(await png.path()).readUInt32BE(16), 320);
  await room.getByLabel("Light size").selectOption("0");
  assert.notEqual(await render(room), first);
  await room.getByLabel("Quality").selectOption("1280");
  await room.getByText("Run in browser").click();
  await room.getByText("Stop", {exact:true}).click();
  assert.equal(await room.locator("output").innerText(), "Stopped");
  await page.setViewportSize({width: 375, height: 800});
  assert.notEqual(await render(lighting), first);
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  assert.deepEqual(errors, []);
});

test("keep the reference image on download failure and retry with a generic MIME type", async t => {
  const { page, errors } = await preview(t);
  await page.goto("https://docs.test/docs/tutorials/headless/");
  const demo = page.locator('[data-scene="lighting"]');
  const run = demo.getByRole("button", {name: "Run in browser"});
  const built = process.env.DOCS_PUBLIC || join(__dirname, "..", "public");
  let attempts = 0;
  await page.route("**/trace.wasm", route => {
    if (++attempts === 1) return route.fulfill({status: 503});
    return route.fulfill({path: join(built, "trace.wasm"), contentType: "application/octet-stream"});
  });
  await run.click();
  await demo.getByText(/Could not run WebAssembly/).waitFor();
  assert.ok(await demo.locator("img").isVisible());
  await run.click();
  await demo.getByText("320 × 180 · 16/16 samples").waitFor({timeout: 60000});
  assert.ok(await demo.locator("canvas").isVisible());
  assert.deepEqual(errors, []);
});

test("single and multi-worker previews match and share one download per render", async t => {
  const { page, errors } = await preview(t);
  let downloads = 0;
  page.on("request", request => {
    if (request.url().endsWith("/trace.wasm")) downloads++;
  });
  await page.goto("https://docs.test/docs/tutorials/headless/");
  const demo = page.locator('[data-scene="room"]');
  const render = async cores => {
    await page.evaluate(value => Object.defineProperty(navigator, "hardwareConcurrency", {
      value, configurable: true
    }), cores);
    const workers = [];
    const track = worker => workers.push(worker);
    page.on("worker", track);
    await demo.getByText("Run in browser").click();
    await demo.getByText("320 × 180 · 16/16 samples").waitFor({timeout: 60000});
    page.off("worker", track);
    assert.equal(workers.length, cores === 1 ? 1 : 4);
    return demo.locator("canvas").evaluate(canvas => canvas.toDataURL());
  };
  const first = await render(1);
  assert.equal(await render(8), first);
  assert.equal(downloads, 2);
  assert.deepEqual(errors, []);
});

test("Canopy Flight links to a lightweight fallback without WebGPU", async (t) => {
  const { page, errors } = await preview(t);
  await page.addInitScript(() => Object.defineProperty(navigator, "gpu", {
    value: location.search ? { requestAdapter: async () => ({ info: { isFallbackAdapter: true } }) } : undefined,
  }));
  const downloads = [];
  page.on("request", request => {
    if (request.url().includes(".wasm")) downloads.push(request.url());
  });
  await page.getByRole("link", { name: /Play in browser/ }).click();
  await page.getByText(/This game needs WebGPU/).waitFor();
  assert.deepEqual(downloads, []);
  await page.getByRole("link", { name: "Fast", exact: true }).click();
  await page.getByText(/This game needs WebGPU/).waitFor();
  assert.deepEqual(downloads, []);
  await page.getByRole("link", { name: /Fly on desktop/ }).click();
  await page.getByRole("link", { name: /Play Canopy Flight in your browser/ }).waitFor();
  assert.deepEqual(errors, []);
});

test("Canopy Flight keeps the poster visible until GPU warmup completes", async (t) => {
  const { page, errors } = await preview(t);
  await page.addInitScript(() => Object.defineProperty(navigator, "gpu", {
    value: { requestAdapter: async () => ({ info: {} }) },
  }));
  await page.route("**/wasm_exec.js", route => route.fulfill({
    contentType: "text/javascript",
    body: "globalThis.Go = class { run() { window.started = this.argv; } };",
  }));
  await page.route("**/canopy.wasm?*", route => route.fulfill({
    contentType: "application/wasm",
    body: Buffer.from([0, 97, 115, 109, 1, 0, 0, 0]),
  }));
  await page.getByRole("link", { name: /Play in browser/ }).click();
  await page.waitForFunction(() => window.started);
  const poster = page.locator(".flight-game img");
  assert.equal(await poster.isVisible(), true);
  await page.evaluate(() => window.dispatchEvent(new Event("canopy-ready")));
  assert.equal(await poster.isHidden(), true);
  assert.equal(await page.evaluate(() => document.activeElement.tagName), "CANVAS");
  for (const [name, flags] of [
    ["Quality", ["-aa", "taa4x"]],
    ["Balanced", ["-aa", "taa", "-upscale", "fsr1"]],
    ["Fast", ["-fast"]],
  ]) {
    const link = page.getByRole("link", { name, exact: true });
    if (name !== "Quality") await link.click();
    await page.waitForFunction(() => Array.isArray(window.started));
    assert.equal(await link.getAttribute("aria-current"), "page");
    assert.deepEqual(await page.evaluate(() => window.started),
      ["canopy-flight", "-offline", ...flags, "-width", "800", "-height", "450"]);
  }
  assert.deepEqual(errors, []);
});
