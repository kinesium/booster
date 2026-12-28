import { describe, expect, test } from "vitest";
import type { UpdateView, VersionNews } from "./core";
import { askedAfter, askedNow, fellWords, isAnother, signOfUpdate, updatedWord, updateWords, versionRows } from "./update";

const page = "https://github.com/pier/booster/releases/tag/v0.4.2";
const now = new Date("2026-12-28T15:00:00");
const release: UpdateView = { number: "0.4.1", looks: true, looking: false };
const newer: UpdateView = { ...release, new: { number: "0.4.2", page, left: false, byItself: true }, before: { number: "0.4.0" } };
const localBuild: UpdateView = { ...newer, number: undefined, commit: "60022a6d0c5b", new: { ...newer.new!, byItself: false }, before: {} };
const refused = { way: "new", why: "it cannot read the files", at: "2026-12-28T14:00:00Z" } as const;

test("the number stands beside the name only for a release that this machine did not leave", () => {
  expect(signOfUpdate(release)).toBeNull();
  expect(signOfUpdate(newer)).toBe("0.4.2");
  expect(signOfUpdate({ ...newer, new: { ...newer.new!, left: true } })).toBeNull();
});

describe("the island", () => {
  test("offers a new release, and says that it comes by itself only where it does", () => {
    const w = updateWords(newer, null, 19)!;
    expect(w).toMatchObject({ here: "0.4.1, this one", there: "0.4.2", lit: "there", runs: false, title: "booster 0.4.2 is here", page, click: "new", first: "Update now", away: "Later" });
    expect(w.why).toEqual(["Comes by itself once you are away for 5 minutes.", "All 19 sessions work on."]);
    const ofLocal = updateWords(localBuild, null, 1)!;
    expect(ofLocal.here).toBe("this local build");
    expect(ofLocal.why).toEqual(["Your session works on."]);
    expect(updateWords(localBuild, null, 0)!.why).toEqual([]);
  });

  test("has nothing to say with no newer release", () => expect(updateWords(release, null, 3)).toBeNull());

  test("says that it comes from the click on, also before the core says it", () => {
    for (const view of [newer, { ...newer, goes: "new" as const }]) expect(updateWords(view, { way: "new" }, 2)).toMatchObject({ runs: true, title: "booster 0.4.2 comes", away: "Close" });
    expect(updateWords({ ...newer, goes: "new" }, null, 2)!.click).toBeUndefined();
  });

  test("says that the version before comes back, with its number where it says one", () => {
    expect(updateWords(newer, { way: "back" }, 2)).toMatchObject({ there: "0.4.0", title: "booster 0.4.0 comes back" });
    expect(updateWords(localBuild, { way: "back" }, 2)).toMatchObject({ there: "the version before", title: "The version before comes back" });
  });

  test("says why it did not take over, and nothing of a try from before the click", () => {
    const view = { ...newer, refused };
    expect(updateWords(view, { way: "new" }, 2)).toMatchObject({ title: "booster 0.4.2 did not take over", fault: "it cannot read the files", lit: "here", click: "new", first: "Try again" });
    expect(updateWords(view, { way: "new", refusedBefore: refused.at }, 2)!.runs).toBe(true);
    expect(updateWords(view, null, 2)!.title).toBe("booster 0.4.2 is here");
    expect(updateWords(newer, { way: "back", fault: "the core is away" }, 2)).toMatchObject({ title: "booster 0.4.0 did not take over", fault: "the core is away", away: "Close" });
    expect(updateWords(newer, { way: "back", fault: "the core is away" }, 2)!.click).toBeUndefined();
  });
});

test("a click ends with the takeover, also when the new version fell and this one runs again", () => {
  const goes: UpdateView = { ...newer, goes: "new" };
  const fell: UpdateView = { ...newer, news: { is: "fell", number: "0.4.2", at: "2026-12-28T15:00:00Z" } };
  const click = askedNow("new", newer);
  expect(askedAfter(click, newer)).toBe(click); // the core did not say yet that it goes on
  const onItsWay = askedAfter(click, goes)!;
  expect(askedAfter(onItsWay, goes)).toBe(onItsWay);
  expect(askedAfter(onItsWay, newer)).toBeNull();
  expect(askedAfter(click, fell)).toBeNull();
  expect(askedAfter(askedNow("new", fell), fell)).not.toBeNull(); // the news are of a try before
  expect(askedAfter(onItsWay, { ...newer, refused })).toBe(onItsWay); // it stays to say why
});

