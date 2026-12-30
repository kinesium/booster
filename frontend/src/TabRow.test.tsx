import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test, vi } from "vitest";
import { session } from "./fixtures";
import { sessionMenu } from "./sessionMenu";
import { TabRow } from "./TabRow";

const nothing = vi.fn();
const text = (html: string) => html.replace(/<[^>]+>/g, "|").split("|").filter(Boolean);

describe("the row of tabs", () => {
  const tabs = [{ ...session("fan:idle"), name: "The fan at night" }, { ...session("login:waiting"), name: "The login form", dir: "/p/ferry-web" }];
  const empty = { key: "new-0", name: "New tab", folder: "" };
  const draw = (current: string | null, renaming: string | null = null, news = current ? [] : [empty], sessions = tabs) =>
    renderToStaticMarkup(
      <TabRow label="The tabs" tabs={sessions} current={current ?? "new-0"} news={news} start={{ name: "New tab", keys: "K" }} renaming={renaming} folderOf={(t) => (t.id === "login" ? "ferry-web" : "")}
        onOpen={nothing} onNew={nothing} onShowNew={nothing} onCloseNew={nothing} onRename={nothing} onRenamed={nothing} onArrange={nothing} onMenu={nothing} onClose={nothing} onLeave={nothing} />,
    );
  const isCurrent = (html: string) => html.split('class="row-tab').slice(1).map((t) => t.split(">")[0].includes('aria-current="true"'));

  test("has each tab with its name and folder, and the way to a new one", () => {
    expect(text(draw("fan"))).toEqual(["The fan at night", "Close The fan at night", "The login form", "ferry-web", "Close The login form", "New tab"]);
  });
  test("marks the one on the screen, or the new one while it begins", () => {
    expect(isCurrent(draw("login"))).toEqual([false, true]);
    expect(isCurrent(draw(null))).toEqual([false, false, true]);
  });
  test("has each one that has not begun, by its words, with its own close", () => {
    const pier = { key: "new-1", name: "Widen the pier", folder: "harbour" };
    expect(text(draw(null, null, [empty, pier], []))).toEqual(["New tab", "Close New tab", "Widen the pier", "harbour", "Close Widen the pier", "New tab"]);
    expect(isCurrent(draw(null, null, [empty, pier], []))).toEqual([true, false]);
    expect(text(draw(null, null, [empty], []))).toEqual(["New tab", "New tab"]); // the only tab stays
  });
  test("one that waits stands out", () => expect(draw("fan")).toMatch(/class="row-tab waiting waits"[^>]*data-session="login"/));
  test("a rename is a field in its tab", () => expect(draw("fan", "login").match(/<input[^>]*value="([^"]*)"/)?.[1]).toBe("The login form"));
  test("the menu moves a tab only to where there is a place", () => {
    const moves = (at: number) => sessionMenu(tabs[0], { at, of: 3 }).flatMap((e) => (e.command.startsWith("move") ? [e.label] : []));
    expect([moves(0), moves(1), moves(2)]).toEqual([["Move right"], ["Move left", "Move right"], ["Move left"]]);
    expect(sessionMenu(tabs[0]).some((e) => e.command.startsWith("move"))).toBe(false);
  });
});
