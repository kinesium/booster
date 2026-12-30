import type { AgentsTree, Card, CardBrief } from "./core";
import { isStopped } from "./autonomous";
import { plural } from "./overview";

export interface CardAnswer {
  readonly changes: Readonly<Record<number, string>>;
  readonly words?: string;
}

export const noAnswer: CardAnswer = { changes: {} };

export function answeredProjects(tree: Pick<AgentsTree, "agents"> | null): string[] {
  const open = tree?.agents.filter((a) => a.autonomous && a.replies?.includes("go-on") && a.replies.includes("undo")) ?? [];
  return [...new Set(open.flatMap((a) => a.repositories.flatMap((r) => (r.project ? [r.project] : []))))].sort();
}

export const awaitsAnswer = (c: Card) => !!c.mode && ["done", "stopped"].includes(c.work?.result?.end?.is ?? "");

export const takesAnswer = (c: Card, projects: readonly string[]) => awaitsAnswer(c) && projects.includes(c.project);

export const awaitsWords = (c: Card, projects: readonly string[]) => takesAnswer(c, projects) && isStopped(c.work?.result);

const wordsOf = (a: CardAnswer) => (a.words ?? "").trim();
const ended = (text: string) => (/[.!?…]$/.test(text) ? text : `${text}.`);

export const isRefused = (a: CardAnswer, decision: number) => a.changes[decision] !== undefined;

export function turned(a: CardAnswer, decision: number): CardAnswer {
  const { [decision]: was, ...others } = a.changes;
  return { ...a, changes: was === undefined ? { ...a.changes, [decision]: "" } : others };
}

export const written = (a: CardAnswer, decision: number, text: string): CardAnswer => ({ ...a, changes: { ...a.changes, [decision]: text } });

export function changesOf(a: CardAnswer): number {
  return Object.keys(a.changes).length + (wordsOf(a) ? 1 : 0);
}

export function mayGoOn(a: CardAnswer, brief: CardBrief | undefined): boolean {
  if (changesOf(a) === 0 || (brief?.why && !wordsOf(a))) return false;
  return Object.entries(a.changes).every(([i, text]) => !!text.trim() || !!brief?.decisions?.[Number(i)]?.alternative);
}

export function goOnText(a: CardAnswer, brief: CardBrief | undefined): string {
  const lines = Object.entries(a.changes).map(([i, text]) => {
    const { text: decided = "", alternative = "" } = brief?.decisions?.[Number(i)] ?? {};
    return [`In place of “${decided}”:`, alternative && ended(alternative), text.trim()].filter(Boolean).join(" ");
  });
  return (brief?.why ? [wordsOf(a), ...lines] : [...lines, wordsOf(a)]).filter(Boolean).join("\n\n");
}

export const sendLabel = (a: CardAnswer) => (changesOf(a) > 0 ? `Send ${plural(changesOf(a), "change", "changes")}` : "Send the change");

export function askOf(why: string): { question: string; advice: string } {
  const at = why.search(/\bI recommend\b/);
  return at < 0 ? { question: why.trim(), advice: "" } : { question: why.slice(0, at).trim(), advice: why.slice(at).trim() };
}
