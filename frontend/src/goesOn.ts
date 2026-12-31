/** What goes on in a row of the Agents tree, in at most five words: the line below its name. No DOM, no React. */

import { askedText } from "./activity";
import { holdsPrompt } from "./arrange";
import type { Brief, Card, Session, ToolNow } from "./core";
import { isEnded } from "./ended";
import { baseName, sessionState, shownOf } from "./model";
import { plural } from "./overview";
import { gaveWork, isHeldIn, toolText, type TreeBranch, type TreeRow, type TreeView } from "./tree";

export interface GoesOn {
  kind: "asks" | "does" | "waits" | "rests";
  says: string;
}

export interface Around {
  view: TreeView | null;
  live: readonly Session[];
  cards: readonly Card[];
  home: string;
  now: Date;
}

const mostWords = 5;
const minute = 60_000;
const oldAfter = 10 * minute;

export const releaseWaits: GoesOn = { kind: "asks", says: "waits for your release" };

export function goesOn({ session: s, moved }: Pick<TreeRow, "session" | "moved">, heads: TreeBranch | undefined, around: Around): GoesOn {
  if (heads && isHeldIn(heads)) return releaseWaits;
  if (isEnded(s)) return { kind: "asks", says: "its program ended" };
  if (holdsPrompt(s)) return { kind: "asks", says: "a prompt waits for you" };
  const state = sessionState(s);
  switch (state) {
    case "waiting":
      return { kind: "asks", says: wordsOf(s.brief, "waits", Date.parse(shownOf(s)?.since ?? "")) || fewWords(askedText(s, around.home)) };
    case "working":
      return { kind: "does", says: wordsOf(s.brief, "works", around.now.getTime() - oldAfter) || doesWith(s, around.home) };
    case "background":
      return { kind: "waits", says: wordsOf(s.brief, "idle") || `${plural(shownOf(s)?.background ?? 1, "task runs", "tasks run")} on` };
    case "idle": {
      const written = wordsOf(s.brief, "idle");
      if (moved) return { kind: "rests", says: fewWords(`its work is on ${moved.to}`) };
      if (s.owner?.question) return { kind: "waits", says: `asks ${around.live.find((o) => o.id === s.owner?.session)?.shortId ?? "its owner"}` };
      const waits = waitsForCard(s, around) || (/^waits for\b/i.test(written) && written) || (heads && waitsForParts(heads, around));
      return waits ? { kind: "waits", says: waits } : { kind: "rests", says: written || "its turn has ended" };
    }
    case "asleep":
      return { kind: "rests", says: "asleep" };
    case "none":
      return { kind: "rests", says: "nothing reported yet" };
    default:
      return { kind: "rests", says: state === "shell" ? "a shell" : "starts" };
  }
}

const wordsOf = (b: Brief | undefined, state: string, since = 0): string => (b?.now && b.state === state && !(Date.parse(b.at) < since) ? b.now : "");

function waitsForCard(s: Session, { cards, live }: Around): string {
  const waits = cards.find((c) => c.work?.session === s.id)?.work?.waits;
  if (!waits || waits.over) return "";
  const by = cards.find((c) => c.id === waits.for)?.work?.session;
  const shortId = by && live.find((l) => l.id === by)?.shortId;
  return shortId ? `waits for ${shortId}` : "waits for another card";
}

function waitsForParts(heads: TreeBranch, { view }: Around): string {
  if (!gaveWork(heads)) return "";
  if (heads.rows.length + heads.sent.length > 1) return `waits for ${heads.rows.length + heads.sent.length} parts`;
  const [part] = heads.rows;
  if (part) return ["waits for its part", part.session.shortId].filter(Boolean).join(" ");
  const to = view?.groups.flatMap((g) => g.branches).find((b) => b.thread?.id === heads.sent[0])?.thread?.to;
  return to ? fewWords(`waits for ${to}`) : "waits for another Agent";
}

const verbs: Record<string, string> = { Bash: "runs", Read: "reads", Edit: "edits", Write: "writes", Grep: "searches for", Glob: "looks for", WebFetch: "reads", WebSearch: "searches the web for" };
const onFiles = ["Read", "Edit", "Write"];

function doesWith(s: Session, home: string): string {
  if (!s.tool) return "works";
  const verb = verbs[s.tool.name];
  if (verb && s.tool.detail) return fewWords(`${verb} ${objectOf(s.tool, s.tool.detail)}`);
  if (s.tool.name === "Agent") return "gives work to a subagent";
  const { words, code } = toolText(s.tool, s.worktree ?? s.dir, home);
  return fewWords(["uses", words, code].filter(Boolean).join(" "));
}

const objectOf = (tool: ToolNow, detail: string): string => (onFiles.includes(tool.name) ? baseName(detail) : tool.name === "Bash" ? commandIn(detail) : detail);

const goesToFolder = /^\s*cd\s+[^;&|\n]+(?:&&|;|\n)\s*/;

const commandIn = (line: string): string => line.replace(goesToFolder, "").split(/\s*(?:&&|\|\|?|;|\n)\s*/)[0] || line;

export function fewWords(text: string): string {
  const words = text.trim().split(/\s+/);
  return words.length <= mostWords ? words.join(" ") : `${words.slice(0, mostWords).join(" ").replace(/[\s,;:.]+$/, "")}…`;
}
