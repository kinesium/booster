import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { session } from "./fixtures";
import { SessionMark } from "./SessionMark";
import type { MarkOfSession } from "./tree";

const marks = new Map<string, MarkOfSession>([
  ["w", { kind: "worker", for: { project: "ledger", asker: "ledger" }, state: "paused" }],
  ["m", { kind: "main", agent: "harbor", project: "harbor", state: "working" }],
]);
const drawn = (id: string) => renderToStaticMarkup(<SessionMark session={session(`${id}@harbor:idle`)} marks={marks} />);

test("a session has the mark of its row, a main one that of its Agent, and one that the tree does not have its state alone", () => {
  expect(drawn("w")).toMatch(/^<span class="kind worker"><i [^>]*title="Worker for ledger">.*<span class="state paused"/);
  expect(drawn("m")).toMatch(/^<span class="tile lit small">.*>ha<\/span><span class="state working"/);
  expect(drawn("new")).toMatch(/^<span class="state idle"/);
});
