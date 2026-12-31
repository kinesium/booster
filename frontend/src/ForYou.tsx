import { Bot } from "lucide-react";
import { useContext, useRef, useState } from "react";
import type { NextCard, Report, Session } from "./core";
import { countsIn, rowsIn, type ForYouList, type Wait } from "./forYouList";
import { ageText } from "./overview";
import { KeyBox, moved, useSelectedInView } from "./popup";
import { ProjectMark, ProjectMarks } from "./ProjectMark";
import { ReportCard } from "./ReportCard";
import { ShortId } from "./ShortId";

interface Props {
  list: ForYouList;
  now: Date;
  sessions: readonly Session[];
  onSession(id: string): void;
  /** Opens a report beside its session. */
  onReport(of: Wait): void;
  onSeen(of: Report): void;
  onStart(of: Report, next: NextCard): void;
  /** Puts a stuck one away until it moves again. */
  onLeave?(key: string): void;
  onDismiss(): void;
}

const parts = [
  { of: "questions", title: "Questions", act: "Answer" },
  { of: "stuck", title: "Stuck", act: "Look" },
  { of: "reports", title: "Reports", act: "Open" },
] as const;

/** For you: all that waits for the Operator, of every Agent and of the Desk, in one list, the oldest question first. */
export function ForYou({ list, now, sessions, onSession, onReport, onSeen, onStart, onLeave, onDismiss }: Props) {
  /** By its key, so that a row that goes above it does not move the choice. */
  const [chosen, setChosen] = useState("");
  /** A report with no session to lie beside opens here. */
  const [read, setRead] = useState("");
  const box = useRef<HTMLDivElement>(null);
  const marks = useContext(ProjectMarks);
  const rows = rowsIn(list);
  const at = Math.max(0, rows.findIndex((r) => r.key === chosen));
  useSelectedInView(box, at);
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
        const next = moved(ev, at, rows.length, "ArrowUp", "ArrowDown");
        if (next !== null) setChosen(rows[next].key);
        else if (ev.key === "Enter") open(rows[at]);
        else if (ev.key.toLowerCase() === "l" && !ev.metaKey && !ev.ctrlKey && !(ev.target instanceof HTMLInputElement || ev.target instanceof HTMLTextAreaElement) && rows[at]?.leaves) onLeave?.(rows[at].leaves);
      }}
    >
      <h2>
        For you <span>{countsIn(list) || "Nothing waits."}</span>
      </h2>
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
                    <div key={w.key} className="wait-row">
                      <button type="button" tabIndex={-1} className="wait" aria-current={rows[at] === w} disabled={!w.session && !w.report} onMouseMove={() => rows[at] !== w && setChosen(w.key)} onClick={() => open(w)}>
                        {marks.has(w.project ?? "") ? <ProjectMark project={w.project} named /> : <Bot />}
                        <span className="who">
                          <b>{w.name}</b>
                          <ShortId of={w} />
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
