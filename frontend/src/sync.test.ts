import { describe, expect, test } from "vitest";
import type { MemorySync, SyncBlock, SyncView } from "./core";
import { otherEnd, signOf, signTip, syncLine, syncWords, type KalfaUpdate } from "./sync";

const now = new Date("2026-12-26T14:36:00Z");
const home = "/home/ada";
const sync = (more: Partial<MemorySync> = {}): MemorySync => ({ state: "in-step", busy: false, synced: "2026-12-26T14:35:00Z", tried: "2026-12-26T14:35:00Z", oldKalfaOn: [], codeHeld: [], ...more });
const view = (more: Partial<MemorySync> = {}, rest: Partial<SyncView> = {}): SyncView => ({ stand: "on", sync: sync(more), machines: ["macbook"], updating: false, ...rest });
/** A kalfa from before the syncs. */
const fromBefore = (reason = ""): SyncView => ({ stand: "old", machines: ["macbook"], block: block("old-kalfa", { reason }), updating: false });
/** A core that kalfa has said nothing to yet, with the names from before. */
const asking = (rest: Partial<SyncView> = {}): SyncView => ({ stand: "asking", machines: ["macbook"], updating: false, ...rest });
const block = (kind: SyncBlock["kind"], more: Partial<SyncBlock> = {}): SyncBlock => ({ kind, reason: "", since: "2026-12-26T14:00:00Z", files: [], shown: false, ...more });
const blocked = (kind: SyncBlock["kind"], more: Partial<SyncBlock> = {}, rest: Partial<SyncView> = {}): SyncView => view({ state: "blocked" }, { block: block(kind, more), ...rest });
const held = (...branches: string[]) => branches.map((branch) => ({ project: "github.com/pier/harbor", path: `/p/${branch}`, branch, reason: "a merge is not finished there" }));
const says = (v: SyncView, update: KalfaUpdate | null = null) => syncWords(v, update, now, home);

describe("the sign", () => {
  const sign = (v: SyncView, work = false) => {
    const s = signOf(v, work);
    return s && [s.there, s.thread, s.held, ...(s.work ? ["work"] : [])].join(" ");
  };

  test("is not there without another machine, and where nothing syncs", () => {
    expect(sign(view({}, { machines: [] }))).toBeNull();
    for (const stand of ["off", "missing", "old"] as const) expect(sign({ stand, machines: ["macbook"], updating: false })).toBeNull();
    expect(sign(asking({ machines: [] }))).toBeNull();
    expect(sign(asking({ machines: [], fault: "exit status 1" }))).toBeNull();
  });

  test("stands for a known machine also before kalfa's first answer and without one, and is not in step", () => {
    expect(sign(asking())).toBe("dark dots 0");
    expect(sign(asking({ fault: "kalfa sync state did not answer within 10s" }))).toBe("dark dots 0");
    expect(signTip(asking(), null, now)).toBe("kalfa has not answered yet");
    expect(signTip(asking({ fault: "exit status 1" }), null, now)).toBe("kalfa did not answer");
  });

  test("says how far the other machine is", () => {
    expect(sign(view())).toBe("lit whole 0");
    expect(sign(view({ busy: true }))).toBe("lit light 0");
    expect(sign(view({ state: "offline" }))).toBe("dark dots 0");
    expect(sign(view({ state: "offline", busy: true }))).toBe("dark light 0");
    expect(sign(view({ state: "waiting" }))).toBe("dark dots 0");
    expect(sign(view({}, { fault: "exit status 1" }))).toBe("dark dots 0");
    expect(sign(view({ oldKalfaOn: ["macbook"] }))).toBe("old whole 0");
  });

  test("stays cut while something waits for the Operator, also in a run that tries again", () => {
    expect(sign(blocked("merge"))).toBe("dim cut 0");
    expect(sign(view({ state: "blocked", busy: true }, { block: block("merge") }))).toBe("dim cut 0");
  });

  test("has its light while kalfa is updated", () => {
    expect(sign(blocked("old-kalfa", {}, { updating: true }))).toBe("dim light 0");
    expect(sign({ ...fromBefore(), updating: true })).toBe("dim light 0");
    expect(sign(view({}, { updating: true }))).toBe("lit light 0");
  });

  test("is there for what blocks also when no other machine is known, or kalfa has no command for it", () => {
    expect(sign(blocked("remote", {}, { machines: [] }))).toBe("dim cut 0");
    expect(sign(fromBefore())).toBe("dim cut 0");
  });

  test("counts the code that stays here beside each state", () => {
    expect(sign(view({ codeHeld: held("a", "b") }))).toBe("lit whole 2");
    expect(sign(view({ state: "offline", codeHeld: held("a") }))).toBe("dark dots 1");
  });

  test("says that work of the other machine can go on here beside each state, but not beside what blocks", () => {
    expect(sign(view(), true)).toBe("lit whole 0 work");
    expect(sign(view({ busy: true }), true)).toBe("lit light 0 work");
    expect(sign(view({ state: "offline" }), true)).toBe("dark dots 0 work");
    expect(sign(view({ oldKalfaOn: ["macbook"], codeHeld: held("a", "b") }), true)).toBe("old whole 2 work");
    expect(sign(blocked("merge"), true)).toBe("dim cut 0");
    expect(sign(blocked("old-kalfa", {}, { updating: true }), true)).toBe("dim light 0");
    expect(sign(view({}, { machines: [] }), true)).toBeNull();
  });

  test("has the time of the last sync in its tip, and the code that stays here once", () => {
    const at = new Date("2026-12-26T14:35:00Z");
    const time = `${String(at.getHours()).padStart(2, "0")}:35`;
    expect(signTip(view(), null, now)).toBe(`In step with macbook\nLast sync: ${time}`);
    expect(signTip(view({ codeHeld: held("a", "b") }), null, now)).toBe(`Code in 2 checkouts stays here\nLast sync: ${time}`);
    expect(signTip(view({ oldKalfaOn: ["macbook"], codeHeld: held("a") }), null, now)).toBe(`kalfa on macbook is too old\nLast sync: ${time}\nCode in one checkout stays here`);
    expect(signTip(fromBefore(), null, now)).toBe("kalfa on this machine is too old. Update it?");
    expect(signTip(view(), null, now, "2 pieces of work are on macbook")).toBe(`In step with macbook\nLast sync: ${time}\n2 pieces of work are on macbook`);
  });
});

