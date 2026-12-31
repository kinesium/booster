/** The core's HTTP API over loopback TCP, as the window's page reaches it. */

import type { PartSound } from "./walk/Teller";
import type { KeptWalk, Walk, WalkState } from "./walk/walk";

export type Kind = "claude" | "pi" | "castro" | "shell";
/** The kinds that run an agent; a shell is the Operator's own. */
export type AgentKind = Exclude<Kind, "shell">;

export interface Size {
  cols: number;
  rows: number;
}

/** What an agent's program does; a shell has none. What prompts and closes go by. */
export interface AgentStatus {
  state: "starting" | "working" | "waiting" | "idle";
  since: string;
  /** What a waiting agent asks about. */
  detail?: string;
  /** How many background tasks an idle agent left running. */
  background?: number;
}

/**
 * What the Operator is shown of an agent: its status, but that one whose last
 * text asks them something waits, and one whose turn ended with background
 * tasks that still run works.
 */
export interface AgentShown extends AgentStatus {
  /** What its last text asks, or a dialog that ended with its program, until the Operator answers. */
  question?: string;
}

export interface SessionInfo {
  id: string;
  kind: Kind;
  dir: string;
  /** What the Operator named it. */
  name?: string;
  /** What the core calls it by the work that it does now. */
  workName?: string;
  workTitle?: string;
  /** What kalfa calls its work by, as m3e3, for a worker, an orchestrator and a request session. No key: two can have the same one. None from an older kalfa. */
  shortId?: string;
  /** What it is about; none while the core has no words for it. Read it through aboutOf (about.ts). */
  brief?: Brief;
  /** What the program calls itself. */
  title: string;
  size: Size;
  started: string;
  status?: AgentStatus;
  /** Read it through shownOf (model.ts). */
  shown?: AgentShown;
  /** The kalfa Agent it works for, and its role there. */
  kalfaAgent?: string;
  kalfaRole?: AgentRole;
  /** The session that started it, which may have ended; none for one the Operator started. */
  startedBy?: string;
  /** The end of the work that it was started for; none while that goes on. Whether it has a row says isOver (model.ts). */
  over?: Over;
  /** The session that it asks in place of the Operator, and what it asks there; none for one that asks the Operator. */
  owner?: { session: string; question?: string };
  /** What the agent runs on and how much of it is used, once it said so; pi does not. */
  usage?: Usage;
  /** The tool the agent runs now, or asks about. */
  tool?: ToolNow;
  /** Its running subagents and the last ones that ended, the first started first. */
  subagents?: Subagent[];
  /** How many files it wrote. */
  filesWritten?: number;
  /** When it wrote a file last; none before the first. */
  lastWrite?: string;
  /** The prompts that wait for its next turn; none when none does. */
  waiting?: WaitingPrompts;
  /** Why the restart that was asked for has not come yet; none when none is due. */
  restart?: RestartHold;
  /** Its agent's program ended and it keeps its place; why says why it did not start again. None while the program runs. */
  stopped?: { at: string; why?: string; /** Its program ended to give back its memory, and the next prompt starts it again: a conversation, or a session whose work is over. */ asleep?: boolean };
  /** The offer of a new thread for the last words in this one, which open another subject. */
  proposes?: { name: string; at: string };
  tab?: number;
  /** How the first prompt of a conversation starts, until its agent takes it. */
  first?: string;
  /** A shell that closes by itself some time after its last command. */
  temporary?: boolean;
}

/** The end of a session's work: its Task was closed, whatever the answer to the Done when, or its request ended. */
export interface Over {
  at: string;
  /** The id of that work in kalfa, one of the two. */
  task?: string;
  thread?: string;
  /** What came of it, on one line. */
  text?: string;
  /** What the Operator left in the session that keeps it from its end, as an unsent text. */
  holds?: string;
}

/** A question of an agent, by its words and the moment it was asked. */
export interface Asked {
  text: string;
  asked: string;
}

/** What the work of a session is for and where it stands, each a sentence that a small model wrote at a moment, and what goes on in it in at most five words. */
export interface Brief {
  task?: string;
  status?: string;
  /** None once another turn began. */
  now?: string;
  /** The agent's state as it was written: "works", "waits" or "idle". */
  state?: string;
  at: string;
}

/** What a restart of a session waits for. */
export type RestartHold = Exclude<WaitingPrompts["reason"], "pause"> | "queue" | "background" | "wakeup" | "trial" | "program";

/** The harnesses that are installed now, for the kinds that have a session, and what holds the restart of each agent's session; none when nothing does. */
export interface RestartPlan {
  harnesses: SetupTool[];
  sessions: { session: string; kind: AgentKind; holds?: RestartHold }[];
}

export interface WaitingPrompts {
  count: number;
  /** Why the first one waits now: the agent works or asks, the Operator's unsent text or a menu is in the input's place, or the agent is not quiet yet. */
  reason: "turn" | "question" | "draft" | "panel" | "quiet" | "pause";
  /** How the first one starts, on one line. */
  first: string;
}

/** What the live agents wrote in a checkout, by paths in it, without the files that are gone. */
export interface WrittenHere {
  /** The file written last; none when there is none. */
  last?: string;
  /** The sessions that wrote here, the first started first, each with its files, the first written first. */
  sessions: { session: string; files: string[] }[];
}

/** One thing said in a session: by the Operator to the agent ("you"), or by the agent, with the tools it used after it. */
export interface TranscriptTurn {
  who: "you" | "agent";
  /** None for an agent's turn that only used tools. */
  text: string;
  tools?: { name: string; detail?: string }[];
  at?: string;
}

/** A turn of a transcript that holds the searched text. */
export interface OutputHit {
  session: string;
  /** Its place in the transcript, from 0. */
  turn: number;
  who: TranscriptTurn["who"];
  at?: string;
  /** The turn on one line, cut around the first match. */
  text: string;
  /** The matches in text, as [start, end) string offsets. */
  ranges: [number, number][];
}

/** The hits, the last said first; more when there are more than the core gives. */
export interface OutputFound {
  hits: OutputHit[];
  more: boolean;
}

/** A command that runs in a shell. */
export interface ShellCommand {
  /** Its command line, on one line; none when the system does not give it. */
  line?: string;
  state: "foreground" | "background" | "stopped";
}

export interface Usage {
  /** As the agent shows it: "Opus 5.5". */
  model: string;
  effort?: string;
  context: { tokens: number; size?: number; /** Of the size at which the agent compacts, so not tokens of size. */ percent?: number };
}

export interface ToolNow {
  /** As the agent names it: "Bash", "mcp__drive__search". */
  name: string;
  /** What it works on: a command, a file, a question. */
  detail?: string;
  since: string;
}

export interface Subagent {
  id: string;
  type?: string;
  task?: string;
  /** None when only its end was seen. */
  started?: string;
  /** None while it runs. */
  ended?: string;
  /** The long tool that it runs now, such as a command. */
  tool?: ToolNow;
}

/** A part of the account's usage limits: how much is used, and when it starts anew. */
export interface LimitWindow {
  percent: number;
  resetsAt: string;
}

/** The Claude account's usage limits, each once an agent reported it. */
export interface Limits {
  fiveHour?: LimitWindow;
  sevenDay?: LimitWindow;
}

/** A session of the feed, with the worktree it is in. */
export interface Session extends SessionInfo {
  /** None for a folder in no Project. */
  project?: string;
  worktree?: string;
  branch?: string;
}

export interface Worktree {
  dir: string;
  branch?: string;
  bare?: boolean;
  /** Its folder is gone. */
  prunable?: boolean;
  /** Its repository, as kalfa's Agent registry names it. */
  key?: string;
}

/** What tells a Project from the others without its name: letters that no other Project has, and the place of its colour in markColours. */
export interface Mark {
  letters: string;
  colour: number;
  icon?: Icon;
}

export type Tone = "ink" | "light" | "deep";

/** What an agent drew for its Project: shapes in tones of the Project's colour, on a grid of 16 by 16, the ones at the back first. */
export interface Icon {
  shows: string;
  shapes: { tone: Tone; d: string }[];
}

export type IconLook = "letters" | "icon" | "before";

export interface ProjectIcon {
  icon?: Icon;
  before?: Icon;
  letters: boolean;
  commits: number;
  days: number;
  established: boolean;
  state: "none" | "drawing" | "failed";
  seconds?: number;
  error?: string;
}

export interface Project {
  name: string;
  /** The main checkout. */
  dir: string;
  /** None from a core older than the marks, or one that cannot store them. */
  mark?: Mark;
  /** What stands in the place of the mark's letters. */
  icon?: Icon;
  worktrees: Worktree[] | null;
  error?: string;
}

/** The columns of the Board. A hand puts a card in Inbox, Ready or Done; In work and For you follow from the card's work. */
export type Column = "inbox" | "ready" | "work" | "you" | "done";

/** The Operator's own words on a card, as they wrote them. */
export interface CardNote {
  first?: string;
  text: string;
  written: string;
  /** What the window showed when it was written. */
  context?: string;
}

/** A part of a card that the Operator can make theirs, so that no agent changes it. */
export type CardPart = "title" | "goal" | "doneWhen" | "place" | "mark" | "kind";

/** What an agent found: the card says the same as another one, or its work exists. */
export interface CardMark {
  kind: "duplicate" | "built";
  /** The card that stays, for a duplicate. */
  of?: string;
  /** Empty where the other card is of another Project: the words could be of that one. */
  reason: string;
  proof?: string;
}

/** How a card came to Done. */
export interface CardClosed {
  /** The last two were said with kalfa, and not on the Board. */
  how: "sent" | "hand" | "duplicate" | "built" | "accepted" | "dropped" | "kalfa";
  at: string;
  /** Only the day of it is known. */
  day?: boolean;
  /** The session that it was sent to, with its title then. */
  session?: { id: string; title: string };
  /** What came of it; for an accepted card, how its Done when was answered. */
  result?: string;
  verdict?: string;
  /** What was done. */
  done?: string;
}

