import { Bot } from "lucide-react";
import { useContext, useEffect, useReducer, useRef, useState } from "react";
import { leftOver, type AnswerDrafts } from "./answerDraft";
import type { NextCard, Report, Session } from "./core";
import { countsIn, rowsIn, type ForYouList, type Wait } from "./forYouList";
import { ageText } from "./overview";
import { KeyBox, moved, useSelectedInView } from "./popup";
import { ProjectMark, ProjectMarks } from "./ProjectMark";
import { ReportCard } from "./ReportCard";
import { SessionMark } from "./SessionMark";
import { ShortId } from "./ShortId";
import type { MarkOfSession } from "./tree";
import { TypedAnswer, type SendAnswer } from "./TypedAnswer";
import { Where } from "./Where";

interface Props {
  list: ForYouList;
  now: Date;
  sessions: readonly Session[];
  /** The marks of the sessions and the requests, as the Agents tree has them. */
  marks: ReadonlyMap<string, MarkOfSession>;
  onSession(id: string): void;
  /** The words that are typed and not sent, which stay when the list closes. */
  drafts: AnswerDrafts;
  onAnswer: SendAnswer;
  /** Opens a report beside its session. */
  onReport(of: Wait): void;
  onSeen(of: Report): void;
  onStart(of: Report, next: NextCard): void;
  /** Puts a stuck one away until it moves again. */
  onLeave?(key: string): void;
  onDismiss(): void;
}

const parts = [
  { of: "questions", title: "Questions", act: "Go to it" },
  { of: "stuck", title: "Stuck", act: "Look" },
  { of: "reports", title: "Reports", act: "Open" },
] as const;

/** For you: all that waits for the Operator, of every Agent and of the Desk, in one list, the oldest question first. */
export function ForYou({ list, now, sessions, marks, onSession, drafts, onAnswer, onReport, onSeen, onStart, onLeave, onDismiss }: Props) {
  /** By its key, so that a row that goes above it does not move the choice. */
  const [chosen, setChosen] = useState(() => rowsIn(list)[0]?.key ?? "");
  const [, drawAgain] = useReducer((n: number) => n + 1, 0);
  /** A report with no session to lie beside opens here. */
  const [read, setRead] = useState("");
  const box = useRef<HTMLDivElement>(null);
  const projects = useContext(ProjectMarks);
  const rows = rowsIn(list);
  const at = rows.findIndex((r) => r.key === chosen);
  const isGone = at < 0;
  useSelectedInView(box, at);
  // The keys never go from a question that went away to the next one by themselves: what is half typed would answer it.
  useEffect(() => {
    const root = box.current;
    (root?.querySelector<HTMLElement>(".asked:has([aria-current=true]) textarea") ?? root?.closest<HTMLElement>("[role=dialog]"))?.focus({ preventScroll: true });
  }, [chosen, isGone]);
  const point = (w: Wait) => w.key !== chosen && !drafts.has(chosen) && setChosen(w.key);
  const open = (w: Wait | undefined) => {
    if (!w) return;
    if (!w.session) return w.report && setRead(read === w.key ? "" : w.key);
    if (w.report) onReport(w);
    else onSession(w.session);
  };
  return (
    <KeyBox
      label="For you"
      className="for-you"
      onDismiss={onDismiss}
      onKeyDown={(ev) => {
        const next = moved(ev, isGone && ev.key === "ArrowUp" ? 0 : at, rows.length, "ArrowUp", "ArrowDown");
        if (next !== null) setChosen(rows[next].key);
        else if (ev.key === "Enter") open(rows[at]);
        else if (ev.key.toLowerCase() === "l" && !ev.metaKey && !ev.ctrlKey && !(ev.target instanceof HTMLInputElement || ev.target instanceof HTMLTextAreaElement) && rows[at]?.leaves) onLeave?.(rows[at].leaves);
      }}
    >
      <h2>
        For you <span>{countsIn(list) || "Nothing waits."}</span>
      </h2>
      {leftOver(drafts, list).map(([key, draft]) => (
        <p className="left-over" role="status" key={key}>
          {draft.name} does not ask that any more, and did not get “{draft.text}”.{" "}
          <button type="button" tabIndex={-1} onClick={() => (drafts.delete(key), drawAgain())}>
            Drop it
          </button>
        </p>
      ))}
      <div className="results" ref={box}>
        {parts.map(
          ({ of, title, act }) =>
            list[of].length > 0 && (
              <section key={of} aria-label={title} className={of}>
                <h3>{title}</h3>
                {list[of].map((w) =>
                  read === w.key && w.report ? (
                    <ReportCard key={w.key} report={w.report} open now={now} sessions={sessions} onToggle={() => setRead("")} onSeen={() => onSeen(w.report!)} onStart={(next) => onStart(w.report!, next)} onSession={onSession} />
                  ) : (
                    <div key={w.key} className={w.asks ? "asked" : w.leaves && "leaves"} onMouseMove={() => point(w)}>
                      <button type="button" tabIndex={-1} className="wait" aria-current={rows[at] === w} disabled={!w.session && !w.report} onClick={() => open(w)}>
                        <SessionMark of={marks.get(w.mark ?? "")} none={projects.has(w.project ?? "") ? <ProjectMark project={w.project} named /> : <Bot />} />
                        <span className="who">
                          <b>{w.name}</b>
                          <ShortId of={w} />
                          {w.project && w.project !== w.name && <Where project={w.project}>{w.project}</Where>}
                        </span>
                        <time dateTime={w.since}>{w.since && ageText(w.since, now)}</time>
                        <span className="says">
                          {w.says} {w.code && <code>{w.code}</code>}
                        </span>
                        <span className="does">{act}</span>
                      </button>
                      {w.leaves && onLeave && (
                        <button type="button" tabIndex={-1} className="leave" title="It goes from here until its session has another turn (L)" onClick={() => onLeave(w.leaves!)}>
                          Leave it
                        </button>
                      )}
                      {w.asks && <TypedAnswer row={w} drafts={drafts} onAnswer={onAnswer} onFocus={() => setChosen(w.key)} onDraft={drawAgain} />}
                    </div>
                  ),
                )}
              </section>
            ),
        )}
      </div>
    </KeyBox>
  );
}
