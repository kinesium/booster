import { describe, expect, test } from "vitest";
import type { CodeElsewhere, WorkClick, WorkElsewhere } from "./core";
import { cameWords, canGoOn, clickKey, codeOffer, codeRows, comesNow, countWords, firstRow, leadCame, machineOf, newEnd, offerOf, reasonOf, refusedWords, shutWords, whyNone, workKey, workRows, type Fact } from "./elsewhere";
import { codeThere, otherCode, work } from "./fixtures";

const now = new Date("2026-12-26T20:04:00Z");
const at = "2026-12-26T20:03:00Z";
const click = (w: WorkElsewhere, more: Partial<WorkClick> = {}): WorkClick => ({ at, work: w, ...more });
const offer = (w: WorkElsewhere, more: Partial<Parameters<typeof offerOf>[1]> & { parts?: WorkElsewhere[] } = {}) => offerOf({ work: w, parts: more.parts ?? [] }, { none: null, now, home: "/home/me", ...more });
/** The facts as "code: 3 commits come". */
const says = (facts: Fact[]) => facts.map((f) => `${f.kind}: ${f.name ? `${f.name}, ` : ""}${f.text}`);

/** Both machines went on with a branch: what kalfa says before a click, whose own command is that click, and what it says from then on. */
const toJoin = (message: string) => ({ reason: "both-went-on", message });
const beforeIt = toJoin("both machines went on with feat/tides: here it has 1 commit, which macbook does not have. This keeps what macbook has beside it, and says how to join the two:\nkalfa agents continue feat-tides");
const withGits = toJoin("both machines went on with feat/tides. This joins the two:\n  git merge refs/x");

describe("code that no work shows", () => {
  const offer = (more: Parameters<typeof otherCode>[1] = {}, branch = "main") => codeOffer(otherCode(branch, more), { now, home: "/home/me" });

  test("stands below the work, and alone where there is none", () => {
    expect(firstRow({ works: [work("a")], code: [otherCode("main")] })).toBe(workKey(work("a")));
    expect(firstRow({ works: [], code: [otherCode("main")] })).toBe(codeRows([otherCode("main")])[0].key);
    expect(firstRow({ works: [] })).toBeUndefined();
    const none = otherCode("", { branch: undefined });
    expect(new Set(codeRows([none, none, otherCode("main"), otherCode("main", { from: { machine: "desk" } })]).map((r) => r.key)).size).toBe(4);
  });

  test("counts for the sign, which shows it while a command can bring it", () => {
    expect(countWords({ works: [work("a")], code: [otherCode("main")] })).toBe("1 piece of work is on macbook\nOther unfinished code is in 1 checkout on macbook");
    expect(countWords({ works: [], code: [otherCode("main"), otherCode("x", { from: { machine: "desk" } })] })).toBe("Unfinished code is in 2 checkouts on your other machines");
    expect(canGoOn({ works: [], code: [otherCode("main")] })).toBe(true);
    expect(canGoOn({ works: [], code: [otherCode("main", { command: undefined }), otherCode("x", { refused: { reason: "no-checkout", message: "why" } })] })).toBe(false);
  });

  test("says what is there, how old it is, what stays, and the command that brings it", () => {
    const { name, next, facts, command } = offer();
    expect([name, next, command]).toEqual(["main", "Unfinished code of harbor", "kalfa sync pickup main"]);
    expect(says(facts)).toEqual([
      "code: 4 changed files are on macbook and not here, as of 2 h ago",
      "heard: macbook was heard of 4 min ago.",
      "stays: 2 files that git does not track stay on macbook",
      "command: This brings it here, in a terminal:",
    ]);
    expect(says(offer({ code: codeThere({ commits: 1, edits: false, untracked: 0 }) }).facts)[0]).toBe("code: 1 commit is on macbook and not here");
    expect(says(offer({ code: codeThere({ commits: 0, edits: false, untracked: 0 }) }).facts)[0]).toBe("code: The checkout here is behind macbook, and origin has all of it");
  });

  test("what did not go out or cannot be read has its reason once, and no command", () => {
    const held = offer({ branch: undefined, code: codeThere({ state: "held", why: "it is on no branch" }), command: undefined });
    expect([held.name, held.command]).toEqual(["On no branch", undefined]);
    expect(says(held.facts)).toEqual(["code: It did not go out from macbook: it is on no branch", "heard: macbook was heard of 4 min ago."]);
    const unread = offer({ project: undefined, branch: undefined, from: { machine: "macbook" }, code: codeThere({ state: "unknown", why: "it needs a newer kalfa" }), command: undefined });
    expect([unread.name, unread.next, ...says(unread.facts)]).toEqual(["Code that cannot be read", "", "code: What macbook has cannot be read here: it needs a newer kalfa"]);
    const refused = offer({ refused: { reason: "no-checkout", message: "harbor is not cloned on this machine" } });
    expect(refused.command).toBeUndefined();
    expect(says(refused.facts).slice(0, 2)).toEqual(["no: Harbor is not cloned on this machine", "code: 4 changed files are on macbook and not here, as of 2 h ago"]);
  });
});

