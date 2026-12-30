/**
 * The stage of a walk: its boxes, the arrows and the cards that run along them. A
 * scene is a world of its own, which the camera moves and scales as a whole.
 */

import { apply, wireOf, type Picture } from "./picture";
import { clamp, placesOf, wayBetween, type Needs, type Places, type Rect } from "./places";
import type { Move, WalkBox, WalkScene } from "./walk";

export interface Camera {
  x: number;
  y: number;
  scale: number;
}

/** What still moves asks this before each step: false when the walk is somewhere else by now. */
export type Alive = () => boolean;

const sleep = (ms: number) => new Promise<void>((done) => setTimeout(done, ms));
const svgNS = "http://www.w3.org/2000/svg";
const cellCount = 24;

function element(tag: string, className: string, text?: string): HTMLElement {
  const e = document.createElement(tag);
  e.className = className;
  if (text !== undefined) e.textContent = text;
  return e;
}

/** A box on the page. */
class BoxView {
  readonly element: HTMLElement;
  private readonly lines = element("div", "lines");
  private readonly cells: HTMLElement[] = [];
  private readonly count = element("div", "count");
  private held: readonly string[] = [];

  constructor(readonly box: WalkBox) {
    this.element = element("div", `box is-${box.kind}${box.many ? " stack" : ""}`);
    if (box.many) this.element.append(element("div", "face"));
    const head = document.createElement("header");
    if (box.kind === "program") head.append(element("i", ""));
    head.append(element("span", "name", box.name));
    if (box.many) head.append(element("span", "many", `× ${box.many}`));
    if (box.kind === "window") head.append(element("span", "x", "×"));
    this.element.append(head);
    if (box.kind === "queue") {
      const row = element("div", "cells");
      for (let i = 0; i < cellCount; i++) this.cells.push(row.appendChild(element("span", "")));
      this.element.append(row, this.count);
      this.fill(0, 1024);
    } else {
      this.element.append(this.lines);
    }
  }

  fill(n: number, of: number): void {
    this.count.textContent = `${n.toLocaleString("en")} of ${of.toLocaleString("en")}`;
    this.cells.forEach((c, i) => c.classList.toggle("full", i < Math.round((n / of) * cellCount)));
  }

  write(lines: readonly string[], rows: number, quick: boolean): void {
    if (lines === this.held) return;
    const grows = this.held.length <= lines.length && this.held.every((l, i) => l === lines[i]);
    if (!grows) this.lines.replaceChildren();
    for (const l of grows ? lines.slice(this.held.length) : lines) this.lines.append(element("div", grows && !quick ? "fresh" : "", l));
    while (this.lines.childElementCount > Math.max(rows, 1)) this.lines.firstElementChild!.remove();
    this.held = lines;
  }

  /** A short sign on it, as a card that arrives gives. */
  hit(): void {
    this.element.classList.remove("hit");
    void this.element.offsetWidth;
    this.element.classList.add("hit");
  }
}

interface Wire {
  line: SVGPathElement;
  head: SVGPathElement;
}

class World {
  readonly element = element("div", "world");
  readonly svg = document.createElementNS(svgNS, "svg");
  readonly boxes = new Map<string, BoxView>();
  readonly wires = new Map<string, Wire>();

  constructor(readonly scene: WalkScene) {
    this.element.append(this.svg);
  }

  move(c: Camera, quick: boolean): void {
    if (quick) this.element.style.transition = "none";
    this.element.style.transform = `translate(${c.x}px,${c.y}px) scale(${c.scale})`;
    if (!quick) return;
    void this.element.offsetWidth;
    this.element.style.transition = "";
  }
}

export class Stage {
  private world: World;
  private camera: Camera = { x: 0, y: 0, scale: 1 };
  private places: Places = {};

  constructor(
    private readonly host: HTMLElement,
    scene: WalkScene,
    private readonly needs: Readonly<Record<string, Needs>>,
  ) {
    this.world = this.mount(scene);
  }

  private mount(scene: WalkScene): World {
    const world = new World(scene);
    this.host.append(world.element);
    return world;
  }

  get scene(): WalkScene {
    return this.world.scene;
  }

  placesIn(scene: WalkScene, p: Picture): Places {
    return placesOf(scene, p, this.needs[scene.id]);
  }

  /** Where a box stands on the stage; null for one that does not show. */
  rectOf(id: string, places: Places = this.places): Rect | null {
    const r = places[id];
    return r ? this.onStage(r) : null;
  }

  private onStage(r: Rect): Rect {
    const { x, y, scale } = this.camera;
    return { x: x + r.x * scale, y: y + r.y * scale, w: r.w * scale, h: r.h * scale };
  }

