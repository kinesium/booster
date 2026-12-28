/* The way of the prompt bar into the terminal: the ground of the bar shrinks to the line of the first prompt, the words go along,
   and the terminal comes up round them. `share` stops it at a part of the way, for a picture. */
window.barGoes = (root, share) => {
  const $ = (q) => root.querySelector(q), glide = "cubic-bezier(0.22, 1, 0.36, 1)", all = [];
  const from = $(".begin").getBoundingClientRect(), to = $(".talk-term .you").getBoundingClientRect(), home = root.getBoundingClientRect();
  const words = $(".begin .words").getBoundingClientRect(), line = $(".talk-term .words").getBoundingClientRect();
  const move = (node, frames, options) => all.push(node.animate(frames, { duration: 620, easing: glide, fill: "both", ...options }));
  const box = (r) => ({ left: `${r.x - home.x}px`, top: `${r.y - home.y}px`, width: `${r.width}px`, height: `${r.height}px` });
  const ground = Object.assign(document.createElement("i"), { className: "bar-ground" });
  root.prepend(ground);
  root.classList.add("goes");
  const size = line.width / words.width, down = (line.height - words.height * size) / 2;
  move(ground, [{ ...box(from), borderRadius: "18px" }, { ...box(to), borderRadius: "2px" }]);
  move(ground, [{ opacity: 1 }, { opacity: 0 }], { duration: 120, delay: 540, easing: "linear" });
  move($(".begin .words"), [{ transform: "none" }, { transform: `translate(${line.x - words.x}px, ${line.y + down - words.y}px) scale(${size})` }]);
  move($(".begin .words"), [{ opacity: 1 }, { opacity: 0 }], { duration: 160, delay: 420, easing: "linear" });
  $(".begin .ask i").hidden = true;
  for (const node of [$(".begin .with"), $(".under")]) move(node, [{ opacity: 1 }, { opacity: 0 }], { duration: 160, easing: "linear" });
  for (const node of root.querySelectorAll(".talk-term > *")) move(node, [{ opacity: 0 }, { opacity: 1 }], { duration: 240, delay: node.matches(".you") ? 420 : 300, easing: "linear" });
  if (share != null) for (const a of all) { a.pause(); a.currentTime = share * 660; }
  return Promise.all(all.map((a) => a.finished));
};
