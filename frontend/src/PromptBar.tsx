import { Folder } from "lucide-react";
import { useImperativeHandle, useLayoutEffect, useRef, type KeyboardEvent, type Ref } from "react";
import type { AgentKind } from "./core";
import { keepFocus, takeKey } from "./input";
import { kindNames } from "./model";

const kinds: AgentKind[] = ["claude", "pi"];

/** What the window does with the bar. */
export interface BarHandle {
  /** Gives it the keys. */
  focus(): void;
  /** Its place over the terminal. */
  element: HTMLElement | null;
}

interface Props {
  handle: Ref<BarHandle>;
  /** What is typed, or the words on their way to the program. */
  text: string;
  kind: AgentKind;
  /** The words are sent, and the program has not taken them yet. */
  sent: boolean;
  /** Why the last start did not work; "" for none. */
  fault: string;
  /** The folder that holds those of the conversations, as "~/Conversations"; "" while it is not known. */
  folder: string;
  onText(text: string): void;
  onKind(kind: AgentKind): void;
  onBegin(): void;
  /** Esc shows the terminal behind the bar at once. */
  onOpen(): void;
}

/**
 * How a conversation begins: a field in the middle of the empty well, with what
 * runs and the folder below the words. Enter starts the agent with them. They
 * stay here until the program has taken them, and then go into the terminal
 * (barWay.ts).
 */
export function PromptBar({ handle, text, kind, sent, fault, folder, onText, onKind, onBegin, onOpen }: Props) {
  const root = useRef<HTMLDivElement>(null);
  const field = useRef<HTMLTextAreaElement>(null);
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
    } else if (ev.key === "Tab") {
      takeKey(ev);
      onKind(kinds[(kinds.indexOf(kind) + 1) % kinds.length]);
    }
  };

  return (
    <div className="talk-bar" ref={root} tabIndex={-1} onKeyDown={onKeyDown}>
      <div className="talk-new">
        <div className="begin">
          {sent ? (
            <p className="ask">
              <span className="words">{text}</span>
            </p>
          ) : (
            <textarea ref={field} className="ask" rows={1} value={text} spellCheck aria-label="What do you want to talk about?" placeholder="What do you want to talk about?" onChange={(ev) => onText(ev.target.value)} />
          )}
          <div className="with" onMouseDown={keepFocus}>
            {kinds.map((k) => (
              <button key={k} className="choice" type="button" tabIndex={-1} aria-pressed={k === kind} disabled={sent} onClick={() => onKind(k)}>
                {kindNames[k]}
              </button>
            ))}
            <span className="choice folder">
              <Folder />
              A folder of its own
            </span>
            <span className="fill" />
            <kbd role={sent ? "status" : undefined}>{sent ? "starts…" : "Enter"}</kbd>
          </div>
        </div>
        {fault ? (
          <p className="under fault" role="alert">
            It did not start: {fault}
          </p>
        ) : (
          <p className="under">{sent ? "Esc shows the terminal." : folder && `It gets a folder in ${folder}. Tab changes what runs.`}</p>
        )}
      </div>
    </div>
  );
}