/** What an agent asks: "asks to run" and the command. With code, what is a command or a path and no sentence. */
export interface CardQuestion {
  words: string;
  what?: string;
  code?: boolean;
  since: string;
}

/** What a closed Task gave. */
export interface CardResult {
  /** Whether its Done when holds, in kalfa's words: "holds", "not met" or "not answered". */
  verdict: string;
  proof?: string;
  done?: string;
  at: string;
  counted?: boolean;
  end?: CardEnd;
  brief?: CardBrief;
  before?: CardEarlier[];
}

export interface CardEarlier {
  id: string;
  closedAt?: string;
  end?: CardEnd;
  brief?: CardBrief;
}

export interface CardReply {
  is: "go-on" | "undo";
  task: string;
  text?: string;
  written?: string;
}

export interface CardEnd {
  is: "done" | "design" | "stopped";
  page?: string;
  for?: string;
}

export interface CardBrief {
  changed: string;
  decisions?: { text: string; alternative?: string }[];
  see?: string;
  proof?: string;
  why?: string;
  undo?: string;
}

/** How far the Plan of a card is, by the Plan page of its repository. */
export interface CardPlan {
  /** The page, from the repository root, and its title. */
  path: string;
  title: string;
  /** The part of the page that has the card's title; none while the page has no such part, and the whole page is counted. */
  part?: string;
  done: number;
  total: number;
}

/** What a card was made of: the Operator put cards together, or a whole topic went to Ready as one Plan. */
export interface CardJoined {
  how: "merge" | "topic";
  /** The work is one Plan. Its steps are the cards of a topic, or what an agent makes of merged ones. */
  plan?: boolean;
  at: string;
  /** The cards as they were, those of a topic the newest note first. */
  cards: Card[];
}

/** Where the Task of an open card stands. */
export interface CardWork {
  name?: string;
  status?: "open" | "closed";
  branch?: string;
  record?: string;
  started?: string;
  /** The folder with the Task's branch, where a new session for it would start. */
  checkout?: string;
  /** The live session that works on it. */
  session?: string;
  question?: CardQuestion;
  result?: CardResult;
  /** Only on a card whose work is one Plan, and once the Plan page was read. */
  plan?: CardPlan;
  /** Why the work is not known as it is now. */
  problem?: string;
  waits?: { for: string; forName?: string; reason: string; since: string; over?: boolean };
  starting?: boolean;
  counted?: boolean;
  lacksOwner?: boolean;
}

/** What became of the yes to a card of Ready, while it has no Task. */
export interface CardStart {
  /** An agent has it, it waits in a session for its turn, it comes after other cards, it waits for another card, no session could get it, it is another machine's to start, it starts by itself at a time, its owner starts, or something else holds it. */
  state: "given" | "queued" | "line" | "waits" | "failed" | "elsewhere" | "timed" | "starting" | "held";
  owner?: boolean;
  /** The session that got it, with its title then, and when; ended when it lives no more. */
  session?: { id: string; title: string };
  at?: string;
  ended?: boolean;
  /** How many cards the agent gets first. */
  before?: number;
  /** The card that it waits for since then, and its name. */
  for?: string;
  forName?: string;
  since?: string;
  /** Why it waits, or why no session could get it. */
  reason?: string;
  /** The name of the other machine that starts it; none where no machine does. */
  machine?: string;
  starts?: string;
  hold?: "pause" | "card" | "limit" | "ends" | "time" | "work";
  until?: string;
}

/** An idea of the Operator's, from the first note to what came of it. */
export interface Card {
  id: string;
  project: string;
  column: Column;
  /** The newest first; none on a card that booster made from a Task, or that was written with kalfa. */
  notes: CardNote[];
  /** None on a raw note. */
  title?: string;
  goal?: string;
  doneWhen?: string;
  /** What somebody wrote under its title with kalfa, and when an idea for later is due. The Board changes neither. */
  body?: string;
  condition?: string;
  /** When it came to be, for a card that kalfa keeps. */
  added?: string;
  /** Only the day of it is known. */
  addedDay?: boolean;
  /** The id of its topic. */
  topic?: string;
  later?: boolean;
  mark?: CardMark;
  yours?: CardPart[];
  approved?: string;
  task?: { project: string; id: string };
  pullRequest?: string;
  closed?: CardClosed;
  /** When it left Done for the archive. */
  archived?: string;
  /** No sort has read it. */
  fresh?: boolean;
  agents?: boolean;
  /** Its file goes to the Operator's other machines, with its Project. */
  shared?: boolean;
  /** It lies in kalfa's Personal layer. */
  personal?: boolean;
  /** booster made it from a Task that no card is tied to; it takes no change. */
  made?: boolean;
  /** The cards that it was made of. */
  joined?: CardJoined;
  work?: CardWork;
  start?: CardStart;
  kind?: string;
  owner?: string;
  mode?: { at?: string; changed?: string };
  reply?: CardReply;
  needs?: CardPart[];
  asks?: string;
  /** What the Operator found missing in the last result. */
  sentBack?: { words: string; at: string; session: { id: string; title: string }; task: { project: string; id: string } };
}

/** Cards of Inbox that belong together. */
export interface Topic {
  id: string;
  name: string;
  about?: string;
  yours?: ("name" | "about")[];
  /** Which cards it may have: those that go to the Operator's other machines, or those that stay here; any while it has none. */
  of?: "shared" | "local";
  /** Its cards go to the other machines, and it waits here until the Operator lets its own words go too. */
  mayGo?: boolean;
}

/** Where the sort of Inbox stands. */
export interface SortState {
  /** When the last one read the cards. */
  last?: string;
  /** When the next one starts by itself. */
  next?: string;
  running: boolean;
  /** The last one, when it failed. */
  failed?: { at: string; why: string };
}

/** Where a card goes: what is left out stays as it is. */
export interface CardPlace {
  column?: "inbox" | "ready";
  /** In Ready, the card that it goes before; "" for the foot. */
  before?: string;
  /** A topic's id; "" for none. */
  topic?: string;
  later?: boolean;
  mine?: boolean;
}

/** The text of cards that a change would bring to the Operator's other machines for the first time. */
export interface Share {
  /** The Project that they go to. */
  project: string;
  /** Each card by its name, with all that its file will say. */
  cards: { name: string; says: { name: string; text: string }[] }[];
  /** What stays on this machine, in words. */
  leftOut: string[] | null;
  /** The yes to this text and to no other one, for the call that makes the change. */
  yes: string;
}

/** What a card says beside the Operator's notes. */
export interface CardWords {
  title?: string;
  goal?: string;
  doneWhen?: string;
}

/** What the Operator changes of a card; what is left out stays. */
export interface CardEdit extends CardWords {
  project?: string;
  text?: string;
}

/** What is open now. */
/** The result of an Agent's work that ended, until a prompt brings it to its session. */
export interface WaitingResult {
  id: string;
  agent: string;
  /** The live session whose next prompt brings it; none while it waits for a thread to start. */
  session?: string;
  /** It lies at each thread of the Agent, and session is the first one. */
  ofAgent?: boolean;
  text: string;
  /** The Operator opened that session since it waits. */
  seen: boolean;
}

export interface NextCard {
  id: string;
  name: string;
  project?: string;
  state: "open" | "ready" | "begun" | "gone";
  start?: CardStart;
}

/** What came of a piece of work that a session gave away: a Task that was closed, or a request that was answered or ended. */
export interface Report {
  id: string;
  /** None for a request of a conversation. */
  agent?: string;
  /** The live session that it lies beside; none while its Agent has no thread, and for a conversation that is closed. */
  session?: string;
  /** It lies beside each thread of the Agent, and session is the first one. */
  ofAgent?: boolean;
  at: string;
  /** None where kalfa does not say how it ended. */
  end?: "done" | "not-done" | "asks";
  /** None for a request. */
  task?: string;
  name: string;
  shortId?: string;
  project?: string;
  /** The Agent that a request went to. */
  to?: string;
  says?: string;
  proof?: string;
  notChecked?: string;
  next?: string;
  nextCards?: NextCard[];
  /** The session's next prompt still brings it to the agent. */
  waits?: boolean;
  /** The live session that did the work, which can still be asked about it. */
  by?: string;
}

export interface PauseState {
  since: string;
  stopped: string[];
}

/** Work that stands still: that of a session, or a request to an Agent on which no session works. */
export interface Stuck {
  key: string;
  session?: string;
  agent?: string;
  says: string;
  since: string;
}

export interface Feed {
  projects: Project[];
  sessions: Session[];
  /** Another number once kalfa said something new for the Agents tree. None from a core older than it. */
  kalfaSaid?: number;
  /** None from a core older than the results. */
  results?: WaitingResult[];
  /** What the Operator has not put away, the oldest first. None from a core older than the reports. */
  reports?: Report[];
  /** The work that stands still while nothing says what it waits for, but for the sessions whose program ended. None from a core older than it. */
  stuck?: Stuck[];
  /** The cards of the Board, in its order; the archive is apart. None from a core older than them, as the topics and the sort. */
  cards?: Card[];
  topics?: Topic[];
  /** What the Operator should know of where the cards lie, with no word of a card. */
  cardProblems?: string[];
  sort?: SortState;
  startsPaused?: string;
  pause?: PauseState;
  /** The repositories of kalfa's Agents that no Project has. None from a core older than them. */
  offers?: Offer[];
  limits?: Limits;
  /** What keeps the desktop notifications away; none while they come. */
  notices?: NoticeFault;
  /** The folder in which each conversation gets a folder of its own. None from a core older than it. */
  conversations?: string;
  /** How many seconds a temporary shell stays with no command that runs. None where the Operator's shell cannot be temporary, and from an older core. */
  temporaryAfter?: number;
  /** Why the core started no session of the last one again, and where their list is; none when it did. */
  notRestored?: string;
  error?: string;
}

