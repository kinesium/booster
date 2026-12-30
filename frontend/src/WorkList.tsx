import { ArrowRight, Check, Clock, FileLock, GitBranch, GitMerge, Laptop, TriangleAlert, type LucideIcon } from "lucide-react";
import type { KeyboardEvent } from "react";
import { Branches, type BranchRow } from "./Branches";
import type { Elsewhere, Session, SyncView, WorkClick, WorkElsewhere } from "./core";
import { cameWords, clickOn, comesNow, goesOn, leadCame, machineOf, offerOf, refusedWords, showedHow, wasBusy, whyNone, workKey, workName, workRows, type Fact } from "./elsewhere";
import { keepFocus, takeKey } from "./input";
import { islandQuestion } from "./islandQuestion";
import { Machines } from "./Machines";
import { useIslandLight } from "./OpenIsland";
import { KeyBox, moved } from "./popup";
import { ProjectMark } from "./ProjectMark";
import { CommandLine } from "./SetupParts";
import { StateMark } from "./StateMark";
import { syncLine, type KalfaUpdate, type SyncClick } from "./sync";
import { SyncLineOf } from "./SyncLineOf";

interface Props {
  /** Its works; the list is open only while there are some. */
  state: Elsewhere;
  /** The chosen work, by its key; one that left the list gives its place to the first. */
  chosen: string;
  onChoose(work: string): void;
  /** The Project here with a repository's key; none where booster has none. */
  projectOf(key: string): string | undefined;
  /** The running sessions, for what the one of before asks. */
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

const signs: Record<Exclude<Fact["kind"], "busy" | "part">, LucideIcon> = { no: TriangleAlert, join: GitMerge, heard: Clock, code: GitBranch, here: Check, stays: FileLock };

/**
 * The work of the other machine as the branch that comes over: that machine
 * with its work below it, and a lit line through the chosen one to the dot
 * where it goes on here. Beside the dot stands what the Operator has to know
 * before the click, and the click is their yes to it. One line says how the
 * sync stands, since the sign of the machines opens the list. Up, Down and Tab
 * choose, and Enter clicks, or lets the sync go on while nothing can come. It is
 * dismissed at any time, and that stops nothing.
 */
export function WorkList({ state, chosen, onChoose, projectOf, sessions, home, now, sync, update, onSync, onSyncOpen, onContinue, onSession, onCopy, onDismiss }: Props) {
  const rows = workRows(state.works);
  const at = Math.max(0, rows.findIndex((r) => r.key === chosen));
  const row = rows[at];
  const none = whyNone(state.works);
  const offer = offerOf(row, { click: clickOn(state, row.key), lead: row.isPart ? undefined : leadCame(row.work, state.clicks), none, now, home });
  const before = offer.way === "asks" ? row.work.session?.id : undefined;
  const asker = sessions.find((s) => s.id === before);
  const asks = asker && islandQuestion(asker, home);
  useIslandLight(none || offer.way === "asks" ? "var(--color-waiting)" : "var(--color-working)");

  const line = syncLine(sync, update, now, home, none);
  const toSync = () => (line.click && line.click !== "look" ? onSync(line.click) : onSyncOpen());
  const syncSays = <SyncLineOf line={line} onClick={toSync} />;

  const isOff = offer.way === "off" || offer.way === "goes";
  const go = () => {
    if (none && line.click) return toSync();
    if (isOff) return;
    if (before) onSession(before);
    else onContinue(row.work);
  };
  const key = (ev: KeyboardEvent) => {
    if (ev.key === "Enter") return go();
    if (ev.key === "Tab") {
      takeKey(ev);
      return onChoose(rows[(at + (ev.shiftKey ? -1 : 1) + rows.length) % rows.length].key);
    }
    const next = moved(ev, at, rows.length, "ArrowUp", "ArrowDown");
    if (next !== null) onChoose(rows[next].key);
  };

  const machine = machineOf(state.works);
  const withParts = new Set(row.parts.map(workKey));
  const lines = rows.map((r, i): BranchRow => {
    const project = projectOf(r.work.project);
    const click = clickOn(state, r.key);
    const onWay = click && goesOn(click) && comesNow(click);
    return {
      key: r.key,
      below: r.isPart ? 0 : rows[i - 1]?.isPart ? rows.slice(0, i).reverse().findIndex((b) => !b.isPart) : 0,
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
  const head = (
    <>
      <Laptop className="machine" />
      <span className="name">{machine || "Your other machines"}</span>
    </>
  );

  return (
    <KeyBox label={`The work of ${machine || "your other machines"}`} className={none ? "new-session work-list is-shut" : "new-session work-list"} onDismiss={onDismiss} onKeyDown={key}>
      {line.above && syncSays}
      <Branches head={head} label="Work" rows={lines} at={at} onChoose={(i) => onChoose(rows[i].key)} runs={offer.way === "goes"}>
        <p className="given">
          {offer.name}
          {offer.next && <small>{offer.next}</small>}
        </p>
        {offer.way === "asks" ? (
          <div className="here-asks">
            {asks && (
              <p>
                {asks.own ? `“${asks.text}”` : asks.text}
                {asks.code && <code>{asks.code}</code>}
              </p>
            )}
            <p className="why">Your session here still asks you this. After your answer the same click goes on in that session.</p>
          </div>
        ) : (
          <Facts of={offer.facts} onCopy={onCopy} />
        )}
        <div className="take" onMouseDown={keepFocus}>
          <button className="act" type="button" tabIndex={-1} onClick={onDismiss}>
            {offer.way === "goes" ? "Close" : "Not now"}
          </button>
          <button className="act first" type="button" tabIndex={-1} disabled={isOff} aria-busy={offer.way === "goes"} onClick={go}>
            {offer.yes}
          </button>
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
                {f.lines.map((l, at) => (l.isCommand ? <CommandLine key={at} label="Copy the command" command={l.text} onCopy={onCopy} /> : <p key={at}>{l.text}</p>))}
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
export function ClickFace({ click, works, home, onOpen }: { click: WorkClick; works: readonly WorkElsewhere[]; home: string; onOpen(): void }) {
  const { title, text } = click.came ? cameWords(click, works) : refusedWords(click, home);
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