test("the word after an update names the version that runs", () => {
  const news: VersionNews = { is: "came", at: "2026-12-28T14:00:00Z" };
  expect(updatedWord({ ...release, page }, news, 19)).toEqual({ title: "booster is 0.4.1 now", came: "All 19 sessions worked on.", page });
  expect(updatedWord(release, { ...news, is: "back" }, 1)).toMatchObject({ title: "booster is 0.4.1 again", came: "Your session worked on." });
  expect(updatedWord(localBuild, { ...news, is: "back" }, 0)).toMatchObject({ title: "The version before is back", came: "" });
});

test("a version that did not hold is named with the reason", () => {
  const news: VersionNews = { is: "fell", number: "0.4.2", why: "no files", at: "2026-12-28T14:00:00Z" };
  expect(fellWords(release, news)).toMatchObject({ here: "0.4.1, this one", there: "0.4.2", lit: "here", title: "booster 0.4.2 did not hold", why: ["booster 0.4.1 runs again. 0.4.2 does not come again by itself."], fault: "no files", away: "Close" });
  expect(fellWords(localBuild, { ...news, number: undefined })).toMatchObject({ there: "the new version", title: "The new version did not hold", why: ["The version before runs again."] });
});

describe("Settings", () => {
  const rows = (view: UpdateView) => versionRows(view, now);

  test("a build of a checkout has no button", () => expect(rows({ looks: false, looking: false })).toEqual([{ key: "this", name: "A local build of booster", says: expect.stringContaining("does not update itself") }]));

  test("say what the last look found", () => {
    expect(rows(release)[0].says).toBe("It looks for a new release each hour.");
    expect(rows({ ...release, looked: "2026-12-28T14:05:00" })[0].says).toBe("There is no newer one, as of 14:05. It looks each hour.");
    expect(rows({ ...newer, looked: "2026-12-28T14:05:00" })[0].says).toContain("There is a newer one");
    expect(rows({ ...release, looking: true })[0].button).toEqual({ does: "look", text: "Looking…", waits: true });
    expect(rows({ ...release, fault: "GitHub answers 502" })[0].fault).toContain("GitHub answers 502");
  });

  test("have the update and the way back, which wait while one goes on", () => {
    expect(rows(newer).map((r) => r.button)).toEqual([
      { does: "look", text: "Look now" },
      { does: "new", text: "Update now", first: true },
      { does: "back", text: "Go back to 0.4.0" },
    ]);
    expect(rows({ ...newer, goes: "back" }).map((r) => [r.button?.text, r.button?.waits])).toEqual([["Look now", undefined], ["Update now", true], ["It comes back…", true]]);
    expect(rows(localBuild)[2]).toMatchObject({ says: "It is kept on this machine.", button: { text: "Go back" } });
  });

  test("a version that was left is no version before", () => {
    const back = { ...release, before: { number: "0.4.10" } };
    expect(rows(back)[1]).toMatchObject({ name: "The version that was left", says: "0.4.10 is kept on this machine.", button: { does: "back", text: "Take 0.4.10 again" } });
    expect(rows({ ...newer, before: { number: "0.4.2" } }).map((r) => r.key)).toEqual(["this", "new"]);
  });

  test("a release that was left can still be had, and the last fault stands at what it is of", () => {
    const left = rows({ ...newer, new: { ...newer.new!, left: true }, refused });
    expect(left[1]).toMatchObject({ says: expect.stringContaining("does not come by itself"), fault: "It did not take over: it cannot read the files", button: { text: "Update now" } });
    expect(left[2].fault).toBeUndefined();
  });
});

test("a page knows that another version runs than its own", () => {
  expect(isAnother(release, { ...newer, looking: true })).toBe(false);
  expect(isAnother(release, { ...release, number: "0.4.2" })).toBe(true);
  expect(isAnother(localBuild, release)).toBe(true);
});