export interface SetupTool {
  id: string;
  found: boolean;
  version?: string;
  /** Why a program that is there does not run. */
  fault?: string;
  /** It is in ~/.local/bin, and the PATH does not have that folder; get adds it. */
  offPath?: boolean;
  /** No agent session can start without it. */
  needed: boolean;
  /** How it comes to this system; none for one that is found. */
  get?: { command?: string; url: string };
}

export interface SetupStep {
  id: string;
  done: boolean;
  skipped: boolean;
}

/** How far the first setup is, as the core reads it from the machine. */
export interface SetupState {
  steps: SetupStep[];
  tools: SetupTool[];
  agents?: { project: string; agent?: string }[];
  agentsFault?: string;
  kalfa?: KalfaState;
}

export interface KalfaState {
  stand: "ready" | "old" | "missing";
  update?: { command?: string; url: string };
  modules: KalfaModule[];
  unknown: { name: string; by: "machine" | "project" }[];
  harnesses: Harness[];
  fault?: string;
}

export interface KalfaModule {
  name: string;
  description?: string;
  on: string[];
  default: boolean;
  advice?: { recommended: boolean; why: string };
  setup?: { done: boolean; command: string };
  problem?: string;
}

export interface Harness {
  name: string;
  settings: string;
  installed: boolean;
  changes: string[];
  problem?: string;
}

export interface KalfaRefusal {
  reason: string;
  message: string;
  threads?: string[];
}

/** How this machine stands with the Operator's others, which share kalfa's memory. */
export interface SyncView {
  /** There is a sync to tell of with "on"; "old" is a kalfa from before the syncs that booster starts. */
  stand: "asking" | "off" | "missing" | "old" | "on";
  /** What kalfa said last; only with "on". */
  sync?: MemorySync;
  /** What the Operator has to repair; a later run repairs all else by itself. */
  block?: SyncBlock;
  /** The names of the other machines; with "asking" those from before. */
  machines: string[];
  /** Why the last run gave no answer; sync is then the one before it. */
  fault?: string;
  /** kalfa is updated at the Operator's click, up to the end of the first sync with the new one. */
  updating: boolean;
}

export interface MemorySync {
  state: "in-step" | "waiting" | "offline" | "blocked";
  /** Why it is offline or something waits. */
  reason?: string;
  /** One goes on now. */
  busy: boolean;
  /** When one came to its end last, and when one was tried last; none for never. */
  synced?: string;
  tried?: string;
  /** The other machines whose kalfa is too old for what this one sends. */
  oldKalfaOn: string[];
  codeHeld: HeldCode[];
}

/** A checkout whose unfinished code stays on this machine, whatever the state is. */
export interface HeldCode {
  /** The key of its repository. */
  project: string;
  path: string;
  branch?: string;
  reason: string;
}

/** kind and since name it: both stay the same while the same thing blocks. */
export interface SyncBlock {
  kind: "old-kalfa" | "merge" | "secret" | "file" | "remote" | "name" | "settings" | "other";
  reason: string;
  /** What a person does about it, where the reason does not say it. */
  wayOut?: string;
  since: string;
  files: string[];
  /** A window had it before the Operator already. */
  shown: boolean;
}

export interface KalfaBuild {
  kind: "release" | "dev" | "try";
  version: string;
  commit?: string;
  branch?: string;
  since: string;
  program: string;
}

export interface KalfaBuilds {
  follows: "dev";
  state: "newest" | "held" | "trying" | "waiting" | "offline" | "blocked";
  reason?: string;
  block?: { kind: string; reason: string; wayOut?: string; since: string };
  live?: KalfaBuild & { installed?: { name: string; changes: string[] }[] };
  before?: KalfaBuild;
  newest?: string;
  looked?: string;
  fell?: { commit: string; branch?: string; at: string; step: string; reason: string };
}

export interface KalfaBuildNews {
  is: "blocked" | "fell" | "installed";
  key: string;
}

export interface KalfaBuildsView {
  builds?: KalfaBuilds;
  runs: boolean;
  fault?: string;
  /** Why this booster does not have kalfa look by itself; none where it does. */
  idle?: string;
  news: KalfaBuildNews[];
}

/** The versions of booster: the one that runs, a newer one, and the one before. */
export interface UpdateView {
  /** The number of the one that runs; none for a build that is no release. */
  number?: string;
  commit?: string;
  changed?: boolean;
  /** Whether develop has the commit of a build that was made by hand; none where no look said it. */
  inDevelop?: boolean;
  /** Where a build with no number came from: by hand, from develop, or from the branch that is tried. */
  is?: "local" | "dev" | "try";
  branch?: string;
  /** What is new in it, on the web. */
  page?: string;
  /** It looks for other versions; a build of a checkout does not, and idle says why. */
  looks: boolean;
  idle?: string;
  /** Which versions come to this machine: the releases, or each good commit of develop. */
  follows: "release" | "dev";
  new?: NewVersion;
  /** A newer commit of develop that this machine cannot take yet. */
  waits?: WaitingVersion;
  /** When it looked for another version last; none for never. */
  looked?: string;
  looking: boolean;
  /** Why the last look found nothing out; new is then what was known before. */
  fault?: string;
  /** Another version takes over now. */
  goes?: UpdateWay;
  /** The last try that did not come to its end. */
  refused?: UpdateRefusal;
  /** The version before, which this machine keeps: its number, or the commit of a build that this machine made. Left, when this machine left it for the one that runs. */
  before?: { number?: string; commit?: string; left?: boolean };
  /** The last change of the version, until a window told of it. */
  news?: VersionNews;
}

/** Where a change of the version goes: to the new one, or to the version before. */
export type UpdateWay = "new" | "back";

/** A release with its number, or a commit of develop with what it does. */
export interface NewVersion {
  number?: string;
  commit?: string;
  title?: string;
  page?: string;
  /** This machine took it back, or it did not take over: the window does not tell of it on its own. */
  left: boolean;
  /** It takes over once the Operator's hands rest for long. */
  byItself: boolean;
}

/** A commit of develop whose checks run or failed, that this machine builds now, or that does not build on it. */
export interface WaitingVersion {
  commit: string;
  title?: string;
  page?: string;
  is: "runs" | "red" | "builds" | "unbuilt";
  why?: string;
}

export interface UpdateRefusal {
  way: UpdateWay;
  why: string;
  at: string;
}

export interface VersionNews {
  is: "came" | "back" | "fell";
  /** The release that fell; none for another build. */
  number?: string;
  /** The commit that was left, or that fell. */
  commit?: string;
  /** Why it fell. */
  why?: string;
  at: string;
}

export interface AgentChange {
  written: boolean;
  agent: { name: string; store?: string; systems: string[] | null };
  shared: boolean;
  notes: string[];
  refused?: KalfaRefusal;
}

export interface NewAgentStep {
  id: string;
  says: string;
  notes: string[];
  warning?: string;
  done: boolean;
}

export interface NewAgentGitHub {
  on: boolean;
  can: boolean;
  fixed: boolean;
  owner?: string;
  name: string;
  says?: string;
}

export interface NewAgentPlan {
  dir: string;
  name: string;
  owned: boolean;
  lives: boolean;
  steps: NewAgentStep[];
  github?: NewAgentGitHub;
  refused?: { field: "folder" | "name" | "repository"; reason?: string; says: string };
}

export interface NewAgentPlace {
  dir: string;
  from: string;
  name: string;
  github: "" | "on" | "off";
  repository: string;
}

export interface NewAgentWish extends NewAgentPlace {
  about: string;
  shown: NewAgentStep[];
}

export interface NewAgentRunning {
  step?: string;
  progress?: string;
  stops: boolean;
}

export interface GitHubRepository {
  name: string;
  private: boolean;
  pushed?: string;
  dir?: string;
}

export interface GitHubRepositories {
  repositories: GitHubRepository[];
  fault?: string;
}

export interface NewAgentOutcome {
  plan: NewAgentPlan;
  failed?: string;
  why?: string;
  agent?: AgentChange;
  session?: SessionInfo;
}

export interface ModuleChange {
  module: string;
  changes: boolean;
  written: boolean;
  settings: string;
  notes: string[];
  refused?: KalfaRefusal;
}

/** Why the Operator gets no desktop notifications, and the address of the system's settings that change it. */
export interface NoticeFault {
  why: string;
  settings: string;
}

export interface Step {
  label: string;
}

export interface OverviewTask {
  id: string;
  goal: string;
  status: "open" | "closed";
  branch?: string;
  /** The path of its Plan from the repository's root, as the Plan's path. */
  plan?: string;
  /** The day it was closed, YYYY-MM-DD, and the moment, which kalfa knows only of the newer ones. */
  closed?: string;
  closedAt?: string;
  /** The path of its record, which no other Task has. */
  record: string;
  /** When its record was last written. */
  updated: string;
  next?: string;
  /** The titles of its closed Sections, the first first. */
  sectionTitles?: string[];
  /** The checkout that has the Task's branch. */
  worktree?: string;
  /** The live sessions in that checkout, or the one that a Task with no branch names. */
  sessions?: string[];
  /** Another machine has it now, since then where kalfa knows it, and which session here had it. */
  moved?: { to: string; since?: string; session: { host: string; id: string } };
}

export interface OverviewPlan {
  path: string;
  title: string;
  /** "active" or "proposed": an open Plan. */
  status: string;
  progress: { done: number; total: number };
  next?: Step;
}

export interface OverviewDeferred {
  id: string;
  summary: string;
  created: string;
  condition?: string;
}

interface Reading {
  readAt: string;
  problems: string[];
  errors: string[];
}

export interface OverviewProject extends Reading {
  name: string;
  dir: string;
  tasks: OverviewTask[];
  plans: OverviewPlan[];
  /** The Plans that are done and that a closed Task here worked on; none from a core older than them. */
  finished?: { path: string; title: string }[];
  deferred: OverviewDeferred[];
}

export interface Overview {
  projects: OverviewProject[];
  personal: Reading & { deferred: OverviewDeferred[] };
}

