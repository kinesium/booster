/** What the window draws and says of the versions of booster: the number beside its name, what opens in the island, the word after an update, and the rows in Settings. No DOM, no React. */

import { clockOf } from "./activity";
import type { UpdateView, UpdateWay, VersionNews } from "./core";

/** A click in this window that lets another version take over, for as long as the island tells of it. */
export interface UpdateAsked {
  way: UpdateWay;
  /** The refusal and the news that were there before the click, by their times: only later ones are of this click. */
  refusedBefore?: string;
  newsBefore?: string;
  /** The core said that it goes on. */
  goes?: true;
  /** Why the core did not take the click. */
  fault?: string;
}

export const askedNow = (way: UpdateWay, view: UpdateView | null): UpdateAsked => ({ way, refusedBefore: view?.refused?.at, newsBefore: view?.news?.at });

const isRefused = (asked: UpdateAsked, { refused }: UpdateView) => !!asked.fault || (!!refused && refused.at !== asked.refusedBefore);

/** The click after what the core says now; null once it came to its end, also where the version that came fell at once and this one runs again. */
export function askedAfter(asked: UpdateAsked, view: UpdateView): UpdateAsked | null {
  if (isRefused(asked, view)) return asked;
  if (view.goes) return asked.goes ? asked : { ...asked, goes: true };
  return asked.goes || (view.news && view.news.at !== asked.newsBefore) ? null : asked;
}

/** The two jellyfish in the island: the version that runs, and the one that it is about. */
export interface TwoVersions {
  here: string;
  there: string;
  /** Which one is lit: the one that has the sessions, or gets them. */
  lit: "here" | "there";
  /** The lights of the sessions are on their way. */
  runs: boolean;
}

export interface UpdateWords extends TwoVersions {
  title: string;
  /** Each on a line of its own. */
  why: string[];
  /** What a program said, of a version that did not come or did not hold. */
  fault?: string;
  /** What is new, on the web. */
  page?: string;
  /** What the first button does; none for one that only tells. */
  click?: UpdateWay;
  first?: string;
  away: "Later" | "Close";
}

/** A word that passes through the island after another version took over. */
export interface UpdatedWord {
  title: string;
  came: string;
  page?: string;
}

const booster = (number: string | undefined, none: string) => (number ? `booster ${number}` : none);
const theOneBefore = "the version before";
const upper = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

/** "All 19 sessions work on.", or in the past; "" with no session. */
function sessionsWork(sessions: number, work: "work" | "worked"): string {
  if (sessions === 0) return "";
  return sessions === 1 ? `Your session ${work === "work" ? "works" : "worked"} on.` : `All ${sessions} sessions ${work} on.`;
}

/** The release whose number stands beside booster's name: one that this machine did not leave. */
export const signOfUpdate = ({ new: newer }: UpdateView): string | null => (newer && !newer.left ? newer.number : null);

const thisOne = ({ number }: UpdateView) => (number ? `${number}, this one` : "this local build");

/** What the island says of another version: that it is here, that it takes over, or why it did not. Null for nothing to tell. */
export function updateWords(view: UpdateView, asked: UpdateAsked | null, sessions: number): UpdateWords | null {
  const refusal = asked && isRefused(asked, view) && (asked.fault ?? view.refused?.why);
  const way = view.goes ?? asked?.way ?? "new";
  const number = way === "back" ? view.before?.number : view.new?.number;
  const name = booster(number, way === "back" ? theOneBefore : "the new version");
  const two = { here: thisOne(view), there: number ?? (way === "back" ? theOneBefore : "") };
  const works = sessionsWork(sessions, "work");
  if (refusal)
    return { ...two, lit: "here", runs: false, title: `${upperName(name)} did not take over`, why: ["Nothing is changed."], fault: refusal, ...(way === "new" && view.new ? { click: "new", first: "Try again", away: "Later" } : { away: "Close" }) };
  if (view.goes || asked) return { ...two, lit: "there", runs: true, title: way === "back" ? `${upperName(name)} comes back` : `${upperName(name)} comes`, why: ["This window opens again in some seconds.", works].filter(Boolean), away: "Close" };
  if (!view.new) return null;
  const { byItself, page } = view.new;
  return { ...two, lit: "there", runs: false, title: `${name} is here`, why: [byItself ? "Comes by itself once you are away for 5 minutes." : "", works].filter(Boolean), page, click: "new", first: "Update now", away: "Later" };
}

