import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { KalfaBuildFace } from "./KalfaBuildFace";

const face = (passes: boolean) => renderToStaticMarkup(<KalfaBuildFace words={{ title: "kalfa fffffff did not hold", why: ["kalfa abcdef1 runs on."], fault: "it wrote", passes }} onLeave={() => {}} />);

test("what became of kalfa stands until it is closed, and a word that passes has no button", () => {
  expect(face(false)).toContain('<p class="why not">it wrote</p>');
  expect(face(false).match(/<button/g)).toHaveLength(1);
  expect(face(true)).not.toContain("<button");
});