/** A session's role for its Agent: its main session, an orchestrator (which holds work with several parts together), a request session (one per thread) or a worker. */
export type AgentRole = "main" | "orchestrator" | "request" | "worker" | "conversation";

/** kalfa's Agents with their sessions by who started what, then the sessions no Agent owns. It names sessions by id; the feed has what each does. */
export interface AgentsTree extends Reading {
  /** In the registry's order. */
  agents: TreeAgent[];
  folders: TreeNode[];
  /** What the sessions that no Agent owns did. */
  activity: ActivityEvent[];
}

export interface TreeAgent {
  name: string;
  /** The key of its own repository; none for an Agent with no store, and so no main session. */
  store?: string;
  autonomous?: boolean;
  replies?: string[];
  systems: string[];
  /** Its first thread, when one lives. */
  main?: string;
  /** All its threads, the first started first; none from a core older than several of them. */
  mains?: string[];
  /** The sessions that its threads started. */
  workers: TreeNode[];
  /** Its orchestrators, whoever started them; none from a core older than them. */
  orchestrators?: TreeOrchestrator[];
  /** The live request threads it received. */
  threads: TreeThread[];
  /** The sessions the Operator started. */
  yours: TreeNode[];
  /** The Operator put it at the foot of the tree. */
  hidden?: boolean;
  repositories: TreeRepository[];
  /** What its sessions did, the newest first. */
  activity: ActivityEvent[];
  /** Its last past sessions, when the tree was asked for them; none of an Agent that has none. */
  past?: RecentPast;
}

/** A session that ended, as the list of them has it. A core from before the list has none. */
export interface PastSession {
  id: string;
  kind: Kind;
  dir: string;
  /** What names it: its name, its Task's or its thread's, its title, or its folder's. */
  label: string;
  /** The Agent it worked for; none for a session that no Agent owns. */
  agent?: string;
  role?: AgentRole;
  startedBy?: string;
  started: string;
  ended: string;
  project?: string;
  branch?: string;
  task?: { id: string; goal: string; status: "open" | "closed" };
  /** The request thread that a request session worked on. */
  thread?: { id: string; summary: string; from: string; to: string; status: string };
  /** The last that was said of what it is about. */
  brief?: Brief;
  /** How its Task answered its Done when, and the proof or why not, where that is known. */
  verdict?: Verdict;
  result?: string;
}

export type Verdict = "holds" | "not met" | "not answered";

/** What the tree shows of an Agent's past sessions. */
export interface RecentPast {
  /** The last ended first; under is the live session or the thread that one stands under. */
  sessions: (PastSession & { under?: string })[];
  /** How many the Agent has, with all that the tree leaves out. */
  all: number;
}

/** Which past sessions a list has: those with every word of text, of one Agent, noAgent for those of none, or with "" of every one. */
export interface PastQuery {
  text: string;
  agent: string;
  limit: number;
}

/** What stands for no Agent in a PastQuery. */
export const noAgent = "-";

export interface PastList {
  sessions: PastSession[];
  /** How many the query finds, with those over its limit. */
  found: number;
  /** How many the text finds of each Agent; "" for those of none. */
  agents: { agent: string; count: number }[];
}

/** How a past session comes back: at once, or after its checkout was made again from a branch; or why it cannot, and the live session that is in its way. */
export interface WayBack {
  open: boolean;
  why?: string;
  branch?: string;
  session?: string;
}

/** One past session with how its Task was closed. */
export interface PastDetail extends PastSession {
  doneWhen?: string;
  done?: string;
  proof?: string;
  /** Why kalfa did not say how it was closed. */
  fault?: string;
  starter?: ActivityActor;
  /** Its folder is not there any more. */
  dirGone: boolean;
  /** booster knows which transcript is its own. */
  conversation: boolean;
}

/** One thing that an Agent's sessions did. */
export interface ActivityEvent {
  kind: "start" | "section" | "task" | "thread";
  /** When it happened. kalfa may know only its day, or neither. */
  at?: string;
  /** YYYY-MM-DD, in place of at. */
  day?: string;
  /** The session that started, that did the Task's work, or that is on the thread for the Agent. */
  session?: ActivityActor;
  /** The session that started it. */
  by?: ActivityActor;
  /** Where it started: a Project, or a folder's name. */
  place?: string;
  /** The Project that it started in, or that the Task is of. */
  project?: string;
  /** The Task's goal, in short. */
  task?: string;
  /** Whether the Done when of a closed Task holds; none until the core read its close, and from an older core. */
  verdict?: Verdict;
  section?: string;
  thread?: ThreadEvent;
}

/** A session of an event, with what is known of one that ended. */
export interface ActivityActor {
  id: string;
  kind?: Kind;
  /** The Agent it works for. */
  agent?: string;
  role?: AgentRole;
  name?: string;
}

/** One move of a request thread, by an Agent or "operator". */
export interface ThreadEvent {
  id: string;
  summary: string;
  from: string;
  to: string;
  verb: string;
  by: string;
}

/** One session, and the sessions it started. */
export interface TreeNode {
  id: string;
  role?: AgentRole;
  /** The Task that names it, else its checkout's: an open one, and for a worker also the one it closed. */
  task?: TreeTask;
  /** The thread of a request session that works for the asking side. */
  thread?: string;
  started: TreeNode[];
}

/** An orchestrator, with the workers it started and the live request threads it sent, by their ids: each stands under the Agent that received it. */
export interface TreeOrchestrator extends TreeNode {
  sent: string[];
}

/** A Task as kalfa lists it; the Overview adds the checkout and its sessions. */
export type TreeTask = Omit<OverviewTask, "worktree" | "sessions">;

/** A live request thread between two Agents, with the live session on it and the workers that session started. */
export interface TreeThread {
  id: string;
  summary: string;
  from: { agent: string; session?: { host: string; id: string } };
  to: string;
  /** open, taken, question or answered. */
  status: string;
  /** Its place in its chain of requests, 1 for the first. */
  hops: number;
  /** "operator" while it waits for the Operator's release. */
  waits?: string;
  /** The command that releases it, while it waits for that. */
  release?: string;
  /** What happened last: request, take, ask, reply, note, answer or release; by an Agent or "operator". */
  last: { verb: string; by: string; at: string };
  session?: string;
  workers: TreeNode[];
}

/** A repository of an Agent; project and dir are its Project and main checkout, when booster has it. */
export interface TreeRepository {
  key: string;
  project?: string;
  dir?: string;
}

/** One entry of a folder of a checkout. */
export interface Entry {
  name: string;
  dir?: boolean;
  /** git ignores it. */
  ignored?: boolean;
}

/** A file's text and its version on disk. */
export interface FileText {
  text: string;
  version: string;
}

/** What changed in the folders a window watches: these paths, or anything (all). */
export interface FileChanges {
  dir: string;
  paths?: string[];
  all?: boolean;
}

/** How a file changed since the base of a checkout's changes. */
export type ChangeStatus = "modified" | "added" | "removed" | "untracked";

/** A changed file, with the lines it adds and removes; a binary file has no lines. */
export interface ChangedFile {
  /** Its path in the checkout, slash-separated. */
  path: string;
  status: ChangeStatus;
  added: number;
  removed: number;
  binary?: boolean;
}

/**
 * A checkout's changes: in a worktree, since its branch left the main
 * branch; in the main checkout, what is not committed.
 */
export interface Changes {
  dir: string;
  /** The commit the changes start from (the empty tree before the first commit); none when they cannot be read. */
  base?: string;
  /** What they are since: the main checkout's branch, or its commit; none in the main checkout. */
  since?: string;
  /** By path. */
  files: ChangedFile[];
  /** Why they cannot be read. */
  error?: string;
}

/** What find in files looks for. */
export interface FindQuery {
  text: string;
  /** Match the case; else ignore it. */
  case: boolean;
  /** Whole words only. */
  word: boolean;
  /** text is a regular expression; else plain text. */
  regex: boolean;
  /** Globs split by commas, as "*.go, !*_test.go"; "" for every file. */
  mask: string;
}

/** A line that holds the text. */
export interface Hit {
  path: string;
  /** From 1. */
  line: number;
  /** The line, cut around its first match when it is long. */
  text: string;
  /** The matches in text, as [start, end) string offsets. */
  ranges: [number, number][];
  /** The matches in the whole line, the same way. */
  columns: [number, number][];
}

/** The hits by path; more when the search stopped at its limit. */
export interface Found {
  hits: Hit[];
  more: boolean;
}

/** What the Operator used last, each kind newest first. */
export interface RecentList {
  sessions: { id: string; at: string }[];
  files: { project: string; dir: string; path: string; at: string }[];
  folders: { dir: string; at: string }[];
}

/** A changed file of a checkout with a session, and when it last changed on disk. */
export interface TouchedFile extends ChangedFile {
  project: string;
  dir: string;
  branch?: string;
  at: string;
}

/** A folder that New session offers. */
export interface FolderChoice {
  dir: string;
  /** It holds a git repository. */
  repo?: boolean;
  /** The Project it is in. */
  project?: string;
}

/** A folder for a tab of the Desk. */
export interface DeskFolder {
  dir: string;
  /** The kalfa Agent that owns the repository around it: no tab gets the folder then. */
  agent?: string;
}

/** What adding a folder as a Project does, as the core tells it before anything changes. */
export interface ProjectPlan {
  /** The main checkout, or the folder that gets a repository. */
  dir: string;
  /** The Project's name, or the name of the Project the folder is in. */
  name: string;
  /** open: it is in a Project; add: its repository becomes one; init: it gets a repository first; make: the folder and a repository are made first. */
  way?: "open" | "add" | "init" | "make";
  /** Why the folder cannot be a Project; way is then empty. */
  refused?: string;
}

/** The repositories that lie in a folder, as the core tells them before an import. */
export interface ImportPlan {
  dir: string;
  repositories: Importable[];
}

export interface Importable {
  name: string;
  /** The main checkout. */
  dir: string;
  /** The Project that it is already. */
  project?: string;
  /** Why it cannot be a Project. */
  refused?: string;
}

