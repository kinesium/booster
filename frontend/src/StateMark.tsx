import { Moon, Pause } from "lucide-react";

const said: Record<string, string> = {
  waiting: "waits for you",
  waits: "waits for the work it gave away",
  working: "works",
  background: "works in the background",
  starting: "starts",
  idle: "idle",
  asleep: "asleep",
  paused: "paused",
  shell: "a shell",
  none: "no agent",
  off: "no session runs",
};

/** A state in words, for what stands beside its mark. */
export const stateText = (state: string) => said[state] ?? state;

/** An agent's state in the shape of the state, the same in the tree, on the rail, the island and the Overview. Bare, it has no tip, for what says the state beside it. */
export function StateMark({ state, bare }: { state: string; bare?: boolean }) {
  const text = stateText(state);
  const sign = state === "asleep" ? <Moon /> : state === "paused" ? <Pause /> : null;
  return bare ? <span className={`state ${state}`} role="img" aria-label={text}>{sign}</span> : <span className={`state ${state}`} title={text}>{sign}</span>;
}
