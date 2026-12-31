/** A card of the Board: what it is called, what it says and where a hand may put it. No DOM, no React. */

import { startsIn, startsItself } from "./autonomous";
import { awaitsWords } from "./cardAnswer";
import type { Card, CardClosed, CardMark, CardNote, CardStart, Column, Session, Topic } from "./core";
import { findCard, isTopic } from "./joined";
import { keyOf } from "./keys";
import { sessionState, tabTitle } from "./model";
import { dayAndTime, dayOf, plural } from "./overview";
import { ageOf, nowOf, type Now } from "./tree";

export const columns: readonly { id: Column; title: string; /** What it says while it is empty. */ fills: string }[] = [
  { id: "inbox", title: "Inbox", fills: `Your notes land here. Some minutes after your last one an agent sorts them into topics, and starts nothing. ${keyOf("note")} writes one from anywhere.` },
  { id: "ready", title: "Ready", fills: "What you said yes to: an agent of its Project starts it at once. No agent starts another card." },
  { id: "work", title: "In work", fills: "What an agent works on now, with what its session does." },
  { id: "you", title: "For you", fills: "A question that waits for your answer, or a result to accept." },
  { id: "done", title: "Done", fills: "What became of each card, for fourteen days, and then the archive." },
];

export const columnTitle = (id: Column) => columns.find((c) => c.id === id)!.title;

/** How much of a note is its name. */
const nameLength = 60;

/** The start of a text as a name: its first line that says something, cut at a word. */
export function firstWords(text: string, most = nameLength): string {
  const line = (text.split("\n").find((l) => l.trim()) ?? "").replace(/\s+/g, " ").trim();
  if (line.length <= most) return line;
  const cut = line.lastIndexOf(" ", most);
  return `${line.slice(0, cut > 0 ? cut : most)}…`;
}

/** The last note that the Operator wrote on it; none on a card that booster made from a Task. */
export const newestNote = (c: Card): CardNote | undefined => ownNotes(c)[0];

export const ownNotes = (c: Card): CardNote[] => c.notes.filter((n) => !n.first);

export const nameOf = (c: Card): string => c.title || wordsOf(c) || c.task?.id || "A card";

/** A card with no title by its newest note, and how many more it was made of. */
function wordsOf(c: Card): string {
  const more = c.joined ? c.notes.length - 1 : 0;
  const words = firstWords(newestNote(c)?.text ?? "", more > 0 ? nameLength - 15 : nameLength);
  return words && more > 0 ? `${words} and ${more} more` : words;
}

/** The name of the card or the topic in a file of kalfa's memory; none for any other file, and for one that is not known here. */
export function nameInFile(file: string, cards: readonly Card[], topics: readonly Topic[]): string | undefined {
  const [, ofTopic, id] = /(?:^|\/)notes\/(topic-)?([^/]+)\.json$/.exec(file) ?? [];
  if (ofTopic) return topics.find((t) => t.id === id)?.name;
  const card = cards.find((c) => c.id === id);
  return card && nameOf(card);
}

/** No agent has shaped it yet: it has the Operator's words alone, at most under a title of theirs. A whole topic has its steps. */
export function isRaw(c: Card): boolean {
  if (isTopic(c)) return false;
  return !c.title || (!c.goal && !c.doneWhen && !c.made && !!c.yours?.includes("title"));
}

/** A card's Project by name. One that was written with kalfa can have none: it is of this machine alone, or of kalfa's Personal layer. */
export const projectName = (project: string, personal = false) => project || (personal ? "Personal" : "No project");

/** What the move to Ready says: no agent starts a card that has no Project. */
export function readyText(cards: readonly Card[], again = false, paused = false): string {
  const one = cards.length === 1;
  const is = `${one ? `${quoted(cards[0])} is` : `${cards.length} cards are`} Ready${again ? " again" : ""}`;
  const bare = cards.filter((c) => !c.project).length;
  if (paused) return `${is}, and held: starts are paused.`;
  if (bare === 0) return `${is}: an agent starts ${one ? "it" : "them"} now.`;
  if (one) return `${is}, but it has no Project: an agent starts it once you choose one on the card.`;
  if (bare === cards.length) return `${is}, but they have no Project: an agent starts each one once you choose one on the card.`;
  return `${is}. ${bare === 1 ? "One of them has" : `${bare} of them have`} no Project: an agent starts ${bare === 1 ? "it" : "each of those"} once you choose one on the card, and the others now.`;
}

