import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { WindowFrame, type FrameState } from "./frame";
import { Strip, type VersionSign } from "./Strip";

const nothing = () => {};
const strip = (state: Partial<FrameState>, name = "booster", version?: VersionSign, update?: { number: string; onOpen(): void }) => {
  const frame = new WindowFrame();
  frame.take({ n: 1, own: false, glass: true, round: true, maximized: false, ...state });
  const actions = { minimize: nothing, toggleMaximize: nothing, close: nothing, windowMenu: nothing };
  return renderToStaticMarkup(<Strip name={name} frame={frame} actions={actions} island={null} ways={null} version={version} update={update} children={null} />);
};
const start = (state: Partial<FrameState>) => strip(state).match(/<div class="start on-glass"[^>]*>/)?.[0];

test("the strip begins beside the buttons of the system where these are on the page", () => {
  expect(start({ systemKeys: 78 })).toBe('<div class="start on-glass" style="padding-left:94px">');
});

test("the strip begins at its own place where the system has no buttons on the page", () => {
  expect(start({})).toBe('<div class="start on-glass">');
});

test("the strip says the name of the window", () => {
  expect(strip({}, "harbour <fix>")).toContain('<span class="name">harbour &lt;fix&gt;</span>');
});

test("the version that runs stands under the name, with its tip, and a new one keeps its own sign", () => {
  const page = strip({}, "booster", { short: "60022a6 · dev", tip: "booster 60022a6 · dev\nIt is a build of develop.", onOpen: nothing }, { number: "1f3c9e2", onOpen: nothing });
  expect(page).toContain('<span class="name">booster</span><span class="version">60022a6 · dev</span></button>');
  expect(page.match(/title="booster 60022a6 · dev\nIt is a build of develop\."/g)).toHaveLength(2);
  expect(page).toMatch(/<button class="new-version"[^>]*>1f3c9e2<\/button>/);
});
