import { Pause, Play, SkipBack, SkipForward, Volume2, VolumeOff, X } from "lucide-react";
import { useEffect, useImperativeHandle, useRef, useState, type KeyboardEvent, type Ref } from "react";
import type { CodeRoom } from "./codeRoom";
import type { Core } from "./core";
import { store, stored } from "./stored";
import type { Showing } from "./useWalk";
import type { CodePane } from "./walk/codePane";
import { Player, rates, type PlayerView, type Progress } from "./walk/Player";
import { clockText, sum } from "./walk/tape";
import { chosenVoice, keepVoice, nameOf } from "./walk/voice";

interface Props {
  showing: Showing;
  core: Pick<Core, "walkSound" | "tellWalks">;
  room: Pick<CodeRoom, "walkCode">;
  /** The code room is on the screen. */
  seen: boolean;
  onLeave(): void;
  ref?: Ref<{ focus(): void }>;
}

const rateKey = "booster.walk.rate";

/** How long the bar and the names stay after the mouse moved, in ms. */
const stirs = 2400;

/** A walk in the place of the editor: the stage, the code beside it, and the bar of a video. */
export function WalkView({ showing, core, room, seen, onLeave, ref }: Props) {
  const { walk, commit, voices, mark } = showing;
  const root = useRef<HTMLElement>(null);
  const page = { stage: useRef<HTMLDivElement>(null), code: useRef<HTMLDivElement>(null), strip: useRef<HTMLDivElement>(null), lines: useRef<HTMLDivElement>(null), pointer: useRef<HTMLDivElement>(null), arrow: useRef<SVGSVGElement>(null), line: useRef<HTMLDivElement>(null) };
  const bar = useRef<HTMLDivElement>(null);
  const time = useRef<HTMLSpanElement>(null);
  const player = useRef<Player | null>(null);
  const shownRate = useRef(1);
  const [view, setView] = useState<PlayerView | null>(null);
  const [fault, setFault] = useState("");
  const [calm, setCalm] = useState(false);
  useImperativeHandle(ref, () => ({ focus: () => root.current?.focus() }), []);

  useEffect(() => {
    let gone = false;
    const panes: CodePane[] = [];
    const showProgress = (p: Progress) => {
      const rate = shownRate.current;
      [...(bar.current?.children ?? [])].forEach((el, i) => {
        const piece = el as HTMLElement;
        piece.style.flexGrow = String(p.parts[i]);
        piece.style.setProperty("--done", String(i < p.part ? 1 : i > p.part ? 0 : p.at / Math.max(1, p.parts[i])));
      });
      if (time.current) time.current.textContent = `${clockText((sum(p.parts.slice(0, p.part)) + p.at) / rate)} / ${clockText(sum(p.parts) / rate)}`;
    };
    const start = async () => {
      for (const [host, kind] of [[page.code, "file"], [page.lines, "lines"]] as const) {
        const pane = await room.walkCode(host.current!, kind);
        if (gone) return pane.dispose();
        panes.push(pane);
      }
      const kept = Number(stored(rateKey));
      const rate = rates.includes(kept) ? kept : 1;
      shownRate.current = rate;
      player.current = new Player(
        { root: root.current!, stage: page.stage.current!, code: page.code.current!, strip: page.strip.current!, pointer: page.pointer.current!, arrow: page.arrow.current!, line: page.line.current! },
        walk,
        { code: panes[0], strip: panes[1] },
        (part, voice, signal) => core.walkSound(commit, part, voice, signal),
        { rate, voice: chosenVoice(voices), voices, spot: mark.spot, playing: mark.plays },
        {
          changed: (next) => {
            shownRate.current = next.rate;
            setView(next);
          },
          progress: showProgress,
          moved: (spot) => (mark.spot = spot),
          tells: (voice) => void core.tellWalks(voice).catch((e: unknown) => console.warn("the voice of the walks:", e)),
        },
      );
      mark.plays = false;
      root.current?.focus();
    };
    start().catch((e: unknown) => setFault(e instanceof Error ? e.message : String(e)));
    return () => {
      gone = true;
      player.current?.dispose();
      player.current = null;
      panes.forEach((p) => p.dispose());
      page.stage.current?.replaceChildren();
    };
  }, [showing]);

  // One who goes to another place comes back to the sentence.
  useEffect(() => {
    if (!seen) player.current?.pause();
  }, [seen]);

  const playing = view?.playing ?? false;
  const rest = useRef(0);
  const stir = () => {
    setCalm(false);
    clearTimeout(rest.current);
    if (playing) rest.current = window.setTimeout(() => setCalm(true), stirs);
  };
  useEffect(() => {
    stir();
    return () => clearTimeout(rest.current);
  }, [playing]);

  const onKey = (ev: KeyboardEvent) => {
    if (ev.ctrlKey || ev.metaKey || ev.altKey || ev.shiftKey) return;
    const p = player.current;
    const does: Record<string, () => void> = { " ": () => p?.toggle(), ArrowRight: () => p?.forth(), ArrowLeft: () => p?.back(), Escape: onLeave };
    if (!does[ev.key]) return;
    ev.preventDefault();
    if (!ev.repeat || ev.key.startsWith("Arrow")) does[ev.key]();
  };
  const nextRate = () => {
    const rate = rates[(rates.indexOf(view!.rate) + 1) % rates.length];
    store(rateKey, String(rate));
    player.current?.setRate(rate);
  };
  const nextVoice = () => {
    const all = [...voices, ""];
    const voice = all[(all.indexOf(view!.coming || view!.voice) + 1) % all.length];
    keepVoice(voice);
    player.current?.choose(voice);
  };
  const part = walk.parts[view?.part ?? 0];
  const place = part && (view?.part ?? 0) > 0 ? (part.breaks && part.scene !== walk.parts[0].scene ? `${sceneName(walk, part.scene)} › ${part.name}` : part.name) : "";
  const [path, before] = pathOf(view?.path ?? null);

  return (
    <section
      ref={root}
      className={["walk", !playing && "paused", calm && playing && "calm"].filter(Boolean).join(" ")}
      tabIndex={-1}
      aria-label={`A walk: ${walk.title}`}
      onKeyDown={onKey}
      onMouseMove={stir}
      onMouseUp={() => root.current?.focus()}
    >
      <div className="walk-stage" ref={page.stage} onClick={() => player.current?.toggle()} />
      <aside className="walk-code" aria-label="The code">
        <header>
          <strong>{path.slice(path.lastIndexOf("/") + 1)}</strong>
          <span>{path.slice(0, Math.max(0, path.lastIndexOf("/")))}</span>
          {before && <em>before</em>}
        </header>
        <div className="walk-file monaco" ref={page.code} />
      </aside>
      <div className="walk-strip" ref={page.strip}>
        <div className="monaco" ref={page.lines} />
      </div>
      <div className="walk-where">
        <button className="icon-btn" type="button" title="Leave the walk (Esc)" onClick={onLeave}>
          <X />
          <span className="visually-hidden">Leave the walk</span>
        </button>
        <strong>{walk.title}</strong>
        {place && <span>{place}</span>}
      </div>
      {view?.silent && (
        <p className="walk-silent" role="status">
          {view.silent}
        </p>
      )}
      {(fault || view?.preparing) && (
        <p className="walk-wait" role="status">
          {fault ? `The walk cannot play: ${fault}` : "The voice gets ready…"}
        </p>
      )}
      <div className="walk-foot">
        <div className="foot-island" role="toolbar" aria-label="The walk">
          <button className="icon-btn" type="button" title="The sentence before (←)" onClick={() => player.current?.back()}>
            <SkipBack />
          </button>
          <button className="icon-btn" type="button" title={`${playing ? "Pause" : "Go on"} (Space)`} onClick={() => player.current?.toggle()}>
            {playing ? <Pause /> : <Play />}
          </button>
          <button className="icon-btn" type="button" title="The next sentence (→)" onClick={() => player.current?.forth()}>
            <SkipForward />
          </button>
          <div className="walk-bar" ref={bar}>
            {walk.parts.map((p, i) => (
              <button key={i} type="button" title={p.name} onClick={(ev) => player.current?.seek(i, shareOf(ev.currentTarget, ev.clientX))} />
            ))}
          </div>
          <span className="time" ref={time} />
          <button className="btn sm" type="button" title="How fast it goes" onClick={nextRate}>
            {view?.rate ?? 1}×
          </button>
          {voices.length > 0 && (
            <button className="btn sm voice" type="button" title="Who tells it: Pocket TTS by Kyutai, with voices of Alba MacKenna and VCTK (CC BY 4.0)" onClick={nextVoice}>
              {view?.coming || view?.voice ? <Volume2 /> : <VolumeOff />}
              <span>{view?.coming ? `${nameOf(view.coming)}…` : nameOf(view?.voice ?? "")}</span>
            </button>
          )}
        </div>
      </div>
      <div className="walk-pointer" ref={page.pointer}>
        <svg viewBox="0 0 24 26" ref={page.arrow} aria-hidden="true">
          <path d="M3 2 L3 20 L8.2 15.6 L11.6 23 L15 21.4 L11.7 14.3 L18.6 13.9 Z" />
        </svg>
        <div className="walk-line none" ref={page.line} aria-live="polite" />
      </div>
    </section>
  );
}

const sceneName = (walk: Showing["walk"], id: string): string => walk.scenes.find((s) => s.id === id)?.name ?? id;

/** A path of a walk as the repository has it, and whether the code is the one from before the change. */
export function pathOf(path: string | null): [path: string, before: boolean] {
  if (path === null) return ["", false];
  const cut = path.indexOf("/");
  return [path.slice(cut + 1), path.slice(0, cut) === "before"];
}

function shareOf(el: HTMLElement, x: number): number {
  const { left, width } = el.getBoundingClientRect();
  return width > 0 ? Math.min(1, Math.max(0, (x - left) / width)) : 0;
}
