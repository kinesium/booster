import { useLayoutEffect, useReducer, useRef, useState } from "react";
import { isAsked } from "./autonomous";
import type { CardMode } from "./board";
import { changesOf, goOnText, isRefused, mayGoOn, noAnswer, sendLabel, takesAnswer, turned, written, type CardAnswer } from "./cardAnswer";
import type { Card, CardBrief } from "./core";
import type { FieldKeys } from "./fieldKeys";
import { takeKey } from "./input";
import { isKey, keyOf } from "./keys";
import type { BoardWays } from "./useBoard";

export interface Answering {
  answer: CardAnswer;
  isOpen: boolean;
  ready: boolean;
  send(): void;
  sendLabel: string;
  turn(decision: number): void;
  field(of: number | "words", label: string, placeholder: string): JSX.Element;
}

export function useAnswering(card: Card, board: BoardWays, mode: CardMode, answered: readonly string[]): Answering | null {
  const [, draw] = useReducer((n: number) => n + 1, 0);
  const [opened, setOpened] = useState<number | null>(null);
  if (!takesAnswer(card, answered)) return null;

  const result = card.work!.result!;
  const answer = board.replies.get(card.id) ?? noAnswer;
  const isStopped = result.end!.is === "stopped";
  const writes = () => mode === "read" && board.change({ do: "card", card: card.id, mode: "answer" });
  const keep = (next: CardAnswer) => {
    board.replies.set(card.id, next);
    draw();
  };
  const ready = mayGoOn(answer, result.brief);
  const send = () => ready && board.reply(card, "go-on", goOnText(answer, result.brief));
  return {
    answer,
    isOpen: !isStopped && (changesOf(answer) > 0 || (mode === "answer" && answer.words !== undefined)),
    ready,
    send,
    sendLabel: isStopped ? "Answer" : sendLabel(answer),
    turn: (decision) => {
      setOpened(isRefused(answer, decision) ? null : decision);
      keep(turned(answer, decision));
      writes();
    },
    field: (of, label, placeholder) => (
      <AnswerField
        key={of}
        keys={board.fieldKeys}
        label={label}
        placeholder={placeholder}
        begins={mode === "answer" && opened === (of === "words" ? null : of)}
        text={of === "words" ? (answer.words ?? "") : answer.changes[of]}
        onChange={(text) => keep(of === "words" ? { ...answer, words: text } : written(answer, of, text))}
        onWrite={writes}
        onSend={send}
      />
    ),
  };
}

export function AnswerField({ keys, label, placeholder, begins, text, onChange, onWrite, onSend }: { keys: FieldKeys; label: string; placeholder: string; begins: boolean; text: string; onChange(text: string): void; onWrite(): void; onSend(): void }) {
  const field = useRef<HTMLTextAreaElement>(null);
  useLayoutEffect(() => {
    if (begins && document.activeElement !== field.current) keys.begin(field.current);
  }, [begins, keys]);
  return (
    <textarea
      className="answer-field"
      rows={2}
      ref={field}
      aria-label={label}
      placeholder={placeholder}
      value={text}
      spellCheck
      onFocus={(ev) => {
        keys.went(ev.currentTarget);
        onWrite();
      }}
      onChange={(ev) => onChange(ev.target.value)}
      onKeyDown={(ev) => {
        if (!isKey(ev, "submit")) return;
        takeKey(ev);
        onSend();
      }}
    />
  );
}

export interface Asked {
  ready: boolean;
  send(): void;
  field: JSX.Element;
}

export function useAsked(card: Card, board: BoardWays, mode: CardMode): Asked | null {
  const [, draw] = useReducer((n: number) => n + 1, 0);
  if (!isAsked(card)) return null;
  const text = board.answers.get(card.id) ?? "";
  const ready = text.trim() !== "";
  const send = () => ready && board.answerAsk(card, text.trim());
  return {
    ready,
    send,
    field: (
      <AnswerField
        key={card.id}
        keys={board.fieldKeys}
        label="Your answer"
        placeholder="Your answer"
        begins={mode === "answer"}
        text={text}
        onChange={(text) => {
          board.answers.set(card.id, text);
          draw();
        }}
        onWrite={() => mode === "read" && board.change({ do: "card", card: card.id, mode: "answer" })}
        onSend={send}
      />
    ),
  };
}

export function Decisions({ brief, answering }: { brief: CardBrief; answering?: Answering | null }) {
  const decisions = brief.decisions ?? [];
  if (decisions.length === 0) return null;
  return (
    <ul className="decided" role="list">
      {decisions.map((d, i) => {
        const refused = !!answering && isRefused(answering.answer, i);
        return (
          <li key={i} className={[answering && "may", refused && "no"].filter(Boolean).join(" ") || undefined}>
            <b>{d.text}</b>
            {d.alternative && (
              <span>
                {refused ? "You want" : "Or"}: {d.alternative}
              </span>
            )}
            {answering && (
              <button type="button" aria-pressed={refused} title={refused ? "Leave it as it was decided" : "Refuse it: you want the other way"} onClick={() => answering.turn(i)}>
                {refused ? "Changed" : "Change"}
              </button>
            )}
            {refused && answering.field(i, `Your words to “${d.text}”`, d.alternative ? "More about it, if you want" : "What do you want in its place?")}
          </li>
        );
      })}
    </ul>
  );
}

export function EarlierTasks({ card }: { card: Card }) {
  const before = (card.work?.result?.before ?? []).filter((t) => t.brief?.changed);
  if (before.length === 0) return null;
  return (
    <>
      <h4>{before.length > 1 ? "The Tasks before it" : "The Task before it"}</h4>
      {before.map((t) => (
        <div className="board-piece" key={t.id}>
          <p className="board-told">{t.brief!.changed}</p>
          <Decisions brief={t.brief!} />
        </div>
      ))}
    </>
  );
}

export function UndoForm({ card, board }: { card: Card; board: BoardWays }) {
  const [words, setWords] = useState(board.answers.get(card.id) ?? "");
  const send = () => board.reply(card, "undo", words.trim());
  return (
    <>
      <div className="board-edit">
        <label>
          <span>An agent takes the work back, and the card goes to Inbox. Why? It may stay empty.</span>
          <textarea
            rows={3}
            value={words}
            spellCheck
            ref={(el) => board.fieldKeys.begin(el)}
            onFocus={(ev) => board.fieldKeys.went(ev.currentTarget)}
            onChange={(ev) => {
              setWords(ev.target.value);
              board.answers.set(card.id, ev.target.value);
            }}
            onKeyDown={(ev) => {
              if (!isKey(ev, "submit")) return;
              takeKey(ev);
              send();
            }}
          />
        </label>
      </div>
      <div className="board-ways">
        <button className="btn primary" type="button" title={keyOf("submit")} onClick={send}>
          Undo the work
        </button>
        <button className="btn" type="button" onClick={() => board.change({ do: "card", card: card.id })}>
          Cancel
        </button>
      </div>
    </>
  );
}
