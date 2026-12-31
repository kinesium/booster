/** For you: everything that waits for the Operator, of all Agents and the Desk. No DOM, no React. */

import type { AgentsTree, Asked, Report, Session, Stuck } from "./core";
import { isEnded } from "./ended";
import { islandQuestion } from "./islandQuestion";
import { questionIn, sessionState, shownOf, tabTitle } from "./model";
import { reportLine } from "./reports";
import { isHeld, requestMark } from "./tree";

export interface Wait {
  key: string;
  /** The session or the request whose mark it has, by its key among the marks (marksOfSessions). */
  mark?: string;
  /** Where it is; none for a session on the Desk. */
  project?: string;
  name: string;
  shortId?: string;
  says: string;
  /** The command or the file that a question is about. */
  code?: string;
  since?: string;
  /** What the Operator can answer with words of their own, under it. */
  asks?: Asked;
  /** The session that a click opens. */
  session?: string;
  /** The report that a click opens. */
  report?: Report;
  /** The key by which the Operator puts it away until it moves again. */
  leaves?: string;
}

export interface ForYouList {
  questions: Wait[];
  stuck: Wait[];
  reports: Wait[];
}

/** The question in an agent's last text; a dialog takes a choice and no words. */
function askedIn(s: Session): Asked | undefined {
  const text = questionIn(s);
  return text && !isEnded(s) ? { text, asked: s.shown!.since } : undefined;
}

const oldestFirst = (a: Wait, b: Wait) => (a.since ?? "").localeCompare(b.since ?? "");

/**
 * The list, the oldest of each kind first. stuck is the work whose owner stopped
 * and names nothing that it waits for; a session whose program ended is one of
 * them.
 */
export function forYouList(sessions: readonly Session[], tree: AgentsTree | null, reports: readonly Report[], home: string, stuck: readonly Stuck[] = []): ForYouList {
  const waiting = sessions.filter((s) => sessionState(s) === "waiting");
  const of = (s: Session): Wait => {
    const { text, code } = islandQuestion(s, home);
    return { key: `session ${s.id}`, mark: s.id, project: s.project, name: tabTitle(s), shortId: s.shortId, says: text, code, since: isEnded(s) ? s.stopped!.at : shownOf(s)?.since, asks: askedIn(s), session: s.id };
  };
  const projectOf = (agent: string) => tree?.agents.find((a) => a.name === agent)?.repositories.find((r) => r.project)?.project;
  const still = stuck.flatMap((k): Wait[] => {
    const s = sessions.find((o) => o.id === k.session);
    if (k.session && !s) return [];
    return [{ key: `stuck ${k.key}`, mark: k.session ?? k.key, project: s ? s.project : projectOf(k.agent ?? ""), name: s ? tabTitle(s) : (k.agent ?? ""), shortId: s?.shortId, says: k.says, since: k.since, session: k.session, leaves: k.key }];
  });
  const held = (tree?.agents ?? []).flatMap((a) =>
    a.threads.filter(isHeld).map(
      (t): Wait => ({
        key: `thread ${t.id}`, mark: requestMark(t.id), project: projectOf(t.from.agent), name: t.from.agent, says: `May it ask ${t.to}: ${t.summary}`, since: t.last.at,
        session: [t.session, tree!.agents.find((x) => x.name === t.from.agent)?.main].find((id) => sessions.some((s) => s.id === id)),
      }),
    ),
  );
  return {
    questions: [...waiting.filter((s) => !isEnded(s)).map(of), ...held].sort(oldestFirst),
    stuck: [...waiting.filter(isEnded).map(of), ...still].sort(oldestFirst),
    reports: reports
      .map((r): Wait => ({ key: `report ${r.id}`, mark: r.by, project: r.project ?? projectOf(r.agent ?? ""), name: r.name, shortId: r.shortId, says: reportLine(r), since: r.at, session: r.session, report: r }))
      .sort(oldestFirst),
  };
}

export const rowsIn = (list: ForYouList): Wait[] => [...list.questions, ...list.stuck, ...list.reports];

/** What the amber bead counts: a report asks nothing. */
export const asksIn = (list: ForYouList): number => list.questions.length + list.stuck.length;

/** "2 questions, 1 stuck, 2 reports" */
export function countsIn({ questions, stuck, reports }: ForYouList): string {
  const some = (n: number, one: string, more: string) => (n === 0 ? [] : [`${n} ${n === 1 ? one : more}`]);
  return [...some(questions.length, "question", "questions"), ...some(stuck.length, "stuck", "stuck"), ...some(reports.length, "report", "reports")].join(", ");
}
