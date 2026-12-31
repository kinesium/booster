/**
 * Plays a walk as a video: the voice leads, and the stage, the agent's own cursor and
 * the light in the code follow it. With no voice each sentence stands there for as long
 * as it takes to read.
 */

import type { CodePane, Lit } from "./codePane";
import { baseOf, fold, type Picture } from "./picture";
import { bestTip, clamp, needsOf, type Block, type Needs, type Places, type Rect, type Tip } from "./places";
import { Stage, type Camera } from "./Stage";
import { after, beatTimes, breath, codeAt, movesTake, nextSentence, sameSpot, sentenceAfter, sentenceBefore, sentenceOf, sentenceText, sum, type Spot } from "./tape";
import { Teller, type PartSound } from "./Teller";
import { nameOf } from "./voice";
import type { Beat, Walk, WalkPart, WalkScene } from "./walk";

export interface PlayerPage {
  /** Everything of the walk is in it. */
  root: HTMLElement;
  stage: HTMLElement;
  code: HTMLElement;
  strip: HTMLElement;
  /** The agent's own cursor, with its arrow and its line. */
  pointer: HTMLElement;
  arrow: Element;
  line: HTMLElement;
}

export interface PlayerView {
  playing: boolean;
  ended: boolean;
  /** It waits for the first sound. */
  preparing: boolean;
  part: number;
  /** The file beside the stage. */
  path: string | null;
  rate: number;
  /** The voice that tells it, "" for none. */
  voice: string;
  voices: readonly string[];
  /** The voice that was chosen and takes over once it can, "" for none. */
  coming: string;
  /** Which voice cannot speak and why, "" when none failed. */
  silent: string;
}

/** How far the walk is, in ms at the speed 1. */
export interface Progress {
  /** How long each part is. */
  parts: readonly number[];
  part: number;
  at: number;
}

export type SoundOf = (part: number, voice: string, signal: AbortSignal) => Promise<PartSound>;

export const rates: readonly number[] = [0.75, 1, 1.25, 1.5];

const tick = 30;
/** The share of the page that the stage has where the code stands beside it. */
const stageShare = 0.44;

const sleep = (ms: number) => new Promise<void>((done) => setTimeout(done, ms));

export class Player {
  private readonly stage: Stage;
  private readonly teller: Teller;
  private readonly needs: Record<string, Needs>;
  private readonly bases: Picture[];
  private readonly sounds = new Map<string, Promise<PartSound>>();
  private readonly known = new Map<string, PartSound>();
  /** What stops the sounds of a voice that are still made. */
  private readonly making = new Map<string, AbortController>();
  private readonly timer: number;
  private readonly sizes: ResizeObserver;

  private spot: Spot = { part: 0, beat: 0 };
  private view: PlayerView;
  /** Each start of a beat has a number: what still moves for an older one stops. */
  private run = 0;
  private settled = false;
  /** How long the beat has been there, and how long it stays, in ms at the speed 1. */
  private clock = 0;
  private length = Infinity;
  private pace = 1;
  private lastTick = performance.now();
  private gone = false;
  /** What moved when it was stopped plays again when it goes on. */
  private cut = false;

  constructor(
    private readonly page: PlayerPage,
    private readonly walk: Walk,
    private readonly panes: { code: CodePane; strip: CodePane },
    private readonly soundOf: SoundOf,
    start: { rate: number; voice: string; voices: readonly string[]; spot: Spot; playing: boolean },
    private readonly events: { changed(view: PlayerView): void; progress(p: Progress): void; moved(spot: Spot): void; tells(voice: string): void },
  ) {
    const { spot, ...view } = start;
    this.spot = spot;
    this.view = { ended: false, preparing: false, part: spot.part, path: null, coming: "", silent: "", ...view };
    this.needs = Object.fromEntries(walk.scenes.map((s) => [s.id, needsOf(s, walk.parts)]));
    this.bases = walk.parts.map((p) => baseOf(this.sceneOf(p), walk.parts, p));
    this.stage = new Stage(page.stage, this.scene, this.needs);
    this.teller = new Teller(
      () => this.setVoice("", faultOf(this.view.voice, "its sound cannot be played")),
      () => this.pause(),
    );
    this.teller.rate = start.rate;
    this.sizes = new ResizeObserver(() => this.resized());
    this.sizes.observe(page.root);
    this.timer = window.setInterval(() => this.onTick(), tick);
    void this.fetchSounds();
    void this.play();
  }