/** booster's name is small also where a sentence begins with it. */
const upperName = (name: string) => (name.startsWith("booster ") ? name : upper(name));

/** What the island says of a version that did not hold, until the Operator closes it. */
export function fellWords(view: UpdateView, news: VersionNews): UpdateWords {
  const { number } = news;
  return {
    here: thisOne(view),
    there: number ?? "the new version",
    lit: "here",
    runs: false,
    title: `${upperName(booster(number, "the new version"))} did not hold`,
    why: [`${upperName(booster(view.number, theOneBefore))} runs again.${number ? ` ${number} does not come again by itself.` : ""}`],
    fault: news.why,
    away: "Close",
  };
}

/** The word that another version runs now. */
export function updatedWord(view: UpdateView, news: VersionNews, sessions: number): UpdatedWord {
  const again = news.is === "back";
  return { title: view.number ? `booster is ${view.number} ${again ? "again" : "now"}` : "The version before is back", came: sessionsWork(sessions, "worked"), page: view.page };
}

/** A row about the versions in Settings, with its button. */
export interface VersionRow {
  key: "this" | "new" | "before";
  name: string;
  says: string;
  /** What went wrong. */
  fault?: string;
  page?: string;
  button?: { does: "look" | UpdateWay; text: string; first?: true; waits?: true };
}

export function versionRows(view: UpdateView, now: Date): VersionRow[] {
  const { new: newer, before, goes, refused } = view;
  const waits = goes ? ({ waits: true } as const) : {};
  const name = booster(view.number, "A local build of booster");
  if (!view.looks) return [{ key: "this", name, says: "It is a build of a checkout, which does not update itself." }];
  const rows: VersionRow[] = [
    {
      key: "this",
      name,
      says: lookedText(view, now),
      fault: view.fault && `The last look found nothing out: ${view.fault}`,
      page: view.page,
      button: { does: "look", text: view.looking ? "Looking…" : "Look now", ...(view.looking && { waits: true }) },
    },
  ];
  if (newer) {
    rows.push({
      key: "new",
      name: `booster ${newer.number} is here`,
      says: newer.left ? "It does not come by itself, since you went back from it or it did not take over." : "The sessions work on during the update.",
      fault: refused?.way === "new" ? `It did not take over: ${refused.why}` : undefined,
      page: newer.page,
      button: { does: "new", text: goes === "new" ? "It comes…" : "Update now", first: true, ...waits },
    });
  }
  // One that was left is kept too; where it is the newest release, its row stands above already.
  if (before && !(before.number && before.number === newer?.number)) {
    const wasLeft = isLater(before.number, view.number);
    const back = before.number ? `Go back to ${before.number}` : "Go back";
    rows.push({
      key: "before",
      name: wasLeft ? "The version that was left" : "The version before",
      says: `${before.number ? `${before.number} is` : "It is"} kept on this machine.${view.number && !wasLeft ? ` After you go back to it, ${view.number} does not come again by itself.` : ""}`,
      fault: refused?.way === "back" ? `It did not take over: ${refused.why}` : undefined,
      button: { does: "back", text: goes === "back" ? "It comes back…" : wasLeft ? `Take ${before.number} again` : back, ...waits },
    });
  }
  return rows;
}

/** Whether a release has a higher number than another one; a build with no number has neither. */
function isLater(a: string | undefined, b: string | undefined): boolean {
  if (!a || !b) return false;
  const [x, y] = [a, b].map((n) => n.split(".").map(Number));
  const at = x.findIndex((part, i) => part !== y[i]);
  return at >= 0 && x[at] > y[at];
}

function lookedText({ looked, new: newer, looking }: UpdateView, now: Date): string {
  if (looking) return "It looks for a new release.";
  if (!looked) return "It looks for a new release each hour.";
  return `${newer ? "There is a newer one" : "There is no newer one"}, as of ${clockOf(looked, now)}. It looks each hour.`;
}

/** Another version runs now than the one that this page came from: its window is about to open again, and tells of it then. */
export const isAnother = (first: UpdateView, now: UpdateView): boolean => first.number !== now.number || first.commit !== now.commit;
