/** The work of the Operator's other machines, and Continue here: what the list says of each, and what became of a click. No DOM, no React. */

import type { CodeElsewhere, OtherCode, Elsewhere, Session, WorkClick, WorkElsewhere, WorkRefusal } from "./core";
import { tabTitle } from "./model";
import { firstStep, listed, plural, taskName } from "./overview";
import { ageOf, ago, repositoryName } from "./tree";

/** Names a work: two Projects can have a Task of one name. */
export const workKey = (w: Pick<WorkElsewhere, "project" | "id">): string => `${w.project} ${w.id}`;

/** What is on the other machines, as one text: it changes when work goes there or comes from there. */
export const worksThere = ({ works }: Pick<Elsewhere, "works">): string => works.map(workKey).sort().join("\n");

export const workName = (w: Pick<WorkElsewhere, "id" | "goal">): string => taskName(w);

/** A row of the list. */
export interface WorkRow {
  key: string;
  work: WorkElsewhere;
  /** The parts of an orchestrator that are on another machine too: they stand below it, and go on with it. */
  parts: WorkElsewhere[];
  /** It stands below its orchestrator. */
  isPart: boolean;
}

/** The parts of an orchestrator that are on another machine still. */
const partsOf = (lead: Pick<WorkElsewhere, "id" | "role">, works: readonly WorkElsewhere[]) => (lead.role === "orchestrator" ? works.filter((w) => w.partOf === lead.id && w.id !== lead.id) : []);

/** The works in the order of the list, each orchestrator with its parts right below it. */
export function workRows(works: readonly WorkElsewhere[]): WorkRow[] {
  const leads = new Set(works.filter((w) => w.role === "orchestrator").map((w) => w.id));
  const isPart = (w: WorkElsewhere) => w.partOf !== undefined && w.partOf !== w.id && leads.has(w.partOf);
  const row = (work: WorkElsewhere, parts: WorkElsewhere[]): WorkRow => ({ key: workKey(work), work, parts, isPart: isPart(work) });
  return works
    .filter((w) => !isPart(w))
    .flatMap((w) => {
      const parts = partsOf(w, works);
      return [row(w, parts), ...parts.map((p) => row(p, []))];
    });
}

/** A row of the list for code that no work in it shows. */
export interface CodeRow {
  key: string;
  code: OtherCode;
}

/** Two checkouts there can be on no branch, so a name that is there already gets a number. */
export function codeRows(list: readonly OtherCode[] = []): CodeRow[] {
  const seen = new Map<string, number>();
  return list.map((code) => {
    const name = `code ${code.from.machine} ${code.project} ${code.branch ?? ""}`;
    const n = (seen.get(name) ?? 0) + 1;
    seen.set(name, n);
    return { key: n === 1 ? name : `${name} ${n}`, code };
  });
}

export const codeName = ({ branch }: Pick<OtherCode, "branch">): string => branch ?? "On no branch";

/** The first row of the list, by its key; none where nothing is on another machine. */
export const firstRow = ({ works, code }: Pick<Elsewhere, "works" | "code">): string | undefined => [...workRows(works), ...codeRows(code)][0]?.key;

/** The machine that all of it is on; "" where it is on several. */
export function machineOf(there: readonly Pick<OtherCode, "from">[]): string {
  const names = new Set(there.map((w) => w.from.machine));
  return names.size === 1 ? [...names][0] : "";
}

/** "3 pieces of work are on macbook", an orchestrator with its parts as one, and a line on the other code; "" for none. */
export function countWords({ works, code = [] }: Pick<Elsewhere, "works" | "code">): string {
  const n = workRows(works).filter((r) => !r.isPart).length;
  const on = (there: readonly Pick<OtherCode, "from">[]) => `on ${machineOf(there) || "your other machines"}`;
  return [n > 0 && `${plural(n, "piece", "pieces")} of work ${n === 1 ? "is" : "are"} ${on(works)}`, code.length > 0 && `${n > 0 ? "Other unfinished" : "Unfinished"} code is in ${plural(code.length, "checkout", "checkouts")} ${on(code)}`].filter(Boolean).join("\n");
}

/** The reasons that lie with this machine and not with the work. */
const ofThisMachine = ["sync-blocked", "old-kalfa"];

