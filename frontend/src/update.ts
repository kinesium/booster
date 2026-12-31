/** What the window draws and says of the versions of booster: the one that runs under its name, the number of a new one beside it, what opens in the island, the word after an update, and the rows in Settings. No DOM, no React. */

import { clockOf } from "./activity";
import type { UpdateView, UpdateWay, VersionNews, WaitingVersion } from "./core";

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

/** How a version is called: by its number, or by the first signs of its commit, as git and GitHub do. */
const called = ({ number, commit }: { number?: string; commit?: string }) => number ?? commit?.slice(0, 7);
export const versionHere = (view: UpdateView): string => [called(view), view.number ? "stable" : (view.is ?? "local")].filter(Boolean).join(" · ");

export function originOf({ number, is, branch, looks, changed, inDevelop }: UpdateView): string {
  if (number) return "It is a release.";
  if (is === "dev") return "It is a build of develop.";
  if (is === "try") return `It is a try of ${branch}, which ends once develop has that branch.`;
  if (!looks) return `It is a build of a checkout${changed ? " with changes that are in no commit" : ""}, which does not update itself.`;
  if (changed) return "It was installed by hand, with changes that are in no commit.";
  if (inDevelop === undefined) return "It was installed by hand.";
  return `It was installed by hand, and develop ${inDevelop ? "has" : "does not have"} its commit.`;
}

const booster = (name: string | undefined, none: string) => (name ? `booster ${name}` : none);
const theOneBefore = "the version before";
const upper = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

/** "All 19 sessions work on.", or in the past; "" with no session. */
function sessionsWork(sessions: number, work: "work" | "worked"): string {
  if (sessions === 0) return "";
  return sessions === 1 ? `Your session ${work === "work" ? "works" : "worked"} on.` : `All ${sessions} sessions ${work} on.`;
}

/** The version that stands beside booster's name: one that this machine did not leave. */
export const signOfUpdate = ({ new: newer }: UpdateView): string | null => (newer && !newer.left && called(newer)) || null;

function thisOne(view: UpdateView): string {
  const name = called(view);
  return name ? `${name}, this one` : "this local build";
}

/** What the island says of another version: that it is here, that it takes over, or why it did not. Null for nothing to tell. */
export function updateWords(view: UpdateView, asked: UpdateAsked | null, sessions: number): UpdateWords | null {
  const refusal = asked && isRefused(asked, view) && (asked.fault ?? view.refused?.why);
  const way = view.goes ?? asked?.way ?? "new";
  const other = way === "back" ? view.before : view.new;
  const short = other && called(other);
  const name = booster(short, way === "back" ? theOneBefore : "the new version");
  const two = { here: thisOne(view), there: short ?? (way === "back" ? theOneBefore : "") };
  const works = sessionsWork(sessions, "work");
  if (refusal)
    return { ...two, lit: "here", runs: false, title: `${upperName(name)} did not take over`, why: ["Nothing is changed."], fault: refusal, ...(way === "new" && view.new ? { click: "new", first: "Try again", away: "Later" } : { away: "Close" }) };
  if (view.goes || asked) return { ...two, lit: "there", runs: true, title: way === "back" ? `${upperName(name)} comes back` : `${upperName(name)} comes`, why: ["This window opens again in some seconds.", works].filter(Boolean), away: "Close" };
  if (!view.new) return null;
  const { byItself, page, title } = view.new;
  return { ...two, lit: "there", runs: false, title: `${name} is here`, why: [title ?? "", byItself ? "Comes by itself once you are away for 5 minutes." : "", works].filter(Boolean), page, click: "new", first: "Update now", away: "Later" };
}

/** booster's name is small also where a sentence begins with it. */
const upperName = (name: string) => (name.startsWith("booster ") ? name : upper(name));

/** What the island says of a version that did not hold, until the Operator closes it. */
export function fellWords(view: UpdateView, news: VersionNews): UpdateWords {
  const name = called(news);
  return {
    here: thisOne(view),
    there: name ?? "the new version",
    lit: "here",
    runs: false,
    title: `${upperName(booster(name, "the new version"))} did not hold`,
    why: [`${upperName(booster(called(view), theOneBefore))} runs again.${name ? ` ${name} does not come again by itself.` : ""}`],
    fault: news.why,
    away: "Close",
  };
}