describe("the list", () => {
  test("an orchestrator has its parts right below it, and the others stay in kalfa's order", () => {
    const rows = workRows([work("feat-snow", { partOf: "winter" }), work("feat-lamp"), work("winter", { role: "orchestrator" }), work("feat-sign", { partOf: "winter" }), work("feat-left", { partOf: "gone" })]);
    expect(rows.map((r) => (r.isPart ? "- " : "") + r.work.id)).toEqual(["feat-lamp", "winter", "- feat-snow", "- feat-sign", "feat-left"]);
    expect(rows[1].parts.map((p) => p.id)).toEqual(["feat-snow", "feat-sign"]);
    expect(new Set(rows.map((r) => r.key)).size).toBe(rows.length);
  });

  test("it is of one machine, or of several", () => {
    const desk = work("b", { from: { machine: "desk" } });
    expect(machineOf([work("a"), work("c")])).toBe("macbook");
    expect(machineOf([work("a"), desk])).toBe("");
  });

  test("it is counted for the sign, an orchestrator with its parts as one", () => {
    expect(countWords({ works: [] })).toBe("");
    expect(countWords({ works: [work("winter", { role: "orchestrator" }), work("feat-snow", { partOf: "winter" })] })).toBe("1 piece of work is on macbook");
    expect(countWords({ works: [work("a"), work("b", { from: { machine: "desk" } })] })).toBe("2 pieces of work are on your other machines");
  });

  test("the sign shows it while the Operator can go on with any of it", () => {
    const no = (reason: string) => ({ refused: { reason, message: `why ${reason}` } });
    expect(canGoOn({ works: [] })).toBe(false);
    expect(canGoOn({ works: [work("a")] })).toBe(true);
    expect(canGoOn({ works: [work("a", no("checkout-in-use")), work("b", no("old-kalfa"))] })).toBe(false);
    expect(canGoOn({ works: [work("a", no("checkout-in-use")), work("b")] })).toBe(true);
    for (const theirs of [no("asks"), { refused: beforeIt }, { refused: withGits }]) expect(canGoOn({ works: [work("a", theirs)] })).toBe(true);
  });

  test("a reason that lies with this machine stands once, where every work has it", () => {
    const no = (reason: string) => ({ refused: { reason, message: `why ${reason}` } });
    expect(whyNone([work("a", no("old-kalfa")), work("b", no("old-kalfa"))])?.message).toBe("why old-kalfa");
    expect(whyNone([work("a", no("sync-blocked"))])?.message).toBe("why sync-blocked");
    expect(whyNone([work("a", no("old-kalfa")), work("b")])).toBeNull();
    expect(whyNone([work("a", no("no-checkout")), work("b", no("no-checkout"))])).toBeNull();
    expect(whyNone([])).toBeNull();
  });
});