/** Why no work at all can come here now: a reason that all of them have, since this machine takes nothing in. It stands once above the list. */
export function whyNone(works: readonly WorkElsewhere[]): WorkRefusal | null {
  const first = works[0]?.refused;
  return first && ofThisMachine.includes(first.reason) && works.every((w) => w.refused?.reason === first.reason) ? first : null;
}

export const clickOn = (state: Elsewhere, key: string): WorkClick | undefined => state.clicks.find((c) => workKey(c.work) === key);

export const goesOn = (c: WorkClick | undefined): boolean => !!c && !c.came && !c.refused;

/** The click that brought the orchestrator of a part here, whose agent brings the part. */
export const leadCame = (work: WorkElsewhere, clicks: readonly WorkClick[]): WorkClick | undefined => clicks.find((c) => c.came && partsOf(c.work, [work]).length > 0);

/** One line beside the dot: what the Operator has to know before the click. */
export interface Fact {
  kind: "no" | "join" | "busy" | "heard" | "code" | "here" | "stays" | "part" | "command";
  text: string;
  /** The text in its lines, where some of them are commands to copy. */
  lines?: ReasonLine[];
  /** The name of a part, before the text. */
  name?: string;
  /** Whether a session was in work on a part there. */
  works?: boolean;
  /** A part whose two branches are to be joined first. */
  toJoin?: boolean;
}

/** What the button does. */
export type Way = "go" | "asks" | "off" | "goes";

export interface Offer {
  name: string;
  /** Under the name: the next step, or what stands in its place. */
  next: string;
  way: Way;
  /** What the button says. */
  yes: string;
  facts: Fact[];
}

const isUnread = (c: CodeElsewhere | undefined) => c?.state === "held" || c?.state === "unknown";

/** "3 commits and 4 changed files"; "" for neither. */
function codeText(list: readonly Pick<CodeElsewhere, "commits" | "edits" | "files">[]): string {
  const commits = list.reduce((n, c) => n + c.commits, 0);
  const edited = list.filter((c) => c.edits);
  const files = edited.reduce((n, c) => n + (c.files ?? 0), 0);
  const known = edited.every((c) => c.files !== undefined);
  return [commits > 0 && plural(commits, "commit", "commits"), edited.length > 0 && (known ? plural(files, "changed file", "changed files") : "changed files")].filter(Boolean).join(" and ");
}

const isOne = (text: string) => text.startsWith("1 ") && !text.includes(" and ");

/** What comes of the code of these works, or why none does; null where none has a branch. */
function codeFact(works: readonly WorkElsewhere[], isRefused: boolean): Fact | null {
  const codes = works.flatMap((w) => w.code ?? []);
  if (codes.length === 0) return null;
  const come = codes.filter((c) => c.state === "comes");
  const text = codeText(come);
  if (text) return { kind: "code", text: `${text} ${isOne(text) ? "comes" : "come"}` };
  const away = codes.find(isUnread);
  if (away) return { kind: "code", text: isRefused || !away.why ? "Its code does not come" : `Its code does not come: ${away.why}` };
  if (come.length > 0) return { kind: "code", text: "Its branch comes, as origin has it" };
  const isSame = codes.every((c) => c.state === "none" && c.same);
  return { kind: "code", text: isSame ? `${works[0].from.machine} has the same code as this machine, so none has to come` : "No unfinished code is known there" };
}

/** What stays on the other machine: "2 files that git does not track stay on macbook"; "" for nothing. */
function staysText(list: readonly Pick<CodeElsewhere, "untracked" | "leftOut">[], machine: string): string {
  const [untracked, leftOut] = [list.reduce((n, c) => n + c.untracked, 0), list.reduce((n, c) => n + c.leftOut, 0)];
  const parts = [untracked > 0 && `${plural(untracked, "file", "files")} that git does not track`, leftOut > 0 && `${untracked > 0 ? leftOut : plural(leftOut, "file", "files")} that kalfa left out`].filter(Boolean);
  return parts.length === 0 ? "" : `${parts.join(" and ")} ${untracked + leftOut === 1 ? "stays" : "stay"} on ${machine}`;
}

/** "macbook was heard of 4 min ago"; "" where that is not known. */
function heardText({ machine, said, synced }: OtherCode["from"], now: Date): string {
  const age = ageOf(said ?? synced ?? "", now);
  return age && `${machine} was heard of ${age === "now" ? "just now" : `${age} ago`}`;
}