/** The word that another version runs now. */
export function updatedWord(view: UpdateView, news: VersionNews, sessions: number): UpdatedWord {
  const again = news.is === "back";
  const name = called(view);
  if (view.is === "try" && !again) return { title: `booster is a try of ${view.branch} now`, came: sessionsWork(sessions, "worked"), page: view.page };
  return { title: name ? `booster is ${name} ${again ? "again" : "now"}` : "The version before is back", came: sessionsWork(sessions, "worked"), page: view.page };
}

/** A row about the versions in Settings, with its button. */
export interface VersionRow {
  key: "this" | "new" | "waits" | "before";
  name: string;
  says: string;
  /** What went wrong. */
  fault?: string;
  page?: string;
  button?: { does: "look" | UpdateWay; text: string; first?: true; waits?: true };
}

/** What a commit of develop waits for. */
const waitsFor: Record<WaitingVersion["is"], string> = {
  runs: "Its checks at GitHub have not ended.",
  red: "Its checks at GitHub failed, so it does not come.",
  builds: "This machine builds it now.",
  unbuilt: "It is built again in half an hour, or when you look now.",
};

const sentences = (...parts: (string | false | undefined)[]) => parts.filter(Boolean).join(" ");

export function versionRows(view: UpdateView, now: Date): VersionRow[] {
  const { new: newer, waits: waiting, before, goes, refused } = view;
  const waits = goes ? ({ waits: true } as const) : {};
  const here = called(view);
  const name = `booster ${versionHere(view)}`;
  const isTry = view.is === "try";
  if (!view.looks) return [{ key: "this", name, says: sentences(originOf(view), view.idle && `It does not look for new versions: ${view.idle}.`) }];
  const rows: VersionRow[] = [
    {
      key: "this",
      name,
      says: sentences(originOf(view), lookedText(view, now)),
      fault: view.fault && `The last look found nothing out: ${view.fault}`,
      page: view.page,
      button: { does: "look", text: view.looking ? "Looking…" : "Look now", ...(view.looking && { waits: true }) },
    },
  ];
  if (newer) {
    rows.push({
      key: "new",
      name: `${booster(called(newer), "a new version")} is here`,
      says: sentences(newer.title && `${newer.title}.`, newer.left ? "It does not come by itself, since you went back from it or it did not take over." : "The sessions work on during the update."),
      fault: refused?.way === "new" ? `It did not take over: ${refused.why}` : undefined,
      page: newer.page,
      button: { does: "new", text: goes === "new" ? "It comes…" : "Update now", first: true, ...waits },
    });
  }
  if (waiting)
    rows.push({
      key: "waits",
      name: `${booster(called(waiting), "")} is not here yet`,
      says: sentences(waiting.title && `${waiting.title}.`, waitsFor[waiting.is]),
      fault: waiting.why,
      page: waiting.page,
    });
  const kept = before && called(before);
  // One that was left is kept too; where it is the newest one, its row stands above already.
  if (before && !(kept && newer && kept === called(newer))) {
    const wasLeft = !!before.left;
    const back = isTry ? "End the try" : kept ? `Go back to ${kept}` : "Go back";
    rows.push({
      key: "before",
      name: wasLeft ? "The version that was left" : "The version before",
      says: `${kept ? `${kept} is` : "It is"} kept on this machine.${isTry && !wasLeft ? " It comes back when you end the try." : here && !wasLeft ? ` After you go back to it, ${here} does not come again by itself.` : ""}`,
      fault: refused?.way === "back" ? `It did not take over: ${refused.why}` : undefined,
      button: { does: "back", text: goes === "back" ? "It comes back…" : wasLeft ? `Take ${kept ?? "it"} again` : back, ...waits },
    });
  }
  return rows;
}

function lookedText({ follows, looked, new: newer, waits, looking }: UpdateView, now: Date): string {
  const [what, often] = follows === "dev" ? ["a new commit of develop", "each minute while a window is open, and every ten minutes with none"] : ["a new release", "each hour"];
  if (looking) return `It looks for ${what}.`;
  if (!looked) return `It looks for ${what} ${often}.`;
  return `${newer || waits ? "There is a newer one" : "There is no newer one"}, as of ${clockOf(looked, now)}. It looks ${follows === "dev" ? "at develop " : ""}${often}.`;
}

/** Another version runs now than the one that this page came from: its window is about to open again, and tells of it then. */
export const isAnother = (first: UpdateView, now: UpdateView): boolean => first.number !== now.number || first.commit !== now.commit;
