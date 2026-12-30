import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { sectionsOf } from "./everywhere";
import { finished, project, session } from "./fixtures";
import { Island } from "./Island";
import { AskFace, DoneFace } from "./IslandFaces";
import { groupsOf } from "./model";
import { placeText } from "./placeText";
import { finishedMenu, sessionMenu } from "./sessionMenu";

const noop = () => {};
const worker = { ...session("w@boats:asks"), name: "Tide tables", kalfaRole: "worker" as const, shortId: "m3e3" };
const main = { ...session("m@boats:idle"), name: "The week", kalfaRole: "main" as const };
const group = groupsOf({ projects: [project("boats")], sessions: [] })[0];
const island = (of: typeof worker | typeof main, lost = false) =>
  renderToStaticMarkup(<Island {...placeText(group, { agent: "harbour", session: of })} tip="" onCopy={noop} onSwitch={noop} rooms={null} waiting={0} waits="" onForYou={noop} sync={null} lost={lost} />);

test("the island has the short id of the session on the screen, as a button of its own that copies it", () => {
  expect(island(worker)).toMatch(/Tide tables<\/span><\/button><button class="short-id"[^>]*title="Copy m3e3[^>]*>m3e3<\/button>/);
  expect(island(main)).not.toContain("short-id");
  expect(island(worker, true)).not.toContain("short-id");
});

test("a question and a word in the island have it beside the name", () => {
  expect(renderToStaticMarkup(<AskFace session={worker} home="/home" more={0} onGo={noop} onLater={noop} />)).toMatch(/Tide tables<\/span><span class="short-id">m3e3</);
  expect(renderToStaticMarkup(<DoneFace session={{ ...finished("a@boats"), name: "Tide tables", shortId: "k7p4" }} />)).toMatch(/Tide tables<\/span><span class="short-id">k7p4<\/span> is done/);
});

test("a session's menu copies it, also a finished one's; without one there is nothing to copy", () => {
  expect(sessionMenu(worker).map((e) => e.label)).toEqual(["Copy m3e3", "Rename", "Close", "New session in this checkout"]);
  expect(sessionMenu(main).map((e) => e.command)).not.toContain("copyId");
  expect(finishedMenu({ ...finished("a@boats"), shortId: "k7p4" }).map((e) => e.label)).toEqual(["Copy k7p4", "Take away"]);
});

test("Search everywhere shows it first after the name, and finds the session by it", () => {
  const found = (query: string) => sectionsOf({ groups: [], sessions: [worker, main], settings: [], cards: [], actions: [], files: null }, query, "sessions").flatMap((s) => s.rows.map((r) => [r.label, r.where]));
  expect(found("")).toEqual([["Tide tables", "m3e3, boats, waits for you"], ["The week", "boats, idle"]]);
  expect(found("m3e3")).toEqual([["Tide tables", "m3e3, boats, waits for you"]]);
});