  dispose(): void {
    this.gone = true;
    this.run++;
    clearInterval(this.timer);
    this.sizes.disconnect();
    this.teller.dispose();
    const { voice, coming } = this.view;
    if (coming) this.handOver(voice, coming);
    for (const sound of this.known.values()) URL.revokeObjectURL(sound.url);
  }

  private sceneOf(p: WalkPart): WalkScene {
    return this.walk.scenes.find((s) => s.id === p.scene)!;
  }
  private get part(): WalkPart {
    return this.walk.parts[this.spot.part];
  }
  private get beat(): Beat {
    return this.part.beats[this.spot.beat];
  }
  private get scene(): WalkScene {
    return this.sceneOf(this.part);
  }

  private pictureAt({ part, beat }: Spot): Picture {
    const p = this.walk.parts[part];
    return fold(this.bases[part], p.beats.slice(0, beat + 1), this.sceneOf(p));
  }

  private change(view: Partial<PlayerView>): void {
    this.view = { ...this.view, ...view };
    this.events.changed(this.view);
    this.tell();
  }

  // The sounds.

  private key = (part: number, voice = this.view.voice) => `${voice} ${part}`;

  private sound(part: number, voice = this.view.voice): Promise<PartSound> {
    const key = this.key(part, voice);
    let coming = this.sounds.get(key);
    if (!coming) {
      const { signal } = this.making.get(voice) ?? this.making.set(voice, new AbortController()).get(voice)!;
      coming = this.soundOf(part, voice, signal).catch((e: unknown) => {
        if (signal.aborted) throw e;
        return sleep(1500).then(() => this.soundOf(part, voice, signal));
      });
      this.sounds.set(key, coming);
      coming.then(
        (sound) => {
          if (this.gone) return URL.revokeObjectURL(sound.url);
          this.known.set(key, sound);
          this.tell();
        },
        () => this.sounds.get(key) === coming && this.sounds.delete(key),
      );
    }
    return coming;
  }

  /** A voice that is left makes room for the next one. */
  private drop(voice: string): void {
    this.making.get(voice)?.abort();
    this.making.delete(voice);
    for (const key of this.sounds.keys()) if (key.startsWith(`${voice} `) && !this.known.has(key)) this.sounds.delete(key);
  }

  private handOver(from: string, to: string): void {
    this.drop(from);
    this.events.tells(to);
  }

  /** Has all the parts said, the one that plays now first, and the last line at the end. */
  private async fetchSounds(): Promise<void> {
    const { voice } = this.view;
    const count = this.walk.parts.length;
    const from = this.spot.part;
    for (const part of [...Array(count + 1).keys()].sort((a, b) => Number(a < from) - Number(b < from) || a - b)) {
      if (this.gone || !voice || this.view.voice !== voice) return;
      await this.sound(part).catch(() => undefined);
    }
  }

  // The time.

  private times(part: number): number[] {
    const p = this.walk.parts[part];
    return beatTimes(p, this.sceneOf(p).beside, this.view.voice ? (this.known.get(this.key(part)) ?? "coming") : null);
  }

  private tell(): void {
    const { part, beat } = this.spot;
    const parts = this.walk.parts.map((_, i) => sum(this.times(i)));
    const here = this.times(part);
    const at = this.view.ended ? parts[part] : sum(here.slice(0, beat)) + clamp(this.clock, 0, here[beat]);
    this.events.progress({ parts, part, at });
  }