describe("before the click", () => {
  test("it says when the machine was heard of, whether a session was in work, what comes and what stays", () => {
    const o = offer(work("feat-tides", { next: "the hour of now stays in view; then the test" }));
    expect([o.name, o.next, o.way, o.yes]).toEqual(["Tides", "Next: the hour of now stays in view", "go", "Continue here"]);
    expect(says(o.facts)).toEqual([
      "heard: macbook was heard of 4 min ago. No session was in work on it then.",
      "code: 3 commits and 4 changed files come",
      "stays: 2 files that git does not track stay on macbook",
    ]);
  });

  test("a session in work there: what it did since does not come along", () => {
    const [first] = offer(work("a", { from: { machine: "macbook", said: "2026-12-26T20:00:00Z", inWork: true } })).facts;
    expect(first).toEqual({ kind: "busy", text: "macbook was heard of 4 min ago. A session was in work on it then. What it did after that does not come along." });
  });

  test.each([
    ["working", "busy: macbook was heard of 4 min ago. A session was in work on it then. What it did after that does not come along."],
    ["asking", "busy: macbook was heard of 4 min ago. A session was in work on it then. What it did after that does not come along."],
    ["idle", "heard: macbook was heard of 4 min ago. Its session was idle then."],
    [undefined, "busy: macbook was heard of 4 min ago. A session was in work on it then. What it did after that does not come along."],
  ] as const)("what the session there did, where kalfa says it: %s", (state, text) => {
    const from = { machine: "macbook", said: "2026-12-26T20:00:00Z", inWork: true, session: { host: "booster", id: "s9", state } };
    expect(says(offer(work("a", { from })).facts)[0]).toBe(text);
    const [part] = offer(work("winter", { role: "orchestrator", code: undefined }), { parts: [work("feat-snow", { partOf: "winter", from })] }).facts;
    expect([part.text, part.works]).toEqual(state === "idle" ? ["idle there 4 min ago", false] : ["in work there 4 min ago", true]);
  });

  test("where kalfa does not know it, nothing is said of a session", () => {
    expect(says(offer(work("a", { from: { machine: "macbook", said: "2026-12-26T20:03:40Z" } })).facts)[0]).toBe("heard: macbook was heard of just now.");
    expect(offer(work("a", { from: { machine: "macbook" }, code: undefined })).facts).toEqual([]);
  });

  test.each<[string, CodeElsewhere, string]>([
    ["one commit", codeThere({ commits: 1, edits: false }), "1 commit comes"],
    ["edits of an unknown number", codeThere({ commits: 0, files: undefined }), "changed files come"],
    ["one of each", codeThere({ commits: 1, files: 1 }), "1 commit and 1 changed file come"],
    ["all of it on origin", codeThere({ commits: 0, edits: false }), "Its branch comes, as origin has it"],
    ["none", codeThere({ state: "none", commits: 0, edits: false }), "No unfinished code is known there"],
    ["the same as here", codeThere({ state: "none", same: true, commits: 0, edits: false }), "macbook has the same code as this machine, so none has to come"],
    ["held", codeThere({ state: "held", commits: 0, edits: false, why: "the secret scan stopped it" }), "Its code does not come: the secret scan stopped it"],
  ])("the code: %s", (_, code, text) => {
    expect(offer(work("a", { code })).facts.find((f) => f.kind === "code")?.text).toBe(text);
  });

  test("the code of an orchestrator's parts is the same as here only where that is known of each", () => {
    const none = (same?: boolean) => work("feat-snow", { partOf: "winter", code: codeThere({ state: "none", same, commits: 0, edits: false }) });
    const text = (...parts: WorkElsewhere[]) => offer(work("winter", { role: "orchestrator", code: undefined }), { parts }).facts.find((f) => f.kind === "code")?.text;
    expect(text(none(true), none(true))).toBe("macbook has the same code as this machine, so none has to come");
    expect(text(none(true), none())).toBe("No unfinished code is known there");
  });

  test("what stays: files that git does not track, and those that kalfa left out", () => {
    const stays = (untracked: number, leftOut: number) => offer(work("a", { code: codeThere({ untracked, leftOut }) })).facts.find((f) => f.kind === "stays")?.text;
    expect(stays(0, 0)).toBeUndefined();
    expect(stays(1, 0)).toBe("1 file that git does not track stays on macbook");
    expect(stays(0, 1)).toBe("1 file that kalfa left out stays on macbook");
    expect(stays(2, 1)).toBe("2 files that git does not track and 1 that kalfa left out stay on macbook");
  });

  test("a click that would be refused is off, with kalfa's reason, also one that booster never heard of", () => {
    for (const reason of ["checkout-in-use", "a-new-one"]) {
      const o = offer(work("a", { refused: { reason, message: "Another session works there." } }));
      expect([o.way, o.yes, says(o.facts)[0]]).toEqual(["off", "Continue here", "no: Another session works there."]);
      expect(o.facts.some((f) => f.kind === "stays")).toBe(false);
    }
    // The reason has the words on the code already.
    const held = offer(work("a", { code: codeThere({ state: "held", why: "the scan" }), refused: { reason: "code-held", message: "It did not go out: the scan" } }));
    expect(says(held.facts)[1]).toBe("code: Its code does not come");
  });

  test("a session here that still asks: the button leads to it", () => {
    const o = offer(work("a", { session: { host: "booster", id: "s1", state: "asking" }, refused: { reason: "asks", message: "It asks." } }));
    expect([o.way, o.yes, o.next]).toEqual(["asks", "Go to it", "Your session here had this work before"]);
  });

  test("a reason that stands above the list does not stand here too, and the button is off", () => {
    const refused = { reason: "old-kalfa", message: "kalfa here is too old" };
    const o = offer(work("a", { refused }), { none: refused });
    expect(o.way).toBe("off");
    expect(o.facts.map((f) => f.kind)).toEqual(["heard", "code", "stays"]);
  });
});

