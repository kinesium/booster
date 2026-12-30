import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import type { ReactNode } from "react";
import type { FinishedSession, Session } from "./core";
import type { Crew } from "./crew";
import { agent, finished, session } from "./fixtures";
import { RoomBar } from "./RoomBar";
import { beside, finishedMenu, sessionMenu } from "./sessionMenu";

const main = { ...session("m@infra:idle"), title: "Mail reports" };
const worker: Session = { ...session("w@infra:working"), title: "DMARC reports", branch: "feat" };
const crew: Crew = { agent: agent("infra"), main, others: [worker] };
const noop = () => {};
const draw = (c: Crew, s = worker, more: { renaming?: boolean; changes?: { files: number; added: number; removed: number }; plate?: ReactNode; onColumn?: () => void } = {}) =>
  renderToStaticMarkup(<RoomBar crew={c} session={s} plate={more.plate} onColumn={more.onColumn} home="/p" renaming={more.renaming ?? false} changes={more.changes ?? null} onRenamed={noop} onMain={noop} onDeliver={noop} onNoAnswer={noop} onReview={noop} />);
const says = (html: string) => html.replace(/<[^>]+>/g, "|").split("|").filter(Boolean);

test("the main session's bar says where it runs, with no way back", () => {
  expect(says(draw(crew, { ...main, branch: "main" }))).toEqual(["main", "~/infra"]);
  expect(draw(crew, main)).not.toContain('class="back"');
});

test("another session's bar says where it runs, and leads back to the main one", () => {
  expect(says(draw(crew))).toEqual(["main", "Alt+1", "feat", "~/infra"]);
  expect(draw(crew)).toContain("Back to infra&#x27;s main session (Alt+1)");
});

test("with no main session there is no way back, and a folder has no branch", () => {
  expect(says(draw({ others: [] }, { ...session("x"), title: "htop" }))).toEqual(["~/x"]);
  expect(says(draw({ ...crew, main: undefined }))).toEqual(["feat", "~/infra"]);
});

test("the checkout's changes open their review from its end", () => {
  expect(says(draw(crew, worker, { changes: { files: 4, added: 26, removed: 0 } })).slice(-2)).toEqual(["4 files", "+26"]);
  expect(draw(crew, worker, { changes: { files: 0, added: 0, removed: 0 } })).not.toContain("handoff");
});

test("what the agent's last text asks stands in the bar, with the way to say that it needs no answer", () => {
  expect(says(draw(crew, session("a@infra:asks"))).slice(-2)).toEqual(["Merge it?", "Needs no answer"]);
  for (const state of ["idle", "working", "waiting", "background"]) expect(draw(crew, session(`a@infra:${state}`))).not.toContain("Needs no answer");
});

test("a prompt that waits says why, with the way to deliver it when the core can type it now", () => {
  const waiting = (reason: "draft" | "panel" | "turn" | "quiet", count = 1) => draw(crew, { ...worker, waiting: { count, reason, first: "look at the log" } });
  expect(says(waiting("draft")).slice(-2)).toEqual(["1 prompt waits: your text is not sent", "Deliver now"]);
  expect(waiting("draft")).toContain('class="held-prompt yours"');
  expect(waiting("draft")).toContain("look at the log");
  expect(says(waiting("turn", 2)).slice(-2)).toEqual(["2 prompts wait for the end of the turn", "Deliver now"]);
  expect(waiting("turn")).not.toContain("yours");
  expect(says(waiting("panel")).slice(-1)).toEqual(["1 prompt waits: a menu is open"]);
  expect(waiting("quiet")).not.toContain("held-prompt");
});

test("the plate of the reports stands at the end, then the way to the column", () => {
  const html = draw(crew, main, { changes: { files: 1, added: 1, removed: 0 }, plate: <i>a plate</i>, onColumn: noop });
  expect(says(html).slice(-3)).toEqual(["1 file", "+1", "a plate"]);
  expect(html).toMatch(/a plate<\/i><button class="fold"/);
  expect(draw(crew, main)).not.toContain('class="fold"');
});

test("a session that has no row in the tree is renamed here", () => {
  const html = draw(crew, { ...worker, name: "build" }, { renaming: true });
  expect(html.match(/<input[^>]*>/g)).toEqual([expect.stringContaining('value="build"')]);
  // An empty name shows the program's own title.
  expect(html).toContain('placeholder="DMARC reports"');
  expect(html).toContain('aria-label="Name of the session"');
});

test("a session's menu: rename, close, and a new session beside it, in its checkout or its folder", () => {
  expect(sessionMenu(worker).map((e) => e.label)).toEqual(["Rename", "Close", "New session in this checkout"]);
  expect(sessionMenu(session("x")).map((e) => e.label)).toEqual(["Rename", "Close", "New session in this folder"]);
  const labels = (more: Partial<FinishedSession>) => finishedMenu(finished("w@infra", more)).map((e) => e.label);
  expect(labels({ for: "m", kalfaAgent: "infra" })).toEqual(["Open the session that got its result", "Take away"]);
  expect(labels({ kalfaAgent: "infra" })).toEqual(["Start infra's main session", "Take away"]);
  expect(labels({})).toEqual(["Take away"]);
  expect(beside({ ...worker, dir: "/p/infra/sub" })).toEqual({ group: "infra", dir: "/p/infra" });
  expect(beside(session("x"))).toEqual({ group: "", dir: "/p/x" });
});