  private onTick(): void {
    const now = performance.now();
    const passed = Math.min(now - this.lastTick, 250);
    this.lastTick = now;
    if (!this.view.playing || this.view.ended) return;
    const sound = this.view.voice ? this.known.get(this.key(this.spot.part)) : undefined;
    const said = sound ? this.teller.at(sound) : null;
    if (sound && said !== null) this.clock = said - sound.begins[this.spot.beat];
    else if (!document.hidden && (!this.view.voice || sound)) this.clock += passed * this.view.rate;
    this.tell();
    // The voice does not wait for what moves, but the end of a part does.
    const inside = said !== null && this.spot.beat + 1 < this.part.beats.length;
    if (this.clock >= this.length && (this.settled || inside || this.clock > this.length * 2 + 4000)) this.onward();
  }

  // Going along.

  private onward(): void {
    const next = after(this.walk.parts, this.spot);
    if (next) void this.go(next);
    else this.end();
  }

  private end(): void {
    this.run++;
    this.settled = true;
    this.change({ playing: false, ended: true });
    this.events.moved({ part: 0, beat: 0 });
    this.page.strip.classList.remove("on");
    this.point(this.pictureAt(this.spot), null, this.walk.end, true);
    const { voice } = this.view;
    if (!voice) return;
    void this.sound(this.walk.parts.length).then(
      (sound) => this.view.ended && this.view.voice === voice && this.teller.say(sound, 0),
      () => undefined,
    );
  }

  private async go(to: Spot): Promise<void> {
    if (this.view.preparing) this.change({ preparing: false });
    const from = this.spot;
    const next = after(this.walk.parts, from);
    const flows = this.view.playing && !this.view.ended && next !== null && sameSpot(next, to) && to.part === from.part;
    if (!flows) this.teller.stop();
    const run = ++this.run;
    this.settled = false;
    const [was, will] = [this.scene, this.sceneOf(this.walk.parts[to.part])];
    if (was.id === will.id) {
      this.spot = to;
    } else if (this.walk.parts[0].scene !== was.id && this.walk.parts[0].scene !== will.id) {
      // From one box into another: over the whole.
      this.spot = { part: 0, beat: this.walk.parts[0].beats.length - 1 };
      this.swap(from, false);
      this.page.pointer.classList.add("away");
      this.length = Infinity;
      await sleep(this.view.voice ? 460 : 850);
      if (run !== this.run) return;
      const over = this.spot;
      this.spot = to;
      this.swap(over, true);
    } else {
      this.spot = to;
      this.swap(from, will.id !== this.walk.parts[0].scene);
    }
    const { coming } = this.view;
    if (coming && this.known.has(this.key(to.part, coming))) this.speakWith(coming);
    this.change({ ended: false, part: to.part });
    this.events.moved(to);
    void this.play();
  }

  private swap(from: Spot, inward: boolean): void {
    const outer = inward ? from : this.spot;
    const inner = inward ? this.spot : from;
    const outerScene = this.sceneOf(this.walk.parts[outer.part]);
    const box = this.stage.placesIn(outerScene, this.pictureAt(outer))[this.walk.parts[inner.part].scene];
    const picture = this.pictureAt(this.spot);
    this.stage.swap(
      this.scene,
      () => this.stage.draw(picture, this.beat.at, true),
      () => this.aim(picture),
      box ? { box, inward } : null,
      this.stageSize(),
    );
    this.showCode(false);
  }