  /** Points along the arrows that stand, for what is not to cover them. */
  wirePoints(): Rect[] {
    const standing = [...this.world.wires.values()].filter((w) => w.line.classList.contains("on"));
    return standing.flatMap(({ line }) => {
      const length = line.getTotalLength();
      return [0.15, 0.3, 0.45, 0.6, 0.75, 0.9].map((k) => {
        const p = line.getPointAtLength(length * k);
        return this.onStage({ x: p.x - 9, y: p.y - 9, w: 18, h: 18 });
      });
    });
  }

  /** The place of the button that closes a window. */
  closeButton(id: string): { x: number; y: number } | null {
    const x = this.world.boxes.get(id)?.element.querySelector(".x")?.getBoundingClientRect();
    const host = this.host.getBoundingClientRect();
    return x ? { x: x.x + x.width / 2 - host.x, y: x.y + x.height / 2 - host.y } : null;
  }

  hit(id: string): void {
    this.world.boxes.get(id)?.hit();
  }

  draw(p: Picture, at: string, quick = false): void {
    const { scene, boxes } = this.world;
    this.places = this.placesIn(scene, p);
    for (const b of scene.boxes) {
      let view = boxes.get(b.id);
      if (!view) {
        view = new BoxView(b);
        boxes.set(b.id, view);
        this.world.element.append(view.element);
      }
      const held = p.boxes[b.id];
      const place = this.places[b.id];
      const { classList, style } = view.element;
      if (place) {
        Object.assign(style, { left: `${place.x}px`, top: `${place.y}px`, width: `${place.w}px`, height: `${place.h}px`, zIndex: String((place.holds ? 1 : 10) + depthOf(scene, b)) });
        classList.toggle("holds", place.holds);
        classList.toggle("bare", !place.holds && place.rows === 0 && b.kind !== "queue");
        view.write(held.lines, place.rows, quick);
      }
      classList.toggle("on", held.on);
      classList.toggle("at", held.on && b.id === at);
      for (const mark of ["broken", "idea", "old", "good"] as const) classList.toggle(mark, held.mark === mark);
      classList.toggle("gone", isGone(scene, p, b.id));
      if (held.fill) view.fill(...held.fill);
    }
    this.drawWires(p);
  }

  private drawWires(p: Picture): void {
    const { scene, wires, svg } = this.world;
    for (const key of new Set([...wires.keys(), ...p.wires])) {
      const [from, to] = key.split(">");
      let wire = wires.get(key);
      if (!wire) {
        wire = { line: document.createElementNS(svgNS, "path"), head: document.createElementNS(svgNS, "path") };
        wire.line.setAttribute("class", "wire");
        wire.head.setAttribute("class", "head");
        svg.append(wire.line, wire.head);
        wires.set(key, wire);
      }
      const [a, b] = [this.places[from], this.places[to]];
      if (a && b) {
        const way = wayBetween(a, b, p.wires.includes(wireOf(to, from)) ? 11 : 0);
        wire.line.setAttribute("d", way);
        wire.head.setAttribute("d", headOf(way));
      }
      const on = p.wires.includes(key) && !!a && !!b && !isGone(scene, p, from) && !isGone(scene, p, to);
      wire.line.classList.toggle("on", on);
      wire.head.classList.toggle("on", on);
    }
  }

  look(c: Camera, quick = false): void {
    this.camera = c;
    this.world.move(c, quick);
  }

  /** Into a box, or out of it: the two pictures move together, one inside the other. */
  swap(scene: WalkScene, draw: () => void, next: () => Camera, inside: { box: Rect; inward: boolean } | null, size: { w: number; h: number }): void {
    const old = this.world;
    const from = this.camera;
    this.world = this.mount(scene);
    draw();
    const to = next();
    if (inside) {
      const { inward } = inside;
      const c = inward ? from : to;
      const r = { x: c.x + inside.box.x * c.scale, y: c.y + inside.box.y * c.scale, w: inside.box.w * c.scale, h: inside.box.h * c.scale };
      const grown = Math.min(size.w / r.w, size.h / r.h);
      const shrunk = Math.min(r.w / size.w, r.h / size.h);
      const big = (v: Camera): Camera => ({ scale: v.scale * grown, x: (v.x - r.x - r.w / 2) * grown + size.w / 2, y: (v.y - r.y - r.h / 2) * grown + size.h / 2 });
      const small = (v: Camera): Camera => ({ scale: v.scale * shrunk, x: r.x + r.w / 2 + (v.x - size.w / 2) * shrunk, y: r.y + r.h / 2 + (v.y - size.h / 2) * shrunk });
      this.world.move(inward ? small(to) : big(to), true);
      old.move(inward ? big(from) : small(from), false);
    }
    this.world.element.style.opacity = "0";
    void this.world.element.offsetWidth;
    this.look(to);
    this.world.element.style.opacity = "1";
    old.element.style.opacity = "0";
    setTimeout(() => old.element.remove(), 640);
  }

