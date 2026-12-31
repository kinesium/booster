import { useLayoutEffect, useRef, useState } from "react";
import { isSame, write, type AnswerDraft, type AnswerDrafts } from "./answerDraft";
import type { Asked } from "./core";
import type { Wait } from "./forYouList";
import { takeKey } from "./input";

export type SendAnswer = (to: Wait, draft: AnswerDraft) => Promise<{ queued: boolean }>;

interface Props {
  row: Wait;
  drafts: AnswerDrafts;
  onAnswer: SendAnswer;
  onFocus(): void;
  onDraft(): void;
}

/** The field under a question: Enter gives the words to its agent, and with no words it leaves the key to the row. */
export function TypedAnswer({ row, drafts, onAnswer, onFocus, onDraft }: Props) {
  const field = useRef<HTMLTextAreaElement>(null);
  const [said, setSaid] = useState<{ asks: Asked; text: string; isFault?: boolean } | null>(null);
  const [sending, setSending] = useState(false);
  const text = drafts.get(row.key)?.text ?? "";
  const asks = row.asks!;
  const asksNow = useRef(asks);
  asksNow.current = asks;
  useLayoutEffect(() => {
    if (!field.current) return;
    field.current.style.height = "0";
    field.current.style.height = `${field.current.scrollHeight}px`;
  }, [text]);

  const type = (next: string) => {
    write(drafts, row, next);
    onDraft();
  };
  const send = async () => {
    const draft = drafts.get(row.key)!;
    setSending(true);
    try {
      const { queued } = await onAnswer(row, draft);
      type("");
      setSaid({ asks: draft.asks, text: queued ? "It gets your answer as soon as it can take one." : "It has your answer." });
    } catch (e) {
      const now = asksNow.current;
      drafts.set(row.key, { ...draft, asks: now });
      const text = isSame(draft.asks, now) ? `Not sent: ${e instanceof Error ? e.message : String(e)}` : "Not sent, since it asks something else now. Enter gives it your words for this question.";
      setSaid({ asks: now, text, isFault: true });
    } finally {
      setSending(false);
    }
  };

  return (
    <div className="typed-answer">
      <textarea
        ref={field}
        rows={1}
        value={text}
        readOnly={sending}
        spellCheck
        aria-label={`Your answer to ${row.name}`}
        placeholder="Your answer"
        onFocus={onFocus}
        onChange={(ev) => type(ev.target.value)}
        onKeyDown={(ev) => {
          if (ev.key === "Escape" || !text) return;
          ev.stopPropagation();
          if (ev.key !== "Enter" || ev.shiftKey || ev.nativeEvent.isComposing) return;
          takeKey(ev);
          if (text.trim() && !sending) void send();
        }}
      />
      {said && isSame(said.asks, asks) && <p role={said.isFault ? "alert" : "status"}>{said.text}</p>}
    </div>
  );
}
