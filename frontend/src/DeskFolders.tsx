import { Folder } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState, type FocusEvent, type KeyboardEvent } from "react";
import type { Core, DeskFolder } from "./core";
import { FolderRows, useFolders } from "./FolderField";
import { startDir } from "./folders";
import { keepFocus, takeKey } from "./input";
import { baseName, shortDir } from "./model";
import { moved, useSelectedInView } from "./popup";

export type FolderCore = Pick<Core, "deskFolders" | "folders" | "recent" | "addProject">;

interface Props {
  core: FolderCore;
  home: string;
  /** The folder that holds those of the talks, as "~/Conversations". */
  talks: string;
  chosen: DeskFolder | null;
  /** null for a folder of its own. It fails with the reason why a tab cannot have the folder. */
  onChoose(dir: string | null): Promise<void>;
  /** back gives the keys to the words again. */
  onClose(back: boolean): void;
}

interface Row {
  name: string;
  says: string;
  dir: string | null;
}

export function folderRows(used: readonly DeskFolder[], chosen: DeskFolder | null, talks: string, home: string): Row[] {
  const isNew = chosen && !chosen.agent && !used.some((f) => f.dir === chosen.dir);
  return [
    { name: "Its own", says: talks ? `for a talk, in ${talks}` : "for a talk", dir: null },
    ...[...(isNew ? [chosen] : []), ...used].map(({ dir }) => ({ name: baseName(shortDir(dir, home)), says: shortDir(dir, home), dir })),
  ];
}

export function DeskFolders({ core, home, talks, chosen, onChoose, onClose }: Props) {
  const box = useRef<HTMLDivElement>(null);
  const [used, setUsed] = useState<readonly DeskFolder[] | null>(null);
  const [typing, setTyping] = useState(false);
  const [fault, setFault] = useState("");
  const rows = folderRows(used ?? [], chosen, talks, home);
  const [picked, pick] = useState<number | null>(null);
  const at = picked ?? Math.max(0, rows.findIndex((r) => r.dir === (chosen?.dir ?? null)));
  useSelectedInView(box, at);

  useEffect(() => {
    let alive = true;
    core.deskFolders().then(
      (found) => alive && setUsed(found),
      () => alive && setUsed([]),
    );
    return () => {
      alive = false;
    };
  }, [core]);
  useLayoutEffect(() => {
    if (!typing) box.current?.focus({ preventScroll: true });
  }, [typing]);

  const choose = (dir: string | null) => {
    setFault("");
    onChoose(dir).then(
      () => onClose(true),
      (e: unknown) => setFault(e instanceof Error ? e.message : String(e)),
    );
  };
  const take = (i: number) => (i === rows.length ? setTyping(true) : choose(rows[i].dir));
  const back = () => {
    box.current?.focus({ preventScroll: true });
    setFault("");
    setTyping(false);
  };

  const onKeyDown = (ev: KeyboardEvent) => {
    if (typing) return;
    if (ev.key === "Escape" || ev.key === "Tab") {
      takeKey(ev);
      return onClose(true);
    }
    if (!used) return;
    if (ev.key === "Enter") {
      takeKey(ev);
      return take(at);
    }
    const next = moved(ev, at, rows.length + 1, "ArrowUp", "ArrowDown");
    if (next !== null) pick(next);
  };
  const onBlur = (ev: FocusEvent) => {
    if (document.hasFocus() && !ev.currentTarget.contains(ev.relatedTarget)) onClose(false);
  };

  return (
    <div className="desk-folders" ref={box} role="group" aria-label="The folder of the tab" tabIndex={-1} onKeyDown={onKeyDown} onBlur={onBlur} onMouseDown={(ev) => !(ev.target instanceof HTMLInputElement) && keepFocus(ev)}>
      {typing ? (
        <FolderPath core={core} home={home} onTake={choose} onBack={back} onType={() => setFault("")} />
      ) : (
        used && (
          <>
            {rows.map((row, i) => (
              <button key={row.dir ?? ""} type="button" tabIndex={-1} className="pick" aria-current={i === at} onClick={() => take(i)}>
                <b>{row.name}</b>
                <span>{row.says}</span>
              </button>
            ))}
            <button type="button" tabIndex={-1} className="pick" aria-current={at === rows.length} onClick={() => take(rows.length)}>
              <b>Another folder…</b>
            </button>
          </>
        )
      )}
      {fault && (
        <p className="fault" role="alert">
          {fault}
        </p>
      )}
    </div>
  );
}

interface PathProps {
  core: FolderCore;
  home: string;
  onTake(dir: string): void;
  onBack(): void;
  onType(): void;
}

function FolderPath({ core, home, onTake, onBack, onType }: PathProps) {
  const folders = useFolders(core, home, "~/", false);
  const list = useRef<HTMLDivElement>(null);
  useSelectedInView(list, folders.at);
  const take = () => onTake(startDir(folders.text, home));
  const onKeyDown = (ev: KeyboardEvent) => {
    if (ev.key === "Escape") {
      takeKey(ev);
      return onBack();
    }
    if (ev.key === "Enter") {
      takeKey(ev);
      return take();
    }
    if (ev.key === "Tab") return takeKey(ev);
    folders.key(ev);
  };
  return (
    <div className="path" onKeyDown={onKeyDown}>
      <label className="field small">
        <Folder />
        <span className="visually-hidden">Folder</span>
        <input
          autoFocus
          value={folders.text}
          spellCheck={false}
          autoComplete="off"
          placeholder="A folder, as ~/work/app"
          onChange={(ev) => {
            onType();
            folders.type(ev.target.value);
          }}
        />
      </label>
      <div className="results" ref={list}>
        <FolderRows folders={folders} home={home} now={new Date()} onChoose={take} />
        {!/^[~/]/.test(folders.text.trim()) && <p className="nothing">A folder starts with / or ~.</p>}
      </div>
    </div>
  );
}
