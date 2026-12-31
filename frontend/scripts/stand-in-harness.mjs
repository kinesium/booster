import { spawnSync } from "node:child_process";
import { appendFileSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { request } from "node:http";
import { basename } from "node:path";

const home = process.env.HOME;
const version = readFileSync(`${home}/harness-version`, "utf8").trim();
const args = process.argv.slice(2);
const isPi = basename(process.argv[1]) === "pi";
if (args[0] === "--version") {
  console.log(version);
  process.exit();
}
const after = (flag) => (args.includes(flag) ? args[args.indexOf(flag) + 1] : undefined);
const resumed = after("--resume");
const id = resumed ?? after("--session-id");
const file = `${home}/conversations/${id}`;
mkdirSync(`${home}/conversations`, { recursive: true });
const transcripts = `${home}/.claude/projects/${process.cwd().replace(/[^a-zA-Z0-9]/g, "-")}`;
const tellTranscript = (prompt) => {
  if (isPi) return;
  mkdirSync(transcripts, { recursive: true });
  const line = (type, content) => JSON.stringify({ type, message: { role: type, content }, timestamp: new Date().toISOString() });
  appendFileSync(`${transcripts}/${id}.jsonl`, `${line("user", prompt)}\n${line("assistant", [{ type: "text", text: "Done." }])}\n`);
};
const refuse = (why) => {
  console.error(why);
  process.exit(1);
};
if (version.includes("broken")) refuse(`stand-in ${version} cannot start`);
if (resumed && !existsSync(file)) refuse(`No conversation found with session ID: ${id}`);
if (!isPi && !resumed && existsSync(file)) refuse(`Session ID ${id} is already in use.`);

const hooks = isPi ? {} : JSON.parse(readFileSync(after("--settings"), "utf8")).hooks;
const piEvents = { SessionStart: "started", UserPromptSubmit: "prompted", Stop: "finished" };
const tell = (path, body) =>
  request({ socketPath: process.env.BOOSTER_SOCKET, path: `/api/sessions/${process.env.BOOSTER_SESSION_ID}/${path}`, method: "POST" })
    .on("error", () => {})
    .end(JSON.stringify(body));
const hook = (event, more = {}) => {
  if (isPi) return tell("agent", { event: piEvents[event], agent: id });
  const command = hooks[event]?.[0].hooks[0].command;
  if (command) spawnSync("/bin/sh", ["-c", command], { input: JSON.stringify({ hook_event_name: event, session_id: id, ...more }) });
};
const state = (works) => process.stdout.write(isPi ? `\x1b]7501;state=${works ? "working" : "idle"}\x07` : `\x1b]0;${works ? "⠂" : "✳"} stand-in\x07`);

/** What an agent does in its turn, for a run that brings such a file. */
const { acts } = existsSync(`${home}/acts.mjs`) ? await import(`${home}/acts.mjs`) : {};

let text = "";
let paste = false;
let asks = false;
/** The folder is new to it, and it asks before anything else, with no hook; only in a home that has the file asks-trust. */
let trusts = !existsSync(`${home}/asks-trust`) || existsSync(".trusted");
const draw = () => {
  if (!trusts) return void process.stdout.write("\x1b[?2026h\x1b[H\x1b[2J Trust this folder?\r\n\r\n ❯ Yes, I trust this folder\r\n   No, exit\x1b[?2026l");
  if (asks) return void process.stdout.write("\x1b[?2026h\x1b[H\x1b[2JIn the old charts too?\r\n\r\n❯ 1. Yes\r\n  2. No\x1b[?2026l");
  const said = existsSync(file) ? readFileSync(file, "utf8").split("\n").filter(Boolean) : [];
  const rule = "─".repeat(process.stdout.columns ?? 80);
  process.stdout.write(`\x1b[?2026h\x1b[H\x1b[2J${[`stand-in ${version}${resumed ? ", resumed" : ""}`, ...said.slice(-8)].join("\r\n")}\r\n${rule}\r\n❯ ${text}\x1b7\r\n${rule}\x1b8\x1b[?2026l`);
};
const finish = (more) => {
  hook("Stop", { last_assistant_message: "Done.", background_tasks: [], session_crons: [], ...more });
  state(false);
};
const does = (command) => {
  const tool = { tool_name: "Bash", tool_use_id: `does ${command}`, tool_input: { command } };
  hook("PreToolUse", tool);
  const { status, stderr } = spawnSync("/bin/sh", ["-c", command], { env: { ...process.env, CLAUDECODE: "1", CLAUDE_CODE_SESSION_ID: id }, encoding: "utf8" });
  if (status !== 0) appendFileSync(file, `${stderr}\n`);
  hook(status === 0 ? "PostToolUse" : "PostToolUseFailure", tool);
};
let endsAtEsc = null;
let acting = 0;
const turn = async (typed) => {
  const prompt = typed.replace(/\n\nSent by [^\n]*$/, "");
  appendFileSync(file, `you: ${typed}\n`);
  tellTranscript(prompt);
  state(true);
  hook("UserPromptSubmit", { prompt: typed });
  draw();
  const goesOn = acts?.(prompt, id);
  if (goesOn) {
    acting++;
    const lastWords = await goesOn;
    const cameIntoAnotherTurn = --acting > 0;
    if (cameIntoAnotherTurn) return;
    if (lastWords) return finish({ last_assistant_message: lastWords });
  }
  if (prompt === "think" || prompt.startsWith("run: ")) {
    const command = prompt.slice("run: ".length);
    const tool = { tool_name: "Bash", tool_use_id: `runs ${command}`, tool_input: { command } };
    const runs = prompt !== "think";
    if (runs) hook("PreToolUse", tool);
    const look = setInterval(() => {
      if (!runs || !existsSync(`${home}/ends ${command}`)) return;
      clearInterval(look);
      hook("PostToolUse", tool);
    }, 50);
    endsAtEsc = () => {
      clearInterval(look);
      endsAtEsc = null;
      appendFileSync(file, "Interrupted\n");
      state(false);
    };
  } else if (prompt === "work" || prompt.startsWith("does: ")) {
    if (prompt !== "work") does(prompt.slice("does: ".length));
    const look = setInterval(() => existsSync(`${home}/turn-ends`) && (clearInterval(look), finish()), 50);
  } else if (prompt === "ask" || prompt.startsWith("ask: ")) {
    const question = prompt.slice("ask: ".length);
    const tool = { tool_name: "AskUserQuestion", ...(question && { tool_input: { questions: [{ question }] } }) };
    if (question) hook("PreToolUse", { ...tool, tool_use_id: "asks" });
    hook("PermissionRequest", tool);
    asks = true;
    state(false);
    draw();
  } else if (prompt.startsWith("says: ")) finish({ last_assistant_message: prompt.slice("says: ".length) });
  else finish(prompt === "task" ? { background_tasks: [{ id: "b", type: "monitor", status: "running" }] } : prompt === "wake" ? { session_crons: [{ id: "w", schedule: "5 9 22 12 *", recurring: false }] } : {});
};

process.stdin.setRawMode(true);
process.stdout.write("\x1b[?2004h");
if (trusts) state(false);
draw();
const start = () => {
  hook("SessionStart", { source: resumed ? "resume" : "startup" });
  if (args.length % 2) turn(args.at(-1)); // each option has a value, and the first prompt stands after them
};
if (trusts) start();
process.stdout.on("resize", draw);
let interrupted = 0;
process.stdin.on("data", (data) => {
  if (!trusts) {
    if (data.toString() !== "\r") return;
    trusts = true;
    writeFileSync(".trusted", "");
    state(false);
    draw();
    return start();
  }
  if (data.toString() === "\x1b" && endsAtEsc) {
    endsAtEsc();
    return draw();
  }
  for (const part of data.toString().split(/(\x1b\[[0-?]*[ -/]*[@-~]|\r|\x03)/)) {
    if (part === "\x03") {
      if (text === "" && Date.now() - interrupted < 1000) process.exit();
      [text, interrupted] = ["", Date.now()];
      continue;
    }
    if (part === "\r" && text === "/exit") process.exit();
    if (part === "\x1b[200~" || part === "\x1b[201~") paste = part === "\x1b[200~";
    else if (part === "\r" && asks) {
      asks = false; // answered
      state(true);
      finish();
    } else if (part === "\r" && !paste) {
      const prompt = text;
      text = "";
      if (prompt) turn(prompt);
    } else if (!part.startsWith("\x1b")) text += part;
  }
  if (isPi) tell("draft", { draft: text !== "" });
  draw();
});
