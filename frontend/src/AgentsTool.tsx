import { ArrowUpRight, BotMessageSquare, ChevronDown, ChevronRight, ChevronsDownUp, ChevronsUpDown, CloudDownload, CornerDownRight, Eye, EyeOff, FolderGit2, History, Inbox, Laptop, Maximize2, Plus, RotateCw } from "lucide-react";
import { useEffect, useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type MouseEvent, type ReactElement, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { askedText, clockOf } from "./activity";
import { arranged, beforeStep, holdsPrompt, isAtFoot, isOpenIn, isProjectAtFoot, projectCounts, rowCounts, wantsYou, type Counts, type TreeLook } from "./arrange";
import { useToday } from "./clock";
import type { AgentsTree, Core, PastSession, PauseState, Session, TreeAgent, TreeRepository, WaitingResult } from "./core";
import { isEnded } from "./ended";
import { keepFocus, takeKey } from "./input";
import { isKey, keyOf } from "./keys";
import { Leaves } from "./Leaves";
import { sessionState, shownOf, tabTitle } from "./model";
import { SessionNameField } from "./NameField";
import { OfferLine, type OfferLineProps } from "./OfferLine";
import { plural } from "./overview";
import { cameOf } from "./past";
import { pausedRow } from "./pauseWork";
import { PastMark } from "./PastMark";
import { PlaceRows, type PlaceRowsProps } from "./PlaceRows";
import type { Point } from "./popup";
import { newIn, newOf, type Results } from "./results";
import { ShortId } from "./ShortId";
import { Skeleton } from "./Skeleton";
import { ViewFrame, type FrameOf } from "./Slots";
import { StateMark } from "./StateMark";
import { footOf, headerState, isHeld, noMain, onlyRepository, projectGroup, projectOfAgent, repositoryName, rowsOf, sessionsIn, type ProjectGroup, type ThreadLine, type TreeBranch, type TreeGroup, type TreeRow, type TreeView } from "./tree";
import { Tile } from "./Tile";
import { TreeCard } from "./TreeCard";
import { TreeFoot } from "./TreeFoot";
import { cardOf } from "./treeCards";
import { useHoverCard } from "./useHoverCard";
import { usePlate } from "./usePlate";
import { useRowDrag } from "./useRowDrag";
import { useTreeMotion, type Rising } from "./useTreeMotion";

/** The session has a row or a header on the screen, where its name can be a field; one on a thread has only the thread's heading. */
export function hasRow(view: TreeView | null, look: TreeLook, id: string): boolean {
  const among = (rows: readonly TreeRow[]) => rows.some((r) => r.session.id === id);
  const inGroup = (g: TreeGroup) => (look.footOpen || !isAtFoot(g, look)) && (g.main?.session.id === id || (isOpenIn(look, g.agent.name) && (among(g.line) || g.branches.some((b) => among(rowsOf(b))))));
  const inProject = ({ project, rows }: ProjectGroup) => isOpenIn(look, projectGroup(project.name)) && among(rows);
  return !!view && (view.groups.some(inGroup) || view.projects.some(inProject));
}

export interface AgentsToolProps extends PlaceRowsProps, OfferLineProps {
  frame: FrameOf;
  core: Core;
  /** The core's tree; none before its first answer. */
  tree: AgentsTree | null;
  /** The tree with what the feed says of its sessions. */
  view: TreeView | null;
  /** Why the core gave none. */
  error: string;
  /** The lights of sessions whose work is over, on their way up in the tree, for what tells of their work after them. */
  rising: Rising;
  /** The map lies over it and shows what happens. */
  covered: boolean;
  /** Unfolds it into the map. */
  onMap(): void;
  live: Session[];
  /** The results that wait for a session. */
  results: readonly WaitingResult[];
  /** The pause of all work, while one holds. */
  pause?: PauseState;
  home: string;
  /** The session on the screen. */
  current: string | null;
  /** The Project on the screen, in either room. */
  onScreen: string | null;
  look: TreeLook;
  onTurned(groups: ReadonlySet<string>): void;
  onFoot(open: boolean): void;
  /** The Operator puts an Agent before another one, or with "" after all. */
  onMoveAgent(name: string, before: string): void;
  onHideAgent(name: string, hidden: boolean): void;
  /** The view is to take the keys now; it says when it has them. */
  wantsKeys: boolean;
  onKeysTaken(): void;
  /** Esc gives the keys back to the program. */
  onLeave(): void;
  onSession(id: string): void;
  /** The tree shows the recent past sessions. */
  past: boolean;
  onPast(on: boolean): void;
  /** The past session that is open in the main area. */
  pastSession: string | null;
  /** Opens a past session, to read what it did. */
  onPastSession(id: string): void;
  /** Opens the list of an Agent's past sessions. */
  onAllPast(agent: string): void;
  /** Starts the main session of an Agent that has none, and shows it. */
  onOpenAgent(name: string): void;
  /** The Agents whose main session starts now. */
  opening: ReadonlySet<string>;
  /** The session whose name is a field in its row. */
  renaming: string | null;
  /** The rename ends: the new name, or null to keep the old one. */
  onRenamed(id: string, name: string | null): void;
  /** A right click on a session, at that point. */
  onMenu(id: string, at: Point): void;
  onAgentMenu(name: string, at: Point): void;
  onMakeAgent(project: string): void;
  onNewAgent(): void;
  /** Opens a repository's main checkout in the code room. */
  onRepository(project: string): void;
  /** Shows a Project that no Agent owns. */
  onProject(project: string): void;
  onNewIn(project: string): void;
  onProjects(): void;
  /** Reads kalfa again. */
  onRefresh(): void;
}

/**
 * The Agents tree: a group per kalfa Agent, whose header is its main session,
 * or starts one when the Agent has none; with no session at all the Agent is
 * that one line. The mark of the Agent's Project stands in the header with the
 * state of the main session in its corner, and becomes the arrow that folds the
 * group under the pointer, where there is something to fold. The group on the
 * screen is open, and each other one is its header, which says how many of its
 * rows ask or work, until its arrow opens it too.
 * A line runs from the mark to each session that the main one started; each
 * orchestrator with its workers and the threads it sent, each thread the Agent
 * received and the Operator's own sessions branch off at their heading.
 * A group ends with the Agent's repositories when they are several. The Agents
 * stand in the Operator's order, which a drag of a header or the keys change,
 * and those that the Operator hid or that are at rest are marks at the foot. After the
 * Agents come the Projects that no Agent owns. A repository that is no Project here leads to its offer, as
 * does the header of an Agent whose store is one: no session can start in it.
 * What a row does not say is in its card, on hover and on focus. A click leaves the
 * keys where they are, and a right click opens the session's menu. A session
 * whose work is over has no row; its report is the way to it while it lives.
 */
export function AgentsTool(p: AgentsToolProps) {
  const { frame, tree, view, live, results, current, onScreen, renaming } = p;
  const { look } = p;
  const { agentOnScreen, footOpen = false } = look;
  const root = useRef<HTMLDivElement>(null);
  const lights = useRef<SVGSVGElement>(null);
  const onPress = usePlate(root);
  const rowGoes = useTreeMotion(root, lights, view, p.rising, p.covered);
  const cardId = useId();
  const card = useHoverCard(root);
  const today = useToday();
  const { stand, foot } = arranged(view?.groups ?? [], look);
  const projects = view?.projects.filter((g) => !isProjectAtFoot(g, look)) ?? [];
  const projectsAtFoot = view?.projects.filter((g) => isProjectAtFoot(g, look)) ?? [];
  const standing = stand.map((g) => g.agent.name);
  const drag = useRowDrag(
    () => [...(root.current?.querySelectorAll<HTMLElement>("[data-stands]") ?? [])],
    (from, { before }) => p.onMoveAgent(standing[from], standing[before] ?? ""),
    root,
  );
  const refocus = useRef("");
  const keysAt = useRef<{ el: Element; group?: string } | null>(null);
  useLayoutEffect(() => {
    const lost = keysAt.current && !keysAt.current.el.isConnected && document.activeElement === document.body ? groupAt(keysAt.current.group) : "";
    const to = refocus.current || lost;
    if (to) root.current?.querySelector<HTMLElement>(to)?.focus();
    refocus.current = "";
  });

  const { wantsKeys, onKeysTaken } = p;
  useEffect(() => {
    if (!wantsKeys) return;
    (root.current?.querySelector<HTMLElement>('[data-nav][aria-current="true"]') ?? root.current?.querySelector<HTMLElement>("[data-nav]"))?.focus();
    onKeysTaken();
  }, [wantsKeys, onKeysTaken]);

  const turn = (group: string) => {
    const next = new Set(look.turnedByHand);
    if (!next.delete(group)) next.add(group);
    p.onTurned(next);
  };
  const hasGroups = !!view && (view.groups.length > 0 || view.projects.some((g) => g.rows.length > 0));
  const turnable = [...stand.filter(hasInside).map((g) => g.agent.name), ...projects.filter((g) => g.rows.length > 0).map((g) => projectGroup(g.project.name))];
  const others = turnable.filter((group) => group !== look.lastOnScreen);
  const allOpen = turnable.every((group) => isOpenIn(look, group));
  const turnsAll = allOpen ? "Shut every group but the one on the screen" : "Open every group";

  const moveByKeys = (name: string, step: -1 | 1) => {
    const before = beforeStep(standing, name, step);
    if (before === null) return;
    refocus.current = groupAt(name);
    p.onMoveAgent(name, before);
  };
  const hideByKeys = (name: string) => {
    const hides = !view?.groups.find((g) => g.agent.name === name)?.agent.hidden;
    const at = standing.indexOf(name);
    refocus.current = groupAt(hides && at >= 0 && name !== agentOnScreen ? (standing[at + 1] ?? standing[at - 1]) : name);
    p.onHideAgent(name, hides);
  };

  const onKeyDown = (ev: KeyboardEvent) => {
    const agent = (ev.target as HTMLElement).dataset.agent;
    const up = isKey(ev, "moveUp");
    if (agent && (up || isKey(ev, "moveDown"))) {
      moveByKeys(agent, up ? -1 : 1);
      return takeKey(ev);
    }
    if (ev.ctrlKey || ev.altKey || ev.metaKey || ev.shiftKey) return;
    const target = ev.target as HTMLElement;
    const header = target.closest(".gh")?.querySelector<HTMLElement>("[data-group]");
    const at = target.closest<HTMLElement>("[data-nav]") ?? header; // the repository in a header is on the header's line
    const acts = [...(header?.closest(".gh")?.querySelectorAll<HTMLElement>(".grepo") ?? [])];
    const all = [...(root.current?.querySelectorAll<HTMLElement>("[data-nav]:not(:disabled)") ?? [])]; // a repository that is no Project takes no keys
    const go = (i: number) => all[Math.max(0, Math.min(i, all.length - 1))]?.focus();
    const group = at?.dataset.group;
    const open = at?.getAttribute("aria-expanded"); // none where there is nothing to fold
    switch (ev.key) {
      case "ArrowDown":
        go(all.indexOf(at!) + 1);
        break;
      case "ArrowUp":
        go(all.indexOf(at!) - 1);
        break;
      case "Home":
        go(0);
        break;
      case "End":
        go(all.length - 1);
        break;
      case "ArrowLeft":
        if (target.matches("[data-foot]")) p.onFoot(false);
        else if (target.matches(".foot-mark")) go(all.indexOf(target) - 1);
        else if (header && target !== header) (acts[acts.indexOf(target) - 1] ?? header).focus();
        else if (group) {
          if (open === "true") turn(group);
        } else at?.closest(".ag-group")?.querySelector<HTMLElement>("[data-group]")?.focus(); // from a row to its header
        break;
      case "ArrowRight":
        if (target.matches("[data-foot]")) p.onFoot(true);
        else if (target.matches(".foot-mark")) go(all.indexOf(target) + 1);
        else if (group && open === "false") turn(group);
        else if (header) acts[acts.indexOf(target) + 1]?.focus();
        break;
      case "h":
        if (!agent) return;
        hideByKeys(agent);
        break;
      case "p":
        p.onPast(!p.past);
        break;
      case "Escape":
        p.onLeave();
        break;
      default:
        return;
    }
    takeKey(ev);
  };

  const ways: RepositoryWays = { offers: p.offers, onOpen: p.onRepository, onOffer: p.onOffer };
  const isOffered = (key: string | undefined) => p.offers.some((o) => o.key === key);
  const none = (agent: TreeAgent) => noMain(agent, { offered: isOffered(agent.store), starts: p.opening.has(agent.name) });

  const shown = card.at && tree && cardOf(card.at.key, view, live, none);

  const menu = (id: string | undefined, open = p.onMenu) => (ev: MouseEvent) => {
    if (!id) return;
    ev.preventDefault();
    open(id, { x: ev.clientX, y: ev.clientY });
  };
  const field = (s: Session) => <SessionNameField session={s} onEnd={(name) => p.onRenamed(s.id, name)} />;

  const markOf = (s: Session) => (pausedRow(s, p.pause).paused ? "paused" : sessionState(s));
  const markOfHeader = (g: TreeGroup) => {
    const state = headerState(g);
    return g.main && state !== "waiting" && state !== "working" ? markOf(g.main.session) : state;
  };
  const wordOf = (s: Session): ReactNode => {
    const { ends } = pausedRow(s, p.pause);
    return endWord(s) ?? (ends ? <span className="end" title={ends}>ends {ends}</span> : null);
  };

  /** A session's row: on the first line of its group, or a step in on a branch, where an orchestrator's is the heading. */
  const row = (r: TreeRow, on: "line" | "branch" | "lead", last: boolean): ReactNode => (
    <Leaves key={r.session.id} by={(el) => rowGoes(r.session.id, el)}>{stationRow(r, words("gr", on === "branch" && "d1", on === "lead" && "lead", last && "last"))}</Leaves>
  );

  const stationRow = (r: TreeRow, where: string): ReactElement => {
    const state = markOf(r.session);
    const here = r.session.id === current;
    const place = words(where, state === "waiting" && "waits", here && "here", r.moved && "moved");
    if (r.session.id === renaming) {
      return (
        <div className={place} data-session={r.session.id}>
          <StateMark state={state} bare />
          {field(r.session)}
        </div>
      );
    }
    return (
      <button
        type="button"
        className={place}
        data-nav
        data-session={r.session.id}
        data-card={`s:${r.session.id}`}
        aria-current={here}
        aria-describedby={card.at?.key === `s:${r.session.id}` ? cardId : undefined}
        onClick={() => p.onSession(r.session.id)}
        onContextMenu={menu(r.session.id)}
      >
        {r.moved && state === "idle" ? <Laptop className="gaway" /> : <StateMark state={state} bare />}
        <span className="name">{tabTitle(r.session)}</span>
        <ShortId of={r.session} />
        <ResultMark of={newIn(results, r.session.id)} />
        {wordOf(r.session) ?? (r.end && <span className="end">{r.end}</span>)}
      </button>
    );
  };

  /** The row of a session that ended: how its Task was closed, what came of it, and when. */
  const pastRow = (s: PastSession, last: boolean): ReactNode => {
    const came = cameOf(s);
    return (
      <button
        key={s.id}
        type="button"
        className={words("gr past d1", last && "last", s.id === p.pastSession && "here")}
        aria-current={s.id === p.pastSession}
        data-nav
        data-card={`p:${s.id}`}
        aria-describedby={card.at?.key === `p:${s.id}` ? cardId : undefined}
        onClick={() => p.onPastSession(s.id)}
      >
        <PastMark of={s} />
        <span className="name-first">
          <span className="name">{s.label}</span>
          {came && <span className="came">{came}</span>}
        </span>
        <span className="end">{clockOf(s.ended, today)}</span>
      </button>
    );
  };

  /** The last past sessions that stand under nothing that lives, at the foot of their Agent's group; the heading leads to all of them. */
  const pastBranch = (agent: string, rows: PastSession[], all: number): ReactNode => (
    <div className="gbranch last">
      <button type="button" className="gsub thread pasts" data-nav title={`All past sessions of ${agent}`} onClick={() => p.onAllPast(agent)}>
        <span className="t">Past</span>
        <span className="end">{all} in all</span>
      </button>
      {rows.map((s, i) => pastRow(s, i === rows.length - 1))}
    </div>
  );

  const threadButton = ({ key, target }: ThreadLine, className: string, here: boolean, says: ReactNode, session?: string) => (
    <button
      key={key}
      type="button"
      className={className}
      data-nav
      data-session={session}
      data-card={`t:${key}`}
      aria-current={here}
      aria-describedby={card.at?.key === `t:${key}` ? cardId : undefined}
      onClick={() => target && p.onSession(target.id)}
      onContextMenu={menu(target?.id)}
    >
      {says}
    </button>
  );

  /** The heading of a thread that the Agent received, which stands for the session on it. */
  const threadHead = (l: ThreadLine, alone: boolean): ReactNode => {
    const { thread, session } = l;
    const here = !!thread.session && thread.session === current;
    return threadButton(
      l,
      words("gsub thread", alone && "alone", here && "here"),
      here,
      <>
        <CornerDownRight className="sign" />
        <span className="t">
          <b>{thread.from.agent}</b> {thread.summary}
        </span>
        <ShortId of={session} />
        {thread.session && <ResultMark of={newIn(results, thread.session)} />}
        {isHeld(thread) ? held : session && wordOf(session)}
      </>,
      session?.id,
    );
  };

  /** A thread that an orchestrator sent: only a way there. The session on it, and what it says of itself, is under its own Agent. */
  const sentLine = (l: ThreadLine, last: boolean): ReactNode =>
    threadButton(
      l,
      words("gsent", last && "last"),
      false,
      <>
        <ArrowUpRight className="sign" />
        <span className="t">
          <span className="visually-hidden">Asked </span>
          <b>{l.thread.to}</b> {l.thread.summary}
        </span>
        {isHeld(l.thread) && held}
      </>,
    );

  const branch = (b: TreeBranch, last: boolean): ReactNode => {
    const { thread, lead, rows, past, sent } = b;
    const after = past.length + sent.length;
    return (
      <div key={b.key} className={words("gbranch", lead && "led", last && "last")}>
        {lead && row(lead, "lead", rows.length + after === 0)}
        {thread && threadHead({ ...b, thread }, rows.length + after === 0)}
        {!lead && !thread && (
          <div className="gsub">
            <span className="t">Yours</span>
          </div>
        )}
        {rows.map((r, i) => row(r, "branch", after === 0 && i === rows.length - 1))}
        {past.map((s, i) => pastRow(s, sent.length === 0 && i === past.length - 1))}
        {sent.map((l, i) => sentLine(l, i === sent.length - 1))}
      </div>
    );
  };

  /** The header of a group: open is null where there is nothing to fold, and main is its second line. A shut group counts what its rows would say. */
  const header = (
    { group, name, mark, open, counts, waiting = null, main, hidden, moves }: { group: string; name: string; mark: ReactNode; open: boolean | null; counts: Counts; waiting?: Results | null; main?: ReactNode; hidden?: boolean; moves?: ReturnType<typeof drag.handlers> },
    button: { agent?: string; session?: string; card?: string; here?: boolean; onMenu?(ev: MouseEvent): void; none?: { says: string; word: string }; says?: string; field?: ReactNode; onClick(): void },
    end?: ReactNode,
  ) => {
    const showsCounts = open === false && counts.asks + counts.works > 0;
    return (
      <div className={words("gh", !main && "single", open !== null && "folds", !!end && "leads", button.none && "quiet", button.here && "here", hidden && "hidden")} data-session={button.session} onContextMenu={button.onMenu} {...moves} onClickCapture={(ev) => drag.endsDrag(ev) && ev.stopPropagation()}>
        <button
          type="button"
          className="to-main"
          data-nav
          data-group={group}
          data-agent={button.agent}
          data-card={button.card}
          aria-current={button.here ?? false}
          aria-expanded={open ?? undefined}
          aria-describedby={button.card && card.at?.key === button.card ? cardId : undefined}
          onClick={button.onClick}
        >
          {mark}
          <span className="gname">{name}</span>
          {(button.none?.says ?? button.says) && <span className="visually-hidden">{button.none?.says ?? button.says}</span>}
          {(waiting || showsCounts || button.none?.word || hidden) && (
            <span className="gside">
              <ResultMark of={waiting} />
              {hidden && <span className="gsum">hidden</span>}
              {button.none?.word && <span className="gsum">{button.none.word}</span>}
              {showsCounts && <Counted {...counts} />}
            </span>
          )}
          {!button.field && main}
        </button>
        {button.field && <div className="gfield">{button.field}</div>}
        {open !== null && (
          <button type="button" className="gfold" tabIndex={-1} title={`${open ? "Fold" : "Open"} ${name}`} onClick={() => turn(group)}>
            {open ? <ChevronDown /> : <ChevronRight />}
            <span className="visually-hidden">{`${open ? "Fold" : "Open"} ${name}`}</span>
          </button>
        )}
        {!button.field && end}
      </div>
    );
  };

  const openAgent = ({ agent: { name, store }, main }: TreeGroup, noStore: () => void) => {
    if (main) p.onSession(main.session.id);
    else if (!store) noStore();
    else if (isOffered(store)) p.onOffer(store);
    else p.onOpenAgent(name);
  };
  const agentsMenu = ({ agent, main }: TreeGroup) => (main ? menu(main.session.id) : menu(agent.name, p.onAgentMenu));

  const topic = ({ agent, main, threads }: TreeGroup): ReactNode => {
    if (!main) return secondLine("off", none(agent).says);
    const sessions = sessionsIn(threads);
    const asking = sessions.find(asksNow);
    if (asking) {
      const question = (
        <>
          <span className="visually-hidden">asks: </span>
          {askedText(asking, p.home)}
        </>
      );
      return secondLine("asks", question);
    }
    return secondLine("", tabTitle(main.session), wordOf(sessions.find(wantsYou) ?? main.session));
  };

  /** An Agent's group, in its place or, with none, at the foot. */
  const group = (g: TreeGroup, place?: number): ReactNode => {
    const { agent, main, line, branches } = g;
    const past = g.past?.rows ?? [];
    const runs = line.length + branches.length > 0;
    const only = onlyRepository(agent);
    const foot = agent.repositories.length > 1;
    const isOpen = isOpenIn(look, agent.name);
    const open = hasInside(g) ? isOpen : null;
    const quiet = !main && !runs;
    const hides = agent.hidden ? `Show ${agent.name} again (H)` : `Hide ${agent.name} at the foot of the tree (H)`;
    return (
      <section key={agent.name} className={words("ag-group", open ? "open" : !isOpen && "shut", !runs && "bare", place !== undefined && drag.classAt(place))} data-stands={place} aria-label={`The Agent ${agent.name}`}>
        {header(
          {
            group: agent.name,
            name: agent.name,
            mark: <Tile name={agent.name} project={projectOfAgent(agent)} state={markOfHeader(g)} />,
            open,
            counts: rowCounts(g),
            waiting: newOf(results, agent.name),
            hidden: agent.hidden && place !== undefined,
            moves: place === undefined ? undefined : drag.handlers(place),
            main: !quiet && topic(g),
          },
          {
            agent: agent.name,
            session: main?.session.id,
            card: main ? `s:${main.session.id}` : `a:${agent.name}`,
            here: !!main && main.session.id === current,
            onMenu: agentsMenu(g),
            none: quiet ? none(agent) : undefined,
            field: main && main.session.id === renaming && field(main.session),
            onClick: () => openAgent(g, () => open !== null && turn(agent.name)),
          },
          <span className="gacts">
            <button className={words("grepo ghide", agent.hidden && "shows")} type="button" title={hides} aria-label={hides} onClick={() => p.onHideAgent(agent.name, !agent.hidden)}>
              {agent.hidden ? <Eye /> : <EyeOff />}
            </button>
            {only && <RepositoryWay to={only} inHeader {...ways} />}
          </span>,
        )}
        {open && (
          <div className="grows">
            {line.map((r, i) => row(r, "line", branches.length + past.length === 0 && i === line.length - 1))}
            {branches.map((b, i) => branch(b, past.length === 0 && i === branches.length - 1))}
            {g.past && past.length > 0 && pastBranch(agent.name, past, g.past.all)}
            {foot && <Repositories list={agent.repositories} {...ways} />}
          </div>
        )}
      </section>
    );
  };

  const projectSection = (g: ProjectGroup): ReactNode => {
    const { project, rows } = g;
    const { name, dir } = project;
    const key = projectGroup(name);
    const isOpen = isOpenIn(look, key);
    const open = rows.length > 0 ? isOpen : null;
    const says = "no Agent";
    const starts = `New session in ${name}`;
    const makes = `Make ${name} an Agent`;
    return (
      <section key={key} className={words("ag-group plain", open ? "open" : !isOpen && "shut")} aria-label={`The Project ${name}, which has no Agent`}>
        {header(
          { group: key, name, mark: <Tile name={name} project={name} />, open, counts: projectCounts(g) },
          { card: `g:${name}`, here: name === onScreen && !current, none: open === null ? { says, word: "" } : undefined, says, onClick: () => p.onProject(name) },
          <span className="gacts three">
            <button className="grepo" type="button" title={makes} aria-label={makes} onClick={() => p.onMakeAgent(name)}>
              <BotMessageSquare />
            </button>
            <button className="grepo" type="button" title={starts} aria-label={starts} onClick={() => p.onNewIn(name)}>
              <Plus />
            </button>
            <RepositoryWay to={{ key: name, project: name, dir }} inHeader {...ways} />
          </span>,
        )}
        {open && <div className="grows">{rows.map((r) => row(r, "line", false))}</div>}
      </section>
    );
  };

  return (
    <ViewFrame
      view="agents"
      frame={frame}
      className="agents-tool"
      strip={
        hasGroups && (
          <button className="map-key" type="button" title={`The map: every Agent at once (${keyOf("map")})`} onClick={p.onMap}>
            <Maximize2 />
            Map
          </button>
        )
      }
      acts={
        <>
          <button className="icon-btn" type="button" title="New Agent" onClick={p.onNewAgent}>
            <Plus />
            <span className="visually-hidden">New Agent</span>
          </button>
          {hasGroups && (
            <button className="icon-btn" type="button" aria-pressed={p.past} title={`${p.past ? "Hide" : "Show"} the recent past sessions (P)`} onClick={() => p.onPast(!p.past)}>
              <History />
              <span className="visually-hidden">Show the recent past sessions</span>
            </button>
          )}
          {others.length > 0 && (
            <button className="icon-btn" type="button" title={turnsAll} onClick={() => p.onTurned(new Set(allOpen ? [] : others))}>
              {allOpen ? <ChevronsDownUp /> : <ChevronsUpDown />}
              <span className="visually-hidden">{turnsAll}</span>
            </button>
          )}
        </>
      }
    >
      <div
        className="scroll atree"
        ref={root}
        onMouseDown={keepFocus}
        onKeyDown={onKeyDown}
        {...card.handlers}
        onPointerDown={(ev) => {
          card.handlers.onPointerDown();
          onPress(ev);
        }}
        onFocus={(ev) => {
          card.handlers.onFocus(ev);
          keysAt.current = { el: ev.target, group: groupWith(ev.target) };
        }}
        onBlur={() => {
          card.handlers.onBlur();
          keysAt.current = null;
        }}
      >
        <PlaceRows place={p.place} forYou={p.forYou} onPlace={p.onPlace} past={p.past} />
        {!view && !p.error && <Skeleton />}
        {p.error && <p className="gfault">The Agents cannot be read: {p.error}</p>}
        {view && view.groups.length + view.projects.length === 0 && (
          <div className="empty-state">
            <strong>No Agents and no Projects yet.</strong>
            <span>An Agent that you make stands here with its sessions, and so does a Project that you add.</span>
            <button className="btn primary" type="button" onClick={p.onNewAgent}>
              New Agent
            </button>
            <button className="btn" type="button" onClick={p.onProjects}>
              Open Projects
            </button>
          </div>
        )}
        {view && view.groups.length + view.projects.length > 0 && (
          <div className={drag.on ? "ag-groups dragging" : "ag-groups"}>
            {stand.map(group)}
            {projects.length > 0 && <h3 className="gpart">Projects with no Agent</h3>}
            {projects.map(projectSection)}
            <TreeFoot
              agents={foot}
              projects={projectsAtFoot}
              open={footOpen}
              onOpen={p.onFoot}
              whyNoMain={(agent) => none(agent).says}
              onAgent={(g) => openAgent(g, () => p.onFoot(true))}
              onProject={p.onProject}
              onMenu={(g, ev) => agentsMenu(g)(ev)}
            >
              {foot.map((g) => group(g))}
              {projectsAtFoot.map(projectSection)}
            </TreeFoot>
          </div>
        )}
        {view && <OfferLine offers={p.offers} onOffer={p.onOffer} />}
        {view && view.faults.length > 0 && (
          <p className="gfault" title={view.faults.join("\n")}>
            <span>{view.faults[0]}</span>
            <button className="btn sm" type="button" onClick={p.onRefresh}>
              <RotateCw />
              Read again
            </button>
          </p>
        )}
        <svg ref={lights} className="tree-lights" aria-hidden="true" />
        {/* It stands over the well too, so it is no part of the tree. */}
        {shown && createPortal(<TreeCard id={cardId} of={shown} at={card.at!.row} core={p.core} home={p.home} />, document.getElementById("root")!)}
      </div>
    </ViewFrame>
  );
}

const groupAt = (group: string | undefined) => (group ? `[data-group="${CSS.escape(group)}"]` : "[data-foot]");
const groupWith = (el: HTMLElement) => el.dataset.group ?? el.closest(".ag-group")?.querySelector<HTMLElement>("[data-group]")?.dataset.group;
const hasInside = (g: TreeGroup) => g.line.length + g.branches.length + (g.past?.rows.length ?? 0) > 0 || g.agent.repositories.length > 1;

const secondLine = (kind: string, says: ReactNode, end?: ReactNode) => (
  <span className={words("gtopic", kind)}>
    <span className="name">{says}</span>
    {end}
  </span>
);

const yours = (word: string) => <span className="end held">{word}</span>;
const asksNow = (s: Session) => !isEnded(s) && !holdsPrompt(s) && sessionState(s) === "waiting";
/** A thread waits for the Operator's release. */
const held = yours("waits");

/** The one word at the end of a session's row that its mark does not say alone: what it wants of the Operator, or how many tasks run on after its agent's turn. */
function endWord(s: Session): ReactNode {
  if (isEnded(s)) return yours("ended");
  if (holdsPrompt(s)) return yours("prompt waits");
  const state = sessionState(s);
  if (state === "waiting") return yours("asks");
  return state === "background" ? <span className="end">{plural(shownOf(s)!.background!, "task", "tasks")}</span> : null;
}

function Counted({ asks, works }: Counts) {
  const says = [asks > 0 && plural(asks, "asks", "ask"), works > 0 && plural(works, "works", "work")].filter(Boolean).join(", ");
  return (
    <span className="counts" role="img" aria-label={says} title={says}>
      {asks > 0 && (
        <span>
          <i className="state waiting" />
          {asks}
        </span>
      )}
      {works > 0 && (
        <span>
          <i className="state working" />
          {works}
        </span>
      )}
    </span>
  );
}

/** Results that the Operator has not seen, with their number when there are more. */
function ResultMark({ of }: { of: Results | null }) {
  return (
    of && (
      <span className="gresult" title={`${of.text}:\n${of.lines}`}>
        <Inbox />
        {of.count > 1 && <span aria-hidden="true">{of.count}</span>}
        <span className="visually-hidden">{of.text}</span>
      </span>
    )
  );
}

interface RepositoryWays extends OfferLineProps {
  /** Opens a Project in the code room. */
  onOpen(project: string): void;
}

/** A repository as a way into the code room, or to its offer when it is no Project here: by its name, or in a header by a mark. */
function RepositoryWay({ to, inHeader = false, offers, onOpen, onOffer }: RepositoryWays & { to: TreeRepository; inHeader?: boolean }) {
  const offered = !to.project && offers.some((o) => o.key === to.key);
  const says = to.project ? `Open ${to.project} in the code room` : offered ? `${to.key} is not here: clone or add it` : `${to.key} is not a Project in booster`;
  const Mark = offered ? CloudDownload : FolderGit2;
  return (
    <button
      className={words(inHeader ? "grepo" : "rp", offered && "offered")}
      type="button"
      data-nav={inHeader ? undefined : true}
      disabled={!to.project && !offered}
      title={says}
      aria-label={inHeader ? says : undefined}
      onClick={() => (to.project ? onOpen(to.project) : onOffer(to.key))}
    >
      {inHeader ? <Mark /> : repositoryName(to)}
    </button>
  );
}

/** The repositories of an Agent that has several, on one line. */
function Repositories({ list, ...ways }: RepositoryWays & { list: TreeRepository[] }) {
  const [all, setAll] = useState(false);
  const { named, more } = footOf(list, all);
  return (
    <div className="grepos">
      <FolderGit2 />
      <span className="rps">
        {named.map((r) => (
          <RepositoryWay key={r.key} to={r} {...ways} />
        ))}
        {more > 0 && (
          <button className="rp" type="button" data-nav title={list.slice(named.length).map(repositoryName).join(", ")} onClick={() => setAll(true)}>
            {more} more
          </button>
        )}
      </span>
    </div>
  );
}

/** The class names that hold. */
function words(...names: (string | false | undefined)[]): string {
  return names.filter(Boolean).join(" ");
}
