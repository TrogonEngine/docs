// Search, copy buttons and the marks in the contents. The pages read the same
// without any of them.
const base = document.body.dataset.base;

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

const side = document.querySelector(".side");
if (side) {
  const small = matchMedia("(max-width: 62rem)");
  const fit = () => (side.open = !small.matches);
  fit();
  small.addEventListener("change", fit);
  const here = side.querySelector("[aria-current]");
  if (here && !small.matches) side.scrollTop = here.getBoundingClientRect().top - side.getBoundingClientRect().top - side.clientHeight / 3;
}

const toc = document.querySelector(".toc");
if (toc) {
  const links = new Map([...toc.querySelectorAll("a")].map((a) => [decodeURIComponent(a.hash.slice(1)), a]));
  const heads = [...document.querySelectorAll(".prose [id]")].filter((h) => links.has(h.id));
  let now;
  const mark = () => {
    let at = heads[0];
    for (const h of heads) if (h.getBoundingClientRect().top < 130) at = h;
    if (innerHeight + scrollY >= document.documentElement.scrollHeight - 2) at = heads.at(-1);
    if (!at || at === now) return;
    links.get(now?.id)?.removeAttribute("aria-current");
    now = at;
    const a = links.get(at.id);
    a.setAttribute("aria-current", "true");
    const t = toc.getBoundingClientRect(), r = a.getBoundingClientRect();
    if (r.top < t.top + 30 || r.bottom > t.bottom - 30) toc.scrollTop += r.top - t.top - t.height / 2;
  };
  addEventListener("scroll", mark, { passive: true });
  mark();
}

const box = document.querySelector(".search"), open = document.querySelector(".find");
const input = box.querySelector("input"), hits = box.querySelector("#hits"), none = box.querySelector(".none");
let index, at = -1;
open.hidden = false;
const show = async () => {
  if (box.open) return;
  box.showModal();
  input.select();
  if (index) return;
  try {
    index = await (await fetch(base + "search.json")).json();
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
  const words = input.value.toLowerCase().split(/\s+/).filter(Boolean);
  hits.replaceChildren();
  none.textContent = "";
  input.setAttribute("aria-expanded", "false");
  input.removeAttribute("aria-activedescendant");
  at = -1;
  if (!index || !words.length) return;
  // Escape only regexp syntax. In Unicode mode, escaping a literal hyphen
  // (as in "anti-aliasing") makes the entire expression invalid.
  const starts = words.map((w) => new RegExp("\\b" + w.replace(/[.*+?^$()|[\]{}\\]/g, "\\$&"), "u"));
  const found = [];
  const archiveTerms = ["version", "versions", "release", "releases", "notes", "changelogs"];
  const add = (title, sub, url, weight, repo, archive = false) => {
    const t = title.toLowerCase(), all = t + " " + sub.toLowerCase();
    if (!words.every((w) => all.includes(w) || w === repo || archive && archiveTerms.includes(w))) return;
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
  for (const [i, f] of found.slice(0, 12).entries()) {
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