  /** Shows the beat: the camera and the cursor first, then what moves. */
  private async play(): Promise<void> {
    this.clock = 0;
    if (!this.view.playing) {
      this.length = 0;
      this.freeze();
      return;
    }
    const run = ++this.run;
    const alive = () => run === this.run;
    const { part, beat: at } = this.spot;
    const { beat, scene } = this;
    this.settled = false;
    this.length = Infinity;
    let sound: PartSound | null = null;
    let silent = "";
    if (this.view.voice) {
      const known = this.known.get(this.key(part));
      if (!known) this.wait();
      sound = known ?? (await this.sound(part).catch((e: unknown) => ((silent = faultOf(this.view.voice, e)), null)));
      if (!alive()) return;
      if (!known) this.change({ preparing: false });
      if (!sound) return this.setVoice("", silent);
    }
    const last = at + 1 === this.part.beats.length;
    this.length = sound ? sound.begins[at + 1] - sound.begins[at] + (last ? breath : 0) : this.times(part)[at];
    const room = Math.max(300, this.length - (beat.touch ? 850 : 0) - 100);
    this.pace = sound ? clamp(movesTake(beat) / room, 1, 3) : 1;

    const before = at === 0 ? this.bases[part] : this.pictureAt({ part, beat: at - 1 });
    const end = this.pictureAt(this.spot);
    this.page.pointer.classList.remove("away");
    this.stage.draw(before, beat.at);
    this.stage.look(this.aim(end));
    const lit = this.showCode(false);
    this.showStrip();
    this.point(end, lit, this.written(), true);
    if (at === 0 && part > 0) await sleep((sound ? 340 : 1000) / this.view.rate);
    else if (!sound) await sleep(beat.do.length > 0 ? 380 : 0);
    if (!alive()) return;
    if (sound) {
      this.clock = 0;
      const said = this.teller.at(sound);
      if (said === null) this.teller.say(sound, sound.begins[at]);
    }
    await this.stage.play(beat.do, before, beat.at, () => this.pace * this.view.rate, alive);
    if (beat.touch) await this.press(beat.touch, alive);
    if (alive() && scene === this.scene) this.settled = true;
  }

  /** The agent's own cursor presses a box, or the button of a window. */
  private async press(what: string, alive: () => boolean): Promise<void> {
    while (alive() && this.clock < this.length - 800 && Number.isFinite(this.length)) await sleep(tick);
    if (!alive()) return;
    const [id, button] = what.split(".");
    const { pointer, arrow, root } = this.page;
    const from = pointer.getBoundingClientRect();
    const home = root.getBoundingClientRect();
    const target = button ? this.stage.closeButton(id) : null;
    const to = target ?? { x: from.x - home.x, y: from.y - home.y };
    (arrow as SVGElement).style.translate = `${to.x - from.x + home.x}px ${to.y - from.y + home.y}px`;
    await sleep(target ? 380 : 60);
    if (!alive()) return;
    const ring = document.createElement("div");
    ring.className = "ring";
    Object.assign(ring.style, { left: `${to.x}px`, top: `${to.y}px` });
    root.append(ring);
    setTimeout(() => ring.remove(), 500);
    this.stage.hit(id);
    await sleep(300);
  }

  /** The voice is on its way: the stage stands as before the beat. */
  private wait(): void {
    const { part, beat } = this.spot;
    const before = beat === 0 ? this.bases[part] : this.pictureAt({ part, beat: beat - 1 });
    this.change({ preparing: true });
    this.stage.draw(before, "", true);
    this.stage.look(this.aim(before), true);
    this.showCode(true);
    this.showStrip();
    this.page.pointer.classList.add("away");
  }

  /** How the beat ends, with nothing that moves. */
  private freeze(): void {
    this.run++;
    this.settled = true;
    this.page.pointer.classList.remove("away");
    this.stage.draw(this.pictureAt(this.spot), this.beat.at, true);
    this.look();
  }

  private look(): void {
    const p = this.pictureAt(this.spot);
    this.stage.look(this.aim(p), true);
    const lit = this.showCode(true);
    this.showStrip();
    this.point(p, lit, this.view.ended ? this.walk.end : this.written(), false);
  }

  private resized(): void {
    if (!this.view.preparing) this.look();
  }

