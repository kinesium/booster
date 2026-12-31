# Development

The daily work is on `develop`, the default branch: a branch starts from it, and its pull
request goes back to it. `main` holds only what was released.

`make check` runs what CI runs: gofmt, go vet, the race tests and the page's tests.
A pull request merges when its CI passes. Before it, `make fmt vet`, which also checks the
types of the page, and the tests of the change are enough. CI has no Mac, so
`make check build` runs on one once per release, [on the commit of the
release](releases.md#the-two-results), and before an install there from a commit that has no
release. It uses every core: one at a time on a machine.

The build is in [Install](install.md). The other pages for work on booster:

- [plan.md](plan.md): the plan, its parts and what is done
- [releases.md](releases.md): how booster is released
- [stack.md](stack.md): the choice of each layer
- [design.md](design.md): the design of the window, and the reasons
- [walkthrough.md](walkthrough.md): how an agent shows the Operator the code that agents
  wrote; its first step is built
- [supervised.md](supervised.md): a way to write code by hand with an agent beside you, which
  the walkthrough replaced
- [CONTEXT.md](../CONTEXT.md): the words that booster uses

## The code

| Path | What it holds |
|---|---|
| `main.go` | Embeds the built page and hands the command line to `internal/cli` |
| `internal/cli` | The commands |
| `internal/core` | The core: the HTTP/WebSocket API on a Unix socket (mode 0600) and on loopback TCP with a token, the client, the detached start |
| `internal/project` | The Project registry, the worktrees from git, the kalfa project key, the import |
| `internal/offers` | The repositories of kalfa's Agents that no Project has, and the ones put away; what a yes would do, the add, and the clone with its stop and its clean end |
| `internal/files` | A checkout's files for the code room: a folder's entries with git's ignored marks, a file's text with its version, a save only over that version, and the watch of the folders the window shows |
| `internal/changes` | What changed in a checkout since its base (its merge base with the main branch, or HEAD in the main checkout), untracked files included, with each file's counts and its text at the base; the tracker that reads it again for the window that shows the checkout |
| `internal/gitcli` | Runs git for the core, which only reads, but for a checkout made again: cut off from the core's own git variables, and without optional locks |
| `internal/cards` | The cards: what an agent and the Operator may change on one, the archive, the prompt that an agent gets with some of them, and what comes in from an older booster; several cards as one; what became of those of Ready; `boundary.go` says what may lie in which folder, and `disk.go` alone knows the files |
| `internal/cardwork` | The cards with their work: In work and For you from a card's Task and its session, the cards of Tasks that have none, the finds that a worker tied to its own Task, what a card in work refuses, Send back, and the answers to an autonomous one; the Giver, which gives the cards of Ready to the Agents' main sessions, the autonomous ones once their time has come and the answered ones before all others, and what it says to them; the folders of the cards, as kalfa names them for the Projects |
| `internal/closings` | How the Tasks of the cards were closed, with the end and the brief of an autonomous one, kept for the time after kalfa has archived them |
| `internal/sorter` | The sort of Inbox: when it runs, what the run is asked (`system.md`) and answers (`answer.schema.json`), and the proof of what is already built |
| `internal/walk` | The walk through the last merged work: which work that is, the folder with its code for the run, what the run is asked (`prompt/`), the check of what it writes, and the walks that are kept |
| `internal/icon` | The icon that an agent draws for its Project: the style (`prompt/`), the check that turns the SVG into tones and numbers, its picture, and the run |
| `internal/voice` | The voice of a walk: the program of the voice's folder with no network, the pauses by their meaning, and when each beat begins; `hear/` has the source of the recogniser for macOS |
| `internal/headless` | A headless, read-only run of Claude Code, as Ask about code, the sort and the names of the sessions use it |
| `internal/naming` | The name of the work that a session does now: from its card, Task or thread, else by a short run of a small model over the Operator's last prompts; and the short form of a long one |
| `internal/notes` | The form of a note as a booster from before the cards keeps it in its file |
| `internal/feed` | What is open now, the Projects, the sessions in them, the cards and the results that wait, pushed at each change |
| `internal/activity` | What the Activity feed needs and nothing else keeps: the sessions that ended and the moves of the request threads |
| `internal/over` | The sessions whose work is over, and their end: with the report, with the session that got the result, or after an hour at rest; and the sleep of a thread |
| `internal/proposal` | The offer of a new thread: a short run of a small model says whether the Operator's last prompt in a thread opens another subject |
| `internal/owners` | Which session asks which: the question or the stop of a part, told to its owner once, and the work that is stuck |
| `internal/past` | Every session that ended, with its transcript's id, its Task and what came of it, in a file that only grows |
| `internal/bringback` | Whether a past session can come back, why not, and its way back, with its checkout made again from the branch |
| `internal/attention` | What the Operator is told, and when |
| `internal/results` | The results of the kalfa Agents' work that wait for the Operator's next prompt, those that the Operator has not seen, and which session gets a result |
| `internal/reports` | The reports that the window shows: each result that was not seen, with what kalfa knows of its Task or its request |
| `internal/desktop` | The desktop notifications, over D-Bus; none on macOS yet |
| `internal/memsync` | When kalfa's memory sync runs, and how this machine stands with the others |
| `internal/elsewhere` | The work of the Operator's other machines, as new as the last sync, and the clicks that go on with it here |
| `internal/sleep` | Has the machine wait with its sleep until something is done: logind's inhibitor on Linux, IOKit on macOS |
| `internal/overview` | The Overview: kalfa's answers kept per Project, joined with the worktrees and the live sessions; the Tasks, and the Plan of a card that is one, read again at a sign, for the cards; the Agents with their sessions and threads, and the Agents tree by who started what |
| `internal/kalfa` | Runs kalfa and reads its JSON |
| `internal/kalfabuilds` | Brings a kalfa that follows its `develop` up to date, one run at a time, and keeps what the window told of it |
| `internal/kalfasetup` | kalfa set up from the window: an Agent for a Project, the Modules, kalfa in the settings of the coding agents; each with its plan |
| `internal/keeper` | Starts the threads (main sessions) of a kalfa Agent that the Operator opens, and starts one again when it ended by itself |
| `internal/agentstate` | An agent's state, from its reports, its title or program status, and the Operator's Esc; the question in its last text, and what the Operator is shown; its activity (turns begun, the last thing it did) |
| `internal/agentwork` | What an agent's work shows beside its state: its model and context, its subagents, the files it wrote, and the account's limits |
| `internal/brief` | What the work of a session is for and where it stands, in two sentences that a small model writes |
| `internal/transcript` | What the agents said and were told, read and searched in the transcripts that Claude Code, pi and castro keep; which one is that of an old session |
| `internal/agents` | What makes the agents report: Claude Code's hooks and the tap in front of its status line, the extension of pi and castro |
| `internal/priority` | The lower priority of what booster starts for an agent |
| `internal/scope` | A group of its own for each session's programs, with the limit on its memory; `scopetest` gives tests real ones |
| `internal/setup` | The first setup: the state of each step, the tools and how a missing one comes to this system, and what was skipped |
| `internal/shellenv` | The login shell's environment, for a core the desktop started, and its `PATH` read again while a tool is missing |
| `internal/versions` | The version that is installed and the one before it, the trial, and a version's number and commit |
| `internal/updates` | The newest release at GitHub: which one it is, and its file, checked and unpacked; which versions the machine follows; the update by itself |
| `internal/devbuild` | The builds of a machine that follows `develop`: the newest commit whose CI is good, and its build from a copy of the source |
| `internal/release` | The command of a release: the next number, from the changelog and the tags; the gate of the pipeline; the two results that a release waits for |
| `internal/realpath` | A path as git and the system name it: links resolved, and on macOS the case on the disk |
| `internal/proctest` | What processes run, for tests |
| `internal/bustest` | A D-Bus bus for tests, with a stand-in for logind |
| `internal/gittest` | Git repositories for tests, with git cut off from the user's configuration |
| `internal/arrangement` | The Operator's order of the Agents in the tree, and which are hidden |
| `internal/instance` | The instance and its runtime, state and config folders |
| `internal/jsonfile` | Small JSON files, written whole |
| `internal/oneline` | One printable line of a text from outside |
| `internal/settings` | The settings file: its schema, which Settings draws, a change of one key, and the hand edits |
| `internal/theme` | The themes: the six that ship and the files of the themes folder, each colour resolved |
| `internal/behind` | The windows below booster's on an X11 desktop, as one small picture; it speaks X's own protocol through `jezek/xgb` |
| `internal/glass` | The desktop's picture and the windows on it as glass: blurred, in the tone of a theme, whose words can be read on it over anything |
| `internal/oklab` | Colours in OKLab, for the glass and the check of the themes' contrast |
| `internal/session` | `session.Backend`, what the core needs from a session host |
| `internal/session/ptyhost` | The PTY session host: each program on its own PTY, its output fed to an emulator (`charmbracelet/x/vt`) so a window that attaches later gets the screen; the saved session list, the resume after a core restart, the restart of every agent's session on a new harness and the main sessions that are to start again; the prompts that wait for an agent's next turn |
| `internal/window` | The Wails window, one per instance, and its frame: on Linux where it stands and what the desktop shows, on macOS the glass and the water below the page; its page talks to the core directly |
| `internal/webviewgpu` | Draws the webview on the integrated GPU of a hybrid laptop |
| `frontend` | The page: React, xterm.js and Monaco in the chosen theme over `src/theme/tokens.css`; `start.ts` opens the window with `opening/`, the jellyfish, before it loads the page; `model.ts`, `ui.ts`, `keys.ts`, `railOrder.ts`, `cards.ts`, `board.ts`, `joined.ts`, `share.ts`, `cardCommands.ts`, `autonomous.ts`, `overview.ts`, `tree.ts`, `arrange.ts`, `restart.ts`, `shells.ts`, `code.ts` and `changes.ts` hold its logic, with no DOM; `codeRoom.ts` opens, saves and reloads the files, and `editor/` holds Monaco and the review's diff; `walk/` plays a walk: `picture.ts`, `places.ts` and `tape.ts` are its logic, `Stage.ts` draws, `Teller.ts` speaks and `Player.ts` leads them |
| `packaging` | What the Makefile does on each system (`Linux.mk`, `Darwin.mk`), the check of a packed release, the desktop entry and the icon, which `booster install` puts beside the program on Linux, and the macOS app with its check |
| `design/logo` | The drawing of the logo, and what makes the rest from it: `make.mjs` the icon, the mark in the window and the layers of the opening (`frontend/src/logo`), then `packaging/macos/icon.sh` the icon for the Mac |
| `spikes` | The platform and session spikes, kept as the record of Parts 1 and 2 |

## Releases

A release is one build of booster for Linux (x86-64) and one for macOS (Apple silicon), both
from the same commit of `main`. [releases.md](releases.md) says how one is proposed, checked,
reviewed and published.

A packed release holds one thing, `booster` or `booster.app`, in a file whose name has
no number: `booster-linux-amd64.tar.gz`, `booster-darwin-arm64.tar.gz`. An older booster
that updates itself looks for exactly this, so neither the names nor the content change.
`make release NUMBER=1.2.3` makes the one of this system, and
`packaging/check-release.sh` proves it.

`booster update` (`internal/updates`) asks GitHub's API for the newest release and then
runs that release's own `booster install`, so what an install does can change from one
release to the next. A trial of it needs no release: a build with
`-ldflags '-X github.com/stevetosak/booster/internal/updates.api=http://127.0.0.1:<port>'`
asks a stand-in for GitHub, which answers `/releases/latest`.

A trial of [the builds of develop](command-line.md#the-builds-of-develop) needs a stand-in
for the repository too: `internal/devbuild.remote` is what git reads, and
`internal/devbuild.api` answers `/actions/workflows/ci.yml/runs`. The machine builds the
next version itself, with no such flags, so the `develop` of the stand-in has a commit that
sets both in the code.

The build for Linux runs in Ubuntu 22.04, because a program needs the C library of the
system that built it, or a newer one.

`booster version` says the number and the commit. A local build has no number, and one
that was built in a linked git worktree does not say its commit either, because Go does
not read it there.

## Known gaps

The restored screen matches xterm.js for a shell, Claude Code and pi (see
the session spike in [docs/stack.md](stack.md)), with these gaps: on the
alternate screen the main screen's visible lines are not restored; soft-wrapped
lines come back as hard line ends; the pen, the character sets, the keypad
mode and the kitty keyboard flags are not restored; and the emulator, not
xterm.js, answers the queries a program sends before a window attaches. A
fullscreen agent (Claude Code with `"tui": "fullscreen"`, pi) keeps its own
history, so a search covers only its screen as it is; Search Everywhere's
Output finds what it said before.

Claude Code's title can turn to `✳` up to 0.1 s before its hook says that it
asks something, so a session may be idle for that moment before it is waiting.
A prompt sent as soon as a new Claude Code is idle can be lost, since its
SessionStart hook fires before it reads its input.

A background task that is stopped in Claude Code's `/tasks` panel is not
reported. The window knows it from the processes, but `booster wait` and `booster
close -idle` go by the report, so they wait until the agent's next turn has
ended.

The emulator takes about 0.3 MB of output a second once the scrollback is full
(10,000 lines), so a program that prints faster than that is slowed down.

A pi extension that asks with its own UI and does not mark it as blocking
shows as working while it asks; only rpiv-ask-user-question's question is
known.
