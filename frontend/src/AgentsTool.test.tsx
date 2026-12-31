import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, test } from "vitest";
import { AgentsTool, hasRow } from "./AgentsTool";
import type { TreeLook } from "./arrange";
import type { AgentsTree, Core, Offer, PauseState, Project, Session, WaitingResult } from "./core";
import { agent, over, overviewTask, past, project, result, session, shell, tree as shown } from "./fixtures";
import type { FrameOf } from "./Slots";
import { ProjectMarks } from "./ProjectMark";
import { projectGroup, treeView } from "./tree";

const frame: FrameOf = { side: "left", onFold() {}, onMove() {} } as unknown as FrameOf;
const core = {} as Core;
const nothing = () => {};

const live: Session[] = [
  { ...session("m@infra:idle"), title: "Mail reports", kalfaAgent: "infra", kalfaRole: "main" },
  { ...session("w@infra:waiting"), title: "DMARC reports", kalfaRole: "worker", startedBy: "m" },
  { ...session("y@doma:idle"), title: "Old grafana" },
  { ...session("f:idle"), title: "Draft" },
];
const tree: AgentsTree = {
  agents: [
    {
      name: "infra", store: "h/o/infra", systems: ["kluster"], main: "m", workers: [{ id: "w", role: "worker", started: [] }],
      threads: [{ id: "r1", summary: "raise the limit", from: { agent: "work" }, to: "infra", status: "open", hops: 1, last: { verb: "new", by: "work", at: "" }, workers: [] }],
      yours: [{ id: "y", started: [] }], repositories: [{ key: "h/o/infra", project: "infra", dir: "/p/infra" }, { key: "h/o/charts" }], activity: [],
    },
    { name: "finki", systems: [], workers: [], threads: [], yours: [], repositories: [], activity: [] },
  ],
  folders: [{ id: "f", started: [] }], activity: [], readAt: "", problems: ["a thread file is bad"], errors: [],
};

type More = { live?: Session[]; results?: WaitingResult[]; renaming?: string; opening?: string[]; offers?: Offer[]; past?: boolean; pastSession?: string; projects?: Project[]; onScreen?: string; look?: Partial<TreeLook>; pause?: PauseState };
const allOpenBut = (t: AgentsTree | null, shut: string[] = [], projects: Project[] = []): TreeLook => ({
  turnedByHand: new Set([...(t?.agents.map((a) => a.name) ?? []), ...projects.map((p) => projectGroup(p.name))].filter((group) => !shut.includes(group))),
  resting: new Set(),
});
const html = (...of: Parameters<typeof tool>) => renderToStaticMarkup(tool(...of));
const tool = (t: AgentsTree | null, folded: string[] = [], current: string | null = null, error = "", more: More = {}) => (
  <AgentsTool
    frame={frame} core={core} tree={t} view={t && treeView(t, more.live ?? live, more.projects)} error={error} live={more.live ?? live} results={more.results ?? []} cards={[]} pause={more.pause} home="/home/me" place={null} forYou={2} onPlace={nothing} current={current} look={{ ...allOpenBut(t, folded, more.projects), ...more.look }} onTurned={nothing} onFoot={nothing} onMoveAgent={nothing} onHideAgent={nothing} rising={new Map()} covered={false} onMap={nothing}
    wantsKeys={false} onKeysTaken={nothing} onLeave={nothing} onSession={nothing} onOpenAgent={nothing} opening={new Set(more.opening)}
    renaming={more.renaming ?? null} onRenamed={nothing} onMenu={nothing} onAgentMenu={nothing} onNewAgent={nothing} onMakeAgent={nothing} past={more.past ?? false} onPast={nothing} pastSession={more.pastSession ?? null} onPastSession={nothing} onAllPast={nothing} onRepository={nothing} offers={more.offers ?? []} onOffer={nothing} onProjects={nothing} onProject={nothing} onNewIn={nothing} onScreen={more.onScreen ?? null} onRefresh={nothing}
  />
  );
test("New Agent stands in the header, also with nothing in the tree, where it is the first way on", () => {
  const empty = html({ ...tree, agents: [], folders: [], problems: [] });
  expect(empty).toContain('title="New Agent"');
  expect(empty).not.toContain("every group");
  expect(empty).toMatch(/class="btn primary"[^>]*>New Agent</);
  expect(html(tree)).toContain('title="New Agent"');
});

