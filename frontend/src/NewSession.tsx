import { Bot, Pi, type LucideIcon } from "lucide-react";
import type { StartPlaces } from "./crew";
import { useState, type KeyboardEvent } from "react";
import type { AgentKind, Session } from "./core";
import { keepFocus, takeKey } from "./input";
import { kindNames } from "./model";
import { theCards } from "./cards";
import { KeyBox, moved } from "./popup";
import { StartBranches } from "./StartBranches";

const kinds: AgentKind[] = ["claude", "pi"];

const kindIcons: Record<AgentKind, LucideIcon> = { claude: Bot, pi: Pi };

interface Props {
  /** The checkouts to choose from, the one on the screen first. */
  from: StartPlaces;
  /** Every running session, for how many run where. */
  sessions: Session[];
  home: string;
  /** How many cards the session gets as its first prompt. */
  cards?: number;
  /** What runs, chosen when the menu opens. */
  firstKind?: AgentKind;
  /** With a prompt, the agent works on it at once; "" for none. */
  onStart(kind: AgentKind, dir: string, prompt: string): void;
  onDismiss(): void;
}

/** How many sessions of a kind run in a checkout. */
export function sessionsHere(sessions: Session[], kind: AgentKind, dir: string): number {
  return sessions.filter((s) => s.kind === kind && s.worktree === dir).length;
}

/**
 * Starts a session, in the island, as the branch that it becomes. A text says
 * what it should do and is its first prompt; with none it starts and waits. The
 * checkouts of the Agent's repositories, or of a Project that no Agent owns,
 * hang from it as in the Agents tree, the one on the screen first, and Tab
 * picks one. While the text is empty a digit starts what runs at once, Up and
 * Down pick the checkout and Left and Right what runs; then they are the text's
 * own.
 */
export function NewSession({ from, sessions, home, cards = 0, firstKind, onStart, onDismiss }: Props) {
  const [kind, setKind] = useState(() => Math.max(0, firstKind ? kinds.indexOf(firstKind) : 0));
  const { places } = from;
  const [chosen, choose] = useState(0);
  const [text, setText] = useState("");
  /** Cards are the first prompt themselves. */
  const asks = cards === 0;
  const place = Math.min(chosen, places.length - 1);
  const { dir } = places[place];
  const start = (k: number) => kinds[k] && onStart(kinds[k], dir, text.trim());

  const key = (ev: KeyboardEvent) => {
    if (ev.key === "Enter") {
      if (ev.shiftKey && asks) return; // a new line
      takeKey(ev);
      return start(kind);
    }
    const tab = ev.key === "Tab" && !ev.ctrlKey && !ev.altKey;
    const digit = new RegExp(`^Digit([1-${kinds.length}])$`).exec(ev.code);
    if (!text && digit && !ev.ctrlKey && !ev.altKey && !ev.shiftKey && !ev.metaKey) {
      takeKey(ev);
      return start(Number(digit[1]) - 1);
    }
    if (tab) takeKey(ev);
    const side = tab ? (place + (ev.shiftKey ? -1 : 1) + places.length) % places.length : text ? null : moved(ev, place, places.length, "ArrowUp", "ArrowDown");
    if (side !== null) return choose(side);
    if (text) return;
    const next = moved(ev, kind, kinds.length, "ArrowLeft", "ArrowRight");
    if (next !== null) setKind(next);
  };

  /** Who starts it, as keys to press: with a text Enter is the marked one's, with none each has its digit. */
  const starters = (
    <div className="starters" role="group" aria-label="What runs" onMouseDown={keepFocus}>
      {kinds.map((k, i) => {
        const Icon = kindIcons[k];
        const n = sessionsHere(sessions, k, dir);
        return (
          <button key={k} type="button" tabIndex={-1} className="act" aria-current={i === kind} title={n > 0 ? `${n} of them ${n === 1 ? "runs" : "run"} there now` : undefined} onClick={() => start(i)}>
            <Icon />
            <span className="name">{kindNames[k]}</span>
            {text ? i === kind && <kbd>Enter</kbd> : <kbd>{i + 1}</kbd>}
          </button>
        );
      })}
    </div>
  );

  return (
    <KeyBox label="New session" className="new-session" onDismiss={onDismiss} onKeyDown={key}>
      <StartBranches from={from} at={place} sessions={sessions} home={home} onChoose={choose}>
        {asks ? (
          <textarea data-first value={text} rows={3} spellCheck aria-label="What it should do" placeholder="What should it do?" onChange={(ev) => setText(ev.target.value)} />
        ) : (
          <p className="given">It starts with {theCards(cards)} as its first prompt.</p>
        )}
        {starters}
      </StartBranches>
    </KeyBox>
  );
}