/** A session was open on it there and did nothing, so nothing that it did stays behind. */
const wasIdle = ({ inWork, session }: WorkElsewhere["from"]) => !!inWork && session?.state === "idle";

/** A session there may have gone on after the machine was last heard of. An older kalfa does not say what it did, so each one that was open counts. */
export const wasBusy = (from: WorkElsewhere["from"]): boolean => !!from.inWork && !wasIdle(from);

function sessionFact({ from }: WorkElsewhere, now: Date): Fact | null {
  const heard = heardText(from, now);
  const says = (...sentences: string[]) => sentences.filter(Boolean).map((s) => `${s}.`).join(" ");
  if (wasBusy(from)) return { kind: "busy", text: says(heard, "A session was in work on it then", "What it did after that does not come along") };
  const text = says(heard, wasIdle(from) ? "Its session was idle then" : from.inWork === false ? "No session was in work on it then" : "");
  return text ? { kind: "heard", text } : null;
}

function partFact(part: WorkElsewhere, said: boolean, now: Date, home: string): Fact {
  const name = workName(part);
  if (areToJoin(part.refused) && said) return { kind: "part", name, toJoin: true, text: "went on on both machines, so its two branches are to be joined first" };
  if (part.refused && said) return { kind: "part", name, text: reasonOf(part.refused, home) };
  const age = ageOf(part.from.said ?? part.from.synced ?? "", now);
  const then = age === "now" ? " just now" : age && ` ${age} ago`;
  const text = wasBusy(part.from) ? `in work there${then}` : wasIdle(part.from) ? `idle there${then}` : part.from.inWork === false ? "no session then" : "";
  return { kind: "part", name, works: wasBusy(part.from), text };
}

/** Both machines committed on the branch. Only the Operator can join the two, with the command that kalfa gives. */
const areToJoin = (no: WorkRefusal | undefined): boolean => no?.reason === "both-went-on";

/** They are to join, and kalfa does not have git's command for it yet: its message ends with the command that is this click. The click gets what the other machine has and leaves it beside the branch, and is refused with git's command. */
const clickShowsHow = (no: WorkRefusal | undefined): boolean => areToJoin(no) && /(^|\n) *kalfa agents continue [^\n]*$/.test(no!.message.trimEnd());

/** Whether the Operator can go on here with any of it: with a click, or once they answered the session here that had it, or joined its two branches; or with the command that brings other code. */
export const canGoOn = ({ works, code = [] }: Pick<Elsewhere, "works" | "code">): boolean => works.some(({ refused: no }) => !no || no.reason === "asks" || areToJoin(no)) || code.some((c) => c.command && !c.refused);

/** A line of kalfa's words. A command stands as it is, since the Operator copies it. */
export interface ReasonLine {
  text: string;
  isCommand: boolean;
}

/** The words begin small, as after "kalfa:"; a name stays as it is, and the home is ~. A command has a line of its own, after the words that lead to it. */
function linesOf(no: WorkRefusal, home: string): ReasonLine[] {
  const lines = no.message.split("\n").map((l) => l.trim()).filter(Boolean);
  return lines.map((line, i) => {
    if (lines[i - 1]?.endsWith(":") && /^(git|kalfa) /.test(line)) return { text: line, isCommand: true };
    const text = line.split(`${home}/`).join("~/");
    return { text: i === 0 && /^(?!kalfa|booster)[a-z]+ /.test(text) ? text[0].toUpperCase() + text.slice(1) : text, isCommand: false };
  });
}

const sessionByItsId = /\b(?:booster )?session ([0-9a-f]{8})\b/g;

function namedAsInTheTree(id: string, sessions: readonly Session[]): string {
  const session = sessions.find((s) => s.id === id);
  return session ? [`“${tabTitle(session)}”`, session.shortId].filter(Boolean).join(" ") : "a session";
}

export function withSessionNames<T extends { refused?: WorkRefusal }>(of: T, sessions: readonly Session[]): T {
  if (!of.refused) return of;
  const message = of.refused.message.replace(sessionByItsId, (_, id: string) => namedAsInTheTree(id, sessions));
  return { ...of, refused: { ...of.refused, message } };
}

export function listWithSessionNames(state: Elsewhere, sessions: readonly Session[]): Elsewhere {
  const named = <T extends { refused?: WorkRefusal }>(list: readonly T[]) => list.map((of) => withSessionNames(of, sessions));
  return { ...state, works: named(state.works), code: state.code && named(state.code), clicks: named(state.clicks) };
}

