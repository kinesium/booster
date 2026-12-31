import { execFileSync } from "node:child_process";
import { chmodSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { homedir, userInfo } from "node:os";
import { join, resolve } from "node:path";
import { limitUnderLoad, openPage, root, scratchHome, wait } from "./scratch.mjs";

/** A booster of its own with real Claude Code sessions, on the login of the person who runs it and on the small model. */
export async function pauseScene(allowed) {
  const scratch = process.argv[2] && resolve(process.argv[2]);
  if (!scratch) throw new Error(`usage, after make build: node ${process.argv[1]} <empty folder with a short path>. It asks the real Claude Code of this account`);
  const { at, env } = scratchHome(scratch, "pause");
  const real = execFileSync("/usr/bin/which", ["claude"], { encoding: "utf8" }).trim();
  writeFileSync(at("bin/claude"), `#!/bin/bash\nexport HOME="${homedir()}" USER="${userInfo().username}" LOGNAME="${userInfo().username}"\nunset XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME\nexec -a claude "${real}" --model haiku --setting-sources project --strict-mcp-config --allowedTools ${allowed} "$@"\n`);
  chmodSync(at("bin/claude"), 0o755);
  const harbour = at("home/code/harbour");
  mkdirSync(harbour);
  execFileSync("git", ["init", "-q"], { cwd: harbour, env });
  execFileSync("git", ["commit", "-q", "--allow-empty", "-m", "first"], { cwd: harbour, env });

  const { base, evaluate, shot, until, click, key, says, isTrue, run, startCore, stopCore, coreLog } = await openPage({ at, env });
  const booster = (...args) => execFileSync(join(root, "bin/booster"), args, { env, encoding: "utf8" });
  const api = async (method, path, body) => {
    const res = await fetch(`${base}${path}`, { method, body: body && JSON.stringify(body) });
    if (!res.ok) throw new Error(`${method} ${path}: ${await res.text()}`);
    return res.status === 204 ? null : res.json().catch(() => null);
  };
  const one = async (id) => (await api("GET", "/api/sessions")).find((s) => s.id === id);
  const terminal = (id, does) =>
    new Promise((done, fail) => {
      const ws = new WebSocket(`${base.replace("http", "ws")}/api/sessions/${id}/attach?token=x`);
      ws.binaryType = "arraybuffer";
      ws.onmessage = async ({ data }) => {
        if (typeof data === "string") return;
        ws.onmessage = null;
        await does?.((keys) => ws.send(new TextEncoder().encode(keys)));
        done(new TextDecoder().decode(data));
        ws.close();
      };
      ws.onerror = () => fail(new Error(`no screen of ${id}`));
    });
  const type = (id, text) => terminal(id, async (keys) => { keys(text); await wait(600); keys("\r"); await wait(300); });
  const stateOf = async (id) => (await one(id))?.status?.state;
  async function comes(what, holds, limit = 20_000) {
    const until = Date.now() + limitUnderLoad(limit);
    while (Date.now() < until) {
      if (await holds().catch(() => false)) return isTrue(what, true);
      await wait(150);
    }
    await shot("failed");
    throw new Error(`not seen: ${what}\n${booster("list")}`);
  }
  async function start(name, text) {
    const { id } = await api("POST", "/api/sessions", { kind: "claude", dir: harbour, prompt: text, size: { cols: 110, rows: 34 } });
    await api("POST", `/api/sessions/${id}/name`, { name });
    return id;
  }
  const made = (file) => existsSync(join(harbour, file));

  /** The first session answers whether the folder is trusted, for all that follow. */
  async function trusted() {
    const first = await start("Trusts the folder", "Answer with the one word READY.");
    await comes("Claude Code asks for its folder, or knows it", async () => /trust this folder/i.test(await terminal(first)) || (await stateOf(first)) === "idle");
    const asksForTrust = async () => /trust this folder/i.test(await terminal(first));
    const isOnYes = async () => /❯ Yes, I trust/.test((await terminal(first)).replace(/\x1b\[[0-9;]*m/g, ""));
    for (let i = 0; i < 8 && (await asksForTrust()) && !(await isOnYes()); i++) await terminal(first, async (keys) => { keys("\x1b[B"); await wait(700); });
    if (await asksForTrust()) {
      isTrue("the answer to its question is Yes", await isOnYes());
      await terminal(first, async (keys) => { keys("\r"); await wait(300); });
    }
    await comes("the first session is at rest", async () => (await stateOf(first)) === "idle");
    isTrue("Claude Code is logged in", !/not logged in/i.test(await terminal(first)));
    return first;
  }
  return { harbour, env, booster, api, one, terminal, type, stateOf, comes, start, made, trusted, evaluate, shot, until, click, key, says, isTrue, run, startCore, stopCore, coreLog };
}
