import { execFileSync } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { limitUnderLoad, openPage, scratchHome, wait } from "./scratch.mjs";

const scratch = process.argv[2] && resolve(process.argv[2]);
if (!scratch) throw new Error("usage, after make build: node frontend/scripts/walk-run.mjs <empty folder with a short path>");
const { at, env } = scratchHome(scratch, "walk");

const harbour = at("home/code/harbour");
mkdirSync(harbour);
const git = (...args) => execFileSync("git", args, { cwd: harbour, env });
const cart = (body) => writeFileSync(`${harbour}/cart.go`, `package harbour\n\nfunc Load(c *Cart, crates []Crate) error {\n${body}\treturn nil\n}\n`);
git("init", "-q");
cart("\tc.crates = append(c.crates, crates...)\n");
git("add", "cart.go");
git("commit", "-q", "-m", "a cart");
git("switch", "-q", "-c", "feat/full-cart");
cart("\tfor _, crate := range crates {\n\t\tif c.Weight()+crate.Weight > c.Most {\n\t\t\treturn ErrFull\n\t\t}\n\t\tc.crates = append(c.crates, crate)\n\t}\n");
git("commit", "-q", "-am", "a cart that is full takes no more");
git("switch", "-q", "main");
git("merge", "-q", "--no-ff", "-m", "Merge the full cart", "feat/full-cart");

const step = (scene, say, box, moves, more) => ({ scene, step: { say, at: box, do: moves, ...more } });
const code = (from, to, word, show) => ({ code: { path: "after/cart.go", from, to, word, show } });
const walk = [
  { title: "What a full cart does" },
  { scene: "whole", name: "The whole", boxes: [{ id: "quay", name: "the quay", kind: "list", at: [0, 0] }, { id: "cart", name: "the cart", kind: "part", at: [1, 0] }] },
  step("whole", "Say you have three crates on the quay.", "quay", [{ do: "show", what: ["quay"] }, { do: "put", what: ["quay"], lines: ["apples", "salt", "an anchor"] }]),
  step("whole", "They go into the cart, one by one.", "cart", [{ do: "show", what: ["cart"] }, { do: "wire", what: ["quay", "cart"] }, { do: "send", what: ["quay", "cart"], text: "apples" }, { do: "put", what: ["cart"], lines: ["apples"] }], code(4, 4, "range crates", true)),
  { scene: "whole", choice: "The cart", into: "cart" },
  { scene: "cart", name: "The cart", beside: true, boxes: [{ id: "load", name: "Load", kind: "part", at: [0, 0] }, { id: "crates", name: "crates", kind: "list", at: [0, 1] }] },
  step("cart", "Before each one it asks for the weight.", "load", [{ do: "show", what: ["load", "crates"] }, { do: "wire", what: ["load", "crates"] }], code(5, 7, "c.Weight()+crate.Weight > c.Most")),
  step("cart", "The anchor stays on the quay.", "crates", [{ do: "put", what: ["crates"], lines: ["apples", "salt"] }], code(6, 6, "ErrFull")),
  { end: "That is the full cart." },
].map((line) => JSON.stringify(line));
const claude = at("bin/claude");
writeFileSync(claude, `#!${process.execPath}
const lines = ${JSON.stringify(walk)};
const say = (o) => process.stdout.write(JSON.stringify(o) + "\\n");
const wait = (ms) => new Promise((done) => setTimeout(done, ms));
let turn = 0;
require("node:readline").createInterface({ input: process.stdin }).on("line", async () => {
  if (turn++ === 0) for (const text of lines) {
    await wait(350);
    say({ type: "stream_event", parent_tool_use_id: null, event: { type: "content_block_delta", delta: { type: "text_delta", text: text + "\\n" } } });
  }
  say({ type: "result", subtype: "success" });
});
`);
chmodSync(claude, 0o755);

