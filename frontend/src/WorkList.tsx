import { ArrowRight, Check, Clock, FileLock, GitBranch, GitMerge, Laptop, Terminal, TriangleAlert, type LucideIcon } from "lucide-react";
import type { KeyboardEvent } from "react";
import { Branches, type BranchRow } from "./Branches";
import type { Elsewhere, Session, SyncView, WorkClick, WorkElsewhere } from "./core";
import { cameWords, clickOn, codeName, codeOffer, codeRows, comesNow, goesOn, leadCame, listWithSessionNames, machineOf, offerOf, refusedWords, showedHow, wasBusy, whyNone, withSessionNames, workKey, workName, workRows, type CodeRow, type Fact, type Offer, type WorkRow } from "./elsewhere";
import { keepFocus, takeKey } from "./input";
import { islandQuestion } from "./islandQuestion";
import { Machines } from "./Machines";
import { useIslandLight } from "./OpenIsland";
import { KeyBox, moved } from "./popup";
import { ProjectMark } from "./ProjectMark";
import { CommandLine, useCopy } from "./SetupParts";
import { StateMark } from "./StateMark";
import { syncLine, type KalfaUpdate, type SyncClick } from "./sync";
import { SyncLineOf } from "./SyncLineOf";

interface Props {
  /** Its works and its other code; the list is open only while there are some. */
  state: Elsewhere;
  /** The chosen row, by its key; one that left the list gives its place to the first. */
  chosen: string;
  onChoose(work: string): void;
  /** The Project here with a repository's key; none where booster has none. */
  projectOf(key: string): string | undefined;
  /** The running sessions, for what the one of before asks and for the names in a refusal. */
  sessions: readonly Session[];
  home: string;
  now: Date;
  sync: SyncView;
  /** The update of kalfa at a click in this window. */
  update: KalfaUpdate | null;
  /** The click that lets the sync go on. */
  onSync(click: SyncClick): void;
  /** Opens all that there is to say of the sync. */
  onSyncOpen(): void;
  onContinue(work: WorkElsewhere): void;
  /** Shows the session here that had the work before. */
  onSession(id: string): void;
  /** Puts a text on the clipboard. */
  onCopy(text: string): Promise<void>;
  onDismiss(): void;
}

/** What stands at the end of the line for the chosen row, and what its button does. */
interface End extends Pick<Offer, "name" | "next" | "facts" | "yes"> {
  /** The session here that had the work before asks something; by is its question, where it is known. */
  asks?: { by: ReturnType<typeof islandQuestion> | undefined };
  /** The work is on its way. */
  comes?: boolean;
  /** None while the button is off. */
  go?(): void;
}

const signs: Record<Exclude<Fact["kind"], "busy" | "part">, LucideIcon> = { no: TriangleAlert, join: GitMerge, heard: Clock, code: GitBranch, here: Check, stays: FileLock, command: Terminal };

/**
 * The work of the other machine as the branch that comes over: that machine
 * with its work below it, and a lit line through the chosen one to the dot
 * where it goes on here. Beside the dot stands what the Operator has to know
 * before the click, and the click is their yes to it. One line says how the
 * sync stands, since the sign of the machines opens the list. Up, Down and Tab
 * choose, and Enter clicks, or lets the sync go on while nothing can come. Code
 * that no work has, such as files edited by hand, stands below the work: no
 * session goes on with it, so there the click copies the command that brings it. The list is dismissed at any
 * time, and that stops nothing.
 */