/** Why a click is refused, in kalfa's words, as sentences of their own; without the commands. */
export const reasonOf = (no: WorkRefusal, home: string): string => linesOf(no, home).filter((l) => !l.isCommand).map((l) => l.text).join("\n");

function noFact(why: WorkRefusal, home: string): Fact {
  const lines = linesOf(why, home);
  return { kind: "no", text: reasonOf(why, home), ...(lines.some((l) => l.isCommand) && { lines }) };
}

/** Two branches to join, with git's command to copy; or the words that lead to the click which gives it, as the button does what the command there does. */
function joinFact(why: WorkRefusal, home: string): Fact {
  return clickShowsHow(why) ? { kind: "join", text: reasonOf(why, home).replace(/:$/, ".") } : { ...noFact(why, home), kind: "join" };
}

/** What a click brings that goes on now. */
export const comesNow = ({ work }: WorkClick): string => (clickShowsHow(work.refused) ? `What ${work.from.machine} has comes here now` : "It comes here now");

/** Why no work can come over at all, as one line above the list. */
export const shutWords = (none: WorkRefusal, home: string): string => (none.reason === "old-kalfa" ? "kalfa here is too old, so no work can come over" : reasonOf(none, home));

/** How long the reason of a refused click stands beside the work, in ms: later it says little of now. */
const reasonFor = 10 * 60_000;

/**
 * What stands beside the dot for the chosen work. none is why no work can come
 * now, which stands above the list and not here again. A click that was refused
 * leaves its reason here and the button on, since the same click tries again.
 * With two branches to join the button is on only until kalfa has git's command
 * for it. Where the code came before the refusal, the list has none any more.
 * lead is the click that brought the orchestrator of this part.
 */
export function offerOf({ work, parts }: Pick<WorkRow, "work" | "parts">, { click, lead, none, now, home }: { click?: WorkClick; lead?: WorkClick; none: WorkRefusal | null; now: Date; home: string }): Offer {
  const coming = parts.filter((p) => !areToJoin(p.refused));
  const no = click && now.getTime() - Date.parse(click.at) < reasonFor ? click.refused : undefined;
  const join = none ? undefined : [no, work.refused].find(areToJoin); // the click knows it before the list does
  const showsHow = clickShowsHow(join);
  const way: Way = goesOn(click) ? "goes" : none ? "off" : work.refused?.reason === "asks" ? "asks" : join ? (showsHow ? "go" : "off") : work.refused && !no ? "off" : "go";
  const lastClick = showsHow && no !== join ? no : undefined; // why the click that asked how gave no command
  const why = way === "goes" || none ? undefined : join ? lastClick : (work.refused ?? no);
  const came = click?.refused && click.work.code?.state === "comes" && work.code?.state !== "comes" ? codeText([click.work.code]) : "";
  const code: Fact | null = came ? { kind: "here", text: `${came} ${isOne(came) ? "is" : "are"} here already` } : codeFact([work, ...coming], !!why);
  const stays = why || join ? "" : staysText([work, ...coming].flatMap((w) => (w.code?.state === "comes" ? w.code : [])), work.from.machine);
  const session = sessionFact(work, now);
  const isBelow = !!why || !!join; // the reason stands first
  const facts: (Fact | null)[] = [
    why ? noFact(why, home) : null,
    join ? joinFact(join, home) : null,
    ...(isBelow || (parts.length > 0 && !wasBusy(work.from)) ? [] : [session]),
    ...parts.map((p) => partFact(p, !none, now, home)),
    join ? null : code, // the reason has what is on each side
    isBelow ? session : null,
    stays ? { kind: "stays", text: stays } : null,
  ];
  const next = () => {
    if (way === "asks") return "Your session here had this work before";
    if (way === "goes") return `${comesNow(click!)}, also when you close this`;
    if (parts.length > 0 && !join) return `It comes first, and ${partsWords(parts.length, coming.length)}`;
    if (lead) return `The agent of ${workName(lead.work)} is here, and brings this part`;
    return work.next ? `Next: ${firstStep(work.next)}` : "";
  };
  const yes = () => {
    if (way === "asks") return "Go to it";
    if (showsHow) return "Show how to join them";
    if (coming.length === 0) return "Continue here";
    return coming.length === parts.length ? `Continue all ${parts.length + 1} here` : `Continue ${coming.length + 1} of ${parts.length + 1} here`;
  };
  return { name: workName(work), next: next(), way, yes: yes(), facts: facts.filter((f) => f !== null) };
}

