const colours = [["0.5 0.125", "0.98 0.012", 255], ["0.5 0.12", "0.98 0.012", 48], ["0.5 0.088", "0.98 0.012", 180], ["0.5 0.15", "0.98 0.012", 295], ["0.5 0.11", "0.98 0.012", 116], ["0.5 0.14", "0.98 0.012", 320], ["0.35 0.094", "0.89 0.06", 255], ["0.35 0.09", "0.89 0.06", 48], ["0.35 0.066", "0.89 0.06", 180], ["0.35 0.113", "0.89 0.06", 295], ["0.35 0.083", "0.89 0.06", 116], ["0.35 0.105", "0.89 0.06", 320]];
const tones = { ink: "var(--ink)", light: "color-mix(in oklab, var(--ink) 58%, var(--ground))", deep: "color-mix(in oklab, var(--ground) 62%, black)" };
const wave = "M-3 11 C-1.5 9.6 0.5 9.6 2 11 C3.5 12.4 5.5 12.4 7 11 C8.5 9.6 10.5 9.6 12 11 C13.5 12.4 15.5 12.4 17 11 L19 11 L19 20 L-3 20 Z";
const toned = (svg) => svg.replace(/(fill|stroke)="(ink|light|deep)"/g, (_, what, tone) => `${what}="${tones[tone]}"`);
const vars = ({ colour }) => { const [g, i, h] = colours[colour]; return `--ground:oklch(${g} ${h});--ink:oklch(${i} ${h})`; };
const mark = (p, style, size, lit) => {
  const drawn = p.drawn ?? style?.drawn[p.name];
  const inside = drawn ? `<svg viewBox="0 0 16 16" stroke-linecap="round" stroke-linejoin="round">${toned(drawn)}${style.water ? `<path class="sea" d="${wave}"/>` : ""}</svg>` : p.letters;
  return `<span class="m s${size}${style?.water ? " whole" : ""}${lit ? " lit" : ""}" style="${vars(p)}" title="${p.name}">${inside}</span>`;
};
const rows = (style, projects = iconProjects) => [46, 26, 18, 16].map((size) => `<div class="row"><span class="size">${size}</span>${projects.map((p, i) => mark(p, style, size, size === 26 && i % 2 === 0)).join("")}</div>`).join("");
const picked = new URLSearchParams(location.search).has("picked"), shown = picked ? [iconStyles.water] : Object.values(iconStyles);
document.body.innerHTML += `<h1>An icon for each Agent</h1><p>${iconProjects.map((p) => `<b>${p.name}</b>, ${p.is}`).join("; ")}. The names are invented. The sizes are those of Switch Project, an Agent's header, a line of the tree and a list.</p><main>${shown.map((s) => `<div><h2>${s.name}</h2><p class="says">${s.says}</p><div class="pane dark">${rows(s)}</div><div class="pane light">${rows(s)}</div></div>`).join("")}</main>`
  + `<h2>What six agents drew</h2><p class="says">Style C is the one that is built. Each of these is by an agent of its own, which read the README of an invented Project and the recipe (internal/icon/prompt/style.md) and saw none of the others: ${iconsDrawn.map((p) => `<b>${p.name}</b>, ${p.shows}`).join("; ")}. At the right a new Project, which has its letters.</p><div class="drawn">${["dark", "light"].map((ground) => `<div class="pane ${ground}">${rows(iconStyles.water, [...iconsDrawn, { name: "sprout", letters: "sp", colour: 5 }])}</div>`).join("")}</div>`;
