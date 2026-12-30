/**
 * The way of a temporary shell, with the real page and a real zsh in a home that has no zsh setup: the button, the
 * command line, a restart of the core, and its end by itself. The quiet time is some seconds here.
 */
import { execFileSync, spawn, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, rmSync } from "node:fs";
import { join, resolve } from "node:path";
import { openPage, root, scratchHome, wait } from "./scratch.mjs";

const scratch = process.argv[2] && resolve(process.argv[2]);
const zsh = ["/bin/zsh", "/usr/bin/zsh"].find(existsSync);
if (!scratch) throw new Error("usage, after make build: node frontend/scripts/temporary-shells-run.mjs <empty folder with a short path>");
if (!zsh) throw new Error("this run needs zsh");
const { at, env } = scratchHome(scratch, "passing");
env.SHELL = zsh;
const quiet = 5;
const args = ["-temporary-after", `${quiet}s`];
const program = join(root, "bin/booster");
const harbour = at("home/code/harbour");
const tides = at("home/code/harbour-tides");
mkdirSync(harbour);
const git = (...a) => execFileSync("git", a, { cwd: harbour, env });
git("init", "-q");
git("commit", "-q", "--allow-empty", "-m", "first");
git("worktree", "add", "-q", "-b", "feat/tides", tides);
const booster = (...a) => execFileSync(program, a, { env, encoding: "utf8" }).trim();
const refused = (...a) => {
  const { status, stderr } = spawnSync(program, a, { env, encoding: "utf8" });
  return status === 0 ? "" : stderr;
};
const sessions = () => JSON.parse(booster("list", "-json"));
const lives = (id) => sessions().some((s) => s.id === id);

/** A core with no page, for what happens before the page opens. */
async function core(more, steps) {
  const info = at("run/booster-passing/core.json");
  const child = spawn(program, ["core", ...args], { env: { ...env, ...more }, stdio: "inherit" });
  const over = new Promise((done) => child.once("exit", done));
  try {
    for (let i = 0; !existsSync(info); i++) {
      if (i > 100 || child.exitCode !== null) throw new Error("the core did not start");
      await wait(100);
    }
    return await steps();
  } finally {
    child.kill("SIGTERM");
    await over;
    rmSync(info, { force: true });
  }
}

const inBash = await core({ SHELL: "/bin/bash" }, () => refused("new", "-temp", "-dir", harbour));
const restarted = await core({}, async () => {
  const id = booster("new", "-temp", "-dir", harbour);
  await wait(1000);
  return id;
});

const opened = Date.now();
const { evaluate, send, shot, until, click, key, says, isTrue, run } = await openPage({ at, env, args });
const tabs = () => evaluate(`[...document.querySelectorAll(".shell-tab")].map((t) => (t.querySelector(".lucide-timer") ? "clock " : "") + [...t.querySelectorAll(".name, .which")].map((e) => e.textContent).join(" "))`);
const shown = `document.querySelector('.shell-tab[aria-selected="true"]')`;
async function ends(what, id, from) {
  for (; lives(id); await wait(100)) if (Date.now() - from > (quiet + 8) * 1000) throw new Error(`did not close: ${what}`);
  isTrue(`${what} closes by itself, after ${((Date.now() - from) / 1000).toFixed(1)} s`, Date.now() - from > (quiet - 1) * 1000);
}
const enter = async (text) => {
  await send("Input.insertText", { text });
  await key("Enter");
};

await run(async () => {
  isTrue("a temporary shell is refused where the shell is bash", inBash.includes("needs zsh") && inBash.includes("bash"));
  isTrue("and for an agent", refused("new", "-kind", "claude", "-temp", "-dir", harbour).includes("is an agent"));
  isTrue("a temporary shell is one after a restart of the core", sessions().find((s) => s.id === restarted)?.temporary === true);
  booster("project", "add", harbour);
  await until("the page", `!!document.querySelector("[data-view=shells]")`);
  if (!(await evaluate(`!!document.querySelector(".shells-tool")`))) await click("Shells");
  await until("the shell that came back", `[...document.querySelectorAll(".shell-tab .lucide-timer")].length === 1`);
  await ends("the shell of the core before", restarted, opened);

  await until("the home folder's shell", `!!${shown}?.innerText.includes("~")`);
  await click("Open a temporary shell", { within: ".shells-tool" });
  await until("its tab, on the screen", `!!${shown}?.querySelector(".lucide-timer")`);
  await until("it has the keys", `!!document.activeElement?.closest(".terminals")`);
  isTrue("it stands beside the shell of its place", JSON.stringify(await tabs()) === JSON.stringify(["~", "clock ~ 2"]));
  const made = sessions().find((s) => s.temporary).id;
  const over = Date.now() + (quiet + 2) * 1000;
  await enter(`sleep ${quiet + 2}; echo over`);
  await wait((quiet + 1) * 1000);
  isTrue("a command keeps it for longer than the quiet time", lives(made));
  await shot("temporary");
  await ends("the shell of the button", made, over);
  await until("the view follows again", says("Follows the session", ".shells-tool"));
  isTrue("with the shell of the place", JSON.stringify(await tabs()) === JSON.stringify(["~"]));

  const first = Date.now();
  const inTides = booster("new", "-temp", "-dir", tides);
  await until("the tab of the command line's", `[...document.querySelectorAll(".shell-tab")].some((t) => t.innerText.includes("feat/tides") && t.querySelector(".lucide-timer"))`);
  await shot("command-line");
  await ends("the shell of the command line", inTides, first);
});