/** What stands beside the dot for code that no work in the list shows. The command is there only while it can bring the code. */
export function codeOffer({ project, branch, from, code, command, refused }: OtherCode, { now, home }: { now: Date; home: string }): Pick<Offer, "name" | "next" | "facts"> & { command?: string } {
  const { machine } = from;
  const heard = heardText(from, now);
  const stays = code.state === "comes" ? staysText([code], machine) : "";
  const brings = refused ? undefined : command;
  const facts: (Fact | null)[] = [
    refused ? noFact(refused, home) : null,
    { kind: "code", text: whereCodeIs(code, machine, !!refused, now) },
    heard ? { kind: "heard", text: `${heard}.` } : null,
    stays ? { kind: "stays", text: stays } : null,
    brings ? { kind: "command", text: "This brings it here, in a terminal:", lines: [{ text: "This brings it here, in a terminal:", isCommand: false }, { text: brings, isCommand: true }] } : null,
  ];
  return { name: codeName({ branch }), next: `Unfinished code of ${repositoryName({ key: project })}`, facts: facts.filter((f) => f !== null), command: brings };
}

/** "4 changed files are on macbook and not here, as of 6 d ago"; or why the code does not come, where no reason above says it. */
function whereCodeIs(code: CodeElsewhere, machine: string, isRefused: boolean, now: Date): string {
  const text = codeText([code]);
  const made = ago(code.made ?? "", now);
  if (code.state === "comes") return text ? `${text} ${isOne(text) ? "is" : "are"} on ${machine} and not here${made && `, as of ${made}`}` : `The checkout here is behind ${machine}, and origin has all of it`;
  return `It did not go out from ${machine}${isRefused || !code.why ? "" : `: ${code.why}`}`;
}

/** What the agent of an orchestrator does with its parts, of which some come. */
function partsWords(all: number, come: number): string {
  if (come === all) return `its agent then brings its ${all === 1 ? "part" : `${all} parts`}`;
  if (come > 0) return `its agent then brings ${come} of its ${all} parts`;
  return `its ${all === 1 ? "part" : `${all} parts`} once the two branches of ${all === 1 ? "it" : "each"} are joined`;
}

/** What the island says once a click came to its end. */
export interface EndWords {
  title: string;
  text: string;
}

/** works are those that are still on another machine: an orchestrator comes alone, and its parts after it. */
export function cameWords({ work, came }: WorkClick, works: readonly WorkElsewhere[]): EndWords {
  const machine = came?.from ?? work.from?.machine ?? "";
  const [text, stays] = came?.code ? [codeText([came.code]), staysText([came.code], machine)] : ["", ""];
  const parts = partsOf(work, works).map(workName);
  const comes = parts.length > 0 && `Its agent now brings its ${parts.length === 1 ? "part" : `${parts.length} parts`} from ${machine}: ${listed(parts)}`;
  const says = [text && `${text} came`, stays, came?.how === "went-on" && "Your session of before has it", comes].filter(Boolean).map((s) => `${s}.`);
  return { title: `${workName(work)} ${came?.how === "here" ? "is here already" : "goes on here"}`, text: says.join(" ") };
}

/** The click was to show how two branches are joined, and that is what came of it. */
export const showedHow = ({ work, refused }: WorkClick): boolean => clickShowsHow(work.refused) && areToJoin(refused) && !clickShowsHow(refused);

/** The command that joins two branches is for the list, where it can be copied. */
export function refusedWords(click: WorkClick, home: string): EndWords {
  const { work, refused } = click;
  if (showedHow(click)) return { title: `${workName(work)} can be joined now`, text: "The command for it stands in the list." };
  const text = areToJoin(refused) ? "Both machines went on with its branch. The list shows how the two are joined." : refused ? reasonOf(refused, home) : "";
  return { title: `${workName(work)} did not come here`, text };
}

/** Names a click: the same work can have several, one after the other. */
export const clickKey = (c: WorkClick): string => `${workKey(c.work)} ${c.at}`;

/** The first click that ended and that the window did not tell of yet. */
export const newEnd = (clicks: readonly WorkClick[], told: ReadonlySet<string>): WorkClick | undefined => clicks.find((c) => !goesOn(c) && !told.has(clickKey(c)));
