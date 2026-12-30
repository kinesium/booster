import { describe, expect, test } from "vitest";
import { changedTab, droppedTab, editedTab, newTabAt, newTabName, noNewTabs, openedTab, type NewTabs } from "./newTabs";

const row = (t: NewTabs) => t.list.map((n) => (n.key === newTabAt(t, null).key ? `${newTabName(n)}*` : newTabName(n)));
const writes = (t: NewTabs, text: string) => editedTab(t, null, newTabAt(t, null).key, { text });

describe("the tabs that have not begun", () => {
  test("the bar has an empty one, which is not kept before the Operator writes in it", () => {
    expect(newTabAt(noNewTabs, "pi")).toMatchObject({ text: "", kind: "pi", folder: null, sent: null });
    expect(row(noNewTabs)).toEqual([]);
    const written = writes(noNewTabs, "Why?");
    expect(newTabAt(written, null).key).toBe(newTabAt(noNewTabs, null).key);
    expect(row(written)).toEqual(["Why?*"]);
  });
  test("each one that is opened comes beside the others, also beside an empty one", () => {
    const two = openedTab(noNewTabs, true, null);
    expect(row(two)).toEqual(["New tab", "New tab*"]);
    expect(row(openedTab(two, true, null))).toEqual(["New tab", "New tab", "New tab*"]);
    expect(row(openedTab(noNewTabs, false, null))).toEqual(["New tab*"]);
  });
  test("each keeps its own words and folder", () => {
    const ferry = { dir: "/work/ferry-web" };
    const two = writes(openedTab(writes(noNewTabs, "Widen the pier\nby a metre"), true, "pi", ferry), "Mend the page");
    expect(row(two)).toEqual(["Widen the pier", "Mend the page*"]);
    expect(two.list.map((n) => n.folder)).toEqual([null, ferry]);
    expect(newTabAt({ ...two, at: two.list[0].key }, null).text).toBe("Widen the pier\nby a metre");
  });
  test("a close shows the one in its place, and no key comes twice", () => {
    const three = ["a", "b", "c"].reduce((t, text) => writes(openedTab(t, false, null), text), noNewTabs);
    const middle = { ...three, at: three.list[1].key };
    expect(row(droppedTab(middle, middle.at))).toEqual(["a", "c*"]);
    expect(row(droppedTab(three, three.at))).toEqual(["a", "b*"]);
    expect(row(droppedTab(three, three.list[0].key))).toEqual(["b", "c*"]);
    const none = three.list.reduce((t, n) => droppedTab(t, n.key), three);
    expect(three.list.map((n) => n.key)).not.toContain(newTabAt(none, null).key);
  });
  test("an answer to one that was closed in the meantime brings nothing back", () => {
    const one = writes(noNewTabs, "a");
    expect(row(changedTab(droppedTab(one, one.at), one.at, { fault: "no" }))).toEqual([]);
  });
});
