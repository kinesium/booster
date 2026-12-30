import { askedIn } from "./activity";
import type { Session } from "./core";
import { endedText, isEnded } from "./ended";

/** What a session that waits asks, in the island's words: a sentence, and the command or the file that it is about. With `own` it is the session's own question. */
export function islandQuestion(s: Session, home: string): { text: string; code?: string; own?: true } {
  if (isEnded(s)) return { text: `${endedText(s, false).title}.` };
  const { words, what, code } = askedIn(s, home);
  if (code) return { text: `May it ${words.replace(/^asks to /, "")}${words === "asks to run" ? " this" : ""}?`, code };
  if (what && words === "asks:") return { text: what, own: true };
  return { text: `It ${words}${what ? ` ${what}` : ""}.` };
}
