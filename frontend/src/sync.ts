/** What the window draws and says of the memory sync between the Operator's machines: the sign beside the island, and the words in it. No DOM, no React. */

import { clockOf } from "./activity";
import type { HeldCode, MemorySync, SyncBlock, SyncView, WorkRefusal } from "./core";
import { reasonOf, shutWords } from "./elsewhere";
import { listed } from "./overview";
import { ago } from "./tree";

/** An update of kalfa at a click in this window, for as long as the island tells of it. */
export type KalfaUpdate =
  | { is: "runs" }
  | { is: "refused"; why: string }
  /** settings: this kalfa has new ones for the coding agents. */
  | { is: "done"; settings: boolean };

/** The sign beside the island: two lights on a thread. */
export interface Sign {
  /** The other machine: in reach, out of it, behind what waits for the Operator here, or with a kalfa that is too old. */
  there: "lit" | "dark" | "dim" | "old";
  /** The thread to it: whole, with a light that goes along it, in dots, or cut. */
  thread: "whole" | "light" | "dots" | "cut";
  /** How many checkouts have code that stays here. */
  held: number;
  /** Work of the other machine can go on here. */
  work: boolean;
}

const nothingYet: MemorySync = { state: "waiting", busy: false, oldKalfaOn: [], codeHeld: [] };

/** Null where there is no other machine to tell of. Before kalfa's first answer the ones that are known have a sign that is not in step. What blocks the sync asks for the Operator, so it stands alone, without the work there. */
export function signOf({ stand, sync = nothingYet, block, machines, fault, updating }: SyncView, work: boolean): Sign | null {
  const held = sync.codeHeld.length;
  if (block) return { there: "dim", thread: updating ? "light" : "cut", held, work: false };
  if ((sync === nothingYet && stand !== "asking") || machines.length === 0) return null;
  const away = isAway(sync, fault);
  return { there: away ? "dark" : sync.oldKalfaOn.length > 0 ? "old" : "lit", thread: updating || sync.busy ? "light" : away ? "dots" : "whole", held, work };
}

/** Something did not go out, and a later run repairs that by itself. */
const isAway = ({ state }: MemorySync, fault: string | undefined) => state === "offline" || state === "waiting" || !!fault;

/** What the pointer reads on the sign, with the work there that can go on here. It has times and no ages, since it stays as it is until the next sync. */
export function signTip(view: SyncView, update: KalfaUpdate | null, now: Date, work = ""): string {
  const { title } = syncWords(view, update, now, "");
  const { synced, codeHeld } = view.sync ?? nothingYet;
  const held = codeHeld.length > 0 ? heldTitle(codeHeld) : "";
  return [title, synced && `Last sync: ${clockOf(synced, now)}`, held !== title && held, work].filter(Boolean).join("\n");
}

/** Where the light on the line between two machines ends: at this one, between them or at the other one; the whole line has it, or it is out. */
export type Stop = "here" | "middle" | "there" | "all" | "none";

/** What a click does: gets the newest kalfa, gives the texts to an agent that joins them, or shows the settings that wait for a yes. */
export type SyncClick = "update" | "join" | "settings";

/** What the open island says of the sync, and the click that it offers. */
export interface SyncWords {
  stop: Stop;
  /** What stands where the light stops: a kalfa that has to go up, texts, a fault, or a tick. */
  knot?: "up" | "texts" | "fault" | "tick";
  /** The colour of the light, as that of a state. */
  light: "waits" | "works" | "done" | "rests";
  title: string;
  why: string;
  /** What ssh or git said, where why has it in plain words. */
  raw?: string;
  /** why says what went wrong with the click. */
  isFault?: boolean;
  /** The files of kalfa's memory that it is about. */
  files?: string[];
  /** The checkouts whose code stays here. */
  held?: HeldCode[];
  click?: SyncClick;
  /** How long it stays when it came by itself: as a question, or as a word that passes; none for as long as it goes on. */
  stays?: "ask" | "word";
}

export function syncWords(view: SyncView, update: KalfaUpdate | null, now: Date, home: string): SyncWords {
  const goesOn = update ?? (view.updating ? ({ is: "runs" } as const) : null);
  return goesOn ? ofUpdate(view, goesOn, home) : view.block ? ofBlock(view, view.block, home) : ofState(view, now, home);
}

