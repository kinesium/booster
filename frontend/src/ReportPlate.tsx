import { useEffect, useRef } from "react";
import { EndMark, ReportList, type ReportsProps } from "./ReportCard";
import { endWords } from "./reports";

interface Props extends ReportsProps {
  open: boolean;
  onOpen(open: boolean): void;
}

/** The reports of a session with no column beside it: a plate in the bar over the terminal, which opens them over it. */
export function ReportPlate({ open, onOpen, ...list }: Props) {
  const box = useRef<HTMLDivElement>(null);
  const shut = useRef(onOpen);
  shut.current = onOpen;
  // A press beside it shuts it. The keys stay in the terminal, whose Esc is its program's.
  useEffect(() => {
    if (!open) return;
    const pressed = (ev: MouseEvent) => {
      if (!box.current?.contains(ev.target as Node)) shut.current(false);
    };
    window.addEventListener("mousedown", pressed, true);
    return () => window.removeEventListener("mousedown", pressed, true);
  }, [open]);
  const [newest, ...others] = list.reports;
  if (!newest) return null;
  return (
    <div ref={box} className="report-place">
      <button type="button" className={`report-plate ${newest.end ?? "ended"}`} aria-expanded={open} title={open ? "Shut the report" : "Open the report over the terminal"} onClick={() => onOpen(!open)}>
        <EndMark of={newest} />
        <b>{newest.name}</b>
        <span>{endWords(newest)}</span>
        {others.length > 0 && <span className="others">+{others.length}</span>}
      </button>
      {open && (
        <div className="report-over" title="" role="region" aria-label="Reports">
          <ReportList {...list} />
        </div>
      )}
    </div>
  );
}