export interface ImportReport {
  added: { name: string; dir: string }[];
  skipped: { dir: string; reason: string }[];
}

/** How git reaches a host. */
export type Reach = "ssh" | "https";

/** A repository of kalfa's Agents that is no Project on this machine. */
export interface Offer {
  /** host/owner/name. */
  key: string;
  /** The Agents that own it. */
  agents: string[];
  /** The Operator put it away. */
  away?: boolean;
  /** Its clone, which runs or failed. */
  clone?: OfferClone;
}

export interface OfferClone {
  address: string;
  dir: string;
  started: string;
  /** git's last words on how far it is. */
  progress?: string;
  /** Why it failed, or that it was stopped; nothing of it is left then. */
  failed?: string;
}

/** What a yes to an offer does, as the core tells it before anything changes. */
export interface OfferPlan {
  key: string;
  /** add: the checkout that is there becomes a Project; clone: git clones the repository first. */
  way: "add" | "clone";
  /** The checkout that is there, or the new folder. */
  dir: string;
  /** The Project's name. */
  name: string;
  /** Where a clone comes from, and how that is reached. */
  address?: string;
  reach?: Reach;
  /** Why it cannot be done with that folder. */
  refused?: string;
}

/** A language of a checkout whose server the core starts. */
export interface LanguageStatus {
  name: string;
  /** The server's program, which names it to the Operator. */
  server: string;
  /** The editor's languages that the server takes. */
  languageIds: string[];
  installed: boolean;
  /** The command that installs the server. */
  install: string;
  /** The server's initializationOptions. */
  initializationOptions?: Record<string, unknown>;
}

/** The code a question of Ask about code is about. */
export interface AskQuote {
  /** The file's path in the checkout. */
  path: string;
  /** The first and the last line, from 1. */
  from: number;
  to: number;
  text: string;
  /** The editor's language id. */
  language: string;
}

/** A tool use of a turn: what Claude Code read or ran. */
export interface AskTool {
  name: string;
  detail: string;
}

/** A question and its answer. */
export interface AskTurn {
  question: string;
  /** The answer's markdown, so far while the turn asks. */
  answer: string;
  tools: AskTool[];
  state: "asking" | "done" | "stopped" | "failed";
  /** Why the turn failed. */
  error?: string;
  /** How long it took, once it ended. */
  seconds: number;
}

/** A checkout's conversation of Ask about code. */
export interface AskThread {
  /** A new thread has a new id. */
  id: string;
  project: string;
  dir: string;
  /** None for a thread that began with a question alone. */
  quote: AskQuote | null;
  turns: AskTurn[];
  /** A run waits for a follow-up; when none does, a follow-up resumes the conversation. */
  running: boolean;
}

/** A change of a checkout's thread: the whole thread (none when the checkout has none), or text an answer grows by. */
export type AskEvent = { type: "thread"; thread?: AskThread } | { type: "text"; turn: number; text: string };

/** The Operator's settings as the core keeps them, and why the file on the disk is not in use when it is not. */
export interface SettingsState {
  settings: Record<string, unknown>;
  /** The settings file's path. */
  file: string;
  fault?: string;
}

/** A theme with every colour resolved: the roles of its two grounds, the terminal's 16 colours and the code's. */
export interface Theme {
  id: string;
  name: string;
  /** A file of the Operator's, not a preset. */
  own: boolean;
  /** How bright the desktop behind the glass is held. */
  ground: "dark" | "light";
  /** The well's, the popups' and the island's. */
  colors: Record<string, string>;
  /** Of what lies on the glass. */
  glass: Record<string, string>;
  /** What of glass changes while an Agent is on the screen, once its hue is turned by the Agent's. */
  agent?: Record<string, string>;
  terminal: Record<string, string>;
  syntax: Record<string, string>;
}

/** Why a file of the themes folder is not a theme. */
export interface ThemeFault {
  file: string;
  fault: string;
}

/** The themes, the presets first, and the faults of the files that are not themes. */
export interface ThemesState {
  themes: Theme[];
  faults?: ThemeFault[];
}

/** An open Task whose session or code is on another machine of the Operator's, as this machine knew it at its last sync. */
export interface WorkElsewhere {
  id: string;
  /** The key of its repository. */
  project: string;
  /** Of the session that goes on with it. */
  role: "worker" | "orchestrator";
  goal: string;
  branch?: string;
  next?: string;
  /** The main checkout here; none where booster has none. */
  folder?: string;
  /** The orchestrator's Task that has it as a part. */
  partOf?: string;
  from: {
    machine: string;
    synced?: string;
    /** When it last said how it stands. */
    said?: string;
    /** Whether a session was in work on it then; none where that is not known. */
    inWork?: boolean;
    session?: SessionOfWork;
  };
  /** None for a Task with no branch. */
  code?: CodeElsewhere;
  /** The session here that had it before and goes on with it; none where a new one starts. */
  session?: SessionOfWork;
  /** Why a click would be refused now, as far as this machine knows without the remote. */
  refused?: WorkRefusal;
}

/** Unfinished code of another machine that no work in the list shows, such as files that the Operator edited by hand with no Task. No click brings it: kalfa's command does. */
export interface OtherCode extends Pick<WorkElsewhere, "folder" | "refused"> {
  /** The key of its repository. */
  project: string;
  /** None for a checkout that is on no branch. */
  branch?: string;
  from: Pick<WorkElsewhere["from"], "machine" | "synced" | "said">;
  code: CodeElsewhere;
  /** What brings it, from any folder; none where it cannot come. */
  command?: string;
}

/** A session that has the work, or had it before. An older kalfa does not say the state of one on another machine. */
export interface SessionOfWork {
  host: string;
  id: string;
  state?: "idle" | "working" | "asking";
}

/** The code that a click brings: it comes, there is none, it did not go out there, or it cannot be read here. */
export interface CodeElsewhere {
  state: "comes" | "none" | "held" | "unknown";
  /** With "none": the other machine has the same code as this one. Without it that is not known, as from an older kalfa. */
  same?: boolean;
  /** Those that origin does not have. */
  commits: number;
  edits: boolean;
  /** How many changed files; none where the other machine did not say. */
  files?: number;
  /** The files that stay there: git does not track them, or kalfa left their content out. */
  untracked: number;
  leftOut: number;
  /** When the other machine looked at the code that comes. */
  made?: string;
  why?: string;
}

/** kalfa's reason, and its words for the Operator, which can have several lines. */
export interface WorkRefusal {
  reason: string;
  message: string;
}

/** What a click did: a new session has the work, the open one of before, or it was here already. */
export interface WorkCame {
  from?: string;
  how: "started" | "went-on" | "here";
  session: { host: string; id: string };
  code?: Pick<CodeElsewhere, "commits" | "edits" | "files" | "untracked" | "leftOut"> & { kept?: string };
  notes: string[];
}

/** The last click on a work, which goes on for as long as it neither came nor was refused. */
export interface WorkClick {
  at: string;
  /** As it was when the Operator clicked. */
  work: WorkElsewhere;
  came?: WorkCame;
  refused?: WorkRefusal;
}

/** The work of the Operator's other machines. */
export interface Elsewhere {
  /** "on" where there is a list; else why there is none. */
  stand: "asking" | "off" | "old" | "missing" | "on";
  /** This machine, as the others call it. */
  machine?: string;
  /** The last written first. */
  works: WorkElsewhere[];
  /** The newest first; none from an older core. */
  code?: OtherCode[];
  clicks: WorkClick[];
  problems: string[];
  /** Why the last read gave no list; the works are then those of the one before it. */
  fault?: string;
}

/** The path of a card; the id of one that booster made has a colon. */
const cardPath = (id: string, what = "") => `/api/cards/${encodeURIComponent(id)}${what && `/${what}`}`;

/** A call the core answered with an error, with its HTTP status. */
export class CoreError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

/** The core did not make a change of cards, since text would go to the Operator's other machines: only their yes to that text makes it. */
export class ShareError extends CoreError {
  constructor(
    message: string,
    readonly share: Share,
  ) {
    super(message, 409);
  }
}

/** The error of an answer that is none of success. */
async function faultOf(res: Response, call: string): Promise<CoreError> {
  const text = (await res.text()).trim();
  if (res.headers.get("Content-Type")?.startsWith("application/json")) {
    const { error, share } = JSON.parse(text) as { error: string; share?: Share };
    return share ? new ShareError(error, share) : new CoreError(error, res.status);
  }
  return new CoreError(text || `${call}: ${res.status}`, res.status);
}

/** Where the core listens and the token it takes; a new core has new ones. */
export interface Address {
  base: string;
  token: string;
}

/** What the page URL that the window opened says. */
export interface PageParams {
  address: Address;
  /** The folder offered for a session in no Project. */
  home: string;
  /** The session to show first; "" for none. */
  session: string;
  /** What the title bar says: "booster", or the name of a trial. */
  name: string;
}

export function readParams(): PageParams {
  const q = new URLSearchParams(location.search);
  const base = q.get("core");
  const token = q.get("token");
  if (!base || !token) {
    throw new Error("the page URL has no core or token parameter; open it from the booster binary");
  }
  return { address: { base, token }, home: q.get("home") ?? "", session: q.get("session") ?? "", name: q.get("name") || "booster" };
}

/**
 * The core's API. Every call and socket takes the address of the moment, so
 * after locate each one that tries again reaches the new core.
 */
export class Core {
  constructor(
    private address: Address,
    private readonly locator: () => Promise<Address>,
  ) {}

  /**
   * Asks the window where the core listens now, after a lost connection. The
   * window starts a core when none answers, and that core starts the sessions
   * again with the same ids.
   */
  async locate(): Promise<void> {
    this.address = await this.locator();
  }

  /** Starts an agent; with a prompt, it works on that at once. */
  create(kind: AgentKind, dir: string, size: Size, prompt = ""): Promise<SessionInfo> {
    return this.call("POST", "/api/sessions", { kind, dir, size, ...(prompt && { prompt }) });
  }