  private written(): string {
    return this.view.voice && this.view.playing ? "" : sentenceText(this.part.beats, this.spot.beat);
  }

  // What the Operator does.

  toggle(): void {
    if (this.view.ended) {
      this.change({ playing: true, ended: false });
      void this.go({ part: 0, beat: 0 });
    } else if (this.view.playing) {
      this.pause();
    } else {
      this.change({ playing: true });
      this.goOn();
    }
  }

  pause(): void {
    if (!this.view.playing || this.view.ended) return;
    this.teller.pause();
    this.cut = !this.settled || this.view.preparing;
    this.change({ playing: false, preparing: false });
    this.freeze();
  }

  /** Goes on after a pause: the voice from where it was, else the sentence again. */
  private goOn(): void {
    const sound = this.view.voice ? this.known.get(this.key(this.spot.part)) : undefined;
    if (sound && this.teller.at(sound) !== null) {
      this.freeze();
      this.teller.goOn();
    } else if (this.view.voice) {
      this.again();
    } else if (this.cut || this.length === 0) {
      void this.play();
    } else {
      this.freeze();
    }
    this.cut = false;
  }

  private again(): void {
    void this.go({ part: this.spot.part, beat: sentenceOf(this.part.beats, this.spot.beat) });
  }

  forth(): void {
    if (this.view.ended) return;
    const next = nextSentence(this.walk.parts, this.spot);
    if (next) void this.go(next);
    else this.end();
  }

  back(): void {
    if (this.view.ended) {
      this.change({ playing: true, ended: false });
      this.again();
      return;
    }
    const begin = sentenceOf(this.part.beats, this.spot.beat);
    const saidFor = this.view.playing ? sum(this.times(this.spot.part).slice(begin, this.spot.beat)) + this.clock : 0;
    const from = this.view.playing ? this.spot : { part: this.spot.part, beat: begin };
    void this.go(sentenceBefore(this.walk.parts, from, saidFor));
  }

  /** Goes to a moment of a part, by its share. */
  seek(part: number, share: number): void {
    const times = this.times(part);
    this.change({ playing: true, ended: false });
    void this.go({ part, beat: sentenceAfter(this.walk.parts[part], times, share * sum(times)) });
  }

  setRate(rate: number): void {
    this.teller.rate = rate;
    this.change({ rate });
  }

  /** The voice takes over once it can say this part; until then the walk goes on as it was. */
  choose(voice: string): void {
    const { coming, voice: now, preparing } = this.view;
    if (coming) this.drop(coming);
    this.change({ coming: "", silent: "" });
    if (voice === now) return;
    if (!voice || preparing || this.known.has(this.key(this.partToSay, voice))) return this.setVoice(voice);
    this.change({ coming: voice });
    void this.getReady(voice);
  }

  private get partToSay(): number {
    return this.view.ended ? 0 : this.spot.part;
  }

  /** Makes this part, and when the walk was faster the next one, until the voice has taken over. */
  private async getReady(voice: string): Promise<void> {
    let part = this.partToSay;
    for (;;) {
      const sound = this.sound(part, voice);
      const making = this.making.get(voice);
      const silent = await sound.then(
        () => "",
        (e: unknown) => faultOf(voice, e),
      );
      if (this.gone || this.view.coming !== voice || this.making.get(voice) !== making) return;
      if (silent) return this.change({ coming: "", silent });
      const here = this.partToSay;
      if (this.known.has(this.key(here, voice))) return this.setVoice(voice);
      const next = here + 1;
      part = this.view.ended || next === this.walk.parts.length || this.known.has(this.key(next, voice)) ? here : next;
    }
  }

  private setVoice(voice: string, silent = ""): void {
    if (voice === this.view.voice) return;
    this.speakWith(voice, silent);
    if (this.view.ended) return;
    if (this.view.playing) this.again();
    else this.freeze();
  }

