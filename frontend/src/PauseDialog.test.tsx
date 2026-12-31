import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import type { PauseState, Session } from "./core";
import { session } from "./fixtures";
import { Island } from "./Island";
import { PauseDialog } from "./PauseDialog";
import { pausedText, workNow } from "./pauseWork";

const noop = () => {};
const at = (id: string, state: string, command = ""): Session => ({ ...session(`${id}@p`), id, name: id, status: { state, since: "" } as Session["status"], tool: command ? { name: "Bash", detail: command, since: "" } : undefined });
const all = [at("thinks", "working"), at("tests", "working", "npm test"), at("asks", "waiting", "npm install"), at("rests", "idle"), { ...at("gone", "working"), stopped: { at: "" } }];
const core = { pauseAll: async () => {}, pauseStarts: async () => {} };
const dialog = (sessions: Session[], pause?: PauseState) => renderToStaticMarkup(<PauseDialog core={core} sessions={sessions} pause={pause} onDismiss={noop} />);

test("the sessions are those that think, those that run a command and those that ask", () => {
  const { thinks, runs, asks } = workNow(all);
  expect([thinks, runs, asks].map((list) => list.map((s) => s.id))).toEqual([["thinks"], ["tests"], ["asks"]]);
  expect(pausedText(all)).toBe("1 ends a command");
  expect(pausedText([all[0]])).toBe("");
  const helper = (command: string, ended?: string) => ({ ...at("sends", "working"), tool: { name: "Agent", detail: "", since: "" }, subagents: [{ id: "a", tool: command ? { name: "Bash", detail: command, since: "" } : undefined, ended }] });
  expect(workNow([helper("")]).thinks).toHaveLength(1);
  expect(workNow([helper("npm test")]).runs).toHaveLength(1);
  expect(workNow([helper("npm test", "2026-12-31T10:00:00Z")]).thinks).toHaveLength(1);
});

test("before the yes it says what stops at once and what first ends its command", () => {
  const html = dialog(all);
  expect(html).toContain("<h3>1 stops at once</h3><ul><li>thinks</li></ul>");
  expect(html).toContain("<h3>1 first ends the command that runs</h3><ul><li>tests<code>npm test</code></li></ul>");
  expect(html).toContain("<h3>1 asks you, and its question stays open</h3><ul><li>asks</li></ul>");
  expect(html).toContain("Pause all<kbd>Enter</kbd>");
  expect(html).toContain("Only the starts of cards");
});

test("in the pause it says what stands and what still ends, and the way out", () => {
  const html = dialog([at("thinks", "idle"), all[1]], { since: "", stopped: ["thinks", "tests"] });
  expect(html).toContain("<h3>1 still ends a command</h3><ul><li>tests<code>npm test</code></li></ul>");
  expect(html).toContain("<h3>1 is paused</h3><ul><li>thinks</li></ul>");
  expect(html).toContain("Go on<kbd>Enter</kbd>");
  expect(html).not.toContain("Only the starts of cards");
});

test("the island says that work is paused, and has the way out", () => {
  const island = (pause?: { still: string; onOpen(): void; onGoOn(): void }, lost = false) =>
    renderToStaticMarkup(<Island name="harbor" what="" onCopy={noop} tip="" rooms={null} waiting={0} waits="" onForYou={noop} sync={null} pause={pause} lost={lost} />);
  expect(island({ still: "2 end a command", onOpen: noop, onGoOn: noop })).toMatch(/Paused<\/strong><span>2 end a command<\/span>.*Go on/);
  expect(island()).not.toContain("Paused");
  expect(island({ still: "", onOpen: noop, onGoOn: noop }, true)).not.toContain("Paused");
});