function ofUpdate(view: SyncView, update: KalfaUpdate, home: string): SyncWords {
  switch (update.is) {
    case "runs":
      return { stop: "here", knot: "up", light: "works", title: "kalfa is being updated", why: "That takes some seconds, or longer where much is new. It goes on also when you close this." };
    case "refused":
      return { stop: "here", knot: "up", light: "waits", title: "kalfa was not updated", why: sentence(update.why, home), isFault: true, click: "update", stays: "ask" };
    case "done": {
      const done = { stop: "here", knot: "tick", light: "done", title: "kalfa is updated" } as const;
      if (update.settings) return { ...done, why: "It has new settings for your coding agents, which wait for your yes.", click: "settings", stays: "ask" };
      if (view.updating) return { ...done, why: "The sync goes on now." };
      if (view.block?.kind === "old-kalfa")
        return { stop: "here", knot: "up", light: "waits", title: "The newest kalfa is too old too", why: `${oneOf(view.machines)} has one that is not on kalfa's main yet. The sync goes on once it is there.`, stays: "ask" };
      return { ...done, why: afterUpdate(view), stays: "word" };
    }
  }
}

/** What the sync that follows an update came to. */
function afterUpdate({ sync = nothingYet, block, machines, fault }: SyncView): string {
  if (block) return "The sync has another question for you.";
  return isAway(sync, fault) ? "The sync goes on by itself once the remote answers." : `This machine is in step with ${named(machines)} again.`;
}

/** One machine of several, where nothing says which. */
const oneOf = (machines: readonly string[]) => (machines.length === 1 ? machines[0] : "One of your other machines");
const named = (machines: readonly string[]) => listed(machines) || "your other machines";

/** The name at the other end of the line: that of the machine it is about, else one for all. */
export function otherEnd({ sync, machines }: SyncView): string {
  const [old] = sync?.oldKalfaOn ?? [];
  return machines.length === 1 ? machines[0] : sync?.oldKalfaOn.length === 1 ? old : "your other machines";
}

function ofBlock({ stand, machines }: SyncView, block: SyncBlock, home: string): SyncWords {
  const asks = { stop: "here", knot: "fault", light: "waits", stays: "ask" } as const;
  switch (block.kind) {
    case "old-kalfa": {
      const why = stand === "old" ? sentence(block.reason, home) : `${oneOf(machines)} writes the memory in a newer form, which this kalfa cannot read.`;
      return { ...asks, knot: "up", title: "kalfa on this machine is too old. Update it?", why: `${why} The click gets the newest kalfa and builds it, in some seconds. Your open sessions go on.`, click: "update" };
    }
    case "merge": {
      const n = block.files.length;
      const where = machines.length === 1 ? "both machines" : "two machines";
      const title = n > 1 ? `${n} texts were changed on ${where}. Join them?` : `One text was changed on ${where}. Join the two?`;
      return { ...asks, stop: "middle", knot: "texts", title, why: "An agent shows you both and asks which words stay.", files: block.files, click: "join" };
    }
    default:
      return { ...asks, stop: block.kind === "remote" ? "middle" : "here", title: blockTitles[block.kind], why: [sentence(block.reason, home), sentence(block.wayOut, home)].filter(Boolean).join(" ") };
  }
}

/** What has no click: kalfa's own words say what to do. */
const blockTitles: Record<Exclude<SyncBlock["kind"], "old-kalfa" | "merge">, string> = {
  secret: "A secret stops the sync",
  file: "A file stops the sync",
  remote: "The remote refuses the sync",
  name: "Two machines have one name",
  settings: "kalfa's settings stop the sync",
  other: "The sync stands still",
};

/** What ssh and git say of a remote that they did not reach, in plain words. kalfa's own words stay as they are. */
const unreached: readonly [RegExp, string][] = [
  [/Network is (?:unreachable|down)|Could not resolve host|name resolution|No route to host/i, "This machine does not reach the internet."],
  [/did not answer|timed out|Timeout, server/i, "The remote does not answer."],
  [/^(?:ssh|fatal|error|client_loop|kex_exchange_identification|git gave no reason)\b|Connection (?:closed|reset|refused|to \S+ closed)|Broken pipe|early EOF|unexpected disconnect/i, "The connection to the remote broke off."],
];

function offlineWords(reason: string, home: string): Pick<SyncWords, "why" | "raw"> {
  const plain = unreached.find(([says]) => says.test(reason))?.[1];
  return plain ? { why: plain, raw: reason } : { why: sentence(reason, home) };
}