/** The moment that the Board counts a card's age from: what it waits since, or when it was written or closed. */
export function movedAt(c: Card): string {
  return c.closed?.at ?? c.work?.question?.since ?? c.work?.result?.at ?? newestNote(c)?.written ?? c.work?.started ?? c.added ?? "";
}

/** Of that moment only the day is known, as of what kalfa made of an old deferred item. */
export const movedOnADay = (c: Card) => (c.closed ? !!c.closed.day : !!c.addedDay && movedAt(c) === c.added);

/** When a card was closed, with the time where it is known. */
export const closedText = (c: CardClosed, now: Date) => (c.day ? dayOf(new Date(c.at), now) : dayAndTime(c.at, now));

/** When a note was written and what was on the screen then. */
export const noteFoot = (n: CardNote, now: Date) => `${n.first ? "Your answer, " : ""}${dayAndTime(n.written, now)}${n.context ? `, with ${n.context} on the screen` : ""}`;

/* Where a hand may put it ----------------------------------------------------------------------------------------- */

/** Its work has not begun, so it is the Operator's to move, to change and to pick. */
export const beforeWork = (c: Card) => !c.made && (c.column === "inbox" || c.column === "ready");

/** A hand may put it in another group of Inbox. */
export const mayPlace = (c: Card) => c.column === "inbox" && !c.mark;

export const mayTake = (c: Card) => mayPlace(c) && !!c.agents;

/** The columns that a hand may put it in. */
export function mayGo(c: Card, answered: readonly string[] = []): Column[] {
  if (c.column === "inbox") return c.mark ? ["done"] : ["ready", "done"];
  if (c.column === "ready") return startsItself(c) ? ["inbox", "done"] : ["inbox", "ready", "done"];
  return c.work?.result && !awaitsWords(c, answered) ? ["done"] : [];
}

/** Why no hand moves it; "" for a card that one does. */
export function fixedWhy(c: Card, answered: readonly string[] = []): string {
  if (awaitsWords(c, answered)) return "It stopped, and it goes on with your answer.";
  if (c.reply) return "You answered it, and its agent starts the next Task by itself.";
  if (c.work?.question) return "The agent waits for an answer: the card goes back to In work with it.";
  if (c.column === "work") return "Its session says where it stands: it moves when the agent asks or ends.";
  return "";
}

/* What it says ----------------------------------------------------------------------------------------------------- */

/** What an agent found, on one line. A mark without words has the name of the other card. */
export function markText(c: Card, all: readonly Card[]): string {
  if (!c.mark) return "";
  const { kind, of, reason, proof } = c.mark;
  const twin = findCard(all, of)?.card;
  if (kind === "duplicate") return twin ? `Same as “${nameOf(twin)}”` : reason ? `A duplicate: ${reason}` : "A duplicate of another card";
  return proof || reason ? `Built: ${proof || reason}` : "Built already";
}

/** Why an agent marked a card, as the open card says it. */
export const markWhy = (m: CardMark) => m.reason || (m.kind === "duplicate" ? "It says the same as a card of another Project." : "Its work exists already.");

/** What became of a closed card, on one line. */
export function endText(c: Card, all: readonly Card[]): string {
  const how = c.closed?.how;
  if (how === "duplicate" || how === "built") return markText(c, all) || (how === "built" ? "Built already" : "A duplicate");
  if (how === "sent") return `Sent to “${c.closed!.session?.title || "a session"}”`;
  if (how === "dropped") return c.closed?.result ? `Dropped: ${c.closed.result}` : "Dropped";
  return c.closed?.result || (how === "accepted" ? "Accepted" : how === "kalfa" ? "Done, as kalfa says" : "Done by hand");
}

/** The session that a card of Ready is in, while it lives: its agent has it, or gets it at its turn. */
export const startSession = (c: Card) => (c.start && !c.start.ended ? c.start.session?.id : undefined);

/** Another machine starts it, since it got its yes there. */
export const startsElsewhere = (c: Card) => c.start?.state === "elsewhere";

export const lacksOwner = (c: Card) => !!c.work?.lacksOwner;

/** A card that its agent may have lost, that waits, that no session could get, whose owner did not start, or that another machine starts: the Operator can have it given here. */
export const mayGiveAgain = (c: Card) => lacksOwner(c) || (startsElsewhere(c) && !c.mode) || (c.start?.state === "waits" && !c.mode) || (!!c.start && ["given", "failed"].includes(c.start.state));

