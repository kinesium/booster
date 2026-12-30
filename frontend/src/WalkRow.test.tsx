import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import type { WalkUse } from "./useWalk";
import { EarlierWalks, WalkRow } from "./WalkRow";
import type { KeptWalk, WalkState } from "./walk/walk";

const none = () => {};
const work = { commit: "c3", title: "a bell", when: "2026-12-30T10:00:00Z", files: 1, added: 1, removed: 0 };
const state: WalkState = { work, state: "ready", voices: [] };
const lock: KeptWalk = { commit: "c2", title: "Who may come in", work: "a lock on the door", when: "2026-12-29T10:00:00Z" };
const door: KeptWalk = { commit: "c1", title: "How the door opens", work: "a door", when: "2026-12-28T10:00:00Z" };
const showing = (commit: string) => ({ commit }) as WalkUse["showing"];
const useOf = (more: Partial<WalkUse>): WalkUse => ({ state, earlier: [], showing: null, make: none, stop: none, play: none, leave: none, ...more });

describe("the walks under Changes", () => {
  test("the row says Go on only for the walk of the last work", () => {
    expect(renderToStaticMarkup(<WalkRow walk={useOf({})} />)).toContain("Walk me through it");
    expect(renderToStaticMarkup(<WalkRow walk={useOf({ showing: showing("c3") })} />)).toContain("Go on with the walk");
    expect(renderToStaticMarkup(<WalkRow walk={useOf({ showing: showing("c2") })} />)).toContain("Walk me through it");
  });

  test("the earlier ones have their own titles, in the order of the core, and the one that plays is marked", () => {
    const html = renderToStaticMarkup(<EarlierWalks walk={useOf({ earlier: [lock, door], showing: showing("c1") })} />);
    expect([...html.matchAll(/class="name">([^<]*)/g)].map((m) => m[1])).toEqual([lock.title, door.title]);
    expect([...html.matchAll(/aria-current="(\w+)"/g)].map((m) => m[1])).toEqual(["false", "true"]);
    expect(html).toContain("Through: a lock on the door");
  });

  test("with none there is no heading either", () => {
    expect(renderToStaticMarkup(<EarlierWalks walk={useOf({})} />)).toBe("");
  });
});