test("a reason is a sentence of its own, and a name at its start stays as it is", () => {
  const says = (message: string) => reasonOf({ reason: "other", message }, "/home/me");
  expect(["the branch went on here", "github.com/pier/harbor is not cloned", "kalfa here is too old", "Task feat-x is closed", "/home/me/code/harbor has changes in /home/me/code"].map(says)).toEqual(["The branch went on here", "github.com/pier/harbor is not cloned", "kalfa here is too old", "Task feat-x is closed", "~/code/harbor has changes in ~/code"]);
  expect(says("git fetch failed in /home/me/code:\nfatal: no access\nand the repository exists.")).toBe("Git fetch failed in ~/code:\nfatal: no access\nand the repository exists.");
  expect(shutWords({ reason: "old-kalfa", message: "format 9" }, "")).toBe("kalfa here is too old, so no work can come over");
  expect(shutWords({ reason: "sync-blocked", message: "this machine does not take in what the others sent" }, "")).toBe("This machine does not take in what the others sent");
});

test("an orchestrator says what is known of each part, and how many go on", () => {
  const parts = [
    work("feat-snow", { partOf: "winter", from: { machine: "macbook", said: "2026-12-26T20:00:00Z", inWork: true } }),
    work("feat-price", { partOf: "winter", code: codeThere({ commits: 4, files: 2, untracked: 0 }) }),
    work("feat-sign", { partOf: "winter", code: undefined, refused: { reason: "no-checkout", message: "It is not cloned here." } }),
  ];
  const o = offer(work("winter", { role: "orchestrator", code: undefined }), { parts });
  expect([o.next, o.yes]).toEqual(["It comes first, and its agent then brings its 3 parts", "Continue all 4 here"]);
  expect(says(o.facts)).toEqual(["part: Snow, in work there 4 min ago", "part: Price, no session then", "part: Sign, It is not cloned here.", "code: 7 commits and 6 changed files come", "stays: 2 files that git does not track stay on macbook"]);
  expect(o.facts.map((f) => f.works)).toEqual([true, false, undefined, undefined, undefined]);
  const busy = offer(work("winter", { role: "orchestrator", code: undefined, from: { machine: "macbook", inWork: true } }), { parts: parts.slice(0, 1) });
  expect([busy.next, busy.yes, busy.facts[0].kind]).toEqual(["It comes first, and its agent then brings its part", "Continue all 2 here", "busy"]);
});

