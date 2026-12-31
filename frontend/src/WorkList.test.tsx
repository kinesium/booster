import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import type { Elsewhere, SyncBlock, SyncView, WorkElsewhere } from "./core";
import { codeRows, workKey } from "./elsewhere";
import { otherCode, session, work } from "./fixtures";
import type { KalfaUpdate } from "./sync";
import { ClickFace, WorkList } from "./WorkList";

const now = new Date("2026-12-26T20:04:00Z");
const nothing = () => {};
const inStep: SyncView = { stand: "on", sync: { state: "in-step", busy: false, synced: "2026-12-26T20:02:00Z", oldKalfaOn: [], codeHeld: [] }, machines: ["macbook"], updating: false };
const blockedBy = (kind: SyncBlock["kind"], more: Partial<SyncBlock> = {}): SyncView => ({ ...inStep, sync: { ...inStep.sync!, state: "blocked" }, block: { kind, reason: "", since: "2026-12-26T20:00:00Z", files: [], shown: true, ...more } });
const draw = (works: WorkElsewhere[], chosen = works[0], more: Partial<Elsewhere> = {}, sync = inStep, update: KalfaUpdate | null = null) =>
  renderToStaticMarkup(
    <WorkList state={{ stand: "on", works, clicks: [], problems: [], ...more }} chosen={workKey(chosen)} onChoose={nothing} projectOf={(key) => key.split("/").pop()} sessions={[{ ...session("s1@harbor:asks"), title: "Which hours are quiet?" }]} home="/home/me" now={now} sync={sync} update={update} onSync={nothing} onSyncOpen={nothing} onContinue={nothing} onSession={nothing} onCopy={async () => {}} onDismiss={nothing} />,
  );
