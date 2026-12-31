import { PanelRightClose } from "lucide-react";
import { keepFocus } from "./input";
import { ReportList, type ReportsProps } from "./ReportCard";
import { StateMark } from "./StateMark";
import type { Run } from "./threadRuns";

interface Props extends ReportsProps {
  runs: readonly Run[];
  onFold(): void;
}

/**
 * The column at the right of an Agent's main session: what runs for it, and the
 * reports of what ended. It takes no keys, so the Operator goes on writing in
 * the terminal beside it.
 */
export function ThreadColumn({ runs, onFold, ...list }: Props) {
  return (
    <aside className="thread-column" aria-label="This thread: what runs for it, and its reports" onMouseDown={keepFocus}>
      <button className="fold" type="button" title="Fold this column. A report comes as a plate in the bar then" aria-label="Fold this column" onClick={onFold}>
        <PanelRightClose />
      </button>
      <h2>Runs for this thread</h2>
      {runs.length === 0 && <p className="none">Nothing runs.</p>}
      {runs.map((r) => (
        <button key={r.key} type="button" className="run" disabled={!r.session} onClick={() => list.onSession(r.session!)}>
          <StateMark state={r.state} bare />
          <b title={r.name}>{r.name}</b>
          {r.shortId && <span className="short-id">{r.shortId}</span>}
          <span className={r.asks ? "end asks" : "end"}>{r.end}</span>
        </button>
      ))}
      <h2>Reports</h2>
      {list.reports.length === 0 && <p className="none">No report waits.</p>}
      <ReportList {...list} />
    </aside>
  );
}
