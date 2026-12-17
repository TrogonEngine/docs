// Search, copy buttons and the marks in the contents. The pages read the same
// without any of them.
const base = document.body.dataset.base;

// Old /guide/#section bookmarks also have a plain link for readers without JS.
function followBookmark() {
  const target = document.getElementById(location.hash.slice(1));
  if (target?.matches("a.moved")) location.replace(target.href);
}
followBookmark();
addEventListener("hashchange", followBookmark);

for (const pre of document.querySelectorAll("pre")) {
  const b = Object.assign(document.createElement("button"), { type: "button", className: "copy", textContent: "Copy" });
  b.addEventListener("click", async () => {
    const code = pre.querySelector("code") ?? pre;
    try { await navigator.clipboard.writeText(code.innerText); b.textContent = "Copied"; }
    catch { getSelection().selectAllChildren(code); b.textContent = "Press Ctrl+C"; }
    setTimeout(() => (b.textContent = "Copy"), 1600);
  });
  const box = Object.assign(document.createElement("div"), { className: "code" });
  pre.replaceWith(box);
  box.append(pre, b);
}

const menu = document.querySelector(".menu");
document.addEventListener("click", (e) => {
  if (!menu.contains(e.target) || e.target.closest("a")) menu.open = false;
});
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && menu.open) {
    menu.open = false;
    menu.querySelector("summary").focus();
  }
});

// With scripting off, every FAQ answer remains readable and linkable.
const faq = document.querySelector("[data-faq]");
if (faq) {
  const article = faq.querySelector("article");
  article.firstElementChild.after(faq.querySelector(".filter"), faq.querySelector(".empty"));
  for (const title of article.querySelectorAll(":scope > h2")) {
    const group = document.createElement("section");
    group.dataset.group = "";
    title.before(group);
    group.append(title);
    while (group.nextElementSibling?.matches("h3")) {
      const question = group.nextElementSibling;
      const row = document.createElement("details"), summary = document.createElement("summary");
      row.dataset.row = "";
      row.dataset.key = title.textContent;
      group.append(row);
      row.append(summary);
      summary.append(question);
      while (group.nextElementSibling && !group.nextElementSibling.matches("h2,h3")) row.append(group.nextElementSibling);
      row.dataset.key += " " + row.textContent;
      const link = document.createElement("a");
      link.href = "#" + question.id;
      link.textContent = "Link to this answer";
      row.append(link);
    }
  }
}

for (const list of document.querySelectorAll("[data-filter]")) {
  const field = list.querySelector(".filter"), query = field.querySelector("input");
  const rows = [...list.querySelectorAll("[data-row]")];
  const groups = list.querySelectorAll("[data-group]");
  const keys = rows.map(row => ((row.dataset.key || "") + " " + (list === faq ? "" : row.textContent)).toLowerCase());
  const filter = () => {
    const words = query.value.toLowerCase().trim().split(/\s+/);
    rows.forEach((row, i) => { row.hidden = !words.every(word => keys[i].includes(word)); });
    groups.forEach(group => { group.hidden = !group.querySelector("[data-row]:not([hidden])"); });
    list.querySelector(".empty").hidden = rows.some(row => !row.hidden);
  };
  field.hidden = false;
  query.addEventListener("input", filter);
  filter();
  if (list === faq) {
    const reveal = () => {
      const target = document.getElementById(location.hash.slice(1));
      if (!target || !faq.contains(target)) return;
      if (target.closest("[hidden]")) { query.value = ""; filter(); }
      const row = target.closest("details");
      if (row) row.open = true;
      target.scrollIntoView();
    };
    document.addEventListener("click", e => {
      const link = e.target.closest("a");
      if (link && link.href === location.href) reveal();
    });
    addEventListener("hashchange", reveal);
    addEventListener("load", reveal);
  }
}

function responsivePanel(selector, breakpoint) {
  const panel = document.querySelector(selector);
  if (!panel) return;
  const compact = matchMedia(breakpoint);
  const resize = () => {
    panel.open = !compact.matches;
    const current = panel.querySelector('[aria-current="page"]');
    if (current && panel.open) {
      const offset = current.getBoundingClientRect().bottom - panel.getBoundingClientRect().top;
      if (offset > panel.clientHeight) panel.scrollTop += offset - panel.clientHeight / 2;
    }
  };
  resize();
  compact.addEventListener("change", resize);
  panel.addEventListener("click", (e) => {
    if (compact.matches && e.target.closest("a")) panel.open = false;
  });
}
responsivePanel(".side", "(max-width: 58rem)");
responsivePanel(".toc", "(max-width: 72rem)");