  private speakWith(voice: string, silent = ""): void {
    const { voice: before, coming } = this.view;
    this.teller.stop();
    this.handOver(before, voice);
    this.change({ voice, silent, coming: coming === voice ? "" : coming, preparing: false });
    void this.fetchSounds();
  }

  // What one sees.

  private get beside(): boolean {
    return this.scene.beside && codeAt(this.walk, this.spot) !== null;
  }

  private stageSize(): { w: number; h: number } {
    const { clientWidth: w, clientHeight: h } = this.page.root;
    return { w: this.beside ? w * stageShare : w, h };
  }

  private aim(p: Picture): Camera {
    const places = this.stage.placesIn(this.scene, p);
    const all = Object.values(places);
    const size = this.stageSize();
    if (all.length === 0) return { x: size.w / 2, y: size.h / 2, scale: 1 };
    const whole = this.fit(all, size, 1.45);
    if (whole.scale >= 0.6 || !this.beside) return whole;
    const own = [this.beat.at, ...this.beat.do.flatMap((m) => m.what)].flatMap((id) => places[id] ?? []);
    return own.length > 0 ? this.fit(own, size, 1) : whole;
  }

  private fit(rects: readonly Rect[], { w, h }: { w: number; h: number }, most: number): Camera {
    const strip = !this.scene.beside && this.walk.parts.some((p) => p.scene === this.scene.id && p.beats.some((b) => b.code?.show));
    const pad = { x: this.beside ? 34 : 58, top: 60, foot: strip ? 186 : 96 };
    const [x1, y1] = [Math.min(...rects.map((r) => r.x)), Math.min(...rects.map((r) => r.y))];
    const [x2, y2] = [Math.max(...rects.map((r) => r.x + r.w)), Math.max(...rects.map((r) => r.y + r.h))];
    const scale = Math.max(0.2, Math.min(most, (w - 2 * pad.x) / (x2 - x1), (h - pad.top - pad.foot) / (y2 - y1)));
    return { scale, x: (w - (x1 + x2) * scale) / 2, y: pad.top + (h - pad.top - pad.foot - (y1 + y2) * scale) / 2 };
  }

  private showCode(quick: boolean): (Lit & { left: number }) | null {
    const at = this.beside ? codeAt(this.walk, this.spot) : null;
    this.page.root.toggleAttribute("data-beside", at !== null);
    const path = at?.lines.path ?? null;
    if (path !== this.view.path) this.change({ path });
    if (!at) return null;
    const lit = this.panes.code.show(at.lines, this.walk.files[at.lines.path] ?? "", at.own, quick);
    if (!lit || !at.own) return null;
    const host = this.page.code;
    const pane = host.offsetParent as HTMLElement;
    const [left, top] = [pane.offsetLeft + host.offsetLeft, pane.offsetTop + host.offsetTop];
    return { x: left + lit.x, top: top + lit.top, bottom: top + lit.bottom, lines: { top: top + lit.lines.top, bottom: top + lit.lines.bottom }, left };
  }

  /** The few lines on which it hangs, under the picture. */
  private showStrip(): void {
    const { code } = this.beat;
    const on = !!code?.show && !this.beside && !this.view.preparing;
    this.page.strip.classList.toggle("on", on);
    if (on) this.panes.strip.show(code, this.walk.files[code.path] ?? "", true, true);
  }