/** A voice that says a tone for each sentence, in the place of the real one. */
function giveVoice() {
  const home = at("home/.local/share/booster/voice");
  mkdirSync(`${home}/voices`, { recursive: true });
  for (const name of ["model.safetensors", "english.yaml", "tokenizer.json", "voices/alba.safetensors", "voices/george.safetensors"]) writeFileSync(`${home}/${name}`, "");
  writeFileSync(`${home}/pocket-tts`, `#!${process.execPath}
const { readFileSync, writeFileSync } = require("node:fs");
const count = (readFileSync(0, "utf8").match(/[.?!]/g) ?? [""]).length;
const [rate, tone, rest] = [24000, 1.6, 0.3];
const wav = Buffer.alloc(44 + count * (tone + rest) * rate * 2);
wav.write("RIFF", 0); wav.writeUInt32LE(wav.length - 8, 4); wav.write("WAVEfmt ", 8); wav.writeUInt32LE(16, 16); wav.writeUInt16LE(1, 20); wav.writeUInt16LE(1, 22);
wav.writeUInt32LE(rate, 24); wav.writeUInt32LE(rate * 2, 28); wav.writeUInt16LE(2, 32); wav.writeUInt16LE(16, 34); wav.write("data", 36); wav.writeUInt32LE(wav.length - 44, 40);
for (let i = 0; 44 + i * 2 < wav.length; i++) if ((i / rate) % (tone + rest) < tone) wav.writeInt16LE(Math.round(6000 * Math.sin(i / 12)), 44 + i * 2);
writeFileSync(process.argv.at(-1), wav);
`);
  writeFileSync(`${home}/hear`, `#!/bin/sh\necho '{"words":[]}'\n`);
  for (const name of ["pocket-tts", "hear"]) chmodSync(`${home}/${name}`, 0o755);
}

const { base, send, evaluate, shot, until, click, key, says, isTrue, run } = await openPage({ at, env });
const keyCodes = { " ": 32, ArrowLeft: 37, ArrowRight: 39, Escape: 27 };
const press = async (name) => {
  for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: name, code: name === " " ? "Space" : name, windowsVirtualKeyCode: keyCodes[name] });
};
const line = (text) => says(text, ".walk-line");
const paused = `document.querySelector(".walk")?.classList.contains("paused")`;
const seconds = async () => {
  const [now, whole] = (await evaluate(`document.querySelector(".walk .time").textContent`)).split(" / ").map((t) => t.split(":").reduce((n, x) => n * 60 + Number(x), 0));
  return { now, whole };
};