describe("what needs nobody", () => {
  test("in step says since when", () => {
    expect(says(view())).toEqual({ stop: "all", light: "rests", title: "In step with macbook", why: "Last sync 1 min ago" });
    expect(says(view({ busy: true }))).toMatchObject({ light: "works", why: "A sync goes on now" });
    expect(says(view({}, { machines: ["macbook", "attic", "mini"] })).title).toBe("In step with macbook, attic and mini");
  });

  test("before kalfa's first answer nothing is said to wait", () => {
    expect(says(asking())).toEqual({ stop: "none", light: "rests", title: "kalfa has not answered yet", why: "Its answer says how this machine stands with macbook." });
    expect(says(asking({ fault: "kalfa sync state did not answer within 10s" }))).toMatchObject({ title: "kalfa did not answer", why: "kalfa sync state did not answer within 10s. booster asks it again by itself." });
    expect(syncLine(asking(), null, now, home, null)).toMatchObject({ text: "kalfa has not answered yet", above: false, light: "rests", click: undefined });
  });

  test("what is offline or waits goes on by itself, and was in step before", () => {
    const offline = { state: "offline", reason: "the remote did not answer in time" } as const;
    expect(says(view(offline))).toEqual({ stop: "none", light: "rests", title: "The sync is offline", why: "The remote does not answer. booster tries again by itself. This machine was in step 1 min ago.", raw: "the remote did not answer in time" });
    expect(says(view({ ...offline, busy: true, synced: undefined }))).toMatchObject({ light: "works", why: "The remote does not answer. booster tries again now." });
    expect(says(view({ state: "waiting", synced: undefined })).why).toBe("It goes on by itself.");
    expect(says(view({}, { fault: "kalfa sync run: exit status 1" }))).toMatchObject({ title: "kalfa did not answer", why: "kalfa sync run: exit status 1. booster asks it again by itself. This machine was in step 1 min ago." });
  });

  test.each([
    ["ssh: connect to host github.com port 22: Network is unreachable", "This machine does not reach the internet."],
    ["ssh: Could not resolve hostname github.com: Temporary failure in name resolution", "This machine does not reach the internet."],
    ["ssh: connect to host github.com port 22: Connection timed out", "The remote does not answer."],
    ["the remote did not answer within 19.6 s", "The remote does not answer."],
    ["Connection closed by 192.0.2.7 port 22", "The connection to the remote broke off."],
    ["fatal: early EOF / fatal: index-pack failed", "The connection to the remote broke off."],
    ["git gave no reason", "The connection to the remote broke off."],
  ])("offline has plain words, and what ssh said on the pointer: %s", (reason, plain) => {
    const { why, raw } = says(view({ state: "offline", synced: undefined, reason }));
    expect([why, raw]).toEqual([`${plain} booster tries again by itself.`, reason]);
  });

  test("offline has kalfa's own words where they are plain already", () => {
    const { why, raw } = says(view({ state: "offline", synced: undefined, reason: "the remote moved during each try; the next sync goes on" }));
    expect([why, raw]).toEqual(["The remote moved during each try; the next sync goes on. booster tries again by itself.", undefined]);
  });

  test("an old kalfa on the other machine is no question here", () => {
    const words = says(view({ oldKalfaOn: ["macbook"] }));
    expect(words).toMatchObject({ stop: "there", light: "rests", title: "kalfa on macbook is too old" });
    expect(words.click).toBeUndefined();
    expect(says(view({ oldKalfaOn: ["macbook", "attic"] })).why).toContain("booster on each of them has the click");
  });

  test("code that stays here is never hidden by a state", () => {
    expect(says(view({ codeHeld: held("a", "b") }))).toMatchObject({ stop: "all", title: "Code in 2 checkouts stays here", why: "All else is in step with macbook, 1 min ago." });
    expect(says(view({ state: "offline", codeHeld: held("a") }))).toMatchObject({ stop: "none", title: "Code in one checkout stays here" });
    for (const v of [view({ codeHeld: held("a") }), view({ state: "waiting", codeHeld: held("a") }), view({ oldKalfaOn: ["macbook"], codeHeld: held("a") })]) expect(says(v).held).toHaveLength(1);
  });
});

