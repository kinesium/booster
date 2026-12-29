import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test, vi } from "vitest";
import { ConversationList } from "./ConversationList";
import { session } from "./fixtures";
import { PromptBar } from "./PromptBar";

const nothing = vi.fn();
const text = (html: string) => html.replace(/<[^>]+>/g, "|").split("|").filter(Boolean);
const named = (id: string, name: string) => ({ ...session(`${id}:idle`), name, started: new Date().toISOString() });

describe("the list of conversations", () => {
  const list = [named("fan", "The fan at night"), { ...named("crew", "The crew list"), stopped: { at: "", asleep: true } }];
  const draw = (current: string | null, closed?: number, renaming: string | null = null) =>
    renderToStaticMarkup(<ConversationList list={list} current={current} closed={closed} now={new Date()} renaming={renaming} onRenamed={nothing} onNew={nothing} onOpen={nothing} onMenu={nothing} onClosed={nothing} onLeave={nothing} />);

  test("the way to a new one, a line for each, and the way to the closed ones", () => {
    const words = text(draw("fan", 14));
    expect(words[0]).toBe("New conversation");
    expect(words[1]).toMatch(/\+Shift\+K$/);
    expect(words.slice(2).filter((w) => w !== "now")).toEqual(["Today", "The fan at night", "The crew list", "Closed", "14"]);
    expect(text(draw("fan")).pop()).toBe("Closed");
  });
  test("the one on the screen is marked, or the new one at the prompt bar", () => {
    expect(draw("fan").match(/aria-current="true"[^>]*title="([^"]*)"/)?.[1]).toBe("The fan at night");
    expect(draw(null)).toMatch(/class="new-row"[^>]*aria-current="true"/);
  });
  test("one that sleeps has the moon", () => expect(draw(null)).toMatch(/aria-label="asleep"><svg/));
  test("a rename is a field in its line", () => expect(draw("fan", 0, "crew").match(/<input[^>]*value="([^"]*)"/)?.[1]).toBe("The crew list"));
});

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