await run(async () => {
  await fetch(`${base}/api/projects`, { method: "POST", body: JSON.stringify({ dir: harbour, name: "harbour" }) });
  await click("Open harbour in the code room");
  await click("Changes");
  await until("the last merged work stands under Changes", says("Merge the full cart", ".walk-row"));
  await shot("row");
  await click("Prepare a walk");
  await until("it says what the agent does", says("An agent writes the walk", ".walk-row"));
  await until("the walk is ready", says("Walk me through it", ".walk-row"), 20_000);

  await click("Walk me through it");
  await until("with no voice the sentence stands on the page", line("Say you have three crates on the quay."));
  await press(" ");
  await until("Space stops it", paused);
  const { now } = await seconds();
  await wait(1200);
  isTrue("its time stands still", (await seconds()).now === now);
  await shot("paused");
  await press("ArrowRight");
  await until("the right arrow goes to the next sentence", line("They go into the cart, one by one."));
  await until("its line of code stands under the picture", `document.querySelector(".walk-strip.on")?.innerText.includes("range")`);
  await shot("strip");
  await press("ArrowLeft");
  await until("the left arrow goes back", line("Say you have three crates on the quay."));
  await press("ArrowRight");
  await press("ArrowRight");
  await until("the next part is in the box, with its code beside it", `document.querySelector(".walk[data-beside] .walk-code strong")?.innerText === "cart.go" && !!document.querySelector(".walk-lit") && !!document.querySelector(".walk-word")`);
  isTrue("the names say where one is", await evaluate(says("The cart", ".walk-where")));
  await shot("code");
  for (const theme of ["frost", "ember"]) {
    await fetch(`${base}/api/settings/theme`, { method: "PUT", body: JSON.stringify(theme) });
    await shot(`code-${theme}`);
  }
  await fetch(`${base}/api/settings/theme`, { method: "DELETE" });

  if (await evaluate(paused)) await press(" ");
  for (const room of ["the agents' room", "the code room"]) {
    const modifiers = (process.platform === "darwin" ? 4 : 2) | 8;
    for (const type of ["keyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, key: " ", code: "Space", modifiers, windowsVirtualKeyCode: 32 });
    await until(room, `(document.querySelector(".code-room")?.offsetParent != null) === ${room === "the code room"}`);
  }
  isTrue("the walk stopped while another room was there", await evaluate(paused));

  const { whole } = await seconds();
  await click("1×");
  await until("the speed", says("1.25×", ".walk-foot"));
  isTrue("a faster walk is shorter", (await seconds()).whole < whole);

  await press("Escape");
  await until("Esc leaves it", `!document.querySelector(".walk")`);
  await click("Walk me through it");
  await until("it goes on with the sentence where it was left", line("Before each one it asks for the weight."));
  await until("it plays to its last line", line("That is the full cart."), 25_000);
  await shot("end");
  await press(" ");
  await until("Space plays it again", line("Say you have three crates on the quay."));
  await press("Escape");

  isTrue("no earlier walk stands under it", await evaluate(`!document.querySelector(".earlier-walks")`));
  writeFileSync(`${harbour}/lamp.go`, "package harbour\n");
  git("add", "lamp.go");
  git("commit", "-q", "-m", "a lamp on the quay");
  await send("Page.reload");
  await click("Open harbour in the code room");
  await until("newer work takes the row, with no walk yet", `${says("a lamp on the quay", ".walk-row")} && ${says("Prepare a walk", ".walk-row")}`);
  await until("the walk before it stands in the list", says("What a full cart does", ".earlier-walks"));
  await shot("earlier");
  await click("What a full cart does");
  await until("a click plays it from its begin", `${line("Say you have three crates on the quay.")} && !!document.querySelector('.earlier-walks [aria-current="true"]')`);
  isTrue("the last work keeps its own button", await evaluate(says("Prepare a walk", ".walk-row")));
  await press("ArrowRight");
  await until("its code is there as it was merged", `document.querySelector(".walk-strip.on")?.innerText.includes("range")`);
  await press("Escape");
  await until("Esc leaves it, and nothing in the list is marked", `!document.querySelector(".walk") && !document.querySelector('.earlier-walks [aria-current="true"]')`);

  if (process.platform === "darwin") {
    giveVoice();
    await send("Page.reload");
    await click("Open harbour in the code room");
    await click("What a full cart does");
    await until("the voice tells it", `document.querySelector(".walk .voice")?.innerText.trim() === "Alba" && !document.querySelector(".walk-wait") && !document.querySelector(".walk").classList.contains("paused")`, 20_000);
    await wait(700);
    isTrue("no sentence stands on the page while it speaks", await evaluate(`document.querySelector(".walk-line").classList.contains("none")`));
    await press(" ");
    await until("at a pause the sentence stands there", line("Say you have three crates on the quay."));
    const held = (await seconds()).now;
    await press(" ");
    await until("the voice goes on from where it was", `!${paused}`);
    await wait(500);
    isTrue("not from the begin", (await seconds()).now >= held);
    await until("the voice says it to its last line", line("That is the full cart."), 30_000);
    const program = at("home/.local/share/booster/voice/pocket-tts");
    const speaks = readFileSync(program);
    writeFileSync(program, "#!/bin/sh\necho 'ERROR: cannot load the model' >&2\nexit 1\n");
    const fromTheBegin = async () => {
      if (await evaluate(paused)) await press(" ");
      else for (let i = 0; i < 4; i++) await press("ArrowLeft");
      await send("Input.dispatchMouseEvent", { type: "mouseMoved", x: 600 + Math.round(Math.random() * 80), y: 560 });
      await until("the walk plays with its bar", `!${paused} && !document.querySelector(".walk").classList.contains("calm")`);
    };
    await fromTheBegin();
    await click("Alba");
    await until("a voice that fails says why, and the one before goes on", `${says("George cannot speak: pocket-tts: cannot load the model", ".walk-silent")} && ${says("Alba", ".walk .voice")}`);
    await fromTheBegin();
    await until("the reason stays when the bar goes", `document.querySelector(".walk.calm .walk-silent")?.checkVisibility({ opacityProperty: true })`);
    await shot("silent");
    writeFileSync(at("home/.local/share/booster/voice/speaks"), speaks, { mode: 0o755 });
    writeFileSync(program, `#!/bin/sh\nsleep 3\nexec '${at("home/.local/share/booster/voice/speaks")}' "$@"\n`);
    await fromTheBegin();
    await click("Alba");
    await until("a voice that is chosen gets ready, and the reason goes", `document.querySelector(".walk .voice")?.innerText.trim() === "George…" && !document.querySelector(".walk-silent")`);
    isTrue("the walk goes on meanwhile", await evaluate(`!document.querySelector(".walk-wait") && !${paused}`));
    await shot("coming");
    await until("the voice takes over", `document.querySelector(".walk .voice")?.innerText.trim() === "George"`, 30_000);
    await fromTheBegin();
    await click("George");
    await until("the voice is off", says("No voice", ".walk-foot"));
    await shot("no-voice");

    const [begun, goOn, failed] = ["begun", "go-on", "failed"].map((name) => at("home", name));
    const speaksAs = (script) => writeFileSync(program, `#!/bin/sh\ncase "$*" in *alba*) voice=alba;; *) voice=george;; esac\n${script}\nexec '${at("home/.local/share/booster/voice/speaks")}' "$@"\n`);
    const nextVoice = async (times) => {
      for (let i = 0; i < times; i++) await evaluate(`document.querySelector(".walk .voice").click()`);
    };
    const toldBy = (voice) => `document.querySelector(".walk .voice")?.innerText.trim() === ${JSON.stringify(voice)}`;
    const madeByAlba = () => (existsSync(begun) ? readFileSync(begun, "utf8").split("alba").length - 1 : 0);
    const eventually = async (what, holds) => {
      for (const end = Date.now() + limitUnderLoad(20_000); !holds(); await wait(20)) if (Date.now() > end) throw new Error(`not seen: ${what}`);
    };
    const leaves = {
      "no voice": async () => {
        await nextVoice(2);
        await until("no voice tells it", toldBy("No voice"));
      },
      "another voice, and then the walk": async () => {
        await nextVoice(1);
        await until("the other voice gets ready", toldBy("George…"));
        await press("Escape");
      },
    };
    for (const [i, what] of Object.keys(leaves).entries()) {
      if (await evaluate(`!!document.querySelector(".walk")`)) await press("Escape");
      for (const old of [begun, goOn, at("home/.local/state/booster-walk/walks/sounds")]) rmSync(old, { recursive: true, force: true });
      speaksAs(`echo $voice >> '${begun}'\n[ "$(wc -l < '${begun}')" -eq 1 ] || until [ -e '${goOn}' ]; do sleep 0.1; done`);
      writeFileSync(`${harbour}/crate${i}.go`, "package harbour\n");
      git("add", `crate${i}.go`);
      git("commit", "-q", "-m", `crate ${i}`);
      await evaluate(`localStorage.setItem("booster.walk.voice", "alba")`);
      await send("Page.reload");
      await click("Open harbour in the code room");
      await until("the next work takes the row", `${says(`crate ${i}`, ".walk-row")} && ${says("Prepare a walk", ".walk-row")}`);
      await click("Prepare a walk");
      await click("Walk me through it");
      await until("the voice that said it ahead tells it", toldBy("Alba"));
      await eventually("the voice says the next part ahead", () => madeByAlba() === 2);
      await leaves[what]();
      await wait(1500);
      writeFileSync(goOn, "");
      await wait(2500);
      isTrue(`a voice that is left for ${what} is no longer made`, madeByAlba() === 2);
    }

    speaksAs(`[ $voice = alba ] || if [ -e '${failed}' ]; then sleep 3; else touch '${failed}'; echo 'ERROR: too early' >&2; exit 1; fi`);
    await evaluate(`localStorage.setItem("booster.walk.voice", "alba")`);
    rmSync(at("home/.local/state/booster-walk/walks/sounds"), { recursive: true, force: true });
    await click("Walk me through it");
    await until("the first voice tells it", `${toldBy("Alba")} && !document.querySelector(".walk-wait") && !${paused}`);
    await nextVoice(1);
    await eventually("the other voice fails", () => existsSync(failed));
    await wait(300);
    await nextVoice(3);
    await until("a voice that was left and is chosen again gets ready", toldBy("George…"));
    await until("it takes over, and nothing is said of the time before", `${toldBy("George")} && !document.querySelector(".walk-silent")`, 12_000);
  }
  isTrue("the walk is one file for the merge", readFileSync(at(`home/.local/state/booster-walk/walks/${git("rev-parse", ":/Merge the full cart").toString().trim()}.json`), "utf8").includes("What a full cart does"));
});