/** The texts on the screen, in their order, without the letters that stand where an Agent has no mark. */
const says = (h: string) => h.replace(/<span class="(?:visually-hidden|pmark plain)"[^>]*>[^<]*<\/span>/g, "").replace(/<[^>]+>/g, "|").replace(/&#x27;/g, "'").split("|").map((t) => t.trim()).filter(Boolean);

describe("the Agents tree", () => {
  test("a group: its header with its main session, the workers, the Operator's own sessions, the repositories", () => {
    const text = says(html(tree));
    expect(text.slice(text.indexOf("infra"), text.indexOf("finki"))).toEqual(["infra", "Mail reports", "DMARC reports", "waits for you", "Old grafana", "doma", "its turn has ended", "infra", "charts"]);
    expect(text.slice(text.indexOf("finki"))).toEqual(["finki", "no store", "a thread file is bad", "Read again"]);
  });

  test("in a pause a stopped session has two bars, and one that still ends a command names it", () => {
    const [main, worker] = live;
    const at = (s: Session, state: string, more: Partial<Session> = {}): Session => ({ ...s, shown: undefined, status: { state, since: "" } as Session["status"], ...more });
    const now = [at(main, "idle"), at(worker, "working", { tool: { name: "Bash", detail: "npm test", since: "" } }), ...live.slice(2)];
    const paused = html(tree, [], null, "", { live: now, pause: { since: "", stopped: [main.id, worker.id] } });
    expect(paused.match(/class="state paused"/g)).toHaveLength(1);
    expect(says(paused)).toContain("ends npm test");
    const goesOn = html(tree, [], null, "", { live: now });
    expect(goesOn).not.toContain("state paused");
    expect(says(goesOn)).not.toContain("ends npm test");
  });

  test("a session of no Project and no Agent is no part of it", () => {
    const text = says(html(tree));
    expect(text).not.toContain("Draft");
    expect(text.slice(0, 5)).toEqual(["Agents", "Map", "Board", "2 for you", "Overview"]);
  });

  test("a worker, an orchestrator, and a request session have the short id of their work beside the name; a main one and an older kalfa's have none", () => {
    const more = {
      live: [{ ...live[0] }, { ...live[1], shortId: "m3e3" }, { ...session("o@infra:working"), title: "The move", kalfaRole: "orchestrator" as const, shortId: "k7p4" }, { ...session("q@infra:working"), title: "Limits", kalfaRole: "request" as const, shortId: "b5c6" }],
    };
    const [infra] = tree.agents;
    const t = {
      ...tree, folders: [],
      agents: [{ ...infra, yours: [], orchestrators: [{ id: "o", role: "orchestrator" as const, started: [], sent: [] }], threads: [{ ...infra.threads[0], session: "q" }] }],
    };
    const text = says(html(t, [], null, "", more)).join(" ");
    for (const named of ["DMARC reports m3e3", "The move k7p4", "Limits b5c6"]) expect(text).toContain(named);
    expect(text.match(/\b[a-z]\d[a-z]\d\b/g)).toHaveLength(3);
    const older = { live: more.live.map((s) => ({ ...s, shortId: undefined })) };
    expect(html(t, [], null, "", older)).not.toContain("short-id");
  });

  test("a session whose work another machine has: the sign of a machine and its name, and still amber when it asks", () => {
    const moved = { to: "macbook", session: { host: "booster", id: "w" } };
    const at = (state: string) => {
      const worker = { ...tree.agents[0].workers[0], task: overviewTask("feat-dmarc", { moved }) };
      return html({ ...tree, agents: [{ ...tree.agents[0], workers: [worker] }] }, [], null, "", { live: live.map((s) => (s.id === "w" ? { ...session(`w@infra:${state}`), title: "DMARC reports", kalfaRole: "worker" as const } : s)) });
    };
    expect(at("idle")).toMatch(/class="gr[^"]* moved"[^]*?class="state idle"[^]*?DMARC reports[^]*?<svg[^>]*gaway[^]*?on macbook/);
    expect(at("waiting")).toMatch(/class="gr[^"]* waits moved"/);
    expect(says(at("waiting")).join("|")).toContain("DMARC reports|on macbook|waits for you");
  });

  test("a shut group counts its rows that ask and work, since an open one shows them", () => {
    const text = says(html(tree, ["infra"]));
    expect(text.slice(text.indexOf("infra"), text.indexOf("finki"))).toEqual(["infra", "1", "Mail reports"]);
    expect(html(tree, ["infra"])).toContain('aria-label="1 asks"');
    expect(html(tree)).not.toContain('class="counts"');
  });

  test("a question in a last text and a background task: the mark, the count, and the line below the name", () => {
    const at = (w: string, q = "q@infra:idle") => {
      const sessions = live.map((s) => (s.id === "w" ? { ...s, status: undefined, ...session(`w@infra:${w}`), title: "DMARC reports" } : s));
      const thread = { ...tree.agents[0].threads[0], session: "q" };
      return html({ ...tree, agents: [{ ...tree.agents[0], threads: [thread] }] }, [], null, "", { live: [...sessions, { ...session(q), title: "Limits" }] });
    };
    expect(at("asks")).toMatch(/class="gr waits[^]*?class="state waiting"[^]*?DMARC reports/);
    expect(says(at("asks")).join("|")).toContain("DMARC reports|Merge it?");
    expect(at("background")).toMatch(/class="state background"[^]*?DMARC reports[^]*?1 task runs on/);
    const main = (state: string, folded: string[]) => says(html(tree, folded, null, "", { live: [{ ...session(`m@infra:${state}`), title: "Mail reports" }] })).join(" ");
    expect(main("background", [])).toContain("infra Mail reports 1 task");
    expect(main("background", ["infra"])).toContain("infra Mail reports 1 task");
    expect(main("waiting", [])).toContain("infra waits for you");
    expect(main("asks", ["infra"])).toContain("infra Merge it?");
    expect(says(at("idle", "q@infra:asks")).join("|")).toContain("Limits|Merge it?");
    expect(says(at("idle", "q@infra:background"))).toContain("1 task runs on");
    expect(says(at("idle"))).not.toContain("Merge it?");
  });

  test("the header of an Agent with no main session says that none runs, and that a click starts one", () => {
    const none = live.filter((s) => s.id !== "m");
    const head = (opening: string[]) => {
      const text = says(html(tree, [], null, "", { live: none, opening }));
      return text[text.indexOf("infra") + 1];
    };
    expect(head([])).toBe("no main session runs");
    expect(head(["infra"])).toBe("its main session starts");
  });

  describe("the recent past sessions", () => {
    const quay = agent("quay", { past: { sessions: [past("a@quay", { label: "Count the crates", result: "all counted", verdict: "holds" }), past("b@quay", { label: "Paint the crane" })], all: 12 } });
    const h = html(shown([quay]), [], null, "", { live: [], past: true, pastSession: "b" });

    test("stand under a heading that leads to all of their Agent, with what came of each and when", () => {
      const text = says(h);
      expect(text.slice(text.indexOf("Past"), text.indexOf("Past") + 4)).toEqual(["Past", "12 in all", "Count the crates", "all counted"]);
      expect(text).toContain("All past sessions");
      expect(h).toContain('title="All past sessions of quay"');
    });
    test("are rows for the keys and the card, and the open one is marked", () => {
      expect(h.match(/data-card="p:\w+"/g)).toEqual(['data-card="p:a"', 'data-card="p:b"']);
      expect(h).toMatch(/class="gr past d1 last here" aria-current="true" data-nav="true" data-card="p:b"/);
    });
    test("fold with their group", () => expect(says(html(shown([quay]), ["quay"], null, "", { live: [], past: true }))).not.toContain("Count the crates"));
    test("leave the tree as it was while they are off", () => {
      const off = says(html(shown([agent("quay")]), [], null, "", { live: [] }));
      expect(off).not.toContain("All past sessions");
      expect(off).not.toContain("Past");
    });
  });

  describe("an Agent with no session at all", () => {
    const group = (a: AgentsTree["agents"][number], more: More = {}, folded: string[] = []) => /<section class="ag-group[^]*?<\/section>/.exec(html(shown([a]), folded, null, "", { live: [], ...more }))![0];
    /** What a screen reader gets and the eye does not. */
    const hidden = (h: string) => [...h.matchAll(/class="visually-hidden">([^<]*)/g)].map((m) => m[1]);

    test("is one line: its name, with a word only for what is out of the ordinary", () => {
      const h = group(agent("quay"));
      expect(says(h)).toEqual(["quay"]);
      expect(hidden(h)).toEqual(["no main session runs"]);
      expect(h).toContain('data-card="a:quay"');
      expect(says(group(agent("quay"), { opening: ["quay"] }))).toEqual(["quay", "starts"]);
      expect(says(group(agent("quay"), { results: [result("a@quay")] }))).toEqual(["quay"]);
      expect(hidden(group(agent("quay"), { results: [result("a@quay")] }))).toEqual(["no main session runs", "1 result waits"]);
    });

    test("has nothing to fold, unless it names several repositories", () => {
      expect(group(agent("quay"))).not.toMatch(/aria-expanded|gfold/);
      const two = agent("quay", { repositories: [...agent("quay").repositories, { key: "h/o/pier", project: "pier", dir: "/p/pier" }] });
      expect(says(group(two))).toEqual(["quay", "quay", "pier"]);
      expect(group(two)).toMatch(/aria-expanded="true"[^]*gfold/);
      expect(says(group(two, {}, ["quay"]))).toEqual(["quay"]);
    });

    test("says more on a second line once a session stands under it", () => {
      const y = session("y@quay:idle");
      const h = group(agent("quay", { yours: [{ id: "y", started: [] }] }), { live: [{ ...y, title: "Ports" }] });
      expect(says(h)).toEqual(["quay", "no main session runs", "Ports", "its turn has ended"]);
      expect(h).toMatch(/class="tile"/); // no state in the corner of the mark
      expect(html(tree)).toMatch(/class="tile lit"/);
    });
  });

  test("the one repository of an Agent is a button in its header, and several are the group's last line", () => {
    const h = html(shown([agent("quay"), tree.agents[0]]));
    expect(h.match(/class="grepo"[^>]*/g)).toEqual([expect.stringContaining('title="Open quay in the code room" aria-label="Open quay in the code room"')]);
    expect([...h.matchAll(/class="rp"[^>]*>([^<]*)/g)].map((m) => m[1])).toEqual(["infra", "charts"]);
    const bad = html(shown([agent("quay", { repositories: [{ key: "h/o/quay" }] })]));
    expect(bad).toMatch(/class="grepo"[^>]*disabled="" title="h\/o\/quay is not a Project in booster"/);
  });

  test("a repository that is no Project here leads to its offer, and so does the header of an Agent whose store is one", () => {
    const away = agent("harbour", { repositories: [{ key: "h/o/harbour" }] });
    const offers: Offer[] = [{ key: "h/o/harbour", agents: ["harbour"] }];
    const offered = html(shown([away]), [], null, "", { offers });
    expect(says(offered)).toContain("clone or add");
    expect(offered).toMatch(/class="visually-hidden">its repository is not here</);
    expect(offered).toMatch(/class="grepo offered"[^>]*title="h\/o\/harbour is not here: clone or add it"/);
    const several = html(shown([{ ...away, repositories: [...away.repositories, { key: "h/o/pier" }] }]), [], null, "", { offers });
    expect(several).toMatch(/class="rp offered"[^>]*title="h\/o\/harbour is not here: clone or add it"/);
    expect(says(offered)).toContain("Clone or add 1 missing repository");
    const none = html(shown([away]));
    expect(none).toContain("no main session runs");
    expect(none).toMatch(/class="grepo"[^>]*disabled="" title="h\/o\/harbour is not a Project in booster"/);
    expect(none).not.toContain("not here");
  });

  test("a header has the mark of the Agent's Project, with its name where the Agent has another", () => {
    const [harbor, quay] = [agent("harbor"), agent("quay", { store: "h/o/pier", repositories: [{ key: "h/o/pier", project: "pier", dir: "/p/pier" }] })];
    const marks = new Map([["harbor", { letters: "ha", colour: 0 }], ["pier", { letters: "pi", colour: 1 }]]);
    const h = renderToStaticMarkup(<ProjectMarks.Provider value={marks}>{tool(shown([harbor, quay, agent("ledger")]))}</ProjectMarks.Provider>);
    const heads = [...h.matchAll(/class="to-main".*?<\/button>/g)].map(([b]) => /<span class="pmark.*?<\/span>/.exec(b)?.[0]);
    expect(heads[0]).toMatch(/title="harbor" aria-hidden="true">ha</);
    expect(heads[1]).toMatch(/title="pier" role="img" aria-label="pier">pi</);
    expect(heads[2]).toBe('<span class="pmark plain" aria-hidden="true">le</span>');
  });

  test("a shut group keeps its header and what it counts", () => {
    const text = says(html(tree, ["infra"]));
    expect(text).toContain("1");
    expect(text).not.toContain("DMARC reports");
    expect(text).not.toContain("Draft");
  });

  test("a session says that a prompt waits for the Operator's text, and not that one waits for its turn", () => {
    const waiting = (id: string, reason: "draft" | "turn") => says(html(tree, [], null, "", { live: live.map((s) => (s.id === id ? { ...s, waiting: { count: 1, reason, first: "look" } } : s)) }));
    expect(waiting("m", "draft").join("|")).toContain("Mail reports|prompt waits");
    expect(waiting("y", "draft").join("|")).toContain("Old grafana|doma|a prompt waits for you");
    expect(waiting("m", "turn")).not.toContain("prompt waits");
  });

  test("a worker whose work is over has no row, until it works again", () => {
    const of = (state: string) => says(html(tree, [], null, "", { live: live.map((s) => (s.id === "w" ? { ...over(`w@infra:${state}`), title: "DMARC reports" } : s)) }));
    expect(of("idle")).not.toContain("DMARC reports");
    expect(of("working")).toContain("DMARC reports");
  });

  describe("a result that waits", () => {
    /** The elements with a mark: their first text, what the mark says and its number. */
    const marks = (results: WaitingResult[], folded: string[] = [], with_ = live) =>
      html(tree, folded, null, "", { live: with_, results })
        .split("data-nav")
        .flatMap((part) => {
          const mark = /class="gresult" title="([^"]*)">.*?<\/svg>(?:<span aria-hidden="true">(\d+)<\/span>)?<span class="visually-hidden">([^<]*)/.exec(part);
          return mark ? [[says(part.slice(part.indexOf(">") + 1))[0], mark[1], mark[2] ?? "", mark[3]].join("|")] : [];
        });

    test("marks the Agent's header, with the number of more than one, also when it is folded", () => {
      expect(marks([result("a@infra:m")])).toEqual(["infra|1 result waits:\nresult a||1 result waits"]);
      const two = [result("a@infra:m"), result("b@infra:m", { text: "<i>b</i>" })];
      const want = ["infra|2 results wait:\nresult a\n&lt;i&gt;b&lt;/i&gt;|2|2 results wait"];
      expect(marks(two)).toEqual(want);
      expect(marks(two, ["infra"])).toEqual(want);
    });

    test("marks the header of an Agent with no main session", () => {
      expect(marks([result("a@infra")], [], live.slice(1))).toEqual(["infra|1 result waits:\nresult a||1 result waits"]);
    });

    test("marks the row of another session too", () => {
      expect(marks([result("a@infra:m"), result("b@infra:y")])).toEqual(["infra|2 results wait:\nresult a\nresult b|2|2 results wait", "Old grafana|1 result waits:\nresult b||1 result waits"]);
    });

    test("marks nothing once the Operator saw it, and stands beside what asks for them", () => {
      expect(marks([result("a@infra:m", { seen: true }), result("b@infra:y", { seen: true })])).toEqual([]);
      const h = html(tree, [], null, "", { results: [result("a@infra:m")] });
      expect(h).toMatch(/class="gside"><span class="gresult"[^]*?<\/span><\/span><span class="gtopic">/);
      expect(html(tree, ["infra"], null, "", { results: [result("a@infra:m")] })).toMatch(/class="gside"><span class="gresult"[^]*?<\/span><span class="counts" role="img" aria-label="1 asks"/);
    });
  });

  describe("an orchestrator", () => {
    const sessions: Session[] = [
      ...live,
      { ...session("o@infra:waiting"), title: "Move the mail", kalfaAgent: "infra", kalfaRole: "orchestrator", startedBy: "m" },
      { ...session("ow@infra:idle"), title: "The mailbox", kalfaAgent: "infra", kalfaRole: "worker", startedBy: "o" },
      { ...session("q@finki:idle"), title: "Ports" },
    ];
    const asked: AgentsTree["agents"][number]["threads"][number] = { ...tree.agents[0].threads[0], id: "r9", summary: "open a port", from: { agent: "infra" }, to: "finki", session: "q" };
    const with_ = (sent = asked): AgentsTree => ({
      ...tree,
      agents: [{ ...tree.agents[0], orchestrators: [{ id: "o", role: "orchestrator", started: [{ id: "ow", role: "worker", started: [] }], sent: ["r9"] }] }, { ...tree.agents[1], threads: [sent] }],
    });
    const show = (t = with_(), more: Parameters<typeof html>[4] = {}, current: string | null = null) => html(t, [], current, "", { live: sessions, ...more });
    const rowWith = (h: string, name: string) => h.split("data-nav").map((part, i, all) => (all[i - 1]?.slice(all[i - 1].lastIndexOf("<")) ?? "") + part).find((part) => part.includes(`>${name}</`))!;

    test("stands over its workers, and the request that it sent is a row at the Agent that does the work", () => {
      const text = says(show());
      expect(text.slice(text.indexOf("DMARC reports"), text.indexOf("Old grafana"))).toEqual(["DMARC reports", "waits for you", "Move the mail", "waits for you", "The mailbox", "its turn has ended"]);
      expect(text.filter((t) => t === "Ports")).toHaveLength(1);
      expect(text.indexOf("Ports")).toBeGreaterThan(text.indexOf("finki"));
    });

    test("at rest has the ring of what waits while its work goes on elsewhere", () => {
      const at = (state: string, sent = ["r9"], started: string[] = [], task?: ReturnType<typeof overviewTask>) => {
        const t = with_();
        const [infra, ...others] = t.agents;
        const agents = [{ ...infra, orchestrators: [{ ...infra.orchestrators![0], task, sent, started: started.map((id) => ({ id, started: [] })) }] }, ...others];
        const live = sessions.map((s) => (s.id === "o" ? { ...s, ...session(`o@infra:${state}`), title: "Move the mail" } : s));
        return /class="state (\w+)"/.exec(rowWith(show({ ...t, agents }, { live }), "Move the mail"))![1];
      };
      expect([at("idle"), at("idle", []), at("idle", [], ["ow"]), at("working"), at("waiting")]).toEqual(["waits", "idle", "waits", "working", "waiting"]);
      expect(at("idle", ["r9"], [], overviewTask("feat-mail", { moved: { to: "macbook", session: { host: "booster", id: "o" } } }))).toBe("idle");
    });

    test("waits in amber, counts in the folded header, and has the mark of a result", () => {
      const h = show(undefined, { results: [result("a@infra:o")] });
      expect(html(with_(), ["infra"], null, "", { live: sessions })).toContain('aria-label="2 ask"');
      expect(rowWith(h, "Move the mail")).toMatch(/^<button[^>]*class="gr lead waits"[^]*state waiting[^]*class="gresult"/);
    });

    test("has a name that can be a field, as a row has", () => {
      expect(show(undefined, { renaming: "o" }).match(/<input[^>]*>/g)).toEqual([expect.stringContaining('value="Move the mail"')]);
      const view = treeView(with_(), sessions);
      expect([hasRow(view, allOpenBut(with_()), "o"), hasRow(view, allOpenBut(with_(), ["infra"]), "o"), hasRow(view, allOpenBut(with_()), "q")]).toEqual([true, false, true]);
    });

    test("gives each row a card of its own", () => {
      const keys = [...show().matchAll(/data-card="([^"]*)"/g)].map((m) => m[1]);
      expect(keys).toEqual(expect.arrayContaining(["s:o", "s:ow", "t:r9"]));
      expect(new Set(keys).size).toBe(keys.length);
    });

    describe("sent a request, whose row", () => {
      test("has the plate, the mark of a result and a name that can be a field, as every row", () => {
        const h = show(undefined, { results: [result("a@finki:q")] }, "q");
        expect(h.match(/aria-current="true"/g)).toHaveLength(1);
        expect(rowWith(h, "Ports")).toMatch(/class="gr lead last here"[^]*class="gresult"/);
        expect(show(undefined, { renaming: "q" }).match(/<input[^>]*>/g)).toEqual([expect.stringContaining('value="Ports"')]);
      });

      test("is in amber while it waits for the Operator's release, also before a session works on it", () => {
        for (const [name, thread] of [["Ports", asked], ["open a port", { ...asked, session: undefined }]] as const) {
          const h = show(with_({ ...thread, waits: "operator" }));
          expect(says(h).filter((t) => t === "waits for your release")).toHaveLength(1);
          expect(rowWith(h, name)).toMatch(/class="gr lead last waits"[^]*class="kind request"[^]*class="state waiting"/);
        }
      });
    });
  });

  test("the mark of a row says the type, the Agent that the work is for, and the state", () => {
    const sessions = [...live, ...["o@infra:working", "q@infra:idle", "t@infra:working"].map((s) => ({ ...session(s), title: `The ${s[0]}` }))];
    const [infra, finki] = tree.agents;
    const t = { ...tree, agents: [{ ...infra, orchestrators: [{ id: "o", role: "orchestrator" as const, started: [], sent: [] }], threads: [{ ...infra.threads[0], from: { agent: "harbor" }, session: "q", workers: [{ id: "t", role: "worker" as const, started: [] }] }] }, finki, agent("harbor")] };
    const marks = new Map([["infra", { letters: "in", colour: 0 }], ["harbor", { letters: "ha", colour: 1 }]]);
    const h = renderToStaticMarkup(<ProjectMarks.Provider value={marks}>{tool(t, [], null, "", { live: sessions })}</ProjectMarks.Provider>);
    const seen = [...h.matchAll(/class="kind (\w+)"><i style="background-color:oklch\([\d. ]+ (\d+)\)[^>]*aria-label="([^"]*)"[^]*?class="state (\w+)"/g)].map((m) => m.slice(1).join(" | "));
    expect(seen).toEqual(["worker | 255 | Worker | waiting", "orchestrator | 255 | Orchestrator | working", "request | 48 | Request for harbor | waits", "worker | 48 | Worker for harbor | working", "yours | 255 | Your own session | idle"]);
  });

  test("only the session on the screen has the plate", () => {
    const h = html(tree, [], "w");
    expect(h.match(/class="gr[^"]* here"/g)).toHaveLength(1);
    expect(h).toMatch(/aria-current="true"[^>]*><span class="kind worker">[^]*?class="state waiting"/);
  });

  test("a repository outside booster cannot open", () => {
    expect(html(tree)).toMatch(/disabled=""[^>]*title="h\/o\/charts is not a Project in booster"/);
  });

  describe("a Project that no Agent owns", () => {
    const lone = [project("infra"), project("pier"), project("crane")];
    const start = { ...session("p@pier:idle"), title: "Paint the pier" };
    const withPier = (more: More = {}, folded: string[] = [], t = tree) => html({ ...t, folders: [...t.folders, { id: "p", started: [] }] }, folded, null, "", { live: [...live, start], projects: lone, ...more });
    const section = (h: string, name: string) => new RegExp(`<section[^>]*aria-label="The Project ${name},[^]*?</section>`).exec(h)?.[0] ?? "";

    test("has a group of its own after the Agents, also with no session", () => {
      const text = says(html(tree, [], null, "", { projects: lone }));
      expect(text.slice(text.indexOf("Projects with no Agent"))).toEqual(["Projects with no Agent", "pier", "crane", "a thread file is bad", "Read again"]);
      expect(text.indexOf("Projects with no Agent")).toBeGreaterThan(text.indexOf("finki"));
    });

    test("holds its sessions, and not those in no Project", () => {
      const text = says(withPier());
      expect(text.slice(text.indexOf("pier"), text.indexOf("a thread file is bad"))).toEqual(["pier", "Paint the pier", "its turn has ended", "crane"]);
    });

    test("has the way to an Agent before the one to a session, and an Agent has none", () => {
      const h = html(tree, [], null, "", { projects: [project("pier")] });
      expect(h.indexOf('aria-label="Make pier an Agent"')).toBeGreaterThan(0);
      expect(h.indexOf('aria-label="Make pier an Agent"')).toBeLessThan(h.indexOf('aria-label="New session in pier"'));
      expect(h.match(/aria-label="Make /g)).toHaveLength(1);
    });

    test("shows with no Agent in kalfa, and with no kalfa", () => {
      const text = says(withPier({}, [], { ...tree, agents: [], problems: [], errors: ["kalfa is not installed"] }));
      expect(text.filter((t) => ["infra", "pier", "crane"].includes(t))).toEqual(["infra", "pier", "crane"]);
      expect(text).toContain("Paint the pier");
      expect(text).not.toContain("No Agents and no Projects yet.");
    });

    test("folds when it has sessions, and has nothing to fold with none", () => {
      const folded = withPier({}, ["project pier"]);
      expect(says(folded)).not.toContain("Paint the pier");
      expect(section(folded, "pier")).toMatch(/aria-expanded="false"/);
      expect(section(folded, "crane")).not.toMatch(/aria-expanded|gfold/);
      const rows = (keys: string[]) => hasRow(treeView({ ...tree, folders: [{ id: "p", started: [] }] }, [start], lone), allOpenBut(null, keys, lone), "p");
      expect([rows([]), rows(["project pier"])]).toEqual([true, false]);
    });

    test("starts a session and opens its code from the header, which is marked while the Project is on the screen", () => {
      const h = section(withPier({ onScreen: "crane" }), "crane");
      expect(h).toContain('aria-label="New session in crane"');
      expect(h).toContain('aria-label="Open crane in the code room"');
      expect(h).toMatch(/class="to-main"[^>]*aria-current="true"/);
      expect(h).toContain('class="visually-hidden">no Agent<');
    });

    test("is a mark at the foot when it is at rest, and stands with its name while it is on the screen", () => {
      const resting = new Set([projectGroup("crane")]);
      const h = withPier({ look: { resting } });
      expect(section(h, "crane")).toBe("");
      expect(says(h)).toContain("1 at rest");
      expect(h).toContain('aria-label="crane, at rest: a Project with no Agent"');
      expect(section(withPier({ look: { resting, lastOnScreen: projectGroup("crane") } }), "crane")).not.toBe("");
      expect(section(withPier({ look: { resting, footOpen: true } }), "crane")).toContain('aria-label="Make crane an Agent"');
    });
  });

  test("with no Agents and no Projects it says so, and leads to the Projects view", () => {
    const text = says(html({ ...tree, agents: [], problems: [] }));
    expect(text).toContain("No Agents and no Projects yet.");
    expect(text).toContain("Open Projects");
  });

  test("a running shell has no row: it is in the Shells view", () => {
    expect(html(tree, [], null, "", { live: [...live, shell("s@infra")] })).toBe(html(tree));
  });

  test("the renamed session has a field in its row, the main one in the header", () => {
    const fields = (id: string) => html(tree, [], null, "", { renaming: id }).match(/<input[^>]*>/g);
    expect(fields("w")).toEqual([expect.stringContaining('value="DMARC reports"')]);
    expect(fields("m")).toEqual([expect.stringContaining('value="Mail reports"')]);
    expect(fields("gone")).toBeNull();
    // A button cannot hold a field.
    expect(html(tree, [], null, "", { renaming: "m" })).not.toMatch(/<button[^>]*>(?:(?!<\/button>).)*<input/);
  });

  test("a session has a row unless its group is folded", () => {
    const all = [...live, { ...session("q@infra:idle"), kalfaRole: "request" as const }];
    const t: AgentsTree = { ...tree, agents: [{ ...tree.agents[0], threads: [{ ...tree.agents[0].threads[0], session: "q" }] }] };
    const rows = (folded: string[]) => all.filter((s) => hasRow(treeView(t, all), allOpenBut(t, folded), s.id)).map((s) => s.id).join("");
    expect(rows([])).toBe("mwyq");
    expect(rows(["infra"])).toBe("m");
    expect(hasRow(null, allOpenBut(null), "m")).toBe(false);
  });

  test("says why there is no tree", () => expect(says(html(null, [], null, "core gone"))).toContain("The Agents cannot be read: core gone"));
});

describe("the foot of the tree", () => {
  const [infra] = tree.agents;
  const hidden = { ...tree, agents: [{ ...infra, hidden: true }, agent("harbor", { main: "h" })] };
  const more = { live: [...live, { ...session("h:idle"), title: "Release 2.4" }] };
  const seen = (look: Partial<TreeLook>, id: string) => hasRow(treeView(hidden, more.live), { ...allOpenBut(hidden), ...look }, id);

  test("a hidden Agent is a mark with its state under the count, which says how many ask; its rows are not there", () => {
    const page = html(hidden, [], null, "", more);
    const text = says(page);
    expect(text.slice(text.indexOf("harbor"), text.indexOf("harbor") + 4)).toEqual(["harbor", "Release 2.4", "1 hidden", "1 asks"]);
    expect(page).toMatch(/class="foot-mark asks"[^>]*aria-label="infra, hidden: waits for you"/);
    expect(text).not.toContain("DMARC reports");
    expect(seen({}, "w")).toBe(false);
  });

  test("opened, it has the group with the way back", () => {
    const page = html(hidden, [], null, "", { ...more, look: { footOpen: true } });
    expect(says(page).join("|")).toMatch(/1 hidden\|1 asks\|infra\|Mail reports\|DMARC reports/);
    expect(page).toContain('title="Show infra again (H)"');
    expect(page).not.toContain("foot-mark");
    expect(seen({ footOpen: true }, "w")).toBe(true);
  });

  test("on the screen it stands in its own place and says that it is hidden, and with no other one there is no foot", () => {
    const page = html(hidden, [], "m", "", { ...more, look: { agentOnScreen: "infra" } });
    expect(says(page).join("|")).toMatch(/infra\|hidden\|Mail reports\|DMARC reports[^]*harbor\|Release 2.4/);
    expect(page).not.toContain("tree-foot");
    expect(seen({ agentOnScreen: "infra" }, "w")).toBe(true);
  });

  test("with none hidden there is no foot, and each Agent can be hidden", () => {
    const page = html(tree);
    expect(page).not.toContain("tree-foot");
    expect(page.match(/title="Hide [a-z]+ at the foot of the tree \(H\)"/g)).toHaveLength(2);
  });

  test("has those at rest too, with what a click on each does not start by itself", () => {
    const t = shown([agent("quay"), agent("harbor", { main: "h" }), agent("ledger", { hidden: true })]);
    const page = html(t, [], null, "", { ...more, look: { resting: new Set(["quay", "harbor"]) } });
    expect(says(page)).toContain("2 at rest, 1 hidden");
    expect([...page.matchAll(/class="foot-mark"[^>]*aria-label="([^"]*)"/g)].map((m) => m[1])).toEqual(["quay, at rest: no main session runs", "harbor, at rest: idle", "ledger, hidden: no session runs"]);
    expect(page).not.toContain('class="ag-group ');
  });
});

describe("one Agent is open", () => {
  const three = shown([agent("harbor", { main: "h", workers: [{ id: "w", role: "worker", started: [] }] }), agent("ledger", { main: "l", yours: [{ id: "y", started: [] }] }), agent("tally", { main: "t" })]);
  const sessions = [session("h@harbor:idle"), { ...session("w@harbor:working"), title: "The arrivals" }, session("l@ledger:asks"), { ...session("y@ledger:waiting"), title: "The rope" }, session("t@tally:idle")];
  const at = (look: Partial<TreeLook>) => html(three, [], null, "", { live: sessions, look: { turnedByHand: new Set(), ...look } });

  test("the one on the screen; each other one is its header with what its main session asks", () => {
    const page = at({ lastOnScreen: "harbor" });
    expect(says(page).join("|")).toMatch(/harbor\|[^|]+\|The arrivals\|works\|ledger\|1\|Merge it\?\|tally/);
    expect(says(page)).not.toContain("The rope");
    expect(page).toMatch(/class="gtopic asks"/);
  });

  test("an arrow opens one more, and one button opens all or goes back to the one on the screen", () => {
    expect(says(at({ lastOnScreen: "harbor", turnedByHand: new Set(["ledger"]) }))).toEqual(expect.arrayContaining(["The arrivals", "The rope"]));
    expect(at({ lastOnScreen: "harbor" })).toContain('title="Open every group"');
    expect(at({ lastOnScreen: "harbor", turnedByHand: new Set(["ledger"]) })).toContain('title="Shut every group but the one on the screen"');
  });
});
