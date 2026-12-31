import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test, vi } from "vitest";
import type { DeskFolder } from "./core";
import { folderRows, type FolderCore } from "./DeskFolders";
import { PromptBar } from "./PromptBar";

const nothing = vi.fn();
const text = (html: string) => html.replace(/<[^>]+>/g, "|").split("|").filter(Boolean);
const core = {} as FolderCore;

describe("the prompt bar", () => {
  const draw = (more: { text?: string; sent?: boolean; fault?: string; folder?: DeskFolder | null; agent?: { name: string; dir: string } }) =>
    renderToStaticMarkup(<PromptBar handle={null} core={core} home="/home/op" text="" kind="claude" sent={false} fault="" talks="~/Conversations" folder={null} onText={nothing} onKind={nothing} onFolder={nothing} onBegin={nothing} onOpen={nothing} {...more} />);

  test("asks what to talk about, and says what runs and where", () => {
    expect(draw({})).toContain('placeholder="What do you want to talk about?"');
    expect(text(draw({}))).toEqual(["Claude Code", "pi", "castro", "A folder of its own", "Enter", "It gets a folder in ~/Conversations. Tab changes what runs, Shift+Tab the folder."]);
  });
  test("names the folder that the Operator chose", () => {
    const html = draw({ folder: { dir: "/home/op/work/ferry-web" } });
    expect(html).toContain('placeholder="What should it do in ferry-web?"');
    expect(text(html)).toEqual(["Claude Code", "pi", "castro", "ferry-web", "Enter", "It works in ~/work/ferry-web. Tab changes what runs, Shift+Tab the folder."]);
  });
  test("leads to the Agent that owns the folder", () => {
    const said = text(draw({ folder: { dir: "/home/op/harbour", agent: "harbour" } }));
    expect(said[said.length - 1]).toBe("The Agent harbour owns this repository and works there by itself. Enter opens its main session, and your words stay here.");
  });
  test("begins a thread of an Agent in its store, with no other folder to choose", () => {
    const html = draw({ agent: { name: "harbour", dir: "/home/op/harbour" } });
    expect(html).toContain('placeholder="What is this thread of harbour about?"');
    expect(text(html)).toEqual(["Claude Code", "pi", "castro", "Enter", "It works in ~/harbour. Tab changes what runs."]);
  });
  test("keeps the words that were sent, which nobody can change now", () => {
    const html = draw({ text: "Why is the sea salt?", sent: true });
    expect(html).not.toContain("<textarea");
    expect(html).toMatch(/<button class="choice folder"[^>]* disabled=""/);
    expect(text(html)).toEqual(["Why is the sea salt?", "Claude Code", "pi", "castro", "A folder of its own", "starts…", "Esc shows the terminal."]);
  });
  test("a start that did not work leaves the words, with the reason", () => {
    const html = draw({ text: "Why?", fault: "the folder lies in a git repository" });
    expect(html).toMatch(/<textarea[^>]*>Why\?<\/textarea>/);
    expect(html).toContain("It did not start: the folder lies in a git repository");
  });
});

describe("the folders to choose from", () => {
  const web = { dir: "/home/op/work/ferry-web" };
  const names = (used: DeskFolder[], chosen: DeskFolder | null) => folderRows(used, chosen, "~/Conversations", "/home/op").map((r) => `${r.name}: ${r.says}`);
  test("are its own one, then those used before", () => {
    expect(names([web, { dir: "/srv/ferry-api" }], null)).toEqual(["Its own: for a talk, in ~/Conversations", "ferry-web: ~/work/ferry-web", "ferry-api: /srv/ferry-api"]);
    expect(names([{ dir: "/home/op" }], null)[1]).toBe("~: ~");
  });
  test("have the chosen one once, and none that an Agent owns", () => {
    expect(names([], web)).toHaveLength(2);
    expect(names([web], web)).toHaveLength(2);
    expect(names([web], { dir: "/home/op/harbour", agent: "harbour" })).toHaveLength(2);
  });
});
