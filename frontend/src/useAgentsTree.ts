import { useCallback, useEffect, useRef, useState } from "react";
import type { AgentChange, AgentsTree, Core, Feed } from "./core";
import { withChange } from "./kalfa";
import { agentMoves, readDue } from "./tree";

/** How often the window looks whether the tree on the screen is to be read again; the core reads kalfa at most as often. */
const lookEvery = 60_000;

export interface AgentsTreeState {
  /** None before the first answer. */
  tree: AgentsTree | null;
  /** Why the last read failed. */
  error: string;
  /** Reads it now; kalfa too, with refresh. */
  read(refresh: boolean): void;
  took(change: AgentChange, gone: boolean): void;
  opened(agent: string): void;
  /** Shows a change of the Operator's order at once, and sends it after those before it. */
  arrange(edit: (tree: AgentsTree) => AgentsTree, send: () => Promise<void>): Promise<void>;
}

/**
 * The core's Agents tree while a view shows it: read at once, when a session
 * or a Project comes or goes, since the feed tells those, when work goes to
 * another machine or comes from it (works names what is there), and every minute
 * while an agent works or after one did, since only that changes what kalfa
 * says; a read runs kalfa a few times per Project, which takes seconds, so a window that starts first shows what the core
 * knows from its last one, and so does one that hears that kalfa said something new (kalfaSaid). An answer that says the same as the last one changes nothing, so a window
 * at rest draws nothing. past asks for the Agents' last past sessions too, and asked for one read at once,
 * by what needs the tree without a view of it.
 */
export function useAgentsTree(core: Core, on: boolean, connected: boolean, feed: Feed | null, past: boolean, works: string, asked: boolean): AgentsTreeState {
  const [state, setState] = useState<{ tree: AgentsTree | null; error: string }>({ tree: null, error: "" });
  const last = useRef("");
  const sessions = useRef(feed?.sessions ?? []);
  /** What is asked for now: an answer that comes after the switch says what the tree does not show any more. */
  const wanted = useRef(past);
  wanted.current = past;
  const turns = useRef({ last: 0, from: 0 });
  const sending = useRef({ last: Promise.resolve(), open: 0 });
  const projects = useRef(feed?.projects ?? []);
  projects.current = feed?.projects ?? [];
  /** When kalfa was read for the tree, and when an agent last changed its state, with the states then. */
  const times = useRef({ readAt: 0, movedAt: 0, moves: "" });
  useEffect(() => {
    sessions.current = feed?.sessions ?? [];
    const moves = agentMoves(sessions.current);
    if (moves !== times.current.moves) times.current = { ...times.current, moves, movedAt: Date.now() };
  }, [feed]);

  const take = useCallback(
    (answer: Promise<AgentsTree | null>) => {
      const turn = ++turns.current.last;
      answer.then(
        (tree) => {
          if (!tree || wanted.current !== past || turn < turns.current.from || sending.current.open > 0) return;
          times.current.readAt = Date.parse(tree.readAt);
          const says = JSON.stringify({ ...tree, readAt: "" });
          if (says === last.current) return;
          last.current = says;
          setState({ tree, error: "" });
        },
        (e: unknown) => {
          last.current = "";
          const error = e instanceof Error ? e.message : String(e);
          setState((s) => (s.error === error ? s : { ...s, error }));
        },
      );
    },
    [past],
  );
  const read = useCallback((refresh: boolean) => take(core.agents(refresh, past)), [core, past, take]);

  /** No read that runs now may bring back what the change took away. */
  const change = useCallback((edit: (tree: AgentsTree) => AgentsTree) => {
    turns.current.from = turns.current.last + 1;
    last.current = "";
    setState((s) => (s.tree ? { ...s, tree: edit(s.tree) } : s));
  }, []);

  const took = useCallback(
    (by: AgentChange, gone: boolean) => {
      change((tree) => withChange(tree, by, gone, projects.current));
      read(false);
    },
    [change, read],
  );

  const opened = useCallback(
    (agent: string) => {
      change((tree) => ({ ...tree, agents: tree.agents.map((a) => (a.name === agent ? { ...a, autonomous: true } : a)) }));
      read(false);
    },
    [change, read],
  );

  const arrange = useCallback(
    (edit: (tree: AgentsTree) => AgentsTree, send: () => Promise<void>) => {
      const queue = sending.current;
      change(edit);
      queue.open++;
      const sent = queue.last.then(send);
      queue.last = sent
        .catch(() => {})
        .then(() => {
          if (--queue.open > 0) return;
          change((tree) => tree);
          read(false);
        });
      return sent;
    },
    [change, read],
  );

  const open = feed ? feed.sessions.map((s) => (s.over ? `${s.id} over` : s.id)).concat(feed.projects.map((p) => p.name)).join("\n") : null;
  const reads = on && connected && open !== null;
  const readsOnce = asked && connected && open !== null;
  const none = state.tree === null;
  useEffect(() => {
    if (!(reads || readsOnce) || !none) return;
    core.knownAgents(past).then(
      (tree) => {
        if (tree && wanted.current === past) setState((s) => (s.tree ? s : { ...s, tree }));
      },
      () => {}, // the read below says what is wrong
    );
  }, [reads, readsOnce, none, core, past]);
  useEffect(() => {
    if (reads) read(false);
  }, [reads, open, works, read]);
  useEffect(() => {
    if (readsOnce) read(false);
  }, [readsOnce, read]);
  const said = feed?.kalfaSaid;
  useEffect(() => {
    if (reads && said) take(core.knownAgents(past));
  }, [reads, said, core, past, take]);
  useEffect(() => {
    if (!reads) return;
    const t = setInterval(() => readDue(sessions.current, times.current, Date.now()) && read(false), lookEvery);
    return () => clearInterval(t);
  }, [reads, read]);

  return { ...state, read, took, opened, arrange };
}