  private point(p: Picture, lit: (Lit & { left: number }) | null, text: string, isNew: boolean): void {
    const { root, pointer, line, arrow } = this.page;
    const words = document.createElement("p");
    words.className = isNew ? "new" : "";
    if (text && this.spot.beat === 0 && this.spot.part > 0 && !this.view.ended) {
      const name = document.createElement("small");
      name.textContent = this.part.name;
      words.append(name);
    }
    words.append(text);
    line.replaceChildren(words);
    line.classList.toggle("none", !text);
    (arrow as SVGElement).style.translate = "";
    const size = text ? { w: line.offsetWidth, h: line.offsetHeight } : { w: 0, h: 0 };
    const { clientWidth: w, clientHeight: h } = root;
    const places = this.stage.placesIn(this.scene, p);
    const { tips, blocks, room } = lit ? codeTips(lit, w, h) : this.boxTips(p, places, w, h);
    if (this.page.strip.classList.contains("on")) blocks.push({ ...within(root, this.page.strip), weight: 9 });
    const { tip, line: spot } = bestTip(tips, size, blocks, room);
    pointer.style.transform = `translate(${tip.x}px,${tip.y}px)`;
    (arrow as SVGElement).style.scale = `${tip.right ? 1 : -1} ${tip.down ? 1 : -1}`;
    Object.assign(line.style, { left: `${spot.x - tip.x}px`, top: `${spot.y - tip.y}px` });
  }

  private boxTips(p: Picture, places: Places, w: number, h: number): { tips: Tip[]; blocks: Block[]; room: Rect } {
    const room = { x: 12, y: 50, w: w - 24, h: h - 116 };
    const at = this.stage.rectOf(this.beat.at, places) ?? { x: w / 2, y: h / 2, w: 0, h: 0 };
    const across = (k: number) => at.x + at.w * k;
    const down = (k: number) => at.y + at.h * k;
    const edge = Math.min(9, at.h * 0.2);
    const sides: [number, boolean][] = [[0.6, true], [0.4, false], [0.15, true], [0.88, false], [0.85, true], [0.15, false]];
    const tips: Tip[] = [
      ...sides.map(([k, right]) => ({ x: across(k), y: at.y + at.h - edge, right, down: true })),
      ...[0.55, 0.3, 0.8].flatMap((k) => [true, false].flatMap((isDown) => [true, false].map((right) => ({ x: right ? at.x + at.w - 10 : at.x + 10, y: down(k), right, down: isDown })))),
      ...sides.map(([k, right]) => ({ x: across(k), y: at.y + edge, right, down: false })),
    ];
    const blocks: Block[] = Object.keys(places)
      .filter((id) => p.boxes[id]?.on)
      .map((id) => {
        const r = this.stage.rectOf(id, places)!;
        return places[id].holds ? { ...r, h: Math.min(46, r.h), weight: 1.2 } : { ...r, weight: id === this.beat.at ? 1.6 : 1.3 };
      });
    blocks.push(...this.stage.wirePoints().map((r) => ({ ...r, weight: 9 })));
    if (this.beside) blocks.push({ x: w * stageShare, y: 0, w: w * (1 - stageShare), h, weight: this.beat.code ? 4 : 0.25 });
    return { tips, blocks, room };
  }
}

/** Where an element comes to stand in the page, without the way that it still moves. */
function within(root: HTMLElement, el: HTMLElement): Rect {
  return { x: (root.clientWidth - el.offsetWidth) / 2, y: el.offsetTop, w: el.offsetWidth, h: el.offsetHeight };
}

function codeTips(lit: Lit & { left: number }, w: number, h: number): { tips: Tip[]; blocks: Block[]; room: Rect } {
  const x = Math.min(lit.x + 6, w - 90);
  return {
    tips: [
      { x, y: lit.bottom - 7, right: true, down: true },
      { x: Math.max(lit.left + 200, x - 40), y: lit.bottom - 4, right: false, down: true },
      { x, y: lit.top + 6, right: true, down: false },
    ],
    blocks: [
      { x: lit.left, y: lit.top, w, h: lit.bottom - lit.top, weight: 3 },
      { x: lit.left, y: lit.lines.top, w, h: lit.lines.bottom - lit.lines.top, weight: 1 },
    ],
    room: { x: lit.left + 8, y: 50, w: w - lit.left - 26, h: h - 66 },
  };
}

function faultOf(voice: string, e: unknown): string {
  return `${nameOf(voice)} cannot speak: ${e instanceof Error ? e.message : String(e)}`;
}
