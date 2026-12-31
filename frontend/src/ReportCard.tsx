import { Check, MessageCircleQuestionMark, Minus, X, type LucideIcon } from "lucide-react";
import type { NextCard, Report, Session } from "./core";
import { keepFocus } from "./input";
import { Long } from "./Long";
import { ageText } from "./overview";
import { endWords, factsOf, nextText, openedIn, reportLine, workerOf } from "./reports";
import { ShortId } from "./ShortId";

const signs = { done: Check, "not-done": X, asks: MessageCircleQuestionMark };

export const signOf = (r: Pick<Report, "end">): LucideIcon => (r.end ? signs[r.end] : Minus);

/** How the work ended, in the place of a state's mark. */
export function EndMark({ of }: { of: Pick<Report, "end"> }) {
  const Sign = signOf(of);
  return (
    <span className={`report-mark ${of.end ?? "ended"}`} role="img" aria-label={endWords(of)}>
      <Sign />
    </span>
  );
}

interface CardProps {
  report: Report;
  open: boolean;
  now: Date;
  sessions: readonly Session[];
  /** Opens it, or shuts it again; none where it is always open. */
  onToggle?(): void;
  onSeen(): void;
  onStart(next: NextCard): void;
  /** Shows the session that did the work. */
  onSession(id: string): void;
}

/** What came of one piece of work. Shut, it is its name and one line; open, it has the proof, what nobody checked, the next step, the word that it was seen and the way to the session that did it. */
export function ReportCard({ report: r, open, now, sessions, onToggle, onSeen, onStart, onSession }: CardProps) {
  const worker = workerOf(r, sessions);
  const head = (
    <>
      <EndMark of={r} />
      <b title={r.name}>{r.name}</b>
      <ShortId of={r} />
      <time dateTime={r.at}>{ageText(r.at, now)}</time>
    </>
  );
  return (
    <section className={`report-card ${r.end ?? "ended"}`} aria-label={`${r.name} ${endWords(r)}`} onMouseDown={keepFocus}>
      <h3>
        {onToggle ? (
          <button type="button" className="head" aria-expanded={open} onClick={onToggle}>
            {head}
          </button>
        ) : (
          <span className="head">{head}</span>
        )}
      </h3>
      {!open && <p className="short">{reportLine(r)}</p>}
      {open && (
        <>
          <Long text={r.says} most={300} />
          <dl>
            {factsOf(r).map((f) => (
              <div key={f.name}>
                <dt>{f.name}</dt>
                <dd>
                  <Long text={f.text} most={240} />
                </dd>
              </div>
            ))}
            {!!r.nextCards?.length && (
              <div>
                <dt>Next step</dt>
                {r.nextCards.map((c) => (
                  <NextStep key={c.id} card={c} says={nextText(c, sessions, now)} onStart={() => onStart(c)} />
                ))}
              </div>
            )}
          </dl>
          <div className="acts">
            <button type="button" className="act" title="Takes the report away" onClick={onSeen}>
              Seen
            </button>
            {worker && (
              <button type="button" className="act quiet" title="Shows the session that did this work. It ends once the report is seen" onClick={() => onSession(worker.id)}>
                Ask it
              </button>
            )}
            {r.waits && <span className="dim">Your next prompt tells the agent of it</span>}
          </div>
        </>
      )}
    </section>
  );
}

function NextStep({ card, says, onStart }: { card: NextCard; says: string; onStart(): void }) {
  return (
    <dd className="next">
      <span title={card.name}>{card.name}</span>
      {says ? (
        <em className={card.start?.state === "failed" ? "stuck" : undefined} title={says}>
          {says}
        </em>
      ) : (
        <button type="button" className="act go" title="Moves this card to Ready: a new session does it" onClick={onStart}>
          Start
        </button>
      )}
    </dd>
  );
}

export interface ReportsProps {
  /** The newest first. */
  reports: readonly Report[];
  /** The one that the Operator opened, null once they shut it, undefined while they chose none. */
  chosen: string | null | undefined;
  now: Date;
  sessions: readonly Session[];
  onChoose(id: string | null): void;
  onSeen(of: Report): void;
  onStart(of: Report, next: NextCard): void;
  onSession(id: string): void;
}

/** The reports beside a session, of which one is open. */
export function ReportList({ reports, chosen, now, sessions, onChoose, onSeen, onStart, onSession }: ReportsProps) {
  const opened = openedIn(reports, chosen);
  return (
    <>
      {reports.map((r) => (
        <ReportCard key={r.id} report={r} open={r.id === opened} now={now} sessions={sessions} onToggle={() => onChoose(r.id === opened ? null : r.id)} onSeen={() => onSeen(r)} onStart={(next) => onStart(r, next)} onSession={onSession} />
      ))}
    </>
  );
}
