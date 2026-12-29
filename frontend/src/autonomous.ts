import type { AgentsTree, Card, CardEnd, CardPart, CardResult } from "./core";
import { listed, plural } from "./overview";

export type ProjectMode = "none" | "closed" | "open";

export function modeOf(project: string, tree: Pick<AgentsTree, "agents"> | null): ProjectMode {
  if (!tree?.agents.some((a) => a.autonomous)) return "none";
  return tree.agents.some((a) => a.autonomous && a.repositories.some((r) => r.project === project)) ? "open" : "closed";
}

export const isAutonomous = (c: Card) => !!c.mode || !!c.work?.result?.end;

export const startsItself = (c: Card) => !!c.mode && c.column === "ready";

const partNames: Partial<Record<CardPart, string>> = { goal: "a goal", doneWhen: "a Done when", kind: "a kind of work" };

const needed = (c: Card) => listed((c.needs ?? []).map((part) => partNames[part] ?? part));

export const needsText = (c: Card) => (c.needs?.length ? `Needs ${needed(c)}` : "");

export const needsSays = (c: Card) => (c.needs?.length ? { text: `It starts by itself once it has ${needed(c)}.`, next: "The agent that sorts Inbox writes what it can." } : null);

export function startsIn(starts: string | undefined, now: Date): string {
  if (!starts) return "";
  const minutes = Math.ceil((Date.parse(starts) - now.getTime()) / 60_000);
  return minutes > 0 ? `in ${minutes} min` : "now";
}

const reasons: Record<string, string> = {
  payment: "a payment",
  infrastructure: "a change of infrastructure",
  install: "an install",
  secret: "a secret",
  "data-loss": "a loss of data",
  "unclear-goal": "the goal is not clear",
  failed: "tried, and it cannot be done",
};

export const isStopped = (r: Pick<CardResult, "end"> | undefined) => r?.end?.is === "stopped";

export function endWord(end: CardEnd, decisions: number): string {
  if (end.is === "design") return "Design ready.";
  if (end.is === "stopped") return `Stopped: ${reasons[end.for ?? ""] ?? end.for ?? "it needs you"}.`;
  return decisions > 0 ? `Done, with ${plural(decisions, "decision", "decisions")}.` : "Done, no decision.";
}
