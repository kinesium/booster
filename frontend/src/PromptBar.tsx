import { ChevronDown, Folder } from "lucide-react";
import { useImperativeHandle, useLayoutEffect, useRef, useState, type KeyboardEvent, type Ref } from "react";
import type { AgentKind, DeskFolder } from "./core";
import { DeskFolders, type FolderCore } from "./DeskFolders";
import { keepFocus, takeKey } from "./input";
import { agentKinds as kinds, baseName, kindNames, shortDir } from "./model";

/** What the window does with the bar. */
export interface BarHandle {
  /** Gives it the keys. */
  focus(): void;
  /** Its place over the terminal. */
  element: HTMLElement | null;
}

interface Props {
  handle: Ref<BarHandle>;
  core: FolderCore;
  home: string;
  /** What is typed, or the words on their way to the program. */
  text: string;
  kind: AgentKind;
  /** The words are sent, and the program has not taken them yet. */
  sent: boolean;
  /** Why the last start did not work; "" for none. */
  fault: string;
  /** The folder that holds those of the conversations, as "~/Conversations"; "" while it is not known. */
  talks: string;
  /** The Agent whose thread it begins, which works in the checkout of its store; none on the Desk. */
  agent?: { name: string; dir: string };
  /** The folder that the Operator chose; null for one of its own. */
  folder: DeskFolder | null;
  onText(text: string): void;
  onKind(kind: AgentKind): void;
  onFolder(dir: string | null): Promise<void>;
  onBegin(): void;
  /** Esc shows the terminal behind the bar at once. */
  onOpen(): void;
}

/**
 * How a tab begins: a field in the middle of the empty well, with what runs and
 * the folder below the words. Enter starts the agent with them, or goes to the
 * kalfa Agent that owns the folder. The words stay here until the program has
 * taken them, and then go into the terminal (barWay.ts).
 */
export function PromptBar({ handle, core, home, text, kind, sent, fault, talks, agent, folder, onText, onKind, onFolder, onBegin, onOpen }: Props) {
  const root = useRef<HTMLDivElement>(null);
  const field = useRef<HTMLTextAreaElement>(null);
  const [choosing, setChoosing] = useState(false);
  const focus = () => (field.current ?? root.current)?.focus({ preventScroll: true });
  useImperativeHandle(handle, () => ({ focus, element: root.current }));
  useLayoutEffect(focus, [sent]);
  const fit = () => {
    if (!field.current) return;
    field.current.style.height = "0";
    field.current.style.height = `${field.current.scrollHeight}px`;
  };
  useLayoutEffect(fit, [text, sent]);
  useLayoutEffect(() => {
    const watch = new ResizeObserver(fit);
    watch.observe(root.current!);
    return () => watch.disconnect();
  }, []);

  const onKeyDown = (ev: KeyboardEvent) => {
    if (sent) {
      if (ev.key !== "Escape") return;
      takeKey(ev);
      return onOpen();
    }
    if (ev.nativeEvent.isComposing || ev.ctrlKey || ev.altKey || ev.metaKey) return;
    if (ev.key === "Enter" && !ev.shiftKey) {
      takeKey(ev);
      onBegin();
    } else if (ev.key === "Tab" && ev.shiftKey) {
      if (agent) return;
      takeKey(ev);
      setChoosing(true);
    } else if (ev.key === "Tab") {
      takeKey(ev);
      onKind(kinds[(kinds.indexOf(kind) + 1) % kinds.length]);
    }
  };

  const name = folder && baseName(shortDir(folder.dir, home));
  const asks = agent ? `What is this thread of ${agent.name} about?` : name && !folder.agent ? `What should it do in ${name}?` : "What do you want to talk about?";
  const place = folder ? `It works in ${shortDir(folder.dir, home)}.` : talks && `It gets a folder in ${talks}.`;
  const says = agent ? `It works in ${shortDir(agent.dir, home)}. Tab changes what runs.` : folder?.agent ? `The Agent ${folder.agent} owns this repository and works there by itself. Enter opens its main session, and your words stay here.` : place && `${place} Tab changes what runs, Shift+Tab the folder.`;

  return (
    <div className="talk-bar" ref={root} tabIndex={-1} onKeyDown={onKeyDown}>
      <div className="talk-new">
        <div className="begin">
          {sent ? (
            <p className="ask">
              <span className="words">{text}</span>
            </p>
          ) : (
            <textarea ref={field} className="ask" rows={1} value={text} spellCheck aria-label={asks} placeholder={asks} onChange={(ev) => onText(ev.target.value)} />
          )}
          <div className="with" onMouseDown={keepFocus}>
            {kinds.map((k) => (
              <button key={k} className="choice" type="button" tabIndex={-1} aria-pressed={k === kind} disabled={sent} onClick={() => onKind(k)}>
                {kindNames[k]}
              </button>
            ))}
            {!agent && (
              <button className="choice folder" type="button" tabIndex={-1} aria-expanded={choosing} title={folder?.dir} disabled={sent} onClick={() => setChoosing(!choosing)}>
                <Folder />
                <span>{name ?? "A folder of its own"}</span>
                <ChevronDown />
              </button>
            )}
            <span className="fill" />
            <kbd role={sent ? "status" : undefined}>{sent ? "starts…" : "Enter"}</kbd>
          </div>
        </div>
        {choosing && !sent ? (
          <DeskFolders
            core={core}
            home={home}
            talks={talks}
            chosen={folder}
            onChoose={onFolder}
            onClose={(back) => {
              setChoosing(false);
              if (back) focus();
            }}
          />
        ) : fault ? (
          <p className="under fault" role="alert">
            It did not start: {fault}
          </p>
        ) : (
          <p className="under">{sent ? "Esc shows the terminal." : says}</p>
        )}
      </div>
    </div>
  );
}