  arrangeTabs(sessions: readonly string[]): Promise<void> {
    return this.call("PUT", "/api/tabs", { sessions });
  }

  /** Starts a conversation, whose first prompt the text is; the core makes its folder. */
  converse(kind: AgentKind, prompt: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", "/api/sessions", { kind, prompt, size, kalfaRole: "conversation" });
  }

  /** Starts a tab of the Desk in a folder that the Operator chose, with its first prompt. */
  openOnDesk(kind: AgentKind, dir: string, prompt: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", "/api/sessions", { kind, dir, prompt, size, desk: true });
  }

  /** The folders of the Desk used before that a tab can have, the last used first. */
  deskFolders(): Promise<DeskFolder[]> {
    return this.call("GET", "/api/desk/folders");
  }

  /** A folder for a tab of the Desk, by its absolute path; it fails with the reason why none can have it. */
  deskFolder(dir: string): Promise<DeskFolder> {
    return this.call("GET", `/api/desk/folder?${new URLSearchParams({ dir })}`);
  }

  /** The main session of a kalfa Agent: the one that lives, else a new one in the main checkout of the Agent's store. */
  openAgent(name: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", `/api/agents/${encodeURIComponent(name)}/main`, { size });
  }

  /** One more thread of a kalfa Agent, with its first prompt. */
  beginThread(name: string, kind: AgentKind, prompt: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", `/api/agents/${encodeURIComponent(name)}/threads`, { kind, prompt, size });
  }

  /** The shell of a checkout, or of a folder in no Project: the one that runs there, else a new one. */
  shellOf(dir: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", "/api/sessions", { kind: "shell", dir, size, perCheckout: true });
  }

  temporaryShell(dir: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", "/api/sessions", { kind: "shell", dir, size, temporary: true });
  }

  rename(id: string, name: string): Promise<void> {
    return this.call("POST", `/api/sessions/${id}/name`, { name });
  }

  /** The commands that run in a shell now, the one in the foreground first; none at its prompt. */
  commands(id: string): Promise<ShellCommand[]> {
    return this.call<{ commands: ShellCommand[] }>("GET", `/api/sessions/${id}/commands`).then((r) => r.commands);
  }

  close(id: string): Promise<void> {
    return this.call("DELETE", `/api/sessions/${id}`);
  }

  /** What a restart of every agent's session finds now; renew has the core read the login shell's PATH again. */
  restartPlan(renew: boolean): Promise<RestartPlan> {
    return this.call("GET", `/api/restart${renew ? "?renew=1" : ""}`);
  }

  /** Starts the program of every agent's session again, or only of those that wait for it already: each once nothing would be lost, or now. */
  restartAgents(now: boolean): Promise<RestartPlan> {
    return this.call("POST", "/api/restart", { now });
  }

  /** Leaves the sessions that wait for their restart as they are. */
  keepAgents(): Promise<void> {
    return this.call("DELETE", "/api/restart");
  }

  /** Has the work of the other machines read again; the events bring what changed. */
  lookElsewhere(): Promise<Elsewhere> {
    return this.call("GET", "/api/elsewhere?refresh=1");
  }

  /** Goes on here with a work of another machine. The events say what becomes of it, which can take two minutes. */
  continueHere(work: Pick<WorkElsewhere, "project" | "id">): Promise<void> {
    return this.call("POST", "/api/elsewhere/continue", { project: work.project, task: work.id });
  }

  /** The Operator has seen a report: it goes. */
  reportSeen(id: string): Promise<void> {
    return this.call("DELETE", `/api/reports/${id}`);
  }

  startNext(report: string, card: string, share?: string): Promise<Card> {
    return this.call("POST", `/api/reports/${encodeURIComponent(report)}/start`, { card, share });
  }

  /** Writes a note: a card of Inbox, with the Operator's title when they gave one. The context is what the window showed, of the Project of. */
  addCard(card: { project: string; title?: string; text: string; context: string; of: string; autonomous?: boolean }): Promise<Card> {
    return this.call("POST", "/api/cards", card);
  }

  /** Changes a card. A ShareError when that would bring text to the Operator's other machines; share is then their yes to it. */
  editCard(id: string, edit: CardEdit, share?: string): Promise<Card> {
    return this.call("PUT", cardPath(id), { ...edit, share });
  }

  /** Puts a card in its place; a ShareError as editCard. */
  placeCard(id: string, place: CardPlace, share?: string): Promise<Card> {
    return this.call("POST", cardPath(id, "place"), { ...place, share });
  }

  /** Makes one card of several of one Project, in Inbox at the place of the first; with plan its work is one Plan. A ShareError as editCard. */
  mergeCards(cards: readonly string[], plan: boolean, share?: string): Promise<Card> {
    return this.call("POST", "/api/cards/merge", { cards, plan, share });
  }

  /** Takes a card apart into the ones that it was made of, each as it was; a ShareError as editCard. */
  splitCard(id: string, share?: string): Promise<Card[]> {
    return this.call("POST", cardPath(id, "split"), { share });
  }

  /** Says yes to a whole topic: its cards become one card of Ready, one Plan, in front of the card before or with "" at the foot. A ShareError as editCard. */
  topicToReady(id: string, before: string, share?: string): Promise<Card> {
    return this.call("POST", `/api/topics/${encodeURIComponent(id)}/ready`, { before, share });
  }

  /** Gives a card words that are an agent's, as an Undo brings them back: an agent may change them again. */
  shapeCard(id: string, words: CardWords): Promise<Card> {
    return this.call("POST", cardPath(id, "shape"), words);
  }

  /** Closes a card: by hand, as what an agent marked it, with the result that shows, or an agent's as not to be done. */
  closeCard(id: string, how: "hand" | "accepted" | "dropped" | CardMark["kind"]): Promise<Card> {
    return this.call("POST", cardPath(id, "close"), { how });
  }

  /** Puts a closed card back in Inbox, also one from the archive. With mark, as an Undo does it, what an agent found waits again; without it the mark was wrong. A ShareError as editCard. */
  putCardBack(id: string, mark = false, share?: string): Promise<Card> {
    return this.call("POST", cardPath(id, "back"), { mark, share });
  }

  /** Takes away what an agent marked a card as; no agent marks it again. */
  refuseMark(id: string): Promise<Card> {
    return this.call("DELETE", cardPath(id, "mark"));
  }

  /** Has a card of Ready given to its Project's agent once more. */
  giveCard(id: string): Promise<Card> {
    return this.call("POST", cardPath(id, "give"));
  }

  startNow(id: string): Promise<Card> {
    return this.call("POST", cardPath(id, "now"));
  }

  pauseAll(paused: boolean): Promise<void> {
    return this.call("POST", "/api/pause", { paused });
  }

  cutOff(session: string): Promise<void> {
    return this.call("POST", "/api/pause/cut", { session });
  }

  pauseStarts(paused: boolean): Promise<void> {
    return this.call("POST", "/api/cards/pause", { paused });
  }

  /** Sends a result back: the agent gets the words as its next prompt. The size is of the terminal of a session that starts for it. */
  sendCardBack(id: string, words: string, size: Size): Promise<Card> {
    return this.call("POST", cardPath(id, "sendback"), { words, size });
  }

  answerCard(id: string, is: CardReply["is"], text: string): Promise<Card> {
    return this.call("POST", cardPath(id, "reply"), { is, text });
  }

  makeAutonomous(id: string): Promise<Card> {
    return this.call("POST", cardPath(id, "autonomous"));
  }

  answerAsk(id: string, text: string): Promise<Card> {
    return this.call("POST", cardPath(id, "asked"), { text });
  }

  guideCard(id: string): Promise<Card> {
    return this.call("POST", cardPath(id, "guided"));
  }

  leaveCard(id: string): Promise<Card> {
    return this.call("POST", cardPath(id, "leave"));
  }

  /** Deletes a card for good. */
  deleteCard(id: string): Promise<void> {
    return this.call("DELETE", cardPath(id));
  }

  /** The cards that have left Done, the last closed first. */
  archivedCards(): Promise<Card[]> {
    return this.call("GET", "/api/cards/archive");
  }

  /** Has an agent sort Inbox now; the feed says how it goes. */
  sortCards(): Promise<void> {
    return this.call("POST", "/api/cards/sort");
  }

  /** Types cards into an agent session as one prompt, in this order; the core closes them once it arrived, all or none. */
  sendCards(cards: readonly string[], session: string): Promise<Card[]> {
    return this.call("POST", "/api/cards/send", { cards, session });
  }

  /** Starts an agent session with cards as its one first prompt. */
  startCards(cards: readonly string[], kind: Kind, dir: string, size: Size): Promise<{ cards: Card[]; session: SessionInfo }> {
    return this.call("POST", "/api/cards/start", { cards, kind, dir, size });
  }

  /** Makes a topic that can have the card. */
  addTopic(name: string, card: string): Promise<Topic> {
    return this.call("POST", "/api/topics", { name, card });
  }

  renameTopic(id: string, name: string): Promise<Topic> {
    return this.call("PUT", `/api/topics/${encodeURIComponent(id)}`, { name });
  }

  /** Lets the words of a topic go to the Operator's other machines, as they were shown. */
  letTopicGo(t: Topic): Promise<Topic> {
    return this.call("POST", `/api/topics/${encodeURIComponent(t.id)}/go`, { name: t.name, about: t.about ?? "" });
  }

  /** Deletes a topic; its cards stay, on their own. */
  deleteTopic(id: string): Promise<void> {
    return this.call("DELETE", `/api/topics/${encodeURIComponent(id)}`);
  }

  /** Puts a Project at a place in the rail, 0 the first. */
  moveProject(name: string, to: number): Promise<void> {
    return this.call("POST", `/api/projects/${encodeURIComponent(name)}/move`, { to });
  }

