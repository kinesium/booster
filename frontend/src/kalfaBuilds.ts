import { clockOf } from "./activity";
import type { KalfaBuild, KalfaBuildNews, KalfaBuilds, KalfaBuildsView } from "./core";
import { sentence, type KalfaUpdate } from "./sync";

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
const joined = (home: string, ...parts: (string | undefined)[]) => parts.flatMap((p) => sentence(p, home) || []).join(" ");

function installedText({ live }: KalfaBuilds, home: string): string {
  const all = live?.installed ?? [];
  return joined(home, ...all.map(({ name, changes }) => `It changed the settings of ${name}: ${changes.join(", ")}`));
}

export function kalfaNewsWords({ builds }: KalfaBuildsView, news: KalfaBuildNews, home: string): KalfaNewsWords | null {
  if (!builds) return null;
  const { live, fell, block } = builds;
  switch (news.is) {
    case "blocked":
      return block ? { title: "kalfa cannot bring itself up to date", why: [sentence(block.reason, home), sentence(block.wayOut, home)].filter(Boolean), passes: false } : null;
    case "fell": {
      if (!fell) return null;
      const name = fell.commit.slice(0, 7);
      return { title: `kalfa ${name} did not hold`, why: [`${kalfa(live)} runs on. ${name} does not come again by itself.`], fault: sentence(fell.reason, home), passes: false };
    }
    case "installed":
      return live?.installed?.length ? { title: `${kalfa(live)} is here`, why: [installedText(builds, home)], passes: true } : null;
  }
}

const itLooks = "It looks at its develop each minute while a window is open, and every ten minutes with none.";

function stateText(builds: KalfaBuilds, idle: string | undefined, now: Date, home: string): string {
  const looks = idle ? `It does not look for a newer one by itself: ${idle}` : itLooks;
  const { state, reason, block, live, looked, fell } = builds;
  const asOf = looked ? `, as of ${clockOf(looked, now)}` : "";
  switch (state) {
    case "newest":
      return joined(home, `There is no newer one${asOf}`, looks);
    case "held":
      return joined(home, fell ? `The commit ${fell.commit.slice(0, 7)} ${fell.step === "back" ? "was taken back" : "did not hold"}, so it does not come again by itself` : reason, looks);
    case "trying":
      return joined(home, `It is a try of ${live?.branch ?? "a branch"}, which ends once develop has that branch`);
    case "blocked":
      return joined(home, "It cannot bring itself up to date", block?.wayOut);
    default:
      return joined(home, reason, looks);
  }
}

function faultOf({ builds, fault }: KalfaBuildsView, update: KalfaUpdate | null, home: string): string | undefined {
  if (update?.is === "refused") return sentence(update.why, home);
  if (fault) return sentence(`kalfa gave no answer: ${fault}`, home);
  if (builds?.state === "blocked") return sentence(builds.block?.reason, home);
  return builds?.state === "held" && builds.fell && builds.fell.step !== "back" ? sentence(builds.fell.reason, home) : undefined;
}

export function kalfaRows(view: KalfaBuildsView, update: KalfaUpdate | null, back: BackClick, now: Date, home: string): KalfaRow[] {
  const { builds, runs } = view;
  if (!builds) return [];
  const { live, before, state } = builds;
  const isLooking = runs || update?.is === "runs";
  const goesBack = back?.is === "runs";
  const rows: KalfaRow[] = [
    {
      key: "kalfa",
      name: kalfa(live),
      says: [stateText(builds, view.idle, now, home), installedText(builds, home)].filter(Boolean).join(" "),
      fault: faultOf(view, update, home),
      button: { does: "look", text: isLooking ? "Looking…" : "Look now", ...((isLooking || goesBack) && { waits: true }) },
    },
  ];
  if (!before) return rows;
  const isTry = state === "trying";
  const stays = live?.commit ? `After you go back to it, ${live.commit.slice(0, 7)} does not come again by itself` : "";
  rows.push({
    key: "kalfa-before",
    name: "The kalfa before",
    says: joined(home, `${called(before)} is kept on this machine`, isTry ? "It comes back when you end the try" : stays),
    fault: back?.is === "refused" ? sentence(back.why, home) : undefined,
    button: { does: "back", text: goesBack ? "It comes back…" : isTry ? "End the try" : `Go back to ${called(before)}`, ...(goesBack && { waits: true }) },
  });
  return rows;
}
