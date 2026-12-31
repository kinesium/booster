import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { session } from "./fixtures";
import { SleepStrip } from "./SleepStrip";

const asleep = { ...session("m@infra:idle"), title: "Lost mail", stopped: { at: "", asleep: true } };
const draw = (words = new Map<string, string>()) => renderToStaticMarkup(<SleepStrip handle={null} session={asleep} words={words} onWords={async () => {}} />);

test("a session that sleeps says how it wakes", () => {
  expect(draw()).toContain("It sleeps. Your next words wake it.");
  expect(draw()).toContain("Your next words to Lost mail");
});

test("words that were typed and not sent are there again", () => {
  expect(draw(new Map([[asleep.id, "and by day?"]]))).toContain("and by day?");
});
