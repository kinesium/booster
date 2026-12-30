import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test, vi } from "vitest";
import { PromptBar } from "./PromptBar";

const nothing = vi.fn();
const text = (html: string) => html.replace(/<[^>]+>/g, "|").split("|").filter(Boolean);

describe("the prompt bar", () => {
  const draw = (more: { text?: string; sent?: boolean; fault?: string }) =>
    renderToStaticMarkup(<PromptBar handle={null} text="" kind="claude" sent={false} fault="" folder="~/Conversations" onText={nothing} onKind={nothing} onBegin={nothing} onOpen={nothing} {...more} />);

  test("asks what to talk about, and says what runs and where", () => {
    expect(draw({})).toContain('placeholder="What do you want to talk about?"');
    expect(text(draw({}))).toEqual(["Claude Code", "pi", "A folder of its own", "Enter", "It gets a folder in ~/Conversations. Tab changes what runs."]);
  });
  test("keeps the words that were sent, which nobody can change now", () => {
    const html = draw({ text: "Why is the sea salt?", sent: true });
    expect(html).not.toContain("<textarea");
    expect(text(html)).toEqual(["Why is the sea salt?", "Claude Code", "pi", "A folder of its own", "starts…", "Esc shows the terminal."]);
  });
  test("a start that did not work leaves the words, with the reason", () => {
    const html = draw({ text: "Why?", fault: "the folder lies in a git repository" });
    expect(html).toMatch(/<textarea[^>]*>Why\?<\/textarea>/);
    expect(html).toContain("It did not start: the folder lies in a git repository");
  });
});
