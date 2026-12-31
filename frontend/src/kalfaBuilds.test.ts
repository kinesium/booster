import { describe, expect, test } from "vitest";
import type { KalfaBuilds, KalfaBuildsView } from "./core";
import { kalfaNewsWords, kalfaRows } from "./kalfaBuilds";

const now = new Date("2026-12-31T10:00:00Z");
const home = "/home/pier";
const release = { kind: "release", version: "0.4.0", since: "2026-12-30T09:00:00Z", program: "/k/0.4.0/dist/kalfa" } as const;
const live = { kind: "dev", version: "0.4.0", commit: "abcdef1234567", since: "2026-12-31T09:00:00Z", program: "/k/dev/dist/kalfa" } as const;
const view = (more: Partial<KalfaBuilds> = {}, rest: Partial<KalfaBuildsView> = {}): KalfaBuildsView => ({ builds: { follows: "dev", state: "newest", live, before: release, looked: "2026-12-31T09:59:00Z", ...more }, runs: false, news: [], ...rest });
const rows = (v: KalfaBuildsView, update: Parameters<typeof kalfaRows>[1] = null, back: Parameters<typeof kalfaRows>[2] = null) => kalfaRows(v, update, back, now, home);

describe("what the island tells of kalfa", () => {
  test("a block with its way out", () => {
    const block = { kind: "program", reason: "npm is not there", wayOut: "install Node 24", since: "2026-12-31T09:00:00Z" };
    expect(kalfaNewsWords(view({ state: "blocked", block }), { is: "blocked", key: "k" }, home)).toEqual({ title: "kalfa cannot bring itself up to date", why: ["Npm is not there.", "Install Node 24."], passes: false });
  });

  test("a fall, with the reason and the kalfa that runs on", () => {
    const fell = { commit: "fffffff7654321", at: "2026-12-31T09:30:00Z", step: "memory", reason: "it wrote to /home/pier/.claude" };
    expect(kalfaNewsWords(view({ state: "held", fell }), { is: "fell", key: "k" }, home)).toEqual({ title: "kalfa fffffff did not hold", why: ["kalfa abcdef1 runs on. fffffff does not come again by itself."], fault: "It wrote to ~/.claude.", passes: false });
  });

  test("what was installed, as a word that passes", () => {
    const installed = [{ name: "claude", changes: ["skills: link /home/pier/.claude/skills/recall", "hooks: add Stop"] }];
    expect(kalfaNewsWords(view({ live: { ...live, installed } }), { is: "installed", key: "k" }, home)).toEqual({ title: "kalfa abcdef1 is here", why: ["It changed the settings of claude: skills: link ~/.claude/skills/recall, hooks: add Stop."], passes: true });
  });

  test("nothing where the document no longer has it", () => {
    for (const is of ["blocked", "fell", "installed"] as const) {
      expect(kalfaNewsWords(view(), { is, key: "k" }, home)).toBeNull();
      expect(kalfaNewsWords({ runs: false, news: [] }, { is, key: "k" }, home)).toBeNull();
    }
  });
});

describe("kalfa in Settings", () => {
  test("has no row where it follows its releases", () => expect(rows({ runs: false, news: [] })).toEqual([]));

  test("has the one that runs, with a look, and the way back", () => {
    const [here, before] = rows(view());
    expect(here.name).toBe("kalfa abcdef1");
    expect(here.button).toEqual({ does: "look", text: "Look now" });
    expect(before.says).toBe("0.4.0 is kept on this machine. After you go back to it, abcdef1 does not come again by itself.");
    expect(before.button).toEqual({ does: "back", text: "Go back to 0.4.0" });
  });

  test("has no way back with none before", () => expect(rows(view({ before: undefined })).map((r) => r.key)).toEqual(["kalfa"]));

  test("ends a try", () => {
    const [here, before] = rows(view({ state: "trying", live: { ...live, kind: "try", branch: "feat/tides" } }));
    expect(here.says).toContain("a try of feat/tides");
    expect(before.button!.text).toBe("End the try");
  });

  test("says what went wrong", () => {
    const fell = { commit: "fffffff7654321", at: "2026-12-31T09:30:00Z", step: "build", reason: "tsc failed" };
    expect(rows(view({ state: "held", fell }))[0].fault).toBe("Tsc failed.");
    expect(rows(view({ state: "held", fell }))[0].says).toContain("The commit fffffff did not hold, so it does not come again by itself.");
    const [back] = rows(view({ state: "held", fell: { ...fell, step: "back" } }));
    expect([back.fault, back.says.startsWith("The commit fffffff was taken back, so")]).toEqual([undefined, true]);
    expect(rows(view({}, { fault: "no document" }))[0].fault).toBe("kalfa gave no answer: no document.");
    expect(rows(view(), { is: "refused", why: "GitHub did not answer" })[0].fault).toBe("GitHub did not answer.");
    expect(rows(view(), null, { is: "refused", why: "a build goes on" })[1].fault).toBe("A build goes on.");
  });

  test("takes no second click while one goes on, and the way back stays open while it looks", () => {
    expect(rows(view({}, { runs: true })).map((r) => r.button!.waits)).toEqual([true, undefined]);
    expect(rows(view(), null, { is: "runs" }).map((r) => r.button!.waits)).toEqual([true, true]);
  });
});
