import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import type { Card, PauseState, Session } from "./core";
import { session } from "./fixtures";
import { Island } from "./Island";
import { PauseDialog } from "./PauseDialog";
import { pausedRow, pausedText, workNow } from "./pauseWork";

const noop = () => {};
const at = (id: string, state: string, command = ""): Session => ({ ...session(`${id}@p`), id, name: id, status: { state, since: "", detail: state === "waiting" ? "Bash" : undefined } as Session["status"], tool: command ? { name: "Bash", detail: command, since: "" } : undefined });
const all = [at("thinks", "working"), at("tests", "working", "npm test"), at("asks", "waiting", "npm install"), at("rests", "idle"), { ...at("gone", "working"), stopped: { at: "" } }];
const core = { pauseAll: async () => {}, pauseStarts: async () => {}, cutOff: async () => {} };
const dialog = (sessions: Session[], pause?: PauseState, cards: Card[] = []) => renderToStaticMarkup(<PauseDialog core={core} sessions={sessions} cards={cards} home="/home/me" pause={pause} onDismiss={noop} />);
const says = (html: string) => html.replace(/<svg.*?<\/svg>/g, "").replace(/<[^>]+>/g, "|").split("|").map((s) => s.trim()).filter(Boolean);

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

test("before the yes it says what stops at once and what first ends its command, and cuts nothing", () => {
  const html = dialog(all);
  expect(says(html)).toEqual([
    "Pause all work", "on this machine",
    "1 stops at once", "thinks",
    "1 first ends the command that runs", "tests", "npm test",
    "1 asks you, and its question stays open", "asks", "asks to run npm install",
    "Until you say Go on, no card starts, and what programs send waits. What you type yourself still gets its answer.",
    "Only the starts of cards", "Pause all", "Enter",
  ]);
});

test("in the pause it says what still ends, what stands, what asks and what waits, and the way out", () => {
  const server: Session = { ...at("serves", "idle"), shown: { state: "working", background: 1, since: "" } as Session["shown"] };
  const held: Session = { ...at("held", "idle"), waiting: { count: 2, reason: "pause", first: "x" } };
  const card = (hold?: "pause" | "card") => ({ id: "c", column: "ready", start: hold && { state: "held", hold } }) as unknown as Card;
  const html = dialog([at("thinks", "idle"), all[1], all[2], server, held], { since: "", stopped: ["thinks", "tests", "asks", "serves"] }, [card("pause"), card("pause"), card("card"), card()]);
  expect(says(html)).toEqual([
    "Paused", "on this machine",
    "1 still ends a command", "tests", "npm test", "Cut off now",
    "2 are paused", "thinks", "serves", "A background task of serves runs on.",
    "1 asks you", "asks", "asks to run npm install",
    "Waits for Go on", "2 cards in Ready, 2 prompts for held",
    "Go on tells each agent that was stopped to go on, and cards start again.", "Go on", "Enter",
  ]);
});

test("a row of the tree says that it is paused, or which command it still ends", () => {
  const pause = { since: "", stopped: ["thinks", "tests", "asks"] };
  expect(pausedRow(at("thinks", "idle"), pause)).toEqual({ paused: true, ends: "" });
  expect(pausedRow(all[1], pause)).toEqual({ paused: false, ends: "npm test" });
  expect(pausedRow(all[2], pause)).toEqual({ paused: false, ends: "" });
  expect(pausedRow(all[3], pause)).toEqual({ paused: false, ends: "" });
  expect(pausedRow(at("thinks", "idle"), undefined)).toEqual({ paused: false, ends: "" });
  expect(pausedRow(all[1], undefined).ends).toBe("");
});

test("the island says that work is paused, and has the way out", () => {
  const island = (pause?: { still: string; onOpen(): void; onGoOn(): void }, lost = false) =>
    renderToStaticMarkup(<Island name="harbor" what="" onCopy={noop} tip="" rooms={null} waiting={0} waits="" onForYou={noop} sync={null} pause={pause} lost={lost} />);
  expect(island({ still: "2 end a command", onOpen: noop, onGoOn: noop })).toMatch(/Paused<\/strong><span>2 end a command<\/span>.*Go on/);
  expect(island()).not.toContain("Paused");
  expect(island({ still: "", onOpen: noop, onGoOn: noop }, true)).not.toContain("Paused");
});
