/** What comes to the island by itself: an agent's question, what blocks the memory sync, and a word that work has ended. No DOM, no React. */

import type { Feed, Report, Session, SyncBlock } from "./core";
import { isOver, sessionState, shownOf } from "./model";
import { blockKey } from "./sync";

/** A question that has not left the island yet: whose it is, and since when it stands. */
export interface Question {
  session: string;
  since: string;
}

/** What asks the Operator: an agent, or a block of the memory sync, by its key. */
export type Asked = Question | { block: string };

/** A session whose Task was closed, as it was then: it can end before the word leaves. */
export interface Word extends Pick<Report, "end"> {
  key: string;
  session: Session;
  /** What came of it. */
  text: string;
}

export interface News {
  /** What the island told, or had no need to tell: a question or the end of a session's work comes to it once. */
  told: ReadonlySet<string>;
  /** What asks and waits for its turn, the first that asked first. */
  asks: readonly Asked[];
  words: readonly Word[];
}

export const noNews: News = { told: new Set(), asks: [], words: [] };

/** How many words of ended work wait for each other at most; the reports have all. */
const maxWords = 3;

export const askKey = (a: Asked): string => ("block" in a ? a.block : `${a.session} ${a.since}`);

/** What a session asks now; null when it does not wait for the Operator. */
export function askedBy(s: Session): Question | null {
  return sessionState(s) === "waiting" ? { session: s.id, since: shownOf(s)!.since } : null;
}

/** The word on each session whose Task was closed and whose row went with it. The end of a request is told by its report alone. */
function wordsOf({ sessions, reports }: Feed): Word[] {
  return sessions.flatMap((s) => {
    if (!s.over?.task || !isOver(s)) return [];
    const report = reports?.find((r) => r.by === s.id);
    return { key: `done ${s.id} ${s.over.at}`, session: s, end: report?.end, text: report?.says || report?.proof || s.over.text || "" };
  });
}

/** What is on the screen when the news come. */
export interface At {
  /** The session that the Operator sees, whose question is no news. */
  shown: string | null;
  /** They look at the sync, so what blocks it is none either. */
  looksAtSync?: boolean;
  /** Something of the Operator's is open in the island or over the window: a question waits for its end, a word is not worth that. */
  busy: boolean;
  /** The window has only just opened: what stands already is no news. */
  first?: boolean;
}

/**
 * Takes what the feed says now, and what blocks the sync. A question comes
 * once, and goes when it is answered, when another one takes its place, or
 * when its session is on the screen. So does a block, which no window showed
 * before: the core keeps that over a restart, so one that stood already when
 * this window opened comes too.
 */
export function takeNews(n: News, feed: Feed, block: SyncBlock | undefined, at: At): News {
  const questions = feed.sessions.flatMap((s) => askedBy(s) ?? []);
  const blocks = block ? [{ block: blockKey(block) }] : [];
  const stands: Asked[] = [...questions, ...blocks];
  const done = wordsOf(feed);
  const isNew = (key: string) => !n.told.has(key);
  const fresh = (key: string) => !at.first && isNew(key);
  const newAsks: Asked[] = [...questions.filter((a) => fresh(askKey(a))), ...blocks.filter((a) => !block?.shown && isNew(askKey(a)))];
  const isSeen = (a: Asked) => ("block" in a ? at.looksAtSync : a.session === at.shown);
  const asks = [...n.asks, ...newAsks].filter((a) => !isSeen(a) && stands.some((s) => askKey(s) === askKey(a)));
  const newWords = done.filter((w) => fresh(w.key));
  /** The end of the Task can be known some moments after the word. */
  const nowKnown = (w: Word) => (w.end ? w : (done.find((d) => d.end && d.key === w.key) ?? w));
  const words = at.busy || asks.length > 0 ? [] : [...n.words.map(nowKnown), ...newWords].slice(-maxWords);
  const told = [...stands.map(askKey), ...done.map((w) => w.key)];
  if (told.every((k) => n.told.has(k)) && sameList(asks, n.asks) && sameList(words, n.words)) return n;
  return { told: new Set([...n.told, ...told]), asks, words };
}

/** What was in the island leaves it: what asks, else the word. */
export function leaveNews(n: News): News {
  return n.asks.length > 0 ? { ...n, asks: n.asks.slice(1) } : { ...n, words: n.words.slice(1) };
}

const sameList = <T>(a: readonly T[], b: readonly T[]) => a.length === b.length && a.every((x, i) => x === b[i]);
