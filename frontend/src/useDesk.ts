import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { barStep, deskTabs } from "./desk";
import type { AgentKind, Core, DeskFolder, Session, Size } from "./core";
import type { BarHandle } from "./PromptBar";
import { findWords, intoTerminal } from "./barWay";
import type { AttachedTerminal } from "./terminal";
import type { TreeView } from "./tree";

interface Options {
  core: Pick<Core, "converse" | "openOnDesk" | "deskFolder">;
  sessions: readonly Session[];
  tree: TreeView | null;
  /** The Desk is on the screen. */
  open: boolean;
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

/** The words that left the field; id is their conversation's, once the core made it. */
interface Sent {
  text: string;
  folder: DeskFolder | null;
  id?: string;
}

/** How long the bar looks for its words in the terminal once the program took them, in ms. */
const findsWithin = 1500;
/** How long the bar stays over a program that takes nothing, in ms. */
const staysFor = 20_000;

/** The Desk: its tabs, and the prompt bar from the first word to the terminal. */
export function useDesk({ core, sessions, tree, open, shown, firstKind, terminal, measure, onShow, onAgent, onKeys }: Options) {
  const tabs = useMemo(() => deskTabs(sessions, tree), [sessions, tree]);
  const [text, setText] = useState("");
  const [picked, setKind] = useState<AgentKind | null>(null);
  const kind = picked ?? firstKind ?? "claude";
  const [folder, setFolder] = useState<DeskFolder | null>(null);
  const [fault, setFault] = useState("");
  const [sent, setSent] = useState<Sent | null>(null);
  const bar = useRef<BarHandle>(null);
  const now = useRef({ shown, onKeys, terminal });
  now.current = { shown, onKeys, terminal };

  const choose = useCallback(
    async (dir: string | null) => {
      const next = dir === null ? null : await core.deskFolder(dir);
      setFolder(next);
      setFault("");
    },
    [core],
  );

  const begin = () => {
    if (sent) return;
    if (folder?.agent) return onAgent(folder.agent);
    const words = text.trim();
    if (!words) return;
    setFault("");
    setSent({ text: words, folder });
    const started = folder ? core.openOnDesk(kind, folder.dir, words, measure()) : core.converse(kind, words, measure());
    started.then(
      (s) => {
        setSent({ text: words, folder, id: s.id });
        setText("");
        setFolder(null);
      },
      (e: unknown) => {
        setSent(null);
        setFault(e instanceof Error ? e.message : String(e));
      },
    );
  };

  const id = sent?.id;
  const came = id !== undefined && sessions.some((s) => s.id === id);
  const atBar = open && !shown;
  /** The one that began was shown, so the Operator who is elsewhere now went away from it. */
  const wasShown = useRef<string | undefined>(undefined);
  useEffect(() => {
    if (!came || shown?.id === id) return;
    if (atBar && wasShown.current !== id) onShow(id);
    else setSent(null);
    wasShown.current = id;
  }, [came, id, atBar, shown?.id, onShow]);

  /** The bar is over the terminal of the conversation that it began. */
  const covers = id !== undefined && shown?.id === id;
  const end = useCallback(() => {
    flushSync(() => setSent(null));
    now.current.onKeys();
  }, []);

  useEffect(() => {
    if (!covers) return;
    const began = performance.now();
    const words = sent!.text;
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

  return { tabs, bar, text, setText, kind, setKind, folder: sent ? sent.folder : folder, choose, fault, begin, end, sent, covers, atBar: atBar || covers };
}
