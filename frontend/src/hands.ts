/** How long nobody touches the window before it may change under the Operator's hands. */
const rest = 3000;
/** How often the page looks whether they rest. */
const look = 500;
/** How long nobody touches the window before booster may update itself, and how often the page looks for that. */
const longRest = 5 * 60_000;
const longLook = 5000;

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

  rest(long = rest): boolean {
    for (const f of this.fields) if (!f.isConnected || !f.value.trim()) this.fields.delete(f);
    return this.fields.size === 0 && this.now() - this.touched >= long;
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

/** An open card is a page to read and no box. */
const boxOnPage = () => document.querySelector("[role=dialog]:not(.board-sheet)") !== null;

/** Tells at each change whether the hands have rested for long, with no box open; it returns the end of it. */
export function tellLongRest(hands: Hands, tell: (rests: boolean) => void, boxOpen = boxOnPage): () => void {
  let told = false;
  const timer = setInterval(() => {
    const rests = hands.rest(longRest) && !boxOpen();
    if (rests !== told) tell((told = rests));
  }, longLook);
  return () => clearInterval(timer);
}

/**
 * Runs act once the hands rest and no box is open, and again after each rest while
 * the page is still there; it returns the end of it. Where the Operator asked for it
 * nothing waits the first time, but a field with text that is not sent.
 */
export function whenTheyRest(hands: Hands, act: () => void, { boxOpen = boxOnPage, asked = () => false }: { boxOpen?(): boolean; asked?(): boolean } = {}): () => void {
  let first = true;
  const timer = setInterval(() => {
    if (first && asked() ? !hands.rest(0) : !hands.rest() || boxOpen()) return;
    first = false;
    hands.touch();
    act();
  }, look);
  return () => clearInterval(timer);
}
