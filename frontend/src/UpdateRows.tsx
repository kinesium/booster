import type { ReactNode } from "react";
import type { UpdateView } from "./core";
import type { KalfaRow } from "./kalfaBuilds";
import { versionRows, type VersionRow } from "./update";

interface RowProps<Does> {
  row: { key: string; name: string; says: string; fault?: string; button?: { does: Does; text: string; first?: true; waits?: true } };
  onDo(what: Does): void;
  children?: ReactNode;
}

function Row<Does>({ row: { key, name, says, fault, button }, onDo, children }: RowProps<Does>) {
  return (
    <div className="setting" data-version={key}>
      <div className="what">
        <span className="nm">{name}</span>
        <span className="ds">
          {says} {children}
        </span>
        {fault && <span className="set-fault">{fault}</span>}
      </div>
      {button && (
        <div className="ctl">
          <button className={button.first ? "btn sm primary" : "btn sm"} type="button" disabled={button.waits} onClick={() => onDo(button.does)}>
            {button.text}
          </button>
        </div>
      )}
    </div>
  );
}

interface Props {
  view: UpdateView;
  now: Date;
  onDo(what: NonNullable<VersionRow["button"]>["does"]): void;
  onPage(url: string): void;
}

/** The versions of booster in Settings: the one that runs, with a look for a newer one, the new one, and the way back. */
export function UpdateRows({ view, now, onDo, onPage }: Props) {
  return versionRows(view, now).map((row) => (
    <Row key={row.key} row={row} onDo={onDo}>
      {row.page && (
        <button type="button" className="page-link" title={row.page} onClick={() => onPage(row.page!)}>
          What is new
        </button>
      )}
    </Row>
  ));
}

export function KalfaRows({ rows, onDo }: { rows: readonly KalfaRow[]; onDo(what: NonNullable<KalfaRow["button"]>["does"]): void }) {
  return rows.map((row) => <Row key={row.key} row={row} onDo={onDo} />);
}