test("the other end of the line has the name of the machine that it is about", () => {
  const all = { machines: ["macbook", "attic"] };
  expect(otherEnd(view())).toBe("macbook");
  expect(otherEnd(view({}, all))).toBe("your other machines");
  expect(otherEnd(view({ oldKalfaOn: ["attic"] }, all))).toBe("attic");
  expect(otherEnd({ ...fromBefore(), machines: [] })).toBe("your other machines");
});

describe("what blocks", () => {
  test("an old kalfa here asks for its update", () => {
    expect(says(blocked("old-kalfa", { reason: "its format 9 is newer than this kalfa knows (8)" }))).toEqual({
      stop: "here", knot: "up", light: "waits", stays: "ask", click: "update", title: "kalfa on this machine is too old. Update it?",
      why: "macbook writes the memory in a newer form, which this kalfa cannot read. The click gets the newest kalfa and builds it, in some seconds. Your open sessions go on.",
    });
    expect(says(blocked("old-kalfa", {}, { machines: ["macbook", "attic"] })).why).toMatch(/^One of your other machines writes/);
    expect(says(fromBefore("This kalfa is from before the syncs")).why).toMatch(/^This kalfa is from before the syncs\. The click/);
  });

  test("texts that were changed on both machines ask to be joined", () => {
    const one = says(blocked("merge", { files: ["projects/github.com/pier/harbor/tasks/night.md"] }));
    expect(one).toMatchObject({ stop: "middle", click: "join", title: "One text was changed on both machines. Join the two?", files: ["projects/github.com/pier/harbor/tasks/night.md"] });
    expect(says(blocked("merge", { files: ["a.md", "b.md"] }, { machines: ["macbook", "attic"] })).title).toBe("2 texts were changed on two machines. Join them?");
  });

  test("what booster has no click for says kalfa's reason and way out", () => {
    const words = says(blocked("secret", { reason: "the secret scan found what must not leave this machine: a.md:3 (github)", wayOut: "Take the value out of the file" }));
    expect(words).toMatchObject({ stop: "here", title: "A secret stops the sync", why: "The secret scan found what must not leave this machine: a.md:3 (github). Take the value out of the file." });
    expect(words.click).toBeUndefined();
    expect(says(blocked("other", { reason: "/home/ada/.local/share/kalfa cannot be read" })).why).toBe("~/.local/share/kalfa cannot be read.");
    expect(says(blocked("remote", { reason: "https://github.com/pier/memory answers a read without a login" }))).toMatchObject({ stop: "middle", why: "https://github.com/pier/memory answers a read without a login." });
  });
});

describe("an update of kalfa", () => {
  const done: KalfaUpdate = { is: "done", settings: false };
  const old = blocked("old-kalfa");

  test("goes on for as long as it takes, and is told also where no click of this window began it", () => {
    const words = says(old, { is: "runs" });
    expect(words).toMatchObject({ light: "works", title: "kalfa is being updated" });
    expect(words.stays).toBeUndefined();
    expect(says({ ...old, updating: true })).toEqual(words);
  });

  test("that is refused says why, and the same click tries again", () => {
    const words = says(old, { is: "refused", why: "kalfa's checkout /home/ada/kalfa is on the branch night, not on main" });
    expect(words).toMatchObject({ light: "waits", isFault: true, click: "update", why: "kalfa's checkout ~/kalfa is on the branch night, not on main." });
  });

  test("that is done waits for the sync after it, and says what that came to", () => {
    const goesOn = says({ ...old, updating: true }, done);
    expect([goesOn.light, goesOn.title, goesOn.why, goesOn.stays]).toEqual(["done", "kalfa is updated", "The sync goes on now.", undefined]);
    expect(says(view(), done)).toMatchObject({ why: "This machine is in step with macbook again.", stays: "word" });
    expect(says(view({ state: "offline" }), done).why).toBe("The sync goes on by itself once the remote answers.");
    expect(says(blocked("merge"), done)).toMatchObject({ why: "The sync has another question for you.", stays: "word" });
  });

  test("whose kalfa is too old too says so", () => {
    expect(says(old, done)).toMatchObject({ light: "waits", title: "The newest kalfa is too old too", stays: "ask" });
    expect(says(fromBefore(), done).title).toBe("The newest kalfa is too old too");
  });

  test("leads to the settings that wait for a yes", () => {
    expect(says(view(), { is: "done", settings: true })).toMatchObject({ title: "kalfa is updated", click: "settings", stays: "ask" });
  });
});
