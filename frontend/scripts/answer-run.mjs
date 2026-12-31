import { readFileSync, writeFileSync } from "node:fs";
import { request } from "node:http";
import { agentsScene } from "./agents-scene.mjs";
import { wait } from "./scratch.mjs";

const [folder] = process.argv.slice(2);
if (!folder) throw new Error("usage, after make build: node frontend/scripts/answer-run.mjs <empty folder with a short path>");
const { at, env, base, booster, get, post, isSeen, key, middleOf, mouse, clicks, mainOf, comesUp, startsMain, send, evaluate, shot, until, isTrue, run } = await agentsScene(folder, "answer");

const types = (text) => send("Input.insertText", { text });
const field = (name) => `document.querySelector('.for-you textarea[aria-label="Your answer to The ${name}"]')`;
const rowOf = (name) => `${field(name)}?.closest(".asked")`;
const said = (name) => `${rowOf(name)}?.querySelector(".typed-answer p")?.innerText`;
const conversations = new Map();
const heard = (id) => readFileSync(at("home/conversations", conversations.get(id)), "utf8");
const shown = async (id) => (await get("/api/sessions")).find((s) => s.id === id).shown;
async function clicksField(name) {
  const place = `(() => { const e = ${field(name)}; if (!e) return ""; const r = e.getBoundingClientRect(); const [x, y] = [r.x + r.width / 2, r.y + r.height / 2]; return document.elementFromPoint(x, y) === e ? x + " " + y : ""; })()`;
  let last = "";
  for (let i = 0; i < 60; i++, await wait(100)) {
    const now = await evaluate(place);
    if (now && now === last) break;
    last = now;
  }
  await clicks(field(name));
  await until(`the field of ${name} has the keys`, `document.activeElement === ${field(name)}`);
}
async function asks(id, question) {
  booster("prompt", id, `says: ${question}`);
  await until(`${id} asks: ${question}`, `fetch("/api/sessions").then((r) => r.json()).then((all) => all.some((s) => s.id === ${JSON.stringify(id)} && s.shown?.question === ${JSON.stringify(question)}))`);
}
async function hears(what, id, text) {
  for (let i = 0; i < 100 && !heard(id).includes(text); i++) await wait(100);
  isTrue(what, heard(id).includes(text));
}
const asAnAgent = (path, body) =>
  new Promise((done, fail) => {
    const req = request({ socketPath: at(`run/booster-${env.BOOSTER_INSTANCE}/core.sock`), path, method: "POST" }, (res) => (res.resume(), done(res.statusCode)));
    req.on("error", fail);
    req.end(JSON.stringify(body));
  });

await run(async () => {
  await comesUp();
  for (const name of ["harbor", "ledger", "tally"]) await startsMain(name);
  await until("three main sessions run", `fetch("/api/sessions").then((r) => r.json()).then((all) => all.filter((s) => s.status?.state === "idle").length === 3)`);
  const [harbor, ledger, tally] = await Promise.all(["harbor", "ledger", "tally"].map(async (name) => {
    const { id, agent } = await mainOf(name);
    conversations.set(id, agent);
    await post(`/api/sessions/${id}/name`, { name: `The ${name}` });
    return id;
  }));
  await asks(harbor, "Shall the lamp burn all night?");
  await hears("a prompt of a program names its sender", harbor, "says: Shall the lamp burn all night?\n\nSent by a program outside booster's sessions, not by the user in booster's window.\n");
  await asks(ledger, "Which colour, blue or green?");
  booster("prompt", tally, "ask: May it count the boats?");

  await clicks(`document.querySelector(".window-strip .bead")`);
  await isSeen("two questions have a field, and the dialog has none", `document.querySelectorAll(".for-you .questions .wait").length === 3 && document.querySelectorAll(".for-you textarea").length === 2`);
  await isSeen("the oldest question has the keys", `document.activeElement === ${field("harbor")}`);
  await shot("1-for-you");
  isTrue("an agent's own call is refused", (await asAnAgent(`/api/sessions/${harbor}/answer`, { text: "yes", question: { text: "Shall the lamp burn all night?", asked: (await shown(harbor)).since } })) === 403);

  await types("Only until ten");
  await mouse("mouseMoved", await middleOf(`${rowOf("ledger")}.querySelector(".wait")`), { button: "none" });
  await wait(200);
  isTrue("the pointer takes no keys from words that are begun", await evaluate(`document.activeElement === ${field("harbor")} && ${field("harbor")}.value === "Only until ten"`));
  await shot("2-typed");
  await key("Enter");
  await hears("the agent has the words as they were typed", harbor, "you: Only until ten\n");
  await isSeen("its question is gone", `!${field("harbor")}`);
  await types("lost?");
  isTrue("what is typed on goes to no other question", await evaluate(`${field("ledger")}.value === ""`));

  await clicksField("ledger");
  await types("blue");
  await asks(ledger, "Which size, small or large?");
  await isSeen("the new question stands above the old words", `${rowOf("ledger")}?.innerText.includes("Which size") && ${field("ledger")}.value === "blue"`);
  await key("Enter");
  await isSeen("words for the question before are not sent, and stay", `/^Not sent, since it asks something else now/.test(${said("ledger")}) && ${field("ledger")}.value === "blue"`);
  await shot("3-another-question");
  isTrue("the agent heard nothing", !heard(ledger).includes("you: blue"));
  await key("Enter");
  await hears("a second Enter gives them to the question that is there", ledger, "you: blue\n");

  await asks(ledger, "Shall it be painted now?");
  booster("prompt", ledger, "work");
  await until("ledger works", `fetch("/api/sessions").then((r) => r.json()).then((all) => all.find((s) => s.id === ${JSON.stringify(ledger)}).status.state === "working")`);
  await clicksField("ledger");
  await types("After the rain");
  await key("Enter");
  await isSeen("an answer waits while the agent works", `${said("ledger")} === "It gets your answer as soon as it can take one."`);
  await shot("4-waits");
  isTrue("and does not go into the turn", !heard(ledger).includes("After the rain"));
  writeFileSync(at("home/turn-ends"), "");
  await hears("it goes in after the turn", ledger, "you: After the rain\n");

  await asks(harbor, "Shall the flag come down?");
  await clicksField("harbor");
  await types("Yes, at");
  await fetch(`${base}/api/sessions/${harbor}/question`, { method: "DELETE" });
  await isSeen("words whose question went away are shown", `document.querySelector(".for-you .left-over")?.innerText.startsWith("The harbor does not ask that any more, and did not get “Yes, at”.")`);
  await shot("5-left-over");
  await clicks(`document.querySelector(".for-you .left-over button")`);
  await isSeen("and can be dropped", `!document.querySelector(".for-you .left-over")`);
});
