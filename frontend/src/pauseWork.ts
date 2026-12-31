import type { Session } from "./core";
import { plural } from "./overview";

export interface WorkNow {
  thinks: Session[];
  runs: Session[];
  asks: Session[];
}

const worksNow = (s: Session) => !s.stopped && s.status?.state === "working";

export function workNow(sessions: readonly Session[]): WorkNow {
  return {
    thinks: sessions.filter((s) => worksNow(s) && !s.tool),
    runs: sessions.filter((s) => worksNow(s) && !!s.tool),
    asks: sessions.filter((s) => !s.stopped && s.status?.state === "waiting"),
  };
}

export const pausedText = (sessions: readonly Session[]) => {
  const { runs } = workNow(sessions);
  return runs.length === 0 ? "" : plural(runs.length, "ends a command", "end a command");
};

export const pausedOf = (sessions: readonly Session[], stopped: readonly string[]) => sessions.filter((s) => stopped.includes(s.id) && !worksNow(s));