/** The rows, as "true Snow", and "- " before a part. */
const rows = (html: string) => [...html.matchAll(/<button type="button" tabindex="-1"( class="[^"]*")?[^>]*aria-pressed="(true|false)".*?<span class="name">([^<]*)/g)].map(([, c, on, name]) => `${/\bpart\b/.test(c ?? "") ? "- " : ""}${on} ${name}`);
/** The button beside the dot: its text, and whether it is off. */
const button = (html: string) => /<button class="act first"[^>]*?( disabled="")? aria-busy="\w+">([^<]*)<\/button>/.exec(html)?.slice(1).map((s) => s ?? "on");
const refused = (reason: string) => ({ refused: { reason, message: `why ${reason}` } });

describe("the list", () => {
  test("the other machine is the head, an orchestrator has its parts below it, and one with a session in work has the mark", () => {
    const lead = work("winter", { role: "orchestrator" });
    const html = draw([work("feat-lamp", { from: { machine: "macbook", inWork: true } }), lead, work("feat-snow", { partOf: "winter" })], lead);
    expect(html).toMatch(/<h2><svg[^]*?<\/svg><span class="name">macbook<\/span><\/h2>/);
    expect(rows(html)).toEqual(["false Lamp", "true Winter", "- false Snow"]);
    expect(html.match(/class="state working" title="A session was in work/g)).toHaveLength(1);
    expect(html).toContain('class="part lit"'); // the light goes through the parts
    expect(button(html)).toEqual(["on", "Continue all 2 here"]);
  });

  test("a session that was idle there is no work that goes on", () => {
    const html = draw([work("a", { from: { machine: "macbook", inWork: true, session: { host: "booster", id: "s9", state: "idle" } } })]);
    expect(html).not.toContain("state working");
    expect(html).toContain("Its session was idle then.");
  });

  test("a part whose orchestrator came says so, but not one whose orchestrator went away again", () => {
    const [lead, snow] = [work("winter", { role: "orchestrator" }), work("feat-snow", { partOf: "winter" })];
    const clicks = [{ at: now.toISOString(), work: lead, came: { from: "macbook", how: "started" as const, session: { host: "booster", id: "s1" }, notes: [] } }];
    expect(draw([snow], snow, { clicks })).toContain("The agent of Winter is here, and brings this part");
    expect(draw([lead, snow], snow, { clicks })).not.toContain("The agent of Winter is here");
  });

  test("works on several machines: each row names its own", () => {
    const html = draw([work("a"), work("b", { from: { machine: "desk" } })]);
    expect(html).toContain('<span class="name">Your other machines</span>');
    expect(html).toContain('<span class="of">desk</span>');
  });

  test("a work that left the list gives its place to the first one", () => {
    expect(rows(draw([work("a"), work("b")], work("gone")))).toEqual(["true A", "false B"]);
  });
});

describe("code that no work shows", () => {
  const code = [otherCode("main"), otherCode("fix/lamp")];
  const at = (n: number) => codeRows(code)[n].key;
  const drawAt = (chosen: string, works: WorkElsewhere[], more: Partial<Elsewhere> = {}, sync = inStep) =>
    renderToStaticMarkup(
      <WorkList state={{ stand: "on", works, code, clicks: [], problems: [], ...more }} chosen={chosen} onChoose={nothing} projectOf={() => "harbor"} sessions={[]} home="/home/me" now={now} sync={sync} update={null} onSync={nothing} onSyncOpen={nothing} onContinue={nothing} onSession={nothing} onCopy={async () => {}} onDismiss={nothing} />,
    );
  const names = (html: string) => [...html.matchAll(/aria-pressed="(true|false)".*?<span class="name">([^<]*)/g)].map(([, on, name]) => `${on} ${name}`);

  test("stands below the work, with the sign of a branch", () => {
    const html = drawAt(at(0), [work("feat-lamp")]);
    expect(names(html)).toEqual(["false Lamp", "true main", "false fix/lamp"]);
    expect(html.match(/class="code"[^>]*title="Unfinished code"/g)).toHaveLength(2);
    expect(names(drawAt("gone", []))).toEqual(["true main", "false fix/lamp"]);
  });

  test("its line comes from the machine, past the parts of the orchestrator above it", () => {
    const works = [work("winter", { role: "orchestrator" }), work("feat-snow", { partOf: "winter" }), work("feat-ice", { partOf: "winter" })];
    expect(drawAt(at(0), works).match(/class="code" style="--below:2"/g)).toHaveLength(1);
  });

  test("the button copies the command, which stands there once", () => {
    const html = drawAt(at(1), [work("a")]);
    expect(html).toContain("<code>kalfa sync pickup fix/lamp</code>");
    expect(html).not.toContain('aria-label="Copy the command"');
    expect(button(html)).toEqual(["on", "Copy the command"]);
    expect(html).not.toContain("Continue here");
  });

  test("without a command there is only the way out", () => {
    const html = drawAt("gone", [], { code: [otherCode("main", { command: undefined })] });
    expect(button(html)).toBeUndefined();
    expect(html).toContain(">Close</button>");
  });

  test("it can come while no work can, and the reason still stands above the list", () => {
    const html = drawAt(at(0), [work("a", refused("sync-blocked"))], {}, blockedBy("merge", { files: ["a.md"] }));
    expect(html).toContain('class="shut"');
    expect(html).not.toContain("is-shut");
    expect(button(html)).toEqual(["on", "Copy the command"]);
  });
});

describe("the button", () => {
  test("off with the reason of the work", () => {
    const html = draw([work("a", refused("no-checkout")), work("b")]);
    expect(button(html)).toEqual([' disabled=""', "Continue here"]);
    expect(html).toMatch(/<li class="no">[^]*?Why no-checkout/);
    expect(html).not.toContain("Update kalfa");
  });

  test("a reason that every work has stands once above the list, with its way out", () => {
    const html = draw([work("a", refused("old-kalfa")), work("b", refused("old-kalfa"))], undefined, {}, blockedBy("old-kalfa"));
    expect(html).toMatch(/class="shut" role="alert"[^]*title="macbook writes the memory in a newer form[^"]*">kalfa here is too old, so no work can come over<[^]*>Update kalfa<[^]*class="branches"/);
    expect(html).not.toContain('<li class="no">');
    expect(html).toContain("is-shut");
    expect(button(html)).toEqual([' disabled=""', "Continue here"]);
  });

  test("a session here that asks shows its question, and the button leads to it", () => {
    const html = draw([work("a", { session: { host: "booster", id: "s1", state: "asking" }, ...refused("asks") })]);
    expect(html).toContain("still asks you this");
    expect(html).toContain('class="here-asks"><p>“Merge it?”</p>');
    expect(button(html)).toEqual(["on", "Go to it"]);
  });

  test("while the work comes the light runs, the button is off, and to close stops nothing", () => {
    const a = work("a");
    const html = draw([a], a, { clicks: [{ at: now.toISOString(), work: a }] });
    expect(html).toContain('class="way runs"');
    expect(html).toContain("also when you close this");
    expect(button(html)?.[0]).toBe(' disabled=""');
  });

  test("two branches to join: all of the words, the command to copy as it stands, and no click", () => {
    const command = "git -C /home/me/code/harbor merge refs/kalfa/'feat tides'";
    const both = { refused: { reason: "both-went-on", message: `both machines committed on feat/tides. Join the two in /home/me/code/harbor:\n  ${command}\nThen the same click goes on.` } };
    const a = work("a");
    for (const html of [draw([work("a", both), work("b")]), draw([a], a, { clicks: [{ at: now.toISOString(), work: a, ...both }] })]) {
      expect(button(html)).toEqual([' disabled=""', "Continue here"]);
      expect(html).toContain("<p>Both machines committed on feat/tides. Join the two in ~/code/harbor:</p>");
      expect(html).toContain(`<code>${command.split("'").join("&#x27;")}</code>`);
      expect(html).toContain('aria-label="Copy the command"');
      expect(html).toContain("<p>Then the same click goes on.</p>");
      expect(html).not.toContain('<li class="no">'); // no fault: only the Operator can do this
    }
  });

  test("two branches to join before kalfa has git's command: the button gets it, so no command stands there", () => {
    const refused = { reason: "both-went-on", message: "both machines went on with feat/tides. This says how to join the two:\nkalfa agents continue feat-tides" };
    const a = work("feat-tides", { refused });
    const html = draw([a, work("b")]);
    expect(button(html)).toEqual(["on", "Show how to join them"]);
    expect(html).toContain("Both machines went on with feat/tides. This says how to join the two.");
    expect(html).not.toMatch(/kalfa agents continue|Copy the command|<li class="no">/);
    const runs = draw([a], a, { clicks: [{ at: now.toISOString(), work: a }] });
    expect(button(runs)).toEqual([' disabled=""', "Show how to join them"]);
    expect(runs).toContain('title="What macbook has comes here now"');
    // A part of an orchestrator has the same sign, and no fault either.
    expect(draw([work("winter", { role: "orchestrator" }), { ...a, partOf: "winter" }])).toMatch(/<li><svg[^>]*git-merge[^]*?<b>Tides<\/b> went on on both machines/);
  });

  test("after a refusal the same click is there again", () => {
    const a = work("a");
    const html = draw([a], a, { clicks: [{ at: now.toISOString(), work: a, ...refused("offline") }] });
    expect(html).toContain("Why offline");
    expect(button(html)).toEqual(["on", "Continue here"]);
  });
});

describe("the line on the sync", () => {
  const foot = (html: string) => /class="branches"[^]*<button class="sync-line"[^>]*>(.*?)<svg/.exec(html)?.[1].replace(/<[^>]*>/g, "|");
  const above = (html: string) => /class="shut"[^]*?<p[^>]*>([^<]*)<\/p>(?:<button[^>]*>([^<]*)<)?[^]*class="branches"/.exec(html)?.slice(1);
  const both = [work("a"), work("b")];

  test("is quiet at the foot while nothing needs the Operator, and leads to the rest", () => {
    expect(foot(draw(both))).toBe("|In step with macbook||Last sync 2 min ago|");
    expect(foot(draw(both, undefined, {}, { ...inStep, sync: { ...inStep.sync!, codeHeld: [{ project: "github.com/pier/harbor", path: "/p/harbor", reason: "a merge is not finished there" }] } }))).toContain("|Code in one checkout stays here|");
    expect(above(draw(both))).toBeUndefined();
  });

  test("a sync that is blocked for the sending alone stands above the list, and the button is on", () => {
    const html = draw(both, undefined, {}, blockedBy("secret", { reason: "the secret scan found a.md:3" }));
    expect(above(html)).toEqual(["A secret stops the sync", "Look at it"]);
    expect(button(html)).toEqual(["on", "Continue here"]);
    expect(html).not.toContain("is-shut");
    expect(foot(html)).toBeUndefined();
  });

  test("while nothing can come it says what to do about it, with that click", () => {
    const html = draw([work("a", refused("sync-blocked"))], undefined, {}, blockedBy("merge", { files: ["a.md"] }));
    expect(above(html)).toEqual(["One text was changed on both machines. Join the two?", "Join them"]);
    expect(html).toContain("is-shut");
  });

  test("can say it before the sync does, with the way out that the reason itself gives", () => {
    expect(above(draw([work("a", refused("old-kalfa"))]))).toEqual(["kalfa here is too old, so no work can come over", "Update kalfa"]);
    expect(above(draw([work("a", refused("sync-blocked"))]))).toEqual(["Why sync-blocked", undefined]);
  });

  test("tells of an update of kalfa up to its end", () => {
    const [old, now] = [[work("a", refused("old-kalfa"))], blockedBy("old-kalfa")];
    expect(above(draw(old, undefined, {}, now, { is: "runs" }))).toEqual(["kalfa is being updated", undefined]);
    expect(above(draw(old, undefined, {}, now, { is: "refused", why: "main cannot go forward" }))).toEqual(["kalfa was not updated. Main cannot go forward.", "Update kalfa"]);
    expect(above(draw(old, undefined, {}, { ...now, updating: true }, { is: "done", settings: false }))).toEqual(["kalfa is updated", undefined]);
    expect(foot(draw(both, undefined, {}, inStep, { is: "done", settings: false }))).toContain("|kalfa is updated|");
    expect(above(draw(both, undefined, {}, inStep, { is: "done", settings: true }))).toEqual([expect.stringContaining("which wait for your yes"), "Look at them"]);
  });
});

test("the word after a click has both machines, and after a refusal the way back to the work", () => {
  const face = (more: object) => renderToStaticMarkup(<ClickFace click={{ at: "", work: work("feat-tides"), ...more }} works={[]} sessions={[]} home="/home/me" onOpen={nothing} />);
  const came = face({ came: { from: "macbook", how: "started", session: { host: "booster", id: "s1" }, notes: [] } });
  expect(came).toMatch(/data-stop="all"[^]*this machine<\/span>[^]*macbook<\/span>[^]*Tides goes on here/);
  expect(came).not.toContain("Look at it");
  const toJoin = (command: string) => ({ refused: { reason: "both-went-on", message: `join the two:\n${command}` } });
  const how = face({ work: work("feat-tides", toJoin("kalfa agents continue feat-tides")), ...toJoin("git merge refs/x") });
  expect(how).toMatch(/lucide-git-merge[^]*Tides can be joined now[^]*Look at it/);
  expect(how).not.toContain("lucide-triangle-alert");
  expect(face(refused("offline"))).toMatch(/data-stop="middle"[^]*macbook<\/span>[^]*Tides did not come here[^]*Why offline[^]*Look at it/);
});

describe("a refusal names the sessions as the Agents tree does", () => {
  const sessions = [
    { ...session("0a1b2c3d@harbor"), workName: "The tide table", shortId: "t4k2" },
    { ...session("4e5f6a7b@harbor"), name: "Harbour talk" },
  ];
  const inUse = {
    refused: {
      reason: "checkout-in-use",
      message: "booster session 0a1b2c3d (worker) and booster session 4e5f6a7b (main) and booster session 8c9d0e1f (request) work in /home/me/harbor, so nothing was changed there; end them first",
    },
  };
  const names = "“The tide table” t4k2 (worker) and “Harbour talk” (main) and a session (request) work in ~/harbor, so nothing was changed there; end them first";
  const ids = /0a1b2c3d|4e5f6a7b|8c9d0e1f/;
  const list = (state: Partial<Elsewhere>, chosen: string) =>
    renderToStaticMarkup(
      <WorkList state={{ stand: "on", works: [], clicks: [], problems: [], ...state }} chosen={chosen} onChoose={nothing} projectOf={() => "harbor"} sessions={sessions} home="/home/me" now={now} sync={inStep} update={null} onSync={nothing} onSyncOpen={nothing} onContinue={nothing} onSession={nothing} onCopy={async () => {}} onDismiss={nothing} />,
    );
  const [tides, lead, part, code] = [work("feat-tides"), work("winter", { role: "orchestrator" }), work("feat-snow", { partOf: "winter", ...inUse }), otherCode("main", inUse)];

  test.each([
    ["work that the list refuses", { works: [work("feat-tides", inUse)] }, workKey(tides)],
    ["work whose click was refused", { works: [tides], clicks: [{ at: now.toISOString(), work: tides, ...inUse }] }, workKey(tides)],
    ["a part of an orchestrator", { works: [lead, part] }, workKey(lead)],
    ["code that no work shows", { code: [code] }, codeRows([code])[0].key],
  ])("beside %s", (_, state, chosen) => {
    const html = list(state, chosen);
    expect(html).toContain(names);
    expect(html).not.toMatch(ids);
  });

  test("in the word after a click", () => {
    const html = renderToStaticMarkup(<ClickFace click={{ at: "", work: tides, ...inUse }} works={[]} sessions={sessions} home="/home/me" onOpen={nothing} />);
    expect(html).toContain(names);
    expect(html).not.toMatch(ids);
  });

  test("a session that is not in the window starts a sentence as any other word does", () => {
    const refused = { reason: "busy", message: "booster session 8c9d0e1f, which had the Task here, ended at this moment; try again" };
    expect(list({ works: [work("feat-tides", { refused })] }, workKey(tides))).toContain("A session, which had the Task here, ended at this moment; try again");
  });
});