describe("after the click", () => {
  const tides = work("feat-tides");
  test("while it goes on there is nothing more to click, and no reason of before", () => {
    const o = offer(work("feat-tides", { refused: { reason: "at-work", message: "no" } }), { click: click(tides) });
    expect([o.way, o.next]).toEqual(["goes", "It comes here now, also when you close this"]);
    expect(o.facts.some((f) => f.kind === "no")).toBe(false);
  });

  test("a refusal leaves the reason and the button on, so the same click tries again", () => {
    const refused = { reason: "changes-here", message: "The branch has changes here." };
    const o = offer(tides, { click: click(tides, { refused }) });
    expect([o.way, o.yes, says(o.facts)[0], says(o.facts)[1]]).toEqual(["go", "Continue here", "no: The branch has changes here.", "code: 3 commits and 4 changed files come"]);
    // Some time later it says nothing of now.
    const later = offer(tides, { click: click(tides, { refused, at: "2026-12-26T19:00:00Z" }) });
    expect([later.way, later.facts[0].kind]).toEqual(["go", "heard"]);
  });

  test("the code can be here already: the list has none any more, and the same click finishes it", () => {
    const refused = { reason: "at-work", message: "Your session here is at work." };
    const left = work("feat-tides", { code: codeThere({ state: "none", commits: 0, edits: false, untracked: 0 }), refused });
    const o = offer(left, { click: click(tides, { refused }) });
    expect([o.way, ...says(o.facts).slice(0, 2)]).toEqual(["go", "no: Your session here is at work.", "here: 3 commits and 4 changed files are here already"]);
    const asks = offer({ ...left, refused: { reason: "asks", message: "It asks." } }, { click: click(tides, { refused }) });
    expect(asks.way).toBe("asks");
  });

  test("two branches to join, with git's command: it is there to copy and the button is off, whether the list says it or the last click", () => {
    const [listed, asked] = [work("feat-tides", { refused: withGits }), work("feat-tides", { refused: beforeIt })];
    const offline = click(tides, { refused: { reason: "offline", message: "no" } });
    for (const o of [offer(listed), offer(tides, { click: click(tides, { refused: withGits }) }), offer(asked, { click: click(asked, { refused: withGits }) }), offer(listed, { click: offline })]) {
      expect([o.way, o.yes, o.facts.map((f) => f.kind)]).toEqual(["off", "Continue here", ["join", "heard"]]);
      expect(o.facts[0].lines).toEqual([{ text: "Both machines went on with feat/tides. This joins the two:", isCommand: false }, { text: "git merge refs/x", isCommand: true }]);
    }
  });

  test("two branches to join, with kalfa's own command: the button is that command, and says what comes of it", () => {
    const listed = work("feat-tides", { next: "the hour of now", refused: beforeIt });
    const o = offer(listed);
    expect([o.way, o.yes, o.next]).toEqual(["go", "Show how to join them", "Next: the hour of now"]);
    expect(says(o.facts)).toEqual([
      "join: Both machines went on with feat/tides: here it has 1 commit, which macbook does not have. This keeps what macbook has beside it, and says how to join the two.",
      "heard: macbook was heard of 4 min ago. No session was in work on it then.",
    ]);
    expect(o.facts[0].lines).toBeUndefined();

    const runs = offer(listed, { click: click(listed) });
    expect([runs.way, runs.yes, runs.next, runs.facts[0].kind]).toEqual(["goes", "Show how to join them", "What macbook has comes here now, also when you close this", "join"]);
    expect(comesNow(click(tides))).toBe("It comes here now");

    // A click that got no command says why, and is there again.
    const again = offer(listed, { click: click(listed, { refused: { reason: "offline", message: "the remote did not answer" } }) });
    expect([again.way, again.yes, again.facts[0].text, again.facts.map((f) => f.kind)]).toEqual(["go", "Show how to join them", "The remote did not answer", ["no", "join", "heard"]]);

    const refused = { reason: "old-kalfa", message: "kalfa here is too old" };
    expect(offer(work("a", { refused }), { none: refused, click: click(work("a"), { refused: beforeIt }) }).way).toBe("off");
  });

  test("the word after a click for the command is no fault, and one that was to bring the work says what stands in its way", () => {
    const asked = work("feat-tides", { refused: beforeIt });
    expect(refusedWords(click(asked, { refused: withGits }), "")).toEqual({ title: "Tides can be joined now", text: "The command for it stands in the list." });
    expect(refusedWords(click(tides, { refused: withGits }), "")).toEqual({ title: "Tides did not come here", text: "Both machines went on with its branch. The list shows how the two are joined." });
    expect(refusedWords(click(asked, { refused: { reason: "offline", message: "the remote did not answer" } }), "")).toEqual({ title: "Tides did not come here", text: "The remote did not answer" });
  });

  test("an orchestrator does not count a part whose branches are to be joined first", () => {
    const winter = work("winter", { role: "orchestrator", code: undefined });
    const [snow, sign] = [work("feat-snow", { partOf: "winter" }), work("feat-sign", { partOf: "winter" })];
    const joins = (w: WorkElsewhere, refused = beforeIt) => ({ ...w, refused });
    for (const refused of [beforeIt, withGits]) {
      const o = offer(winter, { parts: [snow, joins(sign, refused)] });
      expect([o.way, o.yes, o.next]).toEqual(["go", "Continue 2 of 3 here", "It comes first, and its agent then brings 1 of its 2 parts"]);
      expect(says(o.facts)).toEqual(["part: Snow, no session then", "part: Sign, went on on both machines, so its two branches are to be joined first", "code: 3 commits and 4 changed files come", "stays: 2 files that git does not track stay on macbook"]);
    }
    const alone = offer(winter, { parts: [joins(snow)] });
    expect([alone.yes, alone.next]).toEqual(["Continue here", "It comes first, and its part once the two branches of it are joined"]);
    expect(offer(winter, { parts: [joins(snow), joins(sign)] }).next).toBe("It comes first, and its 2 parts once the two branches of each are joined");
    // One that has a branch itself is joined before anything goes on.
    const lead = offer({ ...joins(winter), next: "the colours" }, { parts: [snow] });
    expect([lead.yes, lead.next]).toEqual(["Show how to join them", "Next: the colours"]);
  });

  test("a command can come with another reason too, and the same click tries again then", () => {
    const message = "it has changes of its own. This keeps both:\nkalfa sync pickup feat/tides\nkalfa keeps them for 30 days";
    const o = offer(tides, { click: click(tides, { refused: { reason: "changes-here", message } }) });
    expect([o.way, o.facts[0].text]).toEqual(["go", "It has changes of its own. This keeps both:\nkalfa keeps them for 30 days"]);
    expect(o.facts[0].lines?.filter((l) => l.isCommand)).toEqual([{ text: "kalfa sync pickup feat/tides", isCommand: true }]);
  });

  test("the word of an orchestrator names the parts that its agent still brings, and each of them says so", () => {
    const came = { from: "macbook", how: "started" as const, session: { host: "booster", id: "s1" }, notes: [] };
    const winter = click(work("winter", { role: "orchestrator", code: undefined }), { came });
    const [snow, sign] = [work("feat-snow", { partOf: "winter" }), work("feat-sign", { partOf: "winter" })];
    expect(cameWords(winter, [snow, tides, sign]).text).toBe("Its agent now brings its 2 parts from macbook: Snow and Sign.");
    expect(cameWords(winter, [snow]).text).toBe("Its agent now brings its part from macbook: Snow.");
    expect(cameWords(winter, [tides]).text).toBe("");
    expect(leadCame(snow, [click(tides, { came }), winter])).toBe(winter);
    expect(leadCame(tides, [winter])).toBeUndefined();
    const o = offer(snow, { lead: winter });
    expect([o.next, o.way]).toEqual(["The agent of Winter is here, and brings this part", "go"]);
  });

  test("the word says what came and what stayed", () => {
    const came = { from: "macbook", how: "started" as const, session: { host: "booster", id: "s1" }, code: { commits: 3, edits: true, files: 4, untracked: 2, leftOut: 0 }, notes: [] };
    expect(cameWords(click(tides, { came }), [])).toEqual({ title: "Tides goes on here", text: "3 commits and 4 changed files came. 2 files that git does not track stay on macbook." });
    expect(cameWords(click(tides, { came: { ...came, how: "went-on", code: undefined } }), []).text).toBe("Your session of before has it.");
    expect(cameWords(click(tides, { came: { how: "here", session: came.session, notes: [] } }), [])).toEqual({ title: "Tides is here already", text: "" });
    expect(refusedWords(click(tides, { refused: { reason: "offline", message: "The remote did not answer." } }), "")).toEqual({ title: "Tides did not come here", text: "The remote did not answer." });
  });

  test("each end is told once, also when the same work is clicked again", () => {
    const refused = { reason: "offline", message: "no" };
    const [first, again] = [click(tides, { refused }), click(tides, { refused, at: "2026-12-26T20:03:30Z" })];
    expect(newEnd([click(work("b")), first], new Set())).toBe(first);
    expect(newEnd([first], new Set([clickKey(first)]))).toBeUndefined();
    expect(newEnd([again], new Set([clickKey(first)]))).toBe(again);
  });
});