  /** Puts an Agent before another one in the tree, or with "" after all. */
  moveAgent(name: string, before: string): Promise<void> {
    return this.call("POST", `/api/agents/${encodeURIComponent(name)}/move`, { before });
  }

  hideAgent(name: string, hidden: boolean): Promise<void> {
    return this.call("POST", `/api/agents/${encodeURIComponent(name)}/hidden`, { hidden });
  }

  /** Writes one key of the settings; a CoreError with status 400 for a value the schema refuses, 409 while the file has a fault. */
  putSetting(key: string, value: unknown): Promise<void> {
    return this.call("PUT", `/api/settings/${encodeURIComponent(key)}`, value);
  }

  /** Removes one key of the settings, so that its defaults hold again. */
  removeSetting(key: string): Promise<void> {
    return this.call("DELETE", `/api/settings/${encodeURIComponent(key)}`);
  }

  /** Writes a new theme of the Operator's that changes nothing yet of from; its id and its file's path. */
  makeTheme(from: string, name: string): Promise<{ id: string; path: string }> {
    return this.call("POST", "/api/themes", { from, name });
  }

  /** A file of the Settings place: "settings.json" or "themes/<id>.json"; a CoreError with status 404 when there is none yet. */
  readConfigFile(path: string): Promise<FileText> {
    return this.call("GET", `/api/config/file?${new URLSearchParams({ path })}`);
  }

  /** Saves a file of the Settings place over the version base ("" for a file that is not there); 409 when the file is not that version any more. */
  saveConfigFile(path: string, text: string, base: string): Promise<FileText> {
    return this.call("PUT", `/api/config/file?${new URLSearchParams({ path })}`, { text, base });
  }

  /** A folder's entries, "" for the top of the checkout. */
  listFiles(project: string, dir: string, folder: string): Promise<Entry[]> {
    return this.call("GET", this.filePath("files", project, dir, folder));
  }

  readFile(project: string, dir: string, path: string): Promise<FileText> {
    return this.call("GET", this.filePath("file", project, dir, path));
  }

  /** Saves over the version base; a CoreError with status 409 when the file on disk is not that version any more. */
  saveFile(project: string, dir: string, path: string, text: string, base: string): Promise<FileText> {
    return this.call("PUT", this.filePath("file", project, dir, path), { text, base });
  }

  /** A file's text at a base of the checkout's changes: "" for a file that is not in it. */
  baseText(project: string, dir: string, path: string, base: string): Promise<{ text: string }> {
    return this.call("GET", `${this.filePath("base", project, dir, path)}&${new URLSearchParams({ base })}`);
  }

