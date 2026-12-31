import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { join, relative, resolve } from "node:path";
import { limitUnderLoad, root, scratchHome, wait } from "./scratch.mjs";

const [scratch, kalfa] = process.argv.slice(2, 4).map((p) => resolve(p));
if (!scratch || !kalfa) throw new Error(`usage, after make build: node ${relative(process.cwd(), process.argv[1])} <empty folder with a short path> <kalfa.mjs>`);

/** The Agents harbor and ledger in a home of their own, with the real kalfa and a stand-in harness, whose turns do what the file acts says. */
export function kalfaScene({ acts }) {
  const { at, env } = scratchHome(scratch, "self");
  env.XDG_DATA_HOME = at("data"); // a core that is not main keeps cards at kalfa's places only beside a data folder of its own
  const program = (name, text) => (writeFileSync(at("bin", name), text), chmodSync(at("bin", name), 0o755));
  copyFileSync(join(root, "frontend/scripts/stand-in-harness.mjs"), at("bin/claude.mjs"));
  copyFileSync(join(root, "frontend/scripts", acts), at("home/acts.mjs"));
  program("claude", `#!/bin/bash\nfor a; do [ "$a" = -p ] && exec "${at("bin/node")}" "${at("bin/sorts.mjs")}" "$@"; done\nexec -a claude "${at("bin/node")}" --input-type=module -e 'process.argv.splice(1, 0, "claude"); await import("${at("bin/claude.mjs")}")' -- "$@"\n`);
  writeFileSync(at("home/harness-version"), "1.0.0");
  symlinkSync(kalfa, at("bin/kalfa"));
  const holdsNew = at("home/holds-new");
  program("booster", `#!/bin/bash
booster="${join(root, "bin/booster")}"
holds() { while [ "$(cat "${holdsNew}" 2>/dev/null)" = "$1" ]; do touch "${holdsNew}-reached"; kill -0 $PPID || exit 1; sleep 0.05; done; }
[ "$1" = new ] || exec "$booster" "$@"
[ "$(cat "${holdsNew}" 2>/dev/null)" = fails ] && { echo "no room for a session" >&2; exit 1; }
holds before
said=$("$booster" "$@") || exit
holds after
echo "$said"
`);
  mkdirSync(at("home/.config/kalfa"), { recursive: true });
  writeFileSync(at("home/.config/kalfa/config.yaml"), "schema: 1\nmachine: desk\nmodules: [planner, agents]\n");
  const run = (name, args, { cwd = at("home"), input, env: more } = {}) => {
    try {
      return execFileSync(name, args, { cwd, env: { ...env, ...more }, input, encoding: "utf8", stdio: [input === undefined ? "ignore" : "pipe", "pipe", "pipe"] }).trim();
    } catch (e) {
      throw new Error(`${name} ${args.join(" ")}\n${e.stdout}${e.stderr}`);
    }
  };
  for (const name of ["harbor", "ledger"]) {
    const dir = at("home/code", name);
    mkdirSync(dir);
    execFileSync("git", ["init", "-q", "--bare", at("home", `${name}.git`)], { env });
    run("git", ["init", "-q"], { cwd: dir });
    writeFileSync(join(dir, ".gitignore"), ".kalfa/\n");
    run("git", ["add", ".gitignore"], { cwd: dir });
    run("git", ["commit", "-qm", "first"], { cwd: dir });
    run("git", ["remote", "add", "origin", at("home", `${name}.git`)], { cwd: dir });
    run("git", ["push", "-qu", "origin", "main"], { cwd: dir });
    run("kalfa", ["agents", "add", dir, "--name", name]);
  }
  const lines = () => (existsSync(at("home/acts.log")) ? readFileSync(at("home/acts.log"), "utf8").trim().split("\n").map((l) => JSON.parse(l)) : []);
  const eventually = async (what, asks, quietLimit = 15_000) => {
    const limit = limitUnderLoad(quietLimit);
    for (const end = Date.now() + limit; ; await wait(150)) {
      const got = await asks().catch(() => undefined);
      if (got) return got;
      if (Date.now() > end) throw new Error(`not so in ${limit / 1000} s: ${what}\n${lines().slice(-4).map((l) => JSON.stringify(l).slice(0, 600)).join("\n")}`);
    }
  };
  const holdsNewSessions = (yes, when = "before") => {
    rmSync(`${holdsNew}-reached`, { force: true });
    if (yes) writeFileSync(holdsNew, when);
    else rmSync(holdsNew);
  };
  const isHeld = () => existsSync(`${holdsNew}-reached`);
  const startsOwners = !!JSON.parse(run("kalfa", ["agents", "list", "--json"])).starts;
  return { at, env, run, lines, eventually, holdsNewSessions, isHeld, startsOwners };
}
