import { clockOf } from "./activity";
import type { KalfaBuild, KalfaBuildNews, KalfaBuilds, KalfaBuildsView } from "./core";
import type { KalfaUpdate } from "./sync";

export interface KalfaNewsWords {
  title: string;
  why: string[];
  fault?: string;
  passes: boolean;
}

export interface KalfaRow {
  key: "kalfa" | "kalfa-before";
  name: string;
  says: string;
  fault?: string;
  button?: { does: "look" | "back"; text: string; waits?: true };
}

export type BackClick = { is: "runs" } | { is: "refused"; why: string } | null;

type Named = Pick<KalfaBuild, "commit" | "version">;

const called = ({ commit, version }: Named) => commit?.slice(0, 7) ?? version;
const kalfa = (build: Named | undefined) => (build ? `kalfa ${called(build)}` : "kalfa");
const sentence = (text: string) => text && (/[.!?]$/.test(text) ? text : `${text}.`);
const joined = (...parts: (string | undefined)[]) => parts.flatMap((p) => sentence(p?.trim() ?? "") || []).join(" ");

function installedText({ live }: KalfaBuilds): string {
  const all = live?.installed ?? [];
  return joined(...all.map(({ name, changes }) => `It changed the settings of ${name}: ${changes.join(", ")}`));
}

export function kalfaNewsWords({ builds }: KalfaBuildsView, news: KalfaBuildNews): KalfaNewsWords | null {
  if (!builds) return null;
  const { live, fell, block } = builds;
  switch (news.is) {
    case "blocked":
      return block ? { title: "kalfa cannot bring itself up to date", why: [joined(block.reason), joined(block.wayOut)].filter(Boolean), passes: false } : null;
    case "fell": {
      if (!fell) return null;
      const name = fell.commit.slice(0, 7);
      return { title: `kalfa ${name} did not hold`, why: [`${kalfa(live)} runs on. ${name} does not come again by itself.`], fault: fell.reason, passes: false };
    }
    case "installed":
      return live?.installed?.length ? { title: `${kalfa(live)} is here`, why: [installedText(builds)], passes: true } : null;
  }
}

const looks = "It looks at its develop each minute while a window is open.";

function stateText(builds: KalfaBuilds, now: Date): string {
  const { state, reason, block, live, looked } = builds;
  const asOf = looked ? `, as of ${clockOf(looked, now)}` : "";
  switch (state) {
    case "newest":
      return joined(`There is no newer one${asOf}`, looks);
    case "held":
      return joined("The newest one did not hold here, or you went back from it, so it does not come by itself", looks);
    case "trying":
      return joined(`It is a try of ${live?.branch ?? "a branch"}, which ends once develop has that branch`);
    case "blocked":
      return joined("It cannot bring itself up to date", block?.wayOut);
    default:
      return joined(reason, looks);
  }
}

function faultOf({ builds, fault }: KalfaBuildsView, update: KalfaUpdate | null): string | undefined {
  if (update?.is === "refused") return update.why;
  if (fault) return `kalfa gave no answer: ${fault}`;
  if (builds?.state === "blocked") return builds.block?.reason;
  return builds?.state === "held" && builds.fell && builds.fell.step !== "back" ? `${builds.fell.commit.slice(0, 7)}: ${builds.fell.reason}` : undefined;
}

export function kalfaRows(view: KalfaBuildsView, update: KalfaUpdate | null, back: BackClick, now: Date): KalfaRow[] {
  const { builds, runs } = view;
  if (!builds) return [];
  const { live, before, state } = builds;
  const isLooking = runs || update?.is === "runs";
  const goesBack = back?.is === "runs";
  const rows: KalfaRow[] = [
    {
      key: "kalfa",
      name: kalfa(live),
      says: joined(stateText(builds, now), installedText(builds)),
      fault: faultOf(view, update),
      button: { does: "look", text: isLooking ? "Looking…" : "Look now", ...((isLooking || goesBack) && { waits: true }) },
    },
  ];
  if (!before) return rows;
  const isTry = state === "trying";
  const stays = live?.commit ? `After you go back to it, ${live.commit.slice(0, 7)} does not come again by itself` : "";
  rows.push({
    key: "kalfa-before",
    name: "The kalfa before",
    says: joined(`${called(before)} is kept on this machine`, isTry ? "It comes back when you end the try" : stays),
    fault: back?.is === "refused" ? back.why : undefined,
    button: { does: "back", text: goesBack ? "It comes back…" : isTry ? "End the try" : `Go back to ${called(before)}`, ...(goesBack && { waits: true }) },
  });
  return rows;
}
