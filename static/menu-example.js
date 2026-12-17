// A local exercise for the menu tutorial. Keep the selected item by identity
// while its position changes, just as a static ListView does in Studio.
const practice = document.querySelector(".practice");
const list = practice.querySelector("ol");
const initial = Array.from(list.children);
const selected = initial[0];
const report = practice.querySelector("output");
const reset = practice.querySelector("button");
let drag;

function refresh() {
  const order = Array.from(list.children);
  const index = order.indexOf(selected);
  report.textContent = (index === order.length - 1 ? "Done! " : "") + "Pine Ridge is selected · index " + index;
  order.forEach((row, i) => {
    row.querySelector(".up").setAttribute("aria-disabled", i === 0);
    row.querySelector(".down").setAttribute("aria-disabled", i === order.length - 1);
  });
}

function move(row, before, control) {
  if (before === row || before === row.nextElementSibling) return;
  list.insertBefore(row, before);
  control.focus({ preventScroll: true });
  refresh();
}

function step(row, down, control) {
  const sibling = down ? row.nextElementSibling : row.previousElementSibling;
  if (sibling) move(row, down ? sibling.nextElementSibling : sibling, control);
}

function cancel() {
  if (!drag) return;
  drag.row.classList.remove("dragging");
  list.style.removeProperty("--drop");
  drag = undefined;
}

for (const row of initial) {
  const name = row.textContent;
  row.textContent = "";
  const grip = document.createElement("button");
  grip.className = "grip";
  grip.textContent = name;
  grip.setAttribute("aria-label", name + ". Use Alt and the up or down arrow to move.");
  row.classList.toggle("chosen", row === selected);
  row.append(grip);
  for (const down of [false, true]) {
    const control = document.createElement("button");
    control.className = down ? "down" : "up";
    control.setAttribute("aria-label", "Move " + name + (down ? " down" : " up"));
    control.addEventListener("click", () => step(row, down, control));
    row.append(control);
  }
  grip.addEventListener("keydown", e => {
    if (!e.altKey || !["ArrowUp","ArrowDown"].includes(e.key)) return;
    e.preventDefault();
    step(row, e.key === "ArrowDown", grip);
  });
  grip.addEventListener("pointerdown", e => {
    if (!e.isPrimary || e.button !== 0) return;
    grip.setPointerCapture(e.pointerId);
    drag = { row, id: e.pointerId };
    row.classList.add("dragging");
  });
  const slot = e => {
    const box = list.getBoundingClientRect();
    if (e.clientX < box.left || e.clientX > box.right || e.clientY < box.top || e.clientY > box.bottom) return;
    for (const item of list.children) {
      const r = item.getBoundingClientRect();
      if (e.clientY < r.top + r.height / 2) return {before: item, y: r.top - box.top};
    }
    return {before: null, y: box.height};
  };
  grip.addEventListener("pointermove", e => {
    if (drag?.id !== e.pointerId) return;
    const target = slot(e);
    if (target) list.style.setProperty("--drop", target.y + "px");
    else list.style.removeProperty("--drop");
  });
  grip.addEventListener("pointerup", e => {
    if (drag?.id !== e.pointerId) return;
    const target = slot(e);
    cancel();
    if (target) move(row, target.before, grip);
  });
  grip.addEventListener("lostpointercapture", cancel);
}
document.addEventListener("keydown", e => { if (e.key === "Escape") cancel(); });
reset.addEventListener("click", () => {
  cancel();
  list.replaceChildren(...initial);
  refresh();
});
refresh();
practice.hidden = false;