/** Nothing here needs the Operator. */
function ofState({ stand, sync = nothingYet, machines, fault }: SyncView, now: Date, home: string): SyncWords {
  if (stand === "asking" && !fault) return { stop: "none", light: "rests", title: "kalfa has not answered yet", why: `Its answer says how this machine stands with ${named(machines)}.` };
  const [light, held, old] = [sync.busy ? "works" : "rests", sync.codeHeld, sync.oldKalfaOn] as const;
  const synced = ago(sync.synced ?? "", now);
  if (isAway(sync, fault)) {
    const isOffline = !fault && sync.state === "offline";
    const again = `${fault ? "booster asks it again" : isOffline ? "booster tries again" : "It goes on"} ${sync.busy ? "now" : "by itself"}.`;
    const before = synced && `This machine was in step ${synced}.`;
    const words = (why: string) => [why, again, before].filter(Boolean).join(" ");
    if (held.length > 0) return { stop: "none", light, title: heldTitle(held), why: words("All else waits for the next sync."), held };
    const title = fault ? "kalfa did not answer" : isOffline ? "The sync is offline" : "Something here waits for the next sync";
    const { why, raw } = isOffline ? offlineWords(sync.reason ?? "", home) : { why: sentence(fault ?? sync.reason, home) };
    return { stop: "none", light, title, why: words(why), ...(raw && { raw }) };
  }
  if (old.length > 0) return { stop: "there", knot: "up", light, title: `kalfa on ${listed(old)} is too old`, why: `What you do here waits for it. booster on ${old.length === 1 ? old[0] : "each of them"} has the click that updates it.`, held };
  if (held.length > 0) return { stop: "all", light, title: heldTitle(held), why: `All else is in step with ${named(machines)}${synced && `, ${synced}`}.`, held };
  return { stop: "all", light, title: `In step with ${named(machines)}`, why: sync.busy ? "A sync goes on now" : synced && `Last sync ${synced}` };
}

/** What the list of the other machine's work says of the sync, in one line. */
export interface SyncLine {
  text: string;
  /** What more there is to say, such as what the click does. */
  more: string;
  /** It stands above the list, since the sync asks for the Operator or lets nothing come. Else it is quiet, at the foot. */
  above: boolean;
  light: SyncWords["light"];
  knot?: SyncWords["knot"];
  /** The way out above the list; to look is to open all that there is to say of the sync. */
  click?: SyncClick | "look";
}

/** none is why no work can come here now, where this machine takes nothing in. The list can say so before the sync does. */
export function syncLine(view: SyncView, update: KalfaUpdate | null, now: Date, home: string, none: WorkRefusal | null): SyncLine {
  const { title, why, light, knot, click } = syncWords(view, update, now, home);
  const isUpdate = !!update || view.updating;
  if (none && !isUpdate && (none.reason === "old-kalfa" || !view.block)) {
    const wayOut = none.reason === "old-kalfa" ? ({ knot: "up", click: "update" } as const) : ({ knot: "fault" } as const);
    return { text: shutWords(none, home), more: view.block ? why : reasonOf(none, home), above: true, light: "waits", ...wayOut };
  }
  return { text: isUpdate && click ? `${title}. ${why}` : title, more: why, above: !!none || light === "waits" || !!click, light, knot, click: click ?? (light === "waits" ? "look" : undefined) };
}

export const heldTitle = (held: readonly HeldCode[]): string => `Code in ${held.length === 1 ? "one checkout" : `${held.length} checkouts`} stays here`;

/** A line of kalfa's as a sentence of its own, with the home folder as ~. A path, an address or a program's name at its start stays as it is. */
export function sentence(line = "", home: string): string {
  const words = line.trim().split(`${home}/`).join("~/").replace(/^(?!kalfa\b|booster\b)[a-z]+(?=[\s,])/, (word) => word[0].toUpperCase() + word.slice(1));
  return words && (/[.!?]$/.test(words) ? words : `${words}.`);
}

/** A file of kalfa's memory without the host and the owner of its repository: "harbor/tasks/night.md". */
export const shortFile = (path: string): string => path.replace(/^projects\/[^/]+\/[^/]+\//, "");

/** What names a block, which comes to the Operator once. */
export const blockKey = ({ kind, since }: Pick<SyncBlock, "kind" | "since">): string => `${kind} ${since}`;
