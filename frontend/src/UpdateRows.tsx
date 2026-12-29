import type { UpdateView } from "./core";
import { versionRows, type VersionRow } from "./update";

interface Props {
  view: UpdateView;
  now: Date;
  onDo(what: NonNullable<VersionRow["button"]>["does"]): void;
  onPage(url: string): void;
}

/** The versions of booster in Settings: the one that runs, with a look for a newer one, the new one, and the way back. */
export function UpdateRows({ view, now, onDo, onPage }: Props) {
  return versionRows(view, now).map(({ key, name, says, fault, page, button }) => (
    <div key={key} className="setting" data-version={key}>
      <div className="what">
        <span className="nm">{name}</span>
        <span className="ds">
          {says}{" "}
          {page && (
            <button type="button" className="page-link" title={page} onClick={() => onPage(page)}>
              What is new
            </button>
          )}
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
  ));
}
