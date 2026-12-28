import { expect, test } from "vitest";
import { cutAway, giveBack } from "./mapMotion";

const parts = () => [{ style: {} }, { style: {} }] as unknown as HTMLElement[];

test("a row's words go out of sight without their visibility, which WebKitGTK does not draw again when it comes back", () => {
  const row = parts();
  cutAway(row);
  for (const { style } of row) expect(style).toEqual({ clipPath: "inset(50%)" });
  giveBack(row);
  for (const { style } of row) expect(style).toEqual({ clipPath: "" });
});