export function WorkList({ state: given, chosen, onChoose, projectOf, sessions, home, now, sync, update, onSync, onSyncOpen, onContinue, onSession, onCopy, onDismiss }: Props) {
  const state = listWithSessionNames(given, sessions);
  const works = workRows(state.works);
  const codes = codeRows(state.code);
  const keys = [...works, ...codes].map((r) => r.key);
  const at = Math.max(0, keys.indexOf(chosen));
  const isCode = at >= works.length;
  const none = whyNone(state.works);
  const isShut = !!none && !isCode; // other code comes with a command of its own
  const { copy, saysOf } = useCopy(onCopy);

  const line = syncLine(sync, update, now, home, none);
  const toSync = () => (line.click && line.click !== "look" ? onSync(line.click) : onSyncOpen());
  const syncSays = <SyncLineOf line={line} onClick={toSync} />;

  const ofWork = (row: WorkRow): End => {
    const offer = offerOf(row, { click: clickOn(state, row.key), lead: row.isPart ? undefined : leadCame(row.work, state.clicks), none, now, home });
    const before = offer.way === "asks" ? row.work.session?.id : undefined;
    const asker = sessions.find((s) => s.id === before);
    const go = () => (before ? onSession(before) : onContinue(row.work));
    return { ...offer, asks: offer.way === "asks" ? { by: asker && islandQuestion(asker, home) } : undefined, comes: offer.way === "goes", go: offer.way === "off" || offer.way === "goes" ? undefined : go };
  };
  const ofCode = ({ code }: CodeRow): End => {
    const { command, ...offer } = codeOffer(code, { now, home });
    return { ...offer, yes: (command && saysOf(command)) || "Copy the command", go: command ? () => copy(command) : undefined };
  };
  const end = isCode ? ofCode(codes[at - works.length]) : ofWork(works[at]);
  useIslandLight(isShut || end.asks ? "var(--color-waiting)" : "var(--color-working)");

  const go = () => (isShut && line.click ? toSync() : end.go?.());
  const key = (ev: KeyboardEvent) => {
    if (ev.key === "Enter") return go();
    if (ev.key === "Tab") {
      takeKey(ev);
      return onChoose(keys[(at + (ev.shiftKey ? -1 : 1) + keys.length) % keys.length]);
    }
    const next = moved(ev, at, keys.length, "ArrowUp", "ArrowDown");
    if (next !== null) onChoose(keys[next]);
  };

  const machine = machineOf([...state.works, ...(state.code ?? [])]);
  const withParts = new Set(isCode ? [] : works[at].parts.map(workKey));
  /** How many parts stand between a row and the one that its line comes from. */
  const belowOf = (i: number) => (works[i]?.isPart || !works[i - 1]?.isPart ? 0 : works.slice(0, i).reverse().findIndex((b) => !b.isPart));
  const workLines = works.map((r, i): BranchRow => {
    const project = projectOf(r.work.project);
    const click = clickOn(state, r.key);
    const onWay = click && goesOn(click) && comesNow(click);
    return {
      key: r.key,
      below: belowOf(i),
      className: [r.isPart && "part", r.parts.length > 0 && "lead", withParts.has(r.key) && "lit"].filter(Boolean).join(" ") || undefined,
      title: r.work.goal,
      says: (
        <>
          {!r.isPart && <ProjectMark project={project} />}
          {!machine && !r.isPart && <span className="of">{r.work.from.machine}</span>}
          <span className="name">{workName(r.work)}</span>
          {(wasBusy(r.work.from) || onWay) && (
            <span className="run">
              <span className="state working" title={onWay || "A session was in work on it when the machine was last heard of"} />
            </span>
          )}
        </>
      ),
    };
  });
  const codeLines = codes.map(({ key, code }, i): BranchRow => ({
    key,
    below: belowOf(works.length + i),
    className: "code",
    title: "Unfinished code",
    says: (
      <>
        <ProjectMark project={projectOf(code.project)} />
        {!machine && <span className="of">{code.from.machine}</span>}
        <GitBranch className="of-branch" />
        <span className="name">{codeName(code)}</span>
      </>
    ),
  }));
  const head = (
    <>
      <Laptop className="machine" />
      <span className="name">{machine || "Your other machines"}</span>
    </>
  );

  return (
    <KeyBox label={`The work of ${machine || "your other machines"}`} className={isShut ? "new-session work-list is-shut" : "new-session work-list"} onDismiss={onDismiss} onKeyDown={key}>
      {line.above && syncSays}
      <Branches head={head} label="Work" rows={[...workLines, ...codeLines]} at={at} onChoose={(i) => onChoose(keys[i])} runs={end.comes}>
        <p className="given">
          {end.name}
          {end.next && <small>{end.next}</small>}
        </p>
        {end.asks ? (
          <div className="here-asks">
            {end.asks.by && (
              <p>
                {end.asks.by.own ? `“${end.asks.by.text}”` : end.asks.by.text}
                {end.asks.by.code && <code>{end.asks.by.code}</code>}
              </p>
            )}
            <p className="why">Your session here still asks you this. After your answer the same click goes on in that session.</p>
          </div>
        ) : (
          <Facts of={end.facts} onCopy={onCopy} />
        )}
        <div className="take" onMouseDown={keepFocus}>
          <button className="act" type="button" tabIndex={-1} onClick={onDismiss}>
            {end.comes || isCode ? "Close" : "Not now"}
          </button>
          {(!isCode || end.go) && (
            <button className="act first" type="button" tabIndex={-1} disabled={!end.go} aria-busy={!!end.comes} onClick={go}>
              {end.yes}
            </button>
          )}
        </div>
      </Branches>
      {!line.above && syncSays}
    </KeyBox>
  );
}

function Facts({ of, onCopy }: { of: readonly Fact[]; onCopy: Props["onCopy"] }) {
  return (
    <ul className="facts">
      {of.map((f, i) => {
        const Sign = f.toJoin ? signs.join : f.kind === "busy" || f.kind === "part" ? null : signs[f.kind];
        const isNo = f.kind === "part" && !f.toJoin && f.works === undefined;
        return (
          <li key={i} className={f.kind === "busy" ? "busy" : f.kind === "no" || isNo ? "no" : undefined}>
            {Sign ? <Sign /> : isNo ? <TriangleAlert /> : <StateMark state={f.kind === "busy" || f.works ? "working" : "idle"} bare />}
            {f.lines ? (
              <div className="whole">
                {f.lines.map((l, at) => (f.kind === "command" && l.isCommand ? <code key={at}>{l.text}</code> : l.isCommand ? <CommandLine key={at} label="Copy the command" command={l.text} onCopy={onCopy} /> : <p key={at}>{l.text}</p>))}
              </div>
            ) : (
              <span title={f.kind === "no" ? f.text : undefined}>
                {f.name && <b>{f.name}</b>} {f.text}
              </span>
            )}
          </li>
        );
      })}
    </ul>
  );
}

/** The word after a click: what came, what stayed and what comes after it, under a line that is whole now; or why nothing came, or that the command is there which joins two branches, with the way back to the work. */
export function ClickFace({ click, works, sessions, home, onOpen }: { click: WorkClick; works: readonly WorkElsewhere[]; sessions: readonly Session[]; home: string; onOpen(): void }) {
  const { title, text } = click.came ? cameWords(click, works) : refusedWords(withSessionNames(click, sessions), home);
  return (
    <section className="over-word" onMouseDown={keepFocus}>
      <Machines there={click.came?.from ?? click.work.from?.machine ?? "your other machine"} stop={click.came ? "all" : "middle"} knot={click.came ? Check : showedHow(click) ? GitMerge : TriangleAlert} />
      <div className="says">
        <div>
          <p className="asked">{title}</p>
          {text && (
            <p className="why" title={click.refused && text}>
              {text}
            </p>
          )}
        </div>
        {click.refused && (
          <button className="act" type="button" onClick={onOpen}>
            Look at it <ArrowRight />
          </button>
        )}
      </div>
    </section>
  );
}
