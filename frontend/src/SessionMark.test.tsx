import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { SessionMark } from "./SessionMark";
import type { MarkOfSession } from "./tree";

const marks = new Map<string, MarkOfSession>([
  ["w", { kind: "worker", for: { project: "ledger", asker: "ledger" }, state: "paused" }],
  ["m", { kind: "main", agent: "harbor", project: "harbor", state: "working" }],
]);
const drawn = (id: string) => renderToStaticMarkup(<SessionMark of={marks.get(id)} none="its state alone" />);

test("a session has the mark of its row, a main one that of its Agent, and one that the tree does not have what stands there else", () => {
  expect(drawn("w")).toMatch(/^<span class="kind worker"><i [^>]*title="Worker for ledger">.*<span class="state paused"/);
  expect(drawn("m")).toMatch(/^<span class="tile lit small">.*>ha<\/span><span class="state working"/);
  expect(drawn("new")).toBe("its state alone");
});