  /** Does the moves of a beat one after another, from the picture before it. */
  async play(moves: readonly Move[], from: Picture, at: string, pace: () => number, alive: Alive): Promise<void> {
    const { world } = this;
    const { scene } = world;
    const nap = (ms: number) => sleep(ms / pace());
    let p = from;
    for (const m of moves) {
      if (!alive()) return;
      if (m.do === "send") await this.send(world, m, pace, alive);
      if (m.do === "fill") await this.fill(world, m, p, pace, alive);
      const pieces = m.do === "put" && m.lines && m.lines.length > 1 ? m.lines.map((l) => ({ ...m, lines: [l] })) : [m];
      for (const piece of pieces) {
        if (!alive()) return;
        p = apply(p, piece, scene);
        this.draw(p, at);
        await nap(m.do === "put" ? 180 : m.do === "show" || m.do === "hide" || m.do === "mark" ? 260 : 60);
      }
    }
  }

  private async send(world: World, m: Move, pace: () => number, alive: Alive): Promise<void> {
    const card = world.element.appendChild(element("div", "token", m.text ?? ""));
    const half = { x: card.offsetWidth / 2, y: card.offsetHeight / 2 };
    const path = document.createElementNS(svgNS, "path");
    for (let i = 0; i + 1 < m.what.length && alive(); i++) {
      const [from, to] = [m.what[i], m.what[i + 1]];
      const [a, b] = [this.places[from], this.places[to]];
      if (!a || !b) continue;
      const stands = (key: string) => world.wires.get(key)?.line.classList.contains("on") === true;
      path.setAttribute("d", wayBetween(a, b, stands(wireOf(from, to)) && stands(wireOf(to, from)) ? 11 : 0));
      const length = path.getTotalLength();
      const frames = Array.from({ length: 21 }, (_, k) => {
        const at = path.getPointAtLength((length * k) / 20);
        return { transform: `translate(${at.x - half.x}px,${at.y - half.y}px)`, easing: "linear" };
      });
      const time = clamp(380 + length * 1.5, 450, 950) / pace();
      const run = card.animate(frames, { duration: time, fill: "forwards" });
      for (let left = time; left > 0 && run.playState !== "finished" && alive(); left -= 16) await sleep(16);
      world.boxes.get(to)?.hit();
    }
    card.remove();
  }

  private async fill(world: World, m: Move, p: Picture, pace: () => number, alive: Alive): Promise<void> {
    const view = world.boxes.get(m.what[0]);
    const from = p.boxes[m.what[0]]?.fill?.[0] ?? 0;
    const [to, of] = [m.n ?? 0, m.of ?? 1];
    const start = performance.now();
    for (let k = 0; k < 1 && alive(); await sleep(16)) {
      k = Math.min(1, ((performance.now() - start) * pace()) / 1100);
      view?.fill(Math.round(from + (to - from) * k), of);
    }
  }
}

function depthOf(scene: WalkScene, b: WalkBox): number {
  const holder = scene.boxes.find((o) => o.id === b.in);
  return holder ? 1 + depthOf(scene, holder) : 0;
}

function isGone(scene: WalkScene, p: Picture, id: string): boolean {
  if (p.boxes[id]?.mark === "gone") return true;
  const holder = scene.boxes.find((b) => b.id === id)?.in;
  return holder ? isGone(scene, p, holder) : false;
}

/** The head of an arrow. It is measured on a path that is not on the page: one that is on its way there has the length of before. */
function headOf(way: string): string {
  const path = document.createElementNS(svgNS, "path");
  path.setAttribute("d", way);
  const length = path.getTotalLength();
  const tip = path.getPointAtLength(length);
  const back = path.getPointAtLength(Math.max(0, length - 6));
  const angle = Math.atan2(tip.y - back.y, tip.x - back.x);
  const corner = (side: number) => `${tip.x - 13 * Math.cos(angle) + side * Math.sin(angle)} ${tip.y - 13 * Math.sin(angle) - side * Math.cos(angle)}`;
  return `M${tip.x} ${tip.y} L${corner(7)} L${corner(-7)} Z`;
}
