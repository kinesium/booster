import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import type { ProjectMode } from "./autonomous";
import type { BoardSource, CardMode } from "./board";
import { CardSheet } from "./CardSheet";
import type { Card } from "./core";
import { card } from "./fixtures";
import { ProjectModes } from "./ModeSwitch";
import type { BoardWays } from "./useBoard";

const now = new Date("2026-12-13T12:00:00Z");
const inMinutes = (n: number) => new Date(now.getTime() + n * 60_000).toISOString();
const mode = { at: inMinutes(-4), changed: inMinutes(-4) };
const textOf = (html: string) => html.replace(/<[^>]*>/g, "|").replace(/\|+/g, "|");

function sheet(c: Card, project: ProjectMode, { as = "read", typed = "" }: { as?: CardMode; typed?: string } = {}) {
  const source = { cards: [c], topics: [], projects: ["harbor"], current: "", sort: {}, problems: [], answered: [] } as unknown as BoardSource;
  const board = { answers: new Map(typed ? [[c.id, typed]] : []), edits: new Map(), replies: new Map(), sheet: { current: null }, fieldKeys: { begin() {}, went() {} } } as unknown as BoardWays;
  return renderToStaticMarkup(
    <ProjectModes.Provider value={{ of: () => project, opensWith: () => ["harbor"], open: async () => {} }}>
      <CardSheet card={c} board={board} mode={as} source={source} cards={[c]} sessions={[]} home="" now={now} beside={() => null} onNext={() => {}} />
    </ProjectModes.Provider>,
  );
}

const pressed = (html: string) => [...html.matchAll(/<button[^>]*aria-pressed="(true|false)"([^>]*)>/g)].map(([, is, rest]) => (rest.includes("disabled") ? `${is} off` : is));

describe("the switch on the open card", () => {
  const raw = card("r1@harbor", {});
  const asks = card("r2@harbor", { mode, needs: ["doneWhen", "kind"], asks: "What counts as late?" });

  test("begins as the card is, in Inbox and in Ready", () => {
    expect(pressed(sheet(raw, "open"))).toEqual(["true", "false"]);
    expect(textOf(sheet(raw, "open"))).toContain("An agent starts it once you move it to Ready.");
    expect(textOf(sheet({ ...raw, column: "ready" }, "open"))).toContain("You moved it to Ready.");
    expect(pressed(sheet(asks, "open"))).toEqual(["false", "true"]);
    expect(textOf(sheet(asks, "open"))).toContain("It starts by itself once it has a Done when and a kind of work.");
  });

  test("takes the place of the word in the head, and says the time once", () => {
    const timed = card("t1@harbor", { title: "The map", goal: "g", doneWhen: "d", kind: "small", mode, column: "ready", start: { state: "timed", starts: inMinutes(11), hold: "time" } });
    const html = sheet(timed, "open");
    expect(html).not.toContain("says-self");
    expect(textOf(html).split("It starts by itself in 11 min.").length).toBe(2);
    expect(textOf(html)).toContain("Kind of work: small.");
  });

  test("cannot be turned on in a closed Project, which can be opened there", () => {
    expect(pressed(sheet(raw, "closed"))).toEqual(["true", "false off"]);
    expect(textOf(sheet(raw, "closed"))).toContain("harbor is closed for autonomous cards. |Open harbor|");
    expect(textOf(sheet(raw, "unowned"))).toContain("harbor has no Agent, so its cards stay guided.");
  });

  test("can be turned back also where the Project was closed since", () => {
    expect(pressed(sheet(asks, "closed"))).toEqual(["false", "true"]);
  });

  test("is not there with an older kalfa, nor where no hand can mark the card", () => {
    expect(sheet(raw, "none")).not.toContain("mode-line");
    expect(sheet({ ...raw, later: true }, "open")).not.toContain("mode-line");
    expect(sheet({ ...raw, column: "work" }, "open")).not.toContain("mode-line");
  });
});

describe("the question of the sort", () => {
  const asks = card("r2@harbor", { mode, needs: ["doneWhen"], asks: "What counts as late?" });
  const answer = (html: string) => /<button class="btn primary"[^>]*>/.exec(html)![0];

  test("has a field for the answer, which cannot go while it is empty", () => {
    const html = sheet(asks, "open");
    expect(textOf(html)).toContain("It needs one answer from you: what counts as late?");
    expect(html).toContain("answer-field");
    expect(answer(html)).toContain("disabled");
    expect(answer(sheet(asks, "open", { as: "answer", typed: "one hour" }))).not.toContain("disabled");
    expect(sheet(asks, "open", { as: "answer", typed: "one hour" })).toContain(">one hour</textarea>");
  });

  test("is not there on a card that asks nothing", () => {
    expect(sheet({ ...asks, asks: undefined }, "open")).not.toContain("answer-field");
  });
});
