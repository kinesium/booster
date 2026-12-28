/** How long nobody touches the window before it may change under the Operator's hands. */
const rest = 3000;
/** How often the page looks whether they rest. */
const look = 500;

/** A field as far as unfinished text goes. */
export interface Field {
  readonly isConnected: boolean;
  readonly value: string;
}

/**
 * Whether the Operator has their hands on the window. A window that opens again
 * takes away what is typed and not sent, so a field with text in it counts as long
 * as it is there. The terminals and the editor do not: their text is the program's,
 * or is saved.
 */
export class Hands {
  private touched: number;
  private fields = new Set<Field>();

  constructor(private readonly now: () => number = Date.now) {
    this.touched = now();
  }

  touch(): void {
    this.touched = this.now();
  }

  typed(field: Field): void {
    this.touch();
    this.fields.add(field);
  }

  rest(): boolean {
    for (const f of this.fields) if (!f.isConnected || !f.value.trim()) this.fields.delete(f);
    return this.fields.size === 0 && this.now() - this.touched >= rest;
  }
}

/** Follows the hands on the page; it returns the end of it. */
export function followHands(hands: Hands): () => void {
  const touch = () => hands.touch();
  const typed = (ev: Event) => {
    const at = ev.target;
    if ((at instanceof HTMLInputElement || at instanceof HTMLTextAreaElement) && !at.closest(".xterm, .monaco-editor")) hands.typed(at);
  };
  const touches = ["keydown", "pointerdown", "pointermove", "wheel"];
  for (const name of touches) window.addEventListener(name, touch, { capture: true, passive: true });
  window.addEventListener("input", typed, true);
  return () => {
    for (const name of touches) window.removeEventListener(name, touch, true);
    window.removeEventListener("input", typed, true);
  };
}

/** Runs act once the hands rest and no box is open, and again after each rest while the page is still there; it returns the end of it. An open card is a page to read and no box. */
export function whenTheyRest(hands: Hands, act: () => void, boxOpen = () => document.querySelector("[role=dialog]:not(.board-sheet)") !== null): () => void {
  const timer = setInterval(() => {
    if (!hands.rest() || boxOpen()) return;
    hands.touch();
    act();
  }, look);
  return () => clearInterval(timer);
}