const toc = document.querySelector(".toc");
if (toc) {
  const links = new Map([...toc.querySelectorAll("a")].map((a) => [decodeURIComponent(a.hash.slice(1)), a]));
  const heads = [...document.querySelectorAll(".prose [id]")].filter(h => links.has(h.id));
  let now;
  const mark = () => {
    const visible = faq ? heads.filter(h => !h.closest("[hidden]")) : heads;
    let at = visible[0];
    for (const h of visible) if (h.getBoundingClientRect().top < 110) at = h;
    if (innerHeight + scrollY >= document.documentElement.scrollHeight - 2) at = visible.at(-1);
    if (at === now) return;
    links.get(now?.id)?.removeAttribute("aria-current");
    now = at;
    if (!at) return;
    const a = links.get(at.id);
    a.setAttribute("aria-current", "location");
    const section = a.closest("li details");
    if (section && !section.open) section.open = true;
    if (toc.open && getComputedStyle(toc).position === "sticky") {
      const t = toc.getBoundingClientRect(), r = a.getBoundingClientRect();
      if (r.top < t.top || r.bottom > t.bottom) toc.scrollTop += r.top - t.top - t.height / 2;
    }
  };
  faq?.addEventListener("input", mark);
  faq?.addEventListener("toggle", mark, true);
  addEventListener("scroll", mark, { passive: true });
  mark();
}

