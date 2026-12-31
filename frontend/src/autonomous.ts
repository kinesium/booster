import type { AgentsTree, Card, CardEnd, CardPart, CardResult } from "./core";
import { isTopic } from "./joined";
import { listed, plural } from "./overview";

export type ProjectMode = "none" | "unowned" | "closed" | "open";

type Agents = Pick<AgentsTree, "agents"> | null;

export const agentOf = (project: string, tree: Agents) => tree?.agents.find((a) => a.repositories.some((r) => r.project === project));

export const projectsWith = (project: string, tree: Agents): string[] => [...new Set((agentOf(project, tree)?.repositories ?? []).flatMap((r) => (r.project ? [r.project] : [])))];

export function modeOf(project: string, tree: Agents): ProjectMode {
  if (!tree?.agents.some((a) => a.autonomous !== undefined)) return "none";
  const agent = agentOf(project, tree);
  if (!agent) return "unowned";
  return agent.autonomous ? "open" : "closed";
}

export const isAutonomous = (c: Card) => !!c.mode;

export const startsItself = (c: Card) => !!c.mode && c.column === "ready";

const partNames: Partial<Record<CardPart, string>> = { goal: "a goal", doneWhen: "a Done when", kind: "a kind of work" };

const needed = (c: Card) => listed((c.needs ?? []).map((part) => partNames[part] ?? part));

const withinASentence = (question: string) => question.replace(/^(What|Which|Who|Whose|When|Where|Why|How|Is|Are|Does|Do|Should|Can|May|Must)\b/, (word) => word.toLowerCase());

export function needsText(c: Card): string {
  if (!c.needs?.length) return "";
  return c.asks ? `Needs from you: ${withinASentence(c.asks)}` : `Needs ${needed(c)}`;
}

export function needsSays(c: Card): { text: string; ask?: string; next: string } | null {
  if (!c.needs?.length) return null;
  const text = `It starts by itself once it has ${needed(c)}.`;
  if (c.asks) return { text, ask: `It needs one answer from you: ${withinASentence(c.asks)}`, next: c.needs.includes("doneWhen") ? "Without it no check can prove that the work is done." : "Without it nobody can say what is to be done." };
  return { text, next: c.fresh ? "The agent that sorts Inbox writes what it can." : `The agent that sorts Inbox did not find ${c.needs.length > 1 ? "them" : "it"} in your words. Edit says more.` };
}

const isOnItsWay = (c: Card) => ["given", "queued", "starting"].includes(c.start?.state ?? "");

export const mayChooseMode = (c: Card) => !!c.project && !isOnItsWay(c) && !c.personal && !c.made && !c.task && !c.reply && !c.later && !c.mark && !isTopic(c) && (c.column === "inbox" || c.column === "ready");

export const countsInWork = (c: Card) => !c.reply && !!c.work?.counted;

export function guidedSays(c: Card): { done: string; failed: string } {
  if (!countsInWork(c)) return { done: "is guided now: nothing starts it by itself.", failed: "stays autonomous" };
  if (!isAutonomous(c)) return { done: "takes no place among the two in work any more.", failed: "keeps its place among the two in work" };
  return { done: "is guided now. Its agent goes on and can ask you, and the card takes no place among the two in work.", failed: "stays autonomous" };
}

export const isAsked = (c: Card) => isAutonomous(c) && c.column === "inbox" && !!c.asks;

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
