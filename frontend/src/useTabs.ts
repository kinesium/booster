import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { barStep } from "./desk";
import type { AgentKind, Core, DeskFolder, Session, Size } from "./core";
import { changedTab, droppedTab, editedTab, newTabAt, noNewTabs, openedTab, type NewTab, type NewTabs } from "./newTabs";
import type { BarHandle } from "./PromptBar";
import { findWords, intoTerminal } from "./barWay";
import type { AttachedTerminal } from "./terminal";

/** What has a row of tabs: the Desk, or an Agent with its threads. */
export interface TabPlace {
  key: string;
  tabs: readonly Session[];
  /** The Agent whose threads they are; none on the Desk. */
  agent?: string;
}

interface Options {
  core: Pick<Core, "converse" | "openOnDesk" | "deskFolder" | "beginThread">;
  sessions: readonly Session[];
  /** The one whose room is on the screen. */
  place: TabPlace | null;
  /** The prompt bar stands there and no session. */
  showsBar: boolean;
  /** The session on the screen. */
  shown: Session | null;
  /** What runs, before the Operator chose. */
  firstKind: AgentKind | undefined;
  terminal(): AttachedTerminal | undefined;
  measure(): Size;
  onShow(id: string): void;
  /** The folder is the work of a kalfa Agent: its main session shows. */
  onAgent(name: string): void;
  /** The terminal shows: it takes the keys. */
  onKeys(): void;
}

/** How long the bar looks for its words in the terminal once the program took them, in ms. */
const findsWithin = 1500;
/** How long the bar stays over a program that takes nothing, in ms. */
const staysFor = 20_000;

const noTabs: readonly Session[] = [];

/** The tabs of the place on the screen, those of each place that have not begun, and the prompt bar from the first word to the terminal. */
export function useTabs({ core, sessions, place, showsBar, shown, firstKind, terminal, measure, onShow, onAgent, onKeys }: Options) {
  const tabs = place?.tabs ?? noTabs;
  const placeKey = place?.key ?? "none";
  const [all, setAll] = useState<Readonly<Record<string, NewTabs>>>({});
  const news = all[placeKey] ?? noNewTabs;
  const change = useCallback((of: string, to: (t: NewTabs) => NewTabs) => setAll((was) => ({ ...was, [of]: to(was[of] ?? noNewTabs) })), []);
  const [picked, setPicked] = useState<AgentKind | null>(null);
  const bar = useRef<BarHandle>(null);
  const at = useMemo(() => newTabAt(news, picked), [news, picked]);
  /** The one whose words began the session on the screen: the bar is over that terminal still. */
  const begun = news.list.find((n) => n.sent?.id !== undefined && n.sent.id === shown?.id);
  const here = begun ?? at;
  const kind = here.kind ?? firstKind ?? "claude";
  const now = useRef({ shown, onKeys, terminal, begun });
  now.current = { shown, onKeys, terminal, begun };

  const edit = (to: Partial<NewTab>) => change(placeKey, (t) => editedTab(t, picked, here.key, to));
  const drop = useCallback((key: string) => change(placeKey, (t) => droppedTab(t, key)), [change, placeKey]);
  const show = useCallback((key: string) => change(placeKey, (t) => ({ ...t, at: key })), [change, placeKey]);
  /** Opens one more in a place, which need not be on the screen. */
  const add = useCallback((of: string, folder?: DeskFolder) => change(of, (t) => openedTab(t, showsBar && of === placeKey, picked, folder)), [change, showsBar, placeKey, picked]);
  const setKind = (next: AgentKind) => {
    setPicked(next);
    edit({ kind: next });
  };
  const choose = async (dir: string | null) => edit({ folder: dir === null ? null : await core.deskFolder(dir), fault: "" });

  const begin = () => {
    if (at.sent) return;
    if (at.folder?.agent) return onAgent(at.folder.agent);
    const words = at.text.trim();
    if (!words) return;
    edit({ text: words, fault: "", sent: {} });
    const started = place?.agent ? core.beginThread(place.agent, kind, words, measure()) : at.folder ? core.openOnDesk(kind, at.folder.dir, words, measure()) : core.converse(kind, words, measure());
    started.then(
      (s) => change(placeKey, (t) => changedTab(t, at.key, { sent: { id: s.id } })),
      (e: unknown) => change(placeKey, (t) => changedTab(t, at.key, { sent: null, fault: e instanceof Error ? e.message : String(e) })),
    );
  };

  /** The last one that was shown, so the Operator who is elsewhere now went away from it. */
  const wasShown = useRef<string | undefined>(undefined);
  useEffect(() => {
    for (const [of, { list }] of Object.entries(all)) {
      for (const { key, sent } of list) {
        const id = sent?.id;
        if (id === undefined) continue;
        if (shown?.id === id) wasShown.current = id;
        else if (wasShown.current !== id && !sessions.some((s) => s.id === id)) continue;
        else if (wasShown.current !== id && showsBar && of === placeKey && key === at.key) {
          wasShown.current = id;
          onShow(id);
        } else change(of, (t) => droppedTab(t, key));
      }
    }
  }, [all, sessions, shown?.id, showsBar, placeKey, at.key, onShow, change]);

  const covers = !!begun;
  const end = useCallback(() => {
    const { begun: over } = now.current;
    if (!over) return;
    flushSync(() => drop(over.key));
    now.current.onKeys();
  }, [drop]);

  useEffect(() => {
    if (!covers) return;
    const began = performance.now();
    const words = begun!.text;
    let [last, since, taken, goes] = ["", began, 0, false];
    const look = () => {
      const at = performance.now();
      const screen = now.current.terminal();
      const session = now.current.shown;
      if (goes || !session) return;
      const rows = screen?.rows() ?? [];
      const drawn = rows.join("\n").trimEnd();
      if (drawn !== last) [last, since] = [drawn, at];
      const step = barStep(session, drawn ? at - since : 0);
      if (step === "waits" && at - began < staysFor) return;
      const place = bar.current?.element;
      if (step !== "goes" || !screen || !place) {
        goes = true;
        return end();
      }
      taken ||= at;
      const found = findWords(rows, words);
      if (!found && at - taken < findsWithin) return;
      goes = true;
      void intoTerminal(place, screen.element, found && screen.boxOf(found)).then((clear) => {
        if (going) end();
        clear();
      });
    };
    let going = true;
    const timer = setInterval(look, 60);
    return () => {
      going = false;
      clearInterval(timer);
    };
  }, [covers, end]); // eslint-disable-line react-hooks/exhaustive-deps

  const isLeft = !!place?.agent && tabs.length > 0;
  const waiting = useMemo(() => (news.list.length > 0 ? news.list.filter((n) => !sessions.some((s) => s.id === n.sent?.id)) : showsBar && !isLeft ? [at] : []), [news.list, sessions, showsBar, isLeft, at]);
  /** An Agent's bar is empty and nobody asked for it: its thread began while the Operator was elsewhere. */
  const strayBar = showsBar && isLeft && news.list.length === 0;
  const stops = useMemo(() => [...tabs.map((t) => t.id), ...waiting.map((n) => n.key)], [tabs, waiting]);
  return { tabs, news: waiting, strayBar, stops, current: shown?.id ?? (showsBar ? at.key : null), here, kind, bar, atBar: showsBar || covers, covers, edit, setKind, choose, begin, end, add, show, drop };
}
