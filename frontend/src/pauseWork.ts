import type { Card, PauseState, Session, ToolNow } from "./core";
import { sessionState, shownOf, tabTitle } from "./model";
import { plural } from "./overview";

export interface WorkNow {
  thinks: Session[];
  runs: Session[];
  asks: Session[];
}

const worksNow = (s: Session) => !s.stopped && s.status?.state === "working";
const asksNow = (s: Session) => !s.stopped && s.status?.state === "waiting";

export const commandOf = (s: Session): ToolNow | undefined => (s.tool && s.tool.name !== "Agent" ? s.tool : s.subagents?.find((a) => !a.ended && a.tool)?.tool);

export function workNow(sessions: readonly Session[]): WorkNow {
  return {
    thinks: sessions.filter((s) => worksNow(s) && !commandOf(s)),
    runs: sessions.filter((s) => worksNow(s) && commandOf(s)),
    asks: sessions.filter(asksNow),
  };
}

export const pausedText = (sessions: readonly Session[]) => {
  const { runs } = workNow(sessions);
  return runs.length === 0 ? "" : plural(runs.length, "ends a command", "end a command");
};

export const pausedOf = (sessions: readonly Session[], stopped: readonly string[]) => sessions.filter((s) => stopped.includes(s.id) && !worksNow(s) && !asksNow(s));

export const commandText = (s: Session) => {
  const tool = commandOf(s);
  return tool ? tool.detail || tool.name : "";
};

export function runsOn(sessions: readonly Session[]): string {
  const of = sessions.filter((s) => !s.stopped && !worksNow(s) && shownOf(s)?.background);
  if (of.length === 0) return "";
  const tasks = of.reduce((sum, s) => sum + shownOf(s)!.background!, 0);
  return `${tasks === 1 ? "A background task" : `${tasks} background tasks`} of ${namesOf(of)} ${tasks === 1 ? "runs" : "run"} on.`;
}

export function waitsForGoOn(sessions: readonly Session[], cards: readonly Card[]): string {
  const held = cards.filter((c) => c.start?.hold === "pause").length;
  const of = sessions.filter((s) => s.waiting?.reason === "pause");
  const prompts = of.reduce((sum, s) => sum + s.waiting!.count, 0);
  return [held > 0 && `${plural(held, "card", "cards")} in Ready`, prompts > 0 && `${plural(prompts, "prompt", "prompts")} for ${namesOf(of)}`].filter(Boolean).join(", ");
}

const mostNames = 3;

function namesOf(of: readonly Session[]): string {
  const names = of.slice(0, mostNames).map(tabTitle);
  const more = of.length - names.length;
  if (more > 0) return `${names.join(", ")} and ${more} more`;
  return names.length < 2 ? names.join("") : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

export interface PausedRow {
  paused: boolean;
  ends: string;
}

export function pausedRow(s: Session, pause: PauseState | undefined): PausedRow {
  if (!pause) return { paused: false, ends: "" };
  return { paused: pausedOf([s], pause.stopped).length > 0 && sessionState(s) !== "waiting", ends: worksNow(s) ? commandText(s) : "" };
}

/** The state in the mark of a session: a pause of all work shows on each that it stopped. */
export const stateIn = (pause: PauseState | undefined) => (s: Session): string => (pausedRow(s, pause).paused ? "paused" : sessionState(s));
