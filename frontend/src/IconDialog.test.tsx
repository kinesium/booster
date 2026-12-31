import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import type { Icon, ProjectIcon } from "./core";
import { project, session } from "./fixtures";
import { saysOf } from "./IconDialog";
import { isDrawn, marksOf } from "./marks";
import { ProjectMark, ProjectMarks } from "./ProjectMark";
import { agentMenu, sessionMenu } from "./sessionMenu";

const lighthouse: Icon = {
  shows: "a lighthouse",
  shapes: [
    { tone: "ink", d: "M 6 6 L 10 6 L 12 16 L 4 16 Z" },
    { tone: "deep", d: "M 5.5 8 L 10.5 8 L 11 10 L 5 10 Z" },
  ],
};
const harbor = (icon?: Icon) => marksOf([{ ...project("harbor"), mark: { letters: "ha", colour: 0 }, icon }]);
const drawn = (icon?: Icon) =>
  renderToStaticMarkup(
    <ProjectMarks.Provider value={harbor(icon)}>
      <ProjectMark project="harbor" />
    </ProjectMarks.Provider>,
  );

describe("the icon in a mark", () => {
  test("stands in the place of the letters, on the same colour and with the same name", () => {
    const h = drawn(lighthouse);
    expect(h).toContain('title="harbor" role="img" aria-label="harbor"');
    expect(h).toContain("background-color:oklch(0.5 0.125 255)");
    expect(h).toContain('<path class="ink" d="M 6 6 L 10 6 L 12 16 L 4 16 Z"></path><path class="deep"');
    expect(h).toContain('<path class="water"');
    expect(h).not.toContain("ha</span>");
  });
  test("a Project with none has its letters", () => {
    expect(drawn()).toContain(">ha</span>");
  });
  test("one with anything else in it leaves the letters", () => {
    const [ink] = lighthouse.shapes;
    for (const shapes of [[], [{ ...ink, d: 'M 1 1"/><script>' }], [{ ...ink, d: "M 1 1 L url(x) 2 Z" }], [{ ...ink, tone: "red" as never }], [{ ...ink, d: "" }]]) {
      expect(isDrawn({ ...lighthouse, shapes })).toBe(false);
      expect(drawn({ ...lighthouse, shapes })).toContain(">ha</span>");
    }
  });
});

test("the dialog says how the icon stands", () => {
  const at = (more: Partial<ProjectIcon>) => saysOf({ letters: false, commits: 90, days: 30, established: true, state: "none", ...more });
  expect(at({ icon: lighthouse })).toContain("It shows a lighthouse.");
  expect(at({ icon: lighthouse, letters: true })).toContain("The icon that it keeps shows a lighthouse.");
  expect(at({ letters: true })).toContain("An agent can draw");
  expect(at({ letters: true, established: false, commits: 1, days: 1 })).toContain("this one has 1 commit on 1 day.");
  expect(at({ state: "drawing" })).toContain("half a minute");
});

test("the menu of an Agent leads to its icon where it has a Project", () => {
  expect(agentMenu("harbor", "harbor").map((e) => e.command)).toEqual(["open", "icon", "removeAgent"]);
  expect(agentMenu("harbor").map((e) => e.command)).toEqual(["open", "removeAgent"]);
  const main = { ...session("a"), kalfaAgent: "harbor", kalfaRole: "main" as const };
  expect(sessionMenu({ ...main, project: "harbor" }).map((e) => e.command)).toContain("icon");
  expect(sessionMenu(main).map((e) => e.command)).not.toContain("icon");
});