export const mayStartNow = (c: Card) => !!c.start?.hold && !mayGiveAgain(c);

export const isHeld = (c: Card) => c.start?.state === "held" || (c.start?.state === "waits" && !!c.mode);

/** The session that a card was given to: by its name of now, or for one that ended by its name of then. */
function givenTo(c: Pick<Card, "start">, sessions: readonly Session[]): string {
  const live = sessions.find((s) => s.id === c.start?.session?.id);
  return `“${live ? tabTitle(live) : c.start?.session?.title || "its session"}”`;
}

/** What became of the yes to a card of Ready, on one line; "" for any other card. */
export function startText(c: Pick<Card, "start">, sessions: readonly Session[], now: Date): string {
  const s = c.start;
  switch (s?.state) {
    case "timed":
      return `Starts ${startsIn(s.starts, now) || "by itself"}`;
    case "given":
      return s.ended ? "Its session has ended" : `Given to ${givenTo(c, sessions)}`;
    case "queued":
      return `In line in ${givenTo(c, sessions)}`;
    case "starting":
      return "Its owner starts";
    case "line":
      if (s.owner) return s.before ? `Its owner starts after ${cardsText(s.before)}` : "Its owner starts now";
      return s.before ? `Goes to its agent after ${cardsText(s.before)}` : "Goes to its agent now";
    case "waits":
      return `Waits for “${s.forName || "another card"}”`;
    case "failed":
      return `${s.owner ? "Not started" : "Not given"}: ${s.reason}`;
    case "held":
      return `Held: ${s.reason}${s.until ? `, until ${untilTime(s.until, now)}` : ""}`;
    case "elsewhere":
      return s.machine ? `Starts on ${s.machine}` : "No machine starts it";
    default:
      return "";
  }
}

function untilTime(iso: string, now: Date): string {
  const t = new Date(iso);
  const time = dayAndTime(iso, t).replace(/^today /, "");
  return t.toDateString() === now.toDateString() ? time : `${t.getDate()} ${t.toLocaleString("en", { month: "short" })} ${time}`;
}

const holdsEnd: Partial<Record<NonNullable<CardStart["hold"]>, string>> = {
  pause: "Go on, beside Ready, lets every card start again. What runs goes on.",
  limit: "It goes on by itself then.",
  ends: "It starts by itself once you closed or answered one of them.",
  work: "It starts by itself once one of them has its result.",
};

const afterHold = (hold: CardStart["hold"]) => (hold && holdsEnd[hold]) || "It starts by itself after that.";

/** The same in sentences, for the open card: what is so, since when, and what comes next. */
export function startSays(c: Card, sessions: readonly Session[], now: Date): { text: string; at?: string; reason?: string; next: string; bad?: boolean } | null {
  const s = c.start;
  switch (s?.state) {
    case "timed":
      return { text: `It starts by itself ${startsIn(s.starts, now)}`.trim() + ".", next: "Back to Inbox takes it back. A change of its words starts the time again." };
    case "given":
      return s.ended
        ? { text: `${givenTo(c, sessions)} has ended.`, next: "It had the card, so some work may have begun. Give it again if none runs.", bad: true }
        : { text: `Given to ${givenTo(c, sessions)}.`, at: s.at, next: c.reply ? "Its agent starts the next Task with your answer." : "Its agent starts the work, and the card is In work as soon as that has a Task." };
    case "queued":
      return { text: `It waits for its turn in ${givenTo(c, sessions)}.`, at: s.at, next: "The agent gets it when it can take a prompt." };
    case "starting":
      return { text: "Its owner starts.", next: "It gets a session and a Task of its own, which can take two minutes. No other session has a turn for it." };
    case "line":
      if (s.owner) return { text: `${startText(c, sessions, now)}.`, next: c.reply ? "It goes before every new card." : "One owner starts at a time, in the order of Ready." };
      return { text: `${startText(c, sessions, now)}.`, next: c.reply ? "It goes before every new card." : "An agent gets one card at a time, in the order of Ready." };
    case "waits":
      return { text: `${startText(c, sessions, now)}.`, at: s.since, reason: s.reason, next: "It starts when that card has its result or is closed." };
    case "failed":
      if (s.owner) return { text: "Its owner did not start.", reason: s.reason, next: "It is tried again once that has changed. Give it again tries it now.", bad: true };
      return { text: "Not given to an agent.", reason: s.reason, next: s.session ? "Give it again once that has changed." : "It is given by itself once that has changed.", bad: true };
    case "held":
      return { text: `${startText(c, sessions, now)}.`, next: c.reply && s.hold !== "limit" ? `${afterHold(s.hold)} It goes before every new autonomous card.` : afterHold(s.hold) };
    case "elsewhere":
      return s.machine
        ? { text: `The machine ${s.machine} starts it.`, next: c.reply ? "You answered it there." : c.mode ? "You marked it there." : "You moved it to Ready there. Start it here only when that machine has not begun it." }
        : { text: "No machine starts it.", next: "Nothing says on which one you moved it to Ready.", bad: true };
    default:
      return null;
  }
}

