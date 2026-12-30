import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { WindowFrame, type FrameState } from "./frame";
import { Strip } from "./Strip";

const nothing = () => {};
const start = (state: Partial<FrameState>) => {
  const frame = new WindowFrame();
  frame.take({ n: 1, own: false, glass: true, round: true, maximized: false, ...state });
  const actions = { minimize: nothing, toggleMaximize: nothing, close: nothing, windowMenu: nothing };
  const html = renderToStaticMarkup(<Strip frame={frame} actions={actions} island={null} ways={null} children={null} />);
  return html.match(/<div class="start on-glass"[^>]*>/)?.[0];
};

test("the strip begins beside the buttons of the system where these are on the page", () => {
  expect(start({ systemKeys: 78 })).toBe('<div class="start on-glass" style="padding-left:94px">');
});

test("the strip begins at its own place where the system has no buttons on the page", () => {
  expect(start({})).toBe('<div class="start on-glass">');
});
