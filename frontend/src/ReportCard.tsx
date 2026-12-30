import { Check, MessageCircleQuestionMark, Minus, X } from "lucide-react";
import type { Report } from "./core";
import { keepFocus } from "./input";
import { Long } from "./Long";
import { ageText } from "./overview";
import { endWords, factsOf, openedIn, reportLine } from "./reports";
import { ShortId } from "./ShortId";

const signs = { done: Check, "not-done": X, asks: MessageCircleQuestionMark };

/** How the work ended, in the place of a state's mark. */
export function EndMark({ of }: { of: Pick<Report, "end"> }) {
  const Sign = of.end ? signs[of.end] : Minus;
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
  /** Opens it, or shuts it again; none where it is always open. */
  onToggle?(): void;
  onSeen(): void;
}

/** What came of one piece of work. Shut, it is its name and one line; open, it has the proof, the next step and the word that it was seen. */
export function ReportCard({ report: r, open, now, onToggle, onSeen }: CardProps) {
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
          </dl>
          <div className="acts">
            <button type="button" className="act" title="Takes the report away" onClick={onSeen}>
              Seen
            </button>
            {r.waits && <span className="dim">Your next prompt tells the agent of it</span>}
          </div>
        </>
      )}
    </section>
  );
}

export interface ReportsProps {
  /** The newest first. */
  reports: readonly Report[];
  /** The one that the Operator opened, null once they shut it, undefined while they chose none. */
  chosen: string | null | undefined;
  now: Date;
  onChoose(id: string | null): void;
  onSeen(id: string): void;
}

/** The reports beside a session, of which one is open. */
export function ReportList({ reports, chosen, now, onChoose, onSeen }: ReportsProps) {
  const opened = openedIn(reports, chosen);
  return (
    <>
      {reports.map((r) => (
        <ReportCard key={r.id} report={r} open={r.id === opened} now={now} onToggle={() => onChoose(r.id === opened ? null : r.id)} onSeen={() => onSeen(r.id)} />
      ))}
    </>
  );
}
