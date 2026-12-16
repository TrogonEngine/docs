// Copy buttons, the current section in the contents, and a closed table of
// contents on small screens. The site works without any of them.
for (const pre of document.querySelectorAll("pre")) {
  const b = document.createElement("button");
  b.type = "button";
  b.className = "copy";
  b.textContent = "Copy";
  b.addEventListener("click", async () => {
    const code = pre.querySelector("code").innerText;
    try { await navigator.clipboard.writeText(code); b.textContent = "Copied"; }
    catch { b.textContent = "Press Ctrl+C"; getSelection().selectAllChildren(pre.querySelector("code")); }
    setTimeout(() => (b.textContent = "Copy"), 1600);
  });
  const box = document.createElement("div");
  box.className = "code";
  pre.replaceWith(box);
  box.append(pre, b);
}
const toc = document.querySelector(".toc");
if (toc) {
  const small = matchMedia("(max-width: 60rem)");
  const fit = () => (toc.open = !small.matches);
  fit();
  small.addEventListener("change", fit);
  toc.addEventListener("click", (e) => { if (e.target.closest("a") && small.matches) toc.open = false; });
  const links = new Map([...toc.querySelectorAll("a")].map((a) => [a.hash.slice(1), a]));
  const heads = [...document.querySelectorAll(".prose [id]")].filter((h) => links.has(h.id));
  let now;
  const mark = () => {
    let at = heads[0];
    for (const h of heads) if (h.getBoundingClientRect().top < 120) at = h;
    if (innerHeight + scrollY >= document.body.scrollHeight - 2) at = heads.at(-1);
    if (at === now) return;
    now = at;
    for (const a of links.values()) a.removeAttribute("aria-current");
    const a = links.get(at.id);
    a.setAttribute("aria-current", "true");
    const t = toc.getBoundingClientRect(), r = a.getBoundingClientRect();
    if (!small.matches && (r.top < t.top + 40 || r.bottom > t.bottom - 40)) toc.scrollTop += r.top - t.top - t.height / 2;
  };
  addEventListener("scroll", mark, { passive: true });
  mark();
}