  /** The last merged work of a checkout's repository, and where its walk stands. */
  walkState(project: string, dir: string): Promise<WalkState> {
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/walk?${new URLSearchParams({ dir })}`);
  }

  projectIcon(project: string): Promise<ProjectIcon> {
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/icon`);
  }

  drawIcon(project: string, words: string): Promise<unknown> {
    return this.call("POST", `/api/projects/${encodeURIComponent(project)}/icon`, { words });
  }

  showIcon(project: string, look: IconLook): Promise<unknown> {
    return this.call("POST", `/api/projects/${encodeURIComponent(project)}/icon/look`, { look });
  }

  /** Has an agent write the walk of that work; a CoreError with status 409 when newer work was merged, or another walk is being written. */
  makeWalk(project: string, dir: string, commit: string, voice: string): Promise<unknown> {
    return this.call("POST", `/api/projects/${encodeURIComponent(project)}/walk?${new URLSearchParams({ dir })}`, { commit, voice });
  }

  /** The walks that were written through merges of a checkout's repository, the newest merge first. */
  walks(project: string, dir: string): Promise<KeptWalk[]> {
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/walks?${new URLSearchParams({ dir })}`);
  }

  tellWalks(voice: string): Promise<unknown> {
    return this.call("PUT", "/api/walks/voice", { voice });
  }

  stopWalk(commit: string): Promise<unknown> {
    return this.call("POST", `/api/walks/${commit}/stop`);
  }

  walk(commit: string): Promise<Walk> {
    return this.call("GET", `/api/walks/${commit}`);
  }

  /** The sound of a part of a walk; the one after the last part is its last line. The URL is the caller's to revoke. */
  async walkSound(commit: string, part: number, voice: string, signal?: AbortSignal): Promise<PartSound> {
    const path = `/api/walks/${commit}/parts/${part}`;
    const query = new URLSearchParams({ voice });
    const { begins } = await this.call<{ begins: number[] }>("GET", `${path}?${query}`, undefined, signal);
    const sound = await this.send("GET", `${path}/sound?${query}`, undefined, signal);
    return { begins, url: URL.createObjectURL(await sound.blob()) };
  }

  /** The paths of a checkout's files, without what git ignores. */
  paths(project: string, dir: string): Promise<string[]> {
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/paths?${new URLSearchParams({ dir })}`);
  }

  /** The lines of a checkout's files that hold a text; a CoreError with status 400 for a query that does not parse. */
  find(project: string, dir: string, q: FindQuery, signal?: AbortSignal): Promise<Found> {
    const on = (b: boolean) => (b ? "1" : "");
    const params = new URLSearchParams({ dir, text: q.text, case: on(q.case), word: on(q.word), regex: on(q.regex), mask: q.mask });
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/find?${params}`, undefined, signal);
  }

  /** What the live agents wrote in a checkout. */
  written(project: string, dir: string): Promise<WrittenHere> {
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/written?${new URLSearchParams({ dir })}`);
  }

  /** The turns of the sessions' transcripts that hold a text; a session with no transcript has none. */
  output(text: string, sessions: readonly string[], signal?: AbortSignal): Promise<OutputFound> {
    return this.call("GET", `/api/output?${new URLSearchParams([["text", text], ...sessions.map((id) => ["session", id])])}`, undefined, signal);
  }

  /** What a session's agent said and was told; a CoreError with status 404 when it has no transcript. */
  transcript(id: string, signal?: AbortSignal): Promise<TranscriptTurn[]> {
    return this.call<{ turns: TranscriptTurn[] }>("GET", `/api/sessions/${id}/transcript`, undefined, signal).then((r) => r.turns);
  }

  recent(): Promise<RecentList> {
    return this.call("GET", "/api/recent");
  }

  /** Puts a file that the code room shows first in Recent. */
  recordFile(project: string, dir: string, path: string): Promise<void> {
    return this.call("POST", "/api/recent/files", { project, dir, path });
  }

  /** The changed files of every checkout with a session, the last changed first. */
  changed(): Promise<TouchedFile[]> {
    return this.call("GET", "/api/changed");
  }

  /** The folders whose path starts with prefix, an absolute path. */
  folders(prefix: string, signal?: AbortSignal): Promise<FolderChoice[]> {
    return this.call("GET", `/api/folders?${new URLSearchParams({ prefix })}`, undefined, signal);
  }

  /** The languages of a checkout whose language servers the core starts, and whether each is installed. */
  languages(project: string, dir: string): Promise<LanguageStatus[]> {
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/languages?${new URLSearchParams({ dir })}`);
  }

  /** The WebSocket of a checkout's language server. */
  lspURL(project: string, dir: string, language: string): string {
    return `${this.socketURL(`/api/projects/${encodeURIComponent(project)}/lsp`)}&${new URLSearchParams({ dir, language })}`;
  }

  /** Asks about the code of a checkout: a quote starts a new thread; without one the question follows up. A CoreError with status 409 while the last question is answered. */
  ask(project: string, dir: string, quote: AskQuote | null, question: string): Promise<void> {
    return this.call("POST", `/api/projects/${encodeURIComponent(project)}/ask?${new URLSearchParams({ dir })}`, { quote, question });
  }

  /** Stops the answer to a checkout's last question; the turn keeps what it has. */
  stopAsk(project: string, dir: string): Promise<void> {
    return this.call("POST", `/api/projects/${encodeURIComponent(project)}/ask/stop?${new URLSearchParams({ dir })}`);
  }

  /** The WebSocket of a checkout's thread of Ask about code. */
  askURL(project: string, dir: string): string {
    return `${this.socketURL(`/api/projects/${encodeURIComponent(project)}/ask`)}&${new URLSearchParams({ dir })}`;
  }

  /** Gives a session's agent what the Operator typed under its question, as it is, and only while it asks just that. */
  answer(id: string, question: Asked, text: string): Promise<{ queued: boolean }> {
    return this.call("POST", `/api/sessions/${encodeURIComponent(id)}/answer`, { text, question });
  }

  /** Gives a session the Operator's next words, which wake it where it sleeps. */
  words(id: string, text: string): Promise<{ queued: boolean }> {
    return this.call("POST", `/api/sessions/${encodeURIComponent(id)}/words`, { text });
  }

  /** Begins the thread that is offered in a session, with the words that it was offered for. */
  takeProposal(id: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", `/api/sessions/${encodeURIComponent(id)}/proposal`, { size });
  }

  /** The words stay where they are, and the offer goes. */
  leaveProposal(id: string): Promise<void> {
    return this.call("DELETE", `/api/sessions/${encodeURIComponent(id)}/proposal`);
  }

  /** Says that what a session's agent asks in its last text needs no answer. */
  dropQuestion(id: string): Promise<void> {
    return this.call("DELETE", `/api/sessions/${id}/question`);
  }

  /** Puts away what is stuck until it moves again. */
  leaveStuck(key: string): Promise<void> {
    return this.call("POST", "/api/stuck/leave", { key });
  }

  /** Says that the Operator looks at what a session is about; whether new words come, since those there are old. */
  async look(id: string): Promise<boolean> {
    return (await this.call<{ come: boolean }>("POST", `/api/sessions/${id}/brief`)).come;
  }

  /** Says whose rows the Operator sees: those whose agent works get new words when theirs are five minutes old. */
  seesRows(sessions: string[]): Promise<void> {
    return this.call("POST", "/api/briefs/rows", { sessions });
  }

  /** Types the first prompt that waits in a session now; the Operator's unsent text stays in the input. */
  deliverNow(id: string): Promise<void> {
    return this.call("POST", `/api/sessions/${id}/deliver`);
  }

  /** Types text into a session's program as a paste; with submit, an Enter follows. */
  prompt(id: string, text: string, submit: boolean): Promise<void> {
    return this.call("POST", `/api/sessions/${id}/prompt`, { text, submit });
  }

  /** A file outside the checkouts, by its absolute path, for a read-only tab. */
  outsideFile(path: string): Promise<FileText> {
    return this.call("GET", `/api/file?${new URLSearchParams({ path })}`);
  }

  /** Adds the repository around a folder as a Project. */
  addProject(dir: string): Promise<{ name: string; dir: string }> {
    return this.call("POST", "/api/projects", { dir });
  }

  /** Adds a folder as a Project as addProject does; in no repository, the core first makes the folder and a repository in it. */
  createProject(dir: string): Promise<{ name: string; dir: string }> {
    return this.call("POST", "/api/projects", { dir, init: true });
  }

  /** What adding a folder, an absolute path, as a Project would do. */
  projectPlan(dir: string, signal?: AbortSignal): Promise<ProjectPlan> {
    return this.call("GET", `/api/folders/project?${new URLSearchParams({ dir })}`, undefined, signal);
  }

  importPlan(dir: string, signal?: AbortSignal): Promise<ImportPlan> {
    return this.call("GET", `/api/folders/repositories?${new URLSearchParams({ dir })}`, undefined, signal);
  }

  importProjects(dir: string, picked: readonly string[]): Promise<ImportReport> {
    return this.call("POST", "/api/projects/import", { dir, picked });
  }

  /** What a yes to an offer does with a folder; with none, and with no way to reach the host, the core proposes them. */
  offerPlan(key: string, dir: string, reach?: Reach, signal?: AbortSignal): Promise<OfferPlan> {
    return this.call("GET", `/api/offers/plan?${new URLSearchParams({ key, dir, reach: reach ?? "" })}`, undefined, signal);
  }

  /** Adds the checkout, or starts the clone, that the plan told; the feed says how a clone goes. */
  takeOffer(yes: Pick<OfferPlan, "key" | "way" | "dir" | "reach">): Promise<unknown> {
    return this.call("POST", "/api/offers/take", yes);
  }

  stopClone(key: string): Promise<void> {
    return this.call("POST", "/api/offers/stop", { key });
  }

  /** Puts an offer away on this machine, or takes it back. */
  putOfferAway(key: string, away: boolean): Promise<void> {
    return this.call("POST", "/api/offers/away", { key, away });
  }

  /** Whether the window begins with the setup. */
  setupOpens(): Promise<boolean> {
    return this.call<{ opens: boolean }>("GET", "/api/setup/first").then((r) => r.opens);
  }

  /** The state of now; with renew the core asks the login shell for its PATH again when a tool is missing. */
  setup(renew: boolean): Promise<SetupState> {
    return this.call("GET", `/api/setup${renew ? "?renew=1" : ""}`);
  }

  skipSetupStep(step: string, skipped: boolean): Promise<void> {
    return this.call("POST", "/api/setup/skip", { step, skipped });
  }

  kalfa(): Promise<KalfaState> {
    return this.call("GET", "/api/kalfa");
  }

  agentPlan(project: string, name: string, signal?: AbortSignal): Promise<AgentChange> {
    return this.call("GET", `/api/projects/${encodeURIComponent(project)}/agent?${new URLSearchParams({ name })}`, undefined, signal);
  }

  makeAgent(project: string, name = ""): Promise<AgentChange> {
    return this.call("POST", `/api/projects/${encodeURIComponent(project)}/agent`, { name });
  }

  newAgentPlan(place: NewAgentPlace, signal?: AbortSignal): Promise<NewAgentPlan> {
    return this.call("GET", `/api/folders/agent?${new URLSearchParams({ ...place })}`, undefined, signal);
  }

  newAgentRunning(signal?: AbortSignal): Promise<NewAgentRunning> {
    return this.call("GET", "/api/agents/making", undefined, signal);
  }

  stopNewAgent(): Promise<void> {
    return this.call("DELETE", "/api/agents/making");
  }

  gitHubRepositories(signal?: AbortSignal): Promise<GitHubRepositories> {
    return this.call("GET", "/api/github/repositories", undefined, signal);
  }

  newAgent(wish: NewAgentWish, size: Size): Promise<NewAgentOutcome> {
    return this.call("POST", "/api/agents", { ...wish, size });
  }

  removalPlan(agent: string, signal?: AbortSignal): Promise<AgentChange> {
    return this.call("GET", `/api/agents/${encodeURIComponent(agent)}/removal`, undefined, signal);
  }

  letAutonomous(agent: string, open: boolean): Promise<AgentChange> {
    return this.call("POST", `/api/agents/${encodeURIComponent(agent)}/autonomous`, { open });
  }

  removeAgent(agent: string): Promise<AgentChange> {
    return this.call("DELETE", `/api/agents/${encodeURIComponent(agent)}`);
  }

  switchPlan(module: string, on: boolean): Promise<ModuleChange> {
    return this.call("GET", `/api/kalfa/modules/${encodeURIComponent(module)}/switch?on=${on ? 1 : 0}`);
  }

  switchModule(module: string, on: boolean): Promise<ModuleChange> {
    return this.call("POST", `/api/kalfa/modules/${encodeURIComponent(module)}/switch`, { on });
  }

  installKalfa(shown: readonly Harness[]): Promise<KalfaState> {
    return this.call("POST", "/api/kalfa/install", { shown: shown.map(({ name, changes }) => ({ name, changes })) });
  }

  /** Says that a window has what blocks the sync before the Operator, who then gets no notification of it. */
  syncShown({ kind, since }: SyncBlock): Promise<void> {
    return this.call("POST", "/api/sync/shown", { kind, since });
  }

  /** Says that the Operator opened what there is to say of the sync, so the core asks the remote again. */
  syncOpened(): Promise<void> {
    return this.call("POST", "/api/sync/opened");
  }

  /** The agent that joins the two texts which block the sync: the one that does it already, else a new one. */
  joinTexts(size: Size): Promise<SessionInfo> {
    return this.call("POST", "/api/sync/join", { size });
  }

  /** Gets the newest kalfa and builds it, in some seconds to minutes, and a sync starts after it; a CoreError says why that is refused. */
  updateKalfa(): Promise<KalfaState> {
    return this.call("POST", "/api/kalfa/update");
  }

  kalfaBack(): Promise<void> {
    return this.call("POST", "/api/kalfa/builds/back");
  }

  kalfaBuildShown({ is, key }: KalfaBuildNews): Promise<void> {
    return this.call("POST", "/api/kalfa/builds/shown", { is, key });
  }

  /** Lets the new version, or the version before, take over now. The answer comes at once, and the events say the rest. */
  changeVersion(way: UpdateWay): Promise<void> {
    return this.call("POST", way === "new" ? "/api/update" : "/api/update/back");
  }

  /** Looks for a new version of booster now. */
  lookForUpdate(): Promise<void> {
    return this.call("POST", "/api/update/look");
  }

  /** Says that a window told of the last change of the version. */
  updateShown({ at }: VersionNews): Promise<void> {
    return this.call("POST", "/api/update/shown", { at });
  }

  endSetup(how: "finished" | "away"): Promise<void> {
    return this.call("POST", "/api/setup/end", { how });
  }

  private filePath(route: string, project: string, dir: string, path: string): string {
    return `/api/projects/${encodeURIComponent(project)}/${route}?${new URLSearchParams({ dir, path })}`;
  }

  overview(refresh: boolean): Promise<Overview> {
    return this.call("GET", `/api/overview${refresh ? "?refresh=1" : ""}`);
  }

  /** The Agents tree, from the core's reads of kalfa; refresh reads kalfa again, and past asks for the last past sessions too. */
  agents(refresh: boolean, past: boolean): Promise<AgentsTree> {
    return this.call("GET", `/api/agents?${new URLSearchParams({ ...(refresh && { refresh: "1" }), ...(past && { past: "1" }) })}`);
  }

  /** The Agents tree as the core has it from its last read of kalfa, whatever its age, and so at once; null before the first one. */
  knownAgents(past: boolean): Promise<AgentsTree | null> {
    return this.call("GET", `/api/agents?${new URLSearchParams({ known: "1", ...(past && { past: "1" }) })}`);
  }

  pastSessions(q: PastQuery, signal?: AbortSignal): Promise<PastList> {
    return this.call("GET", `/api/past?${new URLSearchParams({ text: q.text, agent: q.agent, limit: String(q.limit) })}`, undefined, signal);
  }

  wayBack(id: string, signal?: AbortSignal): Promise<WayBack> {
    return this.call("GET", `/api/past/${id}/back`, undefined, signal);
  }

  bringBack(id: string, size: Size): Promise<SessionInfo> {
    return this.call("POST", `/api/sessions/${id}/back`, { size });
  }

  pastSession(id: string, signal?: AbortSignal): Promise<PastDetail> {
    return this.call("GET", `/api/past/${id}`, undefined, signal);
  }

  attachURL(id: string): string {
    return this.socketURL(`/api/sessions/${id}/attach`);
  }

  eventsURL(): string {
    return this.socketURL("/api/events");
  }

  /** A page cannot set headers on a WebSocket, so the token is in the query. */
  private socketURL(path: string): string {
    const url = new URL(path, this.address.base);
    url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
    url.searchParams.set("token", this.address.token);
    return url.toString();
  }

  private async call<T>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
    return (await (await this.send(method, path, body, signal)).json()) as T;
  }

  private async send(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<Response> {
    const { base, token } = this.address;
    const res = await fetch(new URL(path, base), {
      method,
      signal,
      headers: {
        Authorization: `Bearer ${token}`,
        ...(body === undefined ? {} : { "Content-Type": "application/json" }),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (!res.ok) {
      throw await faultOf(res, `${method} ${path}`);
    }
    return res;
  }
}
