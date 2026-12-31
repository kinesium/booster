import { useImperativeHandle, useLayoutEffect, useRef, useState, type Ref } from "react";
import type { Session } from "./core";
import { takeKey } from "./input";
import { tabTitle } from "./model";
import { StateMark } from "./StateMark";

export interface SleepHandle {
  focus(): void;
}

interface Props {
  handle: Ref<SleepHandle>;
  session: Session;
  /** What is typed and not sent, by the id of the session. */
  words: Map<string, string>;
  onWords(text: string): Promise<unknown>;
}

/** Under the terminal of a session that sleeps: the next words wake it and go to its agent. */
export function SleepStrip({ handle, session, words, onWords }: Props) {
  const field = useRef<HTMLTextAreaElement>(null);
  const [text, setText] = useState(words.get(session.id) ?? "");
  const [wakes, setWakes] = useState(false);
  const [fault, setFault] = useState("");
  const focus = () => field.current?.focus({ preventScroll: true });
  useImperativeHandle(handle, () => ({ focus }));
  useLayoutEffect(() => {
    const had = document.activeElement;
    if (!had || had === document.body || had.closest(".stage")) focus();
  }, []);
  useLayoutEffect(() => {
    field.current!.style.height = "0";
    field.current!.style.height = `${field.current!.scrollHeight}px`;
  }, [text]);

  const type = (next: string) => {
    setText(next);
    if (next) words.set(session.id, next);
    else words.delete(session.id);
  };
  const send = async () => {
    setWakes(true);
    setFault("");
    try {
      await onWords(text.trim());
      type("");
    } catch (e) {
      setFault(`It does not wake: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setWakes(false);
    }
  };

  return (
    <section className="sleep-strip" aria-label="This session sleeps">
      <StateMark state="asleep" />
      <div className="next-words">
        <textarea
          ref={field}
          rows={1}
          value={text}
          readOnly={wakes}
          spellCheck
          aria-label={`Your next words to ${tabTitle(session)}`}
          placeholder="It sleeps. Your next words wake it."
          onChange={(ev) => type(ev.target.value)}
          onKeyDown={(ev) => {
            if (ev.key !== "Enter" || ev.shiftKey || ev.nativeEvent.isComposing) return;
            takeKey(ev);
            if (text.trim() && !wakes) void send();
          }}
        />
        {fault && <p role="alert">{fault}</p>}
      </div>
      <kbd role={wakes ? "status" : undefined}>{wakes ? "wakes…" : "Enter"}</kbd>
    </section>
  );
}