/** A start that needs the Operator: no agent has the card. */
export const startStuck = (c: Card) => !!c.start && (c.start.state === "failed" || !!c.start.ended || (startsElsewhere(c) && !c.start.machine));

/** How a Task's Done when was answered. */
export function verdictText(verdict: string | undefined): { text: string; met: boolean } {
  if (verdict === "holds") return { text: "Its Done when holds.", met: true };
  return { text: verdict === "not met" ? "Its Done when does not hold yet." : "Its close does not say whether its Done when holds.", met: false };
}

export const closedVerdict = (c: CardClosed) => (c.verdict ? verdictText(c.verdict) : null);

/** A reason that an agent or the core gave, as a sentence of its own. */
export const sentence = (text: string) => `${text.charAt(0).toUpperCase()}${text.slice(1)}${/[.!?]$/.test(text) ? "" : "."}`;

/** The session that works on a card, while it lives. */
export const sessionOf = (c: Card, sessions: readonly Session[]) => sessions.find((s) => s.id === c.work?.session);

export const workersOf = (cards: readonly Card[], sessions: readonly Session[]) => cards.flatMap((c) => (c.reply ? [] : (sessionOf(c, sessions) ?? [])));

/** What a card's session does now, as the mark and the words of a line. */
export interface Doing extends Now {
  /** A session's state, or "off" where none lives. */
  state: string;
}

export function answeredOf(c: Card, sessions: readonly Session[], now: Date): Doing {
  return { state: "none", words: startText(c, sessions, now) || (c.reply?.is === "undo" ? "Its work is to be undone" : "Goes on with your answer"), age: "" };
}

export function waitsText(c: Card): string {
  const w = c.work?.waits;
  if (!w) return "";
  const other = `“${w.forName || "another card"}”`;
  return w.over ? `${other} has its result` : `Waits for ${other}`;
}

export function waitsSays(c: Card): { text: string; at: string; reason: string; next: string } | null {
  const w = c.work?.waits;
  if (!w) return null;
  return { text: `${waitsText(c)}.`, at: w.since, reason: w.reason, next: w.over ? "Its owner is told with a prompt, and goes on." : "Its owner is told with a prompt when that card has its result or is closed." };
}

export const ownerRole = (c: Card) => (c.owner === "worker" || c.owner === "orchestrator" ? c.owner : c.joined?.plan ? "orchestrator" : "worker");

export const ownerStarts = (c: Card) => !!c.work?.starting && !c.work.session;

export function doingOf(c: Card, session: Session | undefined, home: string, now: Date): Doing {
  if (ownerStarts(c)) return { state: "none", words: "Its owner starts", age: "" };
  if (c.work?.waits) return { state: session ? sessionState(session) : "off", words: waitsText(c), age: ageOf(c.work.waits.since, now) };
  if (!session) return { state: "off", words: "No session runs", age: "" };
  const does = nowOf(session, home, now);
  return { ...does, state: sessionState(session) };
}

/** A text of a Task Record on one line, without the marks of a list. */
export const oneLine = (text: string) => text.replace(/^\s*[-*]\s+/gm, "").replace(/\s+/g, " ").trim();

export const cardsText = (n: number) => plural(n, "card", "cards");

/** What goes to an agent, in words: "the card", "3 cards". */
export const theCards = (n: number) => (n === 1 ? "the card" : cardsText(n));

/** The sessions that can take cards: the agents of their Projects. A shell would run them as commands. */
export const agentsFor = (cards: readonly Card[], sessions: readonly Session[]) => sessions.filter((s) => s.kind !== "shell" && cards.some((c) => c.project === s.project));

/** A card as it is named in a sentence. */
export const quoted = (c: Card) => `“${nameOf(c)}”`;