const box = document.querySelector(".search"), open = document.querySelector(".find");
const input = box.querySelector("input"), hits = box.querySelector("#hits"), none = box.querySelector(".none");
// Keep all links and labels in the generated index. A missing page or
// renamed heading simply drops out, including in partial local builds.
const starters = ["guide/", "editor/", "editor/screens/", "modules/", "editor/project-settings/", "changelogs/"];
const aliases = new Map([
  ["guide/", "guide start starting get getting started quick quickstart beginner setup"],
  ["modules/", "browse directory packages libraries"],
  ["tutorials/", "tutorial examples walkthrough lessons beginner learn"],
  ["guides/", "how how-to tasks"],
  ["faq/", "faq questions answers help troubleshooting"],
  ["tutorials/first-program/", "start create build game go code example first program physics"],
  ["tutorials/menu/", "tutorial list items listview"],
  ["tutorials/headless/", "cpu server headless software render gpu"],
  ["tutorials/replay/", "reproduce failure debug scenario testing"],
  ["guides/performance/", "performance profiling diagnostics"],
  ["guides/packaging/", "shipping distribute packaging"],
  ["assets/#load-during-play", "hot reload hot-reload hotreload"],
  ["editor/#install-studio-with-automatic-updates", "setup installation download update"],
  ["editor/#open-the-example-project", "start launch run sample demo"],
  ["editor/#settings", "preferences prefs config configuration configure options autosave shortcuts"],
  ["editor/#try-live-reload", "hot hot-reload hotreload"],
  ["editor/project-settings/", "configuration configure options profiles plugins"],
  ["editor/#window-controls-and-unsaved-work", "close closing with confirmation save discard quit exit minimize maximize restore button"],
  ["editor/#save-your-work", "autosave automatic saving"],
  ["editor/#recover", "recovery restore crash lost edits journal"],
  ["editor/screens/", "ui designer design screen screens menus hud widgets"],
  ["editor/screens/#auto-layout-and-dpi", "ui screen scale scaling display resolution density responsive hidpi grid"],
  ["editor/screens/#reorder-menu-entries-and-list-items", "ui drag drop drag-and-drop drag/drop move sort rearrange lists row rows grid tile tiles dropdown radio"],
].map(([url, terms]) => [url, terms.split(" ")]));
let index, at = -1;
open.hidden = false;
const show = async () => {
  if (box.open) return;
  menu.open = false;
  box.showModal();
  input.focus();
  input.select();
  if (index) return;
  none.textContent = "Loading documentation…";
  try {
    const res = await fetch(base + "search.json");
    if (!res.ok) throw new Error(res.statusText);
    index = await res.json();
    look();
  } catch { none.textContent = "The search did not load. Check your connection and open it again."; }
};
open.addEventListener("click", show);
addEventListener("keydown", (e) => {
  if (e.target.closest("input, textarea") || e.altKey) return;
  if (e.key === "/" && !e.ctrlKey && !e.metaKey || e.key === "k" && (e.ctrlKey || e.metaKey)) { e.preventDefault(); show(); }
});
box.addEventListener("click", (e) => { if (e.target === box) box.close(); });
const choose = (i) => {
  const all = [...hits.children];
  at = all.length ? (i + all.length) % all.length : -1;
  all.forEach((li, n) => li.setAttribute("aria-selected", n === at));
  all[at]?.scrollIntoView({ block: "nearest" });
  if (at >= 0) input.setAttribute("aria-activedescendant", all[at].id); else input.removeAttribute("aria-activedescendant");
};
const look = () => {
  if (!index) return;
  const words = input.value.toLowerCase().split(/\s+/).filter(Boolean);
  hits.replaceChildren();
  none.textContent = "";
  input.setAttribute("aria-expanded", "false");
  input.removeAttribute("aria-activedescendant");
  at = -1;
  hits.setAttribute("aria-label", words.length ? "Results" : "Suggested pages");
  // Escape only regexp syntax. In Unicode mode, escaping a literal hyphen
  // (as in "anti-aliasing") makes the entire expression invalid.
  const starts = words.map((w) => new RegExp("\\b" + w.replace(/[.*+?^$()|[\]{}\\]/g, "\\$&"), "u"));
  const found = [];
  const archiveTerms = ["version", "versions", "release", "releases", "notes", "changelogs"];
  const add = (title, sub, url, weight, repo, archive = false) => {
    if (!words.length) {
      const i = starters.indexOf(url);
      if (i >= 0) found.push({ title, sub, url, score: -i });
      return;
    }
    const t = title.toLowerCase(), all = t + " " + sub.toLowerCase();
    const terms = aliases.get(url);
    if (!words.every((w) => all.includes(w) || w === repo || terms?.includes(w) || archive && archiveTerms.includes(w))) return;
    if (archive && sub) {
      // The module name alone matches every release. Only show individual
      // notes for a version prefix (with or without v) or prerelease name.
      const version = t.slice(1);
      if (!words.some((w) => version.startsWith(w) || w.length > 1 && (t.startsWith(w) || t.includes("-" + w)))) return;
      // Preserve the index's newest-first order on ties, even for v0.1.10
      // versus v0.1.9. Prefer exact tags and the requested repo (UI vs Game UI).
      const exact = words.includes(t) || words.includes(version);
      found.push({ title, sub, url, score: (exact ? 85 : 55) + (words.includes(repo) ? 10 : 0) });
      return;
    }
    let score = weight;
    // A task in its own guide should beat incidental mentions in roadmaps.
    if (terms && words.some((w, i) => terms.includes(w) || starts[i].test(t))) score += 52;
    if (archive && words.includes(repo)) score += 15;
    if (url === words.join("") + "/") score += 40;
    if (words.length > 1 && t === words.join(" ")) score += 10;
    words.forEach((w, i) => {
      score += t === w || url === w + "/" ? 60 : t.startsWith(w) ? 30 : starts[i].test(t) ? 20 : t.includes(w) ? 8 : 0;
    });
    found.push({ title, sub, url, score: score - title.length / 40 });
  };
  for (const p of index) {
    // A repository's ID may differ from its display name (editor / Studio).
    const [root, module] = p.u.split("/");
    const archive = root === "changelogs", repo = archive ? module : root;
    add(p.t, p.r && p.r !== p.t ? p.r : "", p.u, 25, repo, archive);
    for (const [t, id] of p.h ?? []) add(t, p.r && p.r !== p.t ? p.r + ", " + p.t : p.t, p.u + "#" + encodeURIComponent(id), 0, repo);
  }
  found.sort((a, b) => b.score - a.score);
  // Multiple headings can share a title. Keep the best link for each
  // distinct label, retaining matches from other guides and modules.
  const seen = new Set();
  for (const f of found) {
    const label = f.title + "\n" + f.sub;
    if (seen.has(label)) continue;
    if (seen.size === 12) break;
    const i = seen.size;
    seen.add(label);
    const li = document.createElement("li"), a = document.createElement("a"), b = document.createElement("b"), s = document.createElement("span");
    li.id = "hit" + i;
    li.role = "option";
    a.href = base + f.url;
    a.tabIndex = -1;
    b.textContent = f.title;
    s.textContent = f.sub;
    a.append(b, " ", s);
    li.append(a);
    hits.append(li);
  }
  if (found.length) { input.setAttribute("aria-expanded", "true"); choose(0); }
  else none.textContent = `Nothing about “${input.value.trim()}”. Try a shorter word.`;
};
input.addEventListener("input", look);
input.addEventListener("keydown", (e) => {
  if (e.key === "ArrowDown" || e.key === "ArrowUp") { e.preventDefault(); choose(at + (e.key === "ArrowDown" ? 1 : -1)); }
  if (e.key === "Enter") { e.preventDefault(); hits.children[at]?.firstChild.click(); }
});
hits.addEventListener("click", (e) => { if (e.target.closest("a")) box.close(); });
