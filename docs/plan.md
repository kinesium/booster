---
title: "booster: an IDE for the agentic workflow"
description: "One project-based desktop IDE (Wails 3, Go) with a JetBrains feel that hosts Claude Code and pi sessions, Actions, agentic config, usage analytics and a Task board; two spikes test the Linux webview and the session host first."
type: plan
status: proposed
topics: [ide, agents]
---

booster replaces the pair of Herdr (agent panes) and ttt with symbiosis (code
reading) with one IDE. It hosts the agentic workflow (agent sessions in full
terminals, Actions, agentic config, usage analytics, a Task board) and the
classic IDE side (git, diff review, debugger, search, go to definition, run
configurations), and it opens projects, not folders. It is the Operator's
daily tool first and is shared once it is good. Better code review for the AI
era is a later Plan, built on top of this one.

**Done when:** the Operator does one full working week only in booster, with
no separate Herdr or ttt window.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | Audience | The Operator's daily tool first; shared with others once it is good |
| 2 | GUI or terminal | A GUI, on the condition that full terminals run inside it |
| 3 | Agents on day one | Claude Code and pi |
| 4 | Host | Its own desktop app (first named as Tauri; see 9) |
| 5 | Session backend | An own session host behind a `SessionBackend` interface; tmux may come later as a second backend |
| 6 | Shape | A thin shell, a web frontend behind a `Platform` interface, and a headless core that owns the sessions (see [stack.md](stack.md)) |
| 7 | Code-OSS | Level 3, parts as libraries: own shell and layout, Monaco as the editor, chosen `monaco-vscode-api` services; not the workbench, not a fork (2026-11-22) |
| 8 | Core language | Go, the same binary as the shell (`booster core`); the Operator prefers Go and is open to Rust |
| 9 | Shell | Wails 3: it passed the platform spike, so Tauri 2 and Electron were not measured (2026-11-22) |
| 10 | UI framework | React with TypeScript; the editor and the terminal are imperative widgets inside it |
| 11 | Wails on Ubuntu 22.04 | The GTK3 build tag (WebKitGTK 4.1): the default GTK4 backend needs GTK 4.10+, the laptop has 4.6.9 (2026-11-22) |
| 12 | How clients reach the core | One HTTP/WebSocket API on two listeners: a Unix socket (mode 0600) for local tools, and loopback TCP with a token for the window's page, which talks to the core directly (2026-11-22) |
| 13 | Scope of Parts 3 and 4 | The core and a minimal window; Part 3 ends when booster replaces Herdr for a day of work; kalfa's herdr Module sees only Herdr until a later part (2026-11-22). Part 4 replaces ttt and ends when the Operator says so: booster is their main tool from 2026-12-02, and what they find while they use it is fixed as they go (2026-12-02) |
| 14 | Agents across a core restart | The core owns the PTYs; each agent gets a session id at start and is started again with resume after a core restart; a development build runs as a separate instance; a holder process per session stays a later option behind `session.Backend` (2026-11-22) |
| 15 | How booster knows a Project | An own registry (`$XDG_CONFIG_HOME/booster/projects.json`: name and main checkout), worktrees from `git worktree list`, the kalfa project key computed as kalfa does, a one-time import of `~/Projects/Active` (2026-11-22) |
| 16 | How the Board reads kalfa | Through kalfa's CLI, with new `--json` output; booster does not read kalfa's files (2026-11-22) |
| 17 | Instances | Every build is the dev instance unless `make install` stamps it as the main one; `BOOSTER_INSTANCE` names another for one run; each instance has its own runtime, state and config folders, so a dev instance has its own Project list (2026-11-22) |
| 18 | Agent state | The agents report it (working, waiting for the Operator, idle), with the reporting added to each session at start: Claude Code hooks through `--settings` that run `booster hook`, a booster pi extension through `--extension`; nothing goes into the Operator's global settings (2026-11-22). Claude Code's terminal title says whether it works, since no hook fires on Esc or on a No; the hooks say why it stopped. pi's state comes from its program status (OSC 7501, `PI_PROGRAM_STATUS=1`), and the extension adds the session id and the question of rpiv-ask-user-question: pi's prompt events count a panel that stays open (pi-status's sidebar) as a prompt and hide every real one while it is open (2026-12-01) |
| 19 | What the Board holds | The Tasks, open Plans and open deferred items of every Project (closed Tasks for 14 days), the personal deferred items once; an open Task with the worktree that has its branch and the live sessions in it (2026-12-01). Also the finished Plans that a closed Task still on the Board worked on; in the window an agent's mark stands on the one Task the Agents tree gives its session, since several Tasks can share a branch (2026-12-12) |
| 20 | How fresh the Board is | The core keeps each Project's answer and runs kalfa again only when a client asks and the answer is older than 60 s or the client forces it, at most 4 kalfa at once, one read for all clients. A full read of 9 Projects took 1.1 s and 5.3 s of CPU, so the window's 2 s poll cannot carry it. Watching kalfa's folders would tie booster to its file layout; a batch command in kalfa may come later behind the same API (2026-12-01) |
| 21 | The core's environment | A core not started through a terminal runs the login shell once and gives its environment to kalfa and the sessions: the desktop session's PATH has Node 14, on which kalfa does not start. Own code; `haroldadmin/pathfix` (last change 2020) appends the shell's PATH, so the old Node would still win (2026-12-01) |
| 22 | The rules of the agent state | A single Esc ends waiting; Ctrl+C does not, since Claude Code 2.1.333 keeps a permission and a question open on it. A No by Enter stays waiting until the next prompt. A finished turn with background tasks is idle with their count (the Operator is shown it as working, and one that ends with a question as waiting, since 2026-12-14; see [design.md](design.md)). A new agent session id (`/clear`, `/new`) is saved for the resume. Rejected: the hooks alone (Esc fires none), the title alone (a question and a finished turn look the same), and reading the transcript or the screen (undocumented formats) (2026-12-01) |
| 23 | The window's shape | The window opens on the Board of every Project. A rail on the left has the Board as its first row, then the Projects in the Operator's own order, each with its strongest agent state, and last Folders, the sessions of folders in no Project (once Elsewhere). The selected Project's sessions are tabs on top, its worktrees included, and its two rooms, agents and code, are one key apart. A tab has the program's title or the Operator's name, which the core saves; the order is the start order, and closing a working or waiting agent asks once. Direct keys (Ctrl+Shift+letter, which xterm.js sends nothing for) and no prefix. A click on a Task on the Board goes to its session, or starts one in its worktree. The full design is [design.md](design.md). Rejected: a tree without tabs, a prefix key, a Board click that sends a prompt (an Action, a later part), a Projects home with terminal previews, Project tabs on top as in Herdr (2026-12-01; the rail, the Board first and Folders 2026-12-02; Conversations in the place of Folders, see 50, 2026-12-29) |
| 24 | Notifications | The core sends them over D-Bus (`godbus`, already in the build through Wails) when an agent starts to wait or ends its turn, unless the window shows that session in focus; sound only for waiting; a click opens the session. The core is the only part that sees each change when the window is closed, which Wails' notification service does not cover (2026-12-01) |
| 25 | The window's terminals and state | Every session stays attached and only the shown terminal has the WebGL renderer, since WebKitGTK keeps 16 WebGL contexts per page; the core pushes the state over one WebSocket; the page's logic is tested with Vitest (2026-12-01) |
| 26 | What else the day needs | In the window step: copy and paste, OSC 52 (write only), links in the browser, one window per instance, a desktop entry in `make install`. The Action prompt bar and the folder field leave the window, the prompt API stays. Splits, drag and drop and themes stay out (2026-12-01) |
| 27 | Where the core runs | The window starts the core as its own transient systemd user service per instance (`booster-core`, `booster-<instance>-core`) through `systemd-run --user`, with the window's environment, and forks it only without a user systemd. A fork stayed in the cgroup of what started the window: GNOME moves only the window into its app scope, so the core and every agent sat in GNOME Shell's own service, which ends all its processes when the shell crashes, and from a terminal in Herdr they sat in Herdr's service (2026-12-01) |
| 28 | Notes | The Operator writes an idea down with Ctrl+Shift+N, one note per idea, in their own words; the core keeps the notes as a raw inbox per instance, apart from kalfa's shaped deferred list, and the window shows them in a pane of their own on the Board page, apart from kalfa's items, the current Project first (2026-12-02). A note reaches an agent through Send: typed into an agent session of its Project, or as the first prompt of a new one, in a frame that says where the Operator was; the core marks it sent only once it arrived. Rejected: notes as kalfa deferred items (raw text in a shaped list, no sent state), a running notepad per Project (no state per idea), an agent that pulls the notes by itself (2026-12-01). Since Part 7 the notes have a place and a view of their own in the pane's stead (see 36) |
| 29 | The full window | Shaped in three rounds of a clickable mockup ([design.md](design.md), `design/mockup/`): the Board as Now, then Projects (the live work as tiles, then one line per Plan in each Project), until 37 gave the live work to the Agents tree; an agent's state with one mark and colour everywhere, amber only for waiting and magenta only for the current place and the focus; a tosak theme, dark only, at JetBrains' density; Ctrl+Shift+letter for booster's own commands in both rooms, and JetBrains' editor keys while the editor has the focus (2026-12-02) |
| 30 | Code navigation | Language servers that the core starts, one per worktree and language from a table of languages, connected to Monaco through `monaco-languageclient`: gopls and typescript-language-server in Part 4, for the Go and TypeScript of the Operator's Projects. Rejected: TypeScript only (most of booster, cloud-infra and pult is Go), and tree-sitter outlines only (less than ttt has today) (2026-12-02) |
| 31 | Ask about code | One headless Claude Code run (`claude -p --restricted`) for the thread of a checkout, with Read, Grep, Glob and Claude Code's read-only commands (read-only git among them), Opus at medium effort, and the selected lines as the prompt; the answer streams into a drawer, a follow-up goes on in the same run, and after the run ends (ten minutes after its last answer, or at Stop) a follow-up resumes the conversation. An answer is kept as a note, or pasted as a draft, without Enter, into an agent of the checkout. It is not an Agent session, and the sessions in the worktree are not touched. Rejected: the worktree's Agent session (the question interrupts its work or waits behind it, and the answer stays in the terminal), and a direct model API call (a paid call per question with an API key, and the model cannot read more of the code) (2026-12-02; the tools, model, thread and Send 2026-12-03) |
| 32 | The end of Part 4 | The Operator says the window is done; the faults found in daily use form Part 5's first step, as a fixed list. Rejected: a last step of Part 4, added after its finish line was set, and the deferred list (2026-12-03) |
| 33 | Part 5 | Layout and settings, with the agents' panels as the first views in them: each panel a view, side bars with the sections the Operator chooses, settings and themes. Rejected: the agents' panels in today's fixed layout (they would move again) and customization with no new panels (a model without users) (2026-12-03) |
| 34 | Plugins | A later part of their own; Part 5 builds the settings and the views so that a plugin can add a view, and sets what is a setting and what is a plugin. Rejected: the plugin API in Part 5 (2026-12-03) |
| 35 | kalfa on booster | kalfa's auto flow (the successor tab, `kalfa board`, `kalfa space`) reaches booster through a Plan in the kalfa repository, on booster's socket API (`new`, `prompt`, `list`); booster adds only what kalfa lacks. Rejected: a step of Part 5, and waiting until after it (2026-12-03) |
| 36 | Part 5's design | Shaped in a fourth round of the mockup ([design.md](design.md#views-in-slots), `design/mockup/part5.html`): views in JetBrains slots (a top and a bottom slot per side, a bottom panel), moved by drag or a menu, the layout under `layout` in the settings file; Sessions, every Project's sessions in every place with a card on hover; a Notes place and a Notes view that replaces the Board's pane; a Settings place over one settings file with a schema; a theme file of role colours with three dark presets; the mark of the file written last and Written order; Search Everywhere's Settings and Output tabs; and the rule for what is a setting and what is a plugin. The File system and Terminal views are drawn and built after Part 5. Rejected: VS Code's folding containers, the session's details inline in the list, the sessions as rows of Projects, a light preset and VS Code themes (2026-12-04) |
| 37 | Agent first | The way in is a kalfa Agent's main session, since an Agent then owned several Projects and a list of Projects left open which session to ask (since kalfa's ADR 0005 of 2026-12-12 an Agent has one). The Agents tree takes the rail's place and shows who started what; the agents' room is the main session with the Activity feed beside it and no tab strip, which changes 23; shells leave the tabs for a Shells panel at the bottom, one per checkout and one in `~`. Shaped in a fifth round of the mockup ([design.md](design.md#the-agents-tree), `design/mockup/agents-tree.html`). The tree replaces Part 5's Sessions view; the room, the shells and the Board's groups are Part 6. The Board is the big picture of the work, a row per Project with Done, Now and Next, and leaves the Agents, their threads and the live sessions to the tree ([design.md](design.md#the-places), `design/mockup/board-overview.html`). Rejected: tabs with the main session first, a column of cards, a drawer, a split, the main session docked, and one shell for everything; for the Board, the tree's spine, a time line per Plan, and three columns for all Projects together (2026-12-12). Since 54 the way in is the global session; the tree, the room and the threads stay (2026-12-31) |
| 38 | The Board of cards | The Operator's notes are work for agents, so they become cards on a board with the columns Inbox, Ready, In work, For you and Done: one place to write, sort, approve and follow them. The cards live in booster's core and agents reach them through `booster card`. Agents read and shape the cards in Inbox without asking, and start only a card that the Operator moved to Ready; that move is the Operator's yes. From In work on, a card's place comes from kalfa and the session, never by hand. Inbox is in groups that open in place (New, a row per topic, To close, Later), sorted by an agent, so that it does not pile up into a list to scroll through. A Project shows by a mark of letters and a colour of its own ("easier to read and differentiate"). A closed card stays in Done for 14 days and then in an archive; only the Operator deletes one. The window opens on this Board, and the Board of 37 becomes the Overview, the big picture one key away. Part 8 built this: the cards took the place of the notes of 28 and 36, and the decisions and steps before this one call the Overview the Board. Shaped in two rounds of a mockup (`design/mockup/board-cards.html`). Rejected: cards in kalfa; in Inbox, a group per Project (most cards can be of one) and a group by age (it only hides); lanes per Project (they hide For you in a narrow window) and Project names in text; a card that opens in a popup or a side panel (both cover columns); sprints, estimates and assignees; every closed Task in Done (116 in 14 days, so Done holds only those that came from a card); and a limit of two cards in work per Project ("i want no limits for now") (2026-12-13) |
| 39 | The core on macOS | A fork in its own session, the way that Linux keeps for a machine without a user systemd (see 27). macOS has no cgroups, and the children of an app live on after it quits: measured on macOS 26 for an app that was opened as Finder opens it. Its folders are those of Linux, `~/.config/booster` and `~/.local/state/booster`, since kalfa, Claude Code and pi keep theirs in the home folder too and the documents then hold for both systems; the socket is beside the state, since the system empties the temp folder of what nothing used for three days and gives no other runtime folder. Rejected: a launchd agent (its label stays taken after the core ends, so a second start fails until a `bootout`; its property list would hold the whole environment in a file; it runs only in a login window's domain; and macOS lists it as a background item that a click forbids), and `~/Library/Application Support` (2026-12-13) |
| 40 | The app on macOS | `make install` builds `booster.app` on the Mac that runs it, with an ad hoc signature, into `~/Applications`, and a script `booster` on the `PATH` that starts the program inside it. The app is what Spotlight opens and what macOS' notification service asks for; the script is no link, since a program started through a link does not find its app. `make check build` runs on a Mac once per release, on its commit, and a pull request merges on the CI of Linux alone (2026-12-30; until then it ran before each merge). Rejected: the free macOS runners of GitHub, which did this until 2026-12-22 and often came late or not at all; a Developer ID and a notarized download (a yearly payment, and needed only once others install booster without building it), a Homebrew formula (the same build with one more place to keep), and a universal binary (an app is built where it runs; the one of a release is in 48) (2026-12-13, the checks 2026-12-22) |
| 41 | The keys on macOS | Each system has its own table in `keys.ts`, and every label, the editor's keys and the README's table follow from it or are tested against it. On macOS Cmd stands where Linux has Ctrl, with the same letter, and Ctrl goes to the program: booster takes only Ctrl+Tab and Ctrl+Shift+Tab of it, as macOS' own Terminal does. A key differs from that rule where macOS has another use for it. Cmd+Shift+3 to 6 take pictures of the screen, so the views have Cmd+Option and a digit; Option and a digit type a character on many keyboards, so the sessions have Cmd and a digit; each form of Cmd and the backquote goes to the app's next window, so Shells has Cmd+Option+0; Cmd+Q quits, so the documentation has JetBrains' Ctrl+J. Copy, paste and close are those of every Mac app. Labels are words (`Cmd+Shift+P`), the same in the window and in the docs. Rejected: the symbols of the menu bar, which the docs would have to repeat, and Option as Meta in a terminal, since it would take away the characters that Option types and Claude Code knows them (2026-12-13) |
| 42 | Notifications on macOS | The core sends them, as on Linux (see 24): a process of the app's bundle with no window may ask for the permission, show, replace and withdraw, and it gets each click while its main thread runs a loop and the window leaves the service alone. macOS itself opens the app at a click, and the core tells the window which session to show. The service takes the ad hoc signature, and the permission held after an update with another one. It knows a program by its bundle, so a build that is not the installed app has none. Without the permission a button at the foot of the left side says so, and a click on it opens the system's settings. booster calls the service itself: Wails' own service hides the error, gives up on the question after three minutes and cannot tell a refusal from a question that waits (2026-12-13) |
| 43 | Cmd+Q on macOS | A quit is held until the page has saved, three seconds at most, while the main thread serves the page's answer, and then goes on. Wails lets an app answer only yes or no, and a no would cancel a logout (2026-12-13) |
| 44 | A hidden window on macOS | WebKit's own switch for the timers of a hidden page, `_setHiddenPageDOMTimerThrottlingEnabled:`, is turned off when that WebKit has it. A hidden page otherwise gets one timer a second, so a terminal falls behind its program; `inactiveSchedulingPolicy` and an activity of the process change nothing. The switch is not in WebKit's headers, which only an app in Apple's store may not use. Rejected: a pump of the page's timers through `MessageChannel`, which would replace `setTimeout` for every library (2026-12-13) |
| 45 | Supervised work | The Operator writes the code and an agent helps, for topics that they do not know yet: the scope and its parts in the session, two keys and a helper beside the code in the editor ([supervised.md](supervised.md), 2026-12-18, after a trial on a real card). Rejected: a tree of intents to read after an agent wrote the code, and a fresh agent for each question |
| 46 | The look of the window | The island: one pane of glass, a dark well for what is read, and a black pill that says where the window is and becomes what it asks; six themes with Deep water as the standard one, a light one among them; glass on Linux too, which the window draws below its page from the desktop's picture and, on X11, the windows behind it; and motion that shows what came from where ([design.md](design.md#the-look), `design/mockup/whole-ui.html`). It ends 29's tosak theme, dark only and with magenta for the current place, the title, top and status bars, and 36's three presets, and it takes up the light theme that 36 rejected. Rejected: One line, The working model (too near the Operator's home page) and a solid window on Linux (2026-12-22) |
| 47 | An update of a booster that runs | A takeover: the core becomes the new build in the same process and gives it the terminals, so no program ends and nobody waits until the agents are quiet, which with many sessions almost never comes ([stack.md](stack.md#another-build-takes-over)). Rejected: a holder process for each session, which survives a crash of the core too but adds a process and a second program to update; to wait for quiet agents; and the restart, which cuts off each turn (2026-12-28) |
| 48 | How a release is made | By the merge of a pull request from `release/<number>` into `main`, which GitHub blocks until the full checks and a review of all changes since the last release are good on exactly its commit ([releases.md](releases.md)). A workflow on GitHub proves that, makes the tag, and builds and publishes for Linux and macOS together; it has no start by hand. The app for macOS is built on a Mac of GitHub, and the full checks for macOS run on the Mac of whoever makes the release. The build for Linux runs in Ubuntu 22.04. Rejected: a release each time the checks of `main` pass, the way until 2026-12-30, which made too many and too much CI; a start by hand that took the newest commit with green checks, for some hours of that day, since it could take another commit than the proposed one and nothing held it back without the checks on a Mac; a release for Linux alone, with the Mac building its source (slower there, and it needs the build tools), and one that gets its app for macOS later (nothing can be added to a release that nobody can change) (2026-12-28, the pull request 2026-12-30) |
| 49 | How booster gets a release | By code of its own (`internal/updates`): GitHub's API names the newest release and the SHA-256 of its file, and the program that came puts itself in place. Rejected: `creativeprojects/go-selfupdate`, which takes one file out of an archive, so no app of macOS, and brings the clients of GitLab and Gitea; and the updater of Wails, which ends the application for the exchange, against 47, and does not read the SHA-256 that GitHub gives (2026-12-28) |
| 50 | The Desk | The second way of work beside the Agents: tabs that the Operator arranges, each with an agent that does what is typed there and nothing else, for talks of no repository and for code that they want to supervise ([design.md](design.md#the-desk), 2026-12-30). It takes the place of Conversations (2026-12-28), whose list, plates and switches were clutter in use. Rejected: one long session for all subjects, an Agent with no repository, workers that a talk starts, the list of the talks beside the tree, and for now groups of tabs, splits and a tab with a plain shell. A pause of all work is a switch of booster's and no part of this |
| 51 | The walkthrough | Agents write the code, and one of them shows it to the Operator: a walk that plays by itself like a video, told by a voice, with a drawing and the code beside it, which only a question stops ([walkthrough.md](walkthrough.md), 2026-12-29, after a trial on two real pieces of code). It comes in place of the two keys and the helper of 45, which are not built, since writing the code by hand was too slow for what it taught. Rejected: explanations to read, the session that wrote the code as the one who tells it, and a speech service on the network |
| 52 | The calm Agents tree | The tree shows work that goes on or needs the Operator, and not each session that lives: the Agent on the screen is open and each other one is its header, a row goes when its Task closes, its second line says what goes on, and its mark says the type of the session and the Agent that the work is for ([design.md](design.md#the-calm-tree), 2026-12-30). It changes 37, whose tree had a row for each session. Rejected: all Agents open, a list by state, a row that stays until its result is seen, headings and words for the types, and five other sets of marks |
| 53 | An icon for each Agent | An agent draws what its Project is, in one style, "in the same water", and the icon takes the place of the mark's two letters; a new Project keeps them ([design.md](design.md#an-icon-in-place-of-the-letters), 2026-12-31). The core turns the drawing into tones and numbers and refuses all else. Rejected: two other styles, colours that the agent chooses, the SVG shown as it came, and a turn in the main session |
| 54 | The global session | The way in is one session of no Agent: the Operator writes there, the owner of the work gets the words, and what comes back stands beside the talk ([design.md](design.md#the-global-session), 2026-12-31). An answer that allows a step goes from the window through the core to the owner, and no agent carries it. A payment has a question of its own, a guard holds it back, and no agent has a key that can buy. It changes the way in of 37, and 50 for this one session, which holds no subject. Rejected: answer fields in For you alone, an Agent of its own for it, a yes that an agent passes on, and the main session of one Agent as the way to all |

## 1. Platform spike

**Done when:** one xterm.js frontend runs Claude Code and pi in Wails 3
(WebKitGTK 4.1, GTK3; see 11) on the Operator's laptop, measured on both the AMD panel and
the NVIDIA monitor with the WebGL and DOM renderers; if it lags, the same
frontend is measured in Tauri 2 (WebKitGTK, GTK3) and Electron; the Operator
picks the shell.

- [x] One minimal frontend with one xterm.js terminal on a local PTY, in Wails 3.
- [x] Input latency and output throughput, per renderer and per GPU, in one table ([stack.md](stack.md#measured-on-the-laptop-2026-11-22)).
- [x] The Operator's own check of Claude Code and pi in the window, on both monitors. The first check showed each update one update late, because Wails turns WebKit's DMA-BUF renderer off on this laptop; with the webview on the AMD GPU and DMA-BUF on, both agents run with no lag.
- [x] The Operator's choice recorded in the Decisions (9). Wails did not lag, so Tauri 2 and Electron, with their memory, were not measured.

## 2. Session spike

**Done when:** a prototype session host keeps one Claude Code and one pi
session alive across a restart of the window, restores the screen on
reattach, keeps xterm.js scrollback and search, and delivers an Action prompt
to each agent.

- [x] A Go session host on `creack/pty` and `charmbracelet/x/vt` with a socket protocol (`spikes/session`, see 12).
- [x] The restored screen and scrollback compared with `@xterm/headless` on the same output ([stack.md](stack.md#measured-the-session-spike-2026-11-22)).
- [x] The spike app attaches to it, closes, opens and attaches again, with a shell, Claude Code and pi (the Operator's check). A search finds a shell line restored from the scrollback; in the fullscreen agents it holds only for the screen as it is, so a search over an agent's output comes from its transcript in a later part.
- [x] An Action prompt reaches Claude Code and pi and starts a turn in each (the Operator's check).

## 3. Core skeleton

**Done when:** the Operator does one full day of agent work in booster with
no Herdr: Projects open by name, Claude Code and pi sessions run per Project
in tabs and survive a restart of the window, and the Board shows the Tasks of
every Project.

The core leaves the spike and becomes `booster core`, the long-lived service
in the booster binary. The window stays minimal; the IDE layout comes with the
shell and the editor in Part 4, which replaces ttt. During
this part kalfa's herdr Module (`kalfa board`, the successor tab, `kalfa
space`) still sees only Herdr (see 13).

- [x] The code tree: one Go module at the repository root with `booster` (the window) and `booster core`; the spike's session host, core and window move in and are cleaned, and `spikes/` stays as the record. The build is a Makefile, not Wails' generated Taskfiles, and CI runs gofmt, vet, the race tests and the build on GTK3.
- [x] Projects: the registry, the worktrees, the kalfa project key and the one-time import (see 15). `booster project list|add|remove|import` and the API under `/api/projects`; the key matched kalfa's own `projectKey` for each of the 10 checkouts in `~/Projects/Active`. It differs from kalfa only on a remote URL with `..` in its path, an IPv6 host or a non-ASCII host, which no remote has.
- [x] Sessions: a session id per agent, the session list saved, resume after a core restart, a separate instance for development builds (see 14 and 17); the agent's state (working, idle, waiting for the Operator) is shaped as its own design question (see 18). The Operator's check: a Claude Code and a pi session showed their conversation after `booster stop` and a new start. A Claude Code session that got no message has nothing to resume and starts new with the same id.
- [x] `--json` output in kalfa for `task list`, `task show`, `plan` and `defer`, in the kalfa repository (see 16). `task`, `plan` and `defer` each have it on `list` and `show`: one document on one line with a `schema` number, and kalfa's `src/cli/json.ts` is the contract. A repository without Plans gives an empty list, a broken Plan page or deferred item is named in `problems`, and a broken Task Record still fails the whole command.
- [x] The Board: the Tasks of every Project, from kalfa's CLI (see 19, 20 and 21): `booster board` and `/api/board`. The Operator's check passed. A Task is joined to a worktree by its branch, so Tasks started on one branch share its worktree and sessions.
- [x] Agent state: the agents report working, waiting for the Operator or idle to the core (see 18 and 22), and `booster list`, the Board and the window's session line show it. A live run of Claude Code and of pi with pi-status and rpiv-ask-user-question showed each state, and the Operator's check passed. A pi extension that asks with its own UI and does not mark it as blocking shows as working.
- [x] The minimal window: a Project switcher, session tabs per Project, the Board as a list (see 23 to 26). The Operator's check passed: Projects by name, Claude Code, pi and shell tabs started, switched, renamed and ended, each agent's state in every Project, the Board, the sessions across a restart of the window, and the notifications with a click that brings the window to the front. GNOME Shell 42 hands the program no activation token for that click, so the window raises itself with the X server's current time. Not proven yet: two monitors. Three older faults of the core were fixed on the way: a PTY that could open another terminal (creack/pty pinned after 1.1.24), a session's programs that outlived their tab, and windows that saw the sessions end in a stop.
- [x] The Operator's one-day check without Herdr. From 2026-12-01 the Operator worked in the main instance with no Herdr, writing faults and ideas down as notes in booster itself; the check passed on 2026-12-03.

## 4. The shell and the editor

**Done when:** the Operator says the window is done. booster is their main
tool from 2026-12-02; what they find while they use it is fixed as they go
(see 13).

The full window of [design.md](design.md) replaces the minimal one of Part
3, the frame first, so that the Operator works in the new frame while the
code room grows behind the room switch. Each step reaches main and the main
instance, and the core gets what each step needs with it (design.md, What
the core needs).

- [x] The UI and UX design of the full window: the places, the attention model, the look and the keys ([design.md](design.md), the mockup in `design/mockup/`; see 29). Shaped in three rounds of the mockup; the Operator approved it with these steps.
- [x] The frame: the rail in the Operator's own order (saved by the core) with Folders last (Elsewhere renamed in the core, the CLI and the README), the Board as Now, then Projects with each Task's last Section, the Notes pane, the top bar, the status bar, the theme's tokens and its loading, empty and core-lost states. A control comes with the step that makes it work. The rail and the Notes pane fold sideways; the Notes pane starts folded.
- [x] The code room: the room switch and Monaco with the chosen `monaco-vscode-api` services (see 7), open files as tabs, the breadcrumb and the Files tool window; the core serves a worktree's files (the tree, a file's text, a save) and reports the files the agents change. The room shows the checkout of the shown session; files save themselves as in JetBrains, and a save over a file that changed on disk is refused until the Operator chooses whose text stays.
- [x] Changes and the review: the git state of each worktree in the core, the Changes tool window, the counts on the room switch and the tab strip, and the review as a split diff with F7 and Shift+F7. The changes run from the merge base with main to the disk (the main checkout: what is not committed); Changes names the checkout's sessions; the review is a mode of the file's tab, editable with its autosave, and a new or removed file shows its one side alone.
- [x] Search Everywhere, Recent and Switch Project: Projects, files, sessions, notes and actions; text search through ripgrep; the recent list of sessions, files and folders in the core, with folder completion in New session. Find in files is a popup with a preview, as in JetBrains; Recent's Changed view lists what the agents touched last in every checkout with a session; every list matches with VS Code's fuzzyScorer; Search Everywhere's Files are the shown checkout's. On the way, a checkout with no changes blanked the window, since the core sent its list as null (the code of the step before).
- [x] Code navigation: gopls and typescript-language-server from the core (see 30), with go to definition, references, hover and the Symbols of Search Everywhere.
- [x] Ask about code: the run in the core and the drawer, with Note and Send to a session for its answer (see 31). A checkout has one thread, whose run goes on for a follow-up and resumes after it ended; Send pastes the answer as a draft, without Enter, into an agent of the checkout.

The Operator said the window is done on 2026-12-03; the faults found in
daily use moved to Part 5 (see 32).

## 5. Layout, settings and the agents' panels

**Done when:** the Operator arranges both side bars as they want and the
core keeps that layout, sets booster through its settings and a theme, sees
what each agent does from the Agents tree, and says the part is done.

The window keeps the places of [design.md](design.md), but they stop being
fixed in code: each panel becomes a view, and each side bar holds the
sections the Operator chooses (see 33). The first new views are those that
daily use asked for: the agents' section and its details. The settings and the views are built so that a plugin
can add a view later (see 34). kalfa's booster Module is a Plan in the kalfa
repository (see 35). The design is in [design.md](design.md#views-in-slots),
drawn in `design/mockup/part5.html` (see 36).

- [x] The faults of daily use (see 32): undo and redo in the editor, the code room opening on Files, an error boundary that shows a render error instead of a blank window, a save when the window closes, a review tab that the next file replaces until it is edited, a review that does not save a stray key unseen, and making and renaming tabs.
- [x] The design of this part in the mockup: the side bars' sections and how the Operator chooses them, settings, themes, the agents' section and its details, what the agents wrote and the notes view, and the rule for what is a setting and what is a plugin (see 36).
- [x] Views in slots: Projects, Files, Changes and Ask about code as views in JetBrains slots, each side with a top and a bottom slot and a bottom panel whose buttons sit at the status bar's left end; a view moves by drag of its button or by its menu, keeps its slot in every place, and each place remembers which views are open; Ask narrow by default. The settings file starts here: one JSON file with a schema that the core writes and watches, with the layout under `layout`, and Reset the layout. The Operator's check passed. Files and Changes also open in the agents' room, for the shown session's checkout, and a click there opens the file or its review in the code room. The schema names each slot and place as a property, since a `propertyNames` fault in santhosh-tekuri/jsonschema v6.0.3 can name a sibling key's place.
- [x] Settings and themes: the Settings place (Ctrl+,) over the settings file, with groups, a search and a control per setting, and Open the file with completion from the schema; Search Everywhere's Settings tab, where Enter flips a switch; booster's theme file of role colours with the terminal's and the editor's colours, the presets tosak Dark, Dusk and Contrast, and the Operator's own themes in `~/.config/booster/themes`. Nine settings ship, the ones that work today; Settings draws them from the schema, so a new setting needs only its entry there and its effect. Each was changed in a test window and its effect seen (2026-12-12).
- [x] The Agents tree, in the Sessions view's place (see 37): a group per Agent with its main session as the header, the workers, the received threads and Yours on the metro spine, its repositories at the foot, and Folders last; the core keeps which session started each session; the card on hover (who started it, checkout, Task, now, model and effort, context, subagents, changes); the 5-hour and 7-day limits in the status bar; a tap in front of the Operator's status line command for the model, effort, context and limits. Until Part 6 a click opens the session's tab in today's agents' room, and the Projects view stays one click away on the stripe. The core gives the tree at `GET /api/agents`, and in the feed who started each session, its usage, subagents, count of written files and the tool it runs now, and the limits; a pi session reports only its state. An older layout in the settings file keeps all the Operator set, and the tree takes the place of Projects in it. Seen in a test window with sessions that `kalfa worker`, a request thread and the Operator started, and with Claude Code itself (2026-12-12).

The Operator said the part is done on 2026-12-12; what the agents wrote and
the notes moved to Part 7.

## 6. Agent first

**Done when:** the Operator talks to each Agent through its main session with
the Activity feed beside it, runs manual commands in the Shells panel, tells
one group from the next on the Board at a glance, and says the part is done.

The Agents tree of Part 5 gives the way in; this part gives the rooms behind it
(see 37). The design is in [design.md](design.md#the-activity-feed). A main
session that starts a worker for the Operator's own request needs a change in
kalfa, which is a Plan in the kalfa repository, as in 35.

- [x] The agents' room: the main session with the Activity feed beside it, no tab strip, the bar that leads back to the main session, and New session at the top of the window. The core joins the sessions' starts and states with kalfa's Sections, Tasks and threads into one list of events per Agent.
- [x] The shells: the Shells panel with one shell per checkout, made on first use, and one in `~`; it follows the session on the screen until the Operator picks another; the code room's checkout picker. A second shell of a checkout, from `booster new` or an older build, has a tab of its own. Seen in a test window over an instance that began with the build before it: its four shells, two of them in one checkout, its layout and its settings file came through (2026-12-12).
- [x] The Board's groups: the mockup round began with the tree's spine for the Agents band and the Projects' blocks, and ended with another Board (see 37): a row per Project with Done, Now and Next, opened in place, and a Task's card with the way to its session. The Agents band, the threads and the Now tiles are gone, since the tree has them. The core adds the finished Plans to its answer. Seen in a test window on the Operator's own Projects at 960, 1400 and 1920 px beside the mockup; a forced read of 11 Projects took 2.9 s on average and 2.8 s before it, less than the spread between two reads (2026-12-12).

The Operator said the part is done on 2026-12-12.

## 7. What the agents wrote, and the notes

**Done when:** the Operator sees in Files and Changes which file an agent wrote
last and in what order, finds what an agent said from Search Everywhere, works
through the notes in their own place, and says the part is done.

Two steps that began in Part 5 and waited for Part 6, since the Agent-first
window was what daily use missed most (the Operator, 2026-12-12). Their design
is in [design.md](design.md#what-the-agents-wrote).

- [x] What the agents wrote: the mark on the file an agent wrote last in Files and Changes, and Written order, which numbers the files a session wrote, without the editor following it; Search Everywhere's Output tab over the sessions' transcripts, whose Enter opens the transcript read-only at the hit. Written order at the start is the tenth setting, and pi's extension now reports the files it writes. The core reads the transcripts of Claude Code and pi with its own code, since ripgrep would find the tools' output in them and know no turn; it keeps no index, because a search is fast without one: 0.24 s for the largest transcript on the laptop (65 MB), 0.37 s for the ten largest (349 MB) and 0.75 s for the thirty largest (648 MB), at most four read at one time, and under five such searches at once the core's other answers took 2 ms at most. Seen in a test window with a Claude Code and a pi stand-in in one worktree, by mouse and by keys (2026-12-12).
- [x] The notes: the Notes place (Ctrl+Shift+M) with the list, the selected note whole and several notes picked by Ctrl+click or by Space for one session, and the Notes view (Ctrl+Shift+5), which replaced the Board's notes pane. The core sends the picked notes as one prompt, each with its own frame, and marks all of them sent or none; a note sent or removed in the meantime stops the whole prompt. Done now keeps a note for two weeks, as a sent one, with Undo, since it removed the note for good before. `notes.json` gained only an optional `done` time, which an older build reads past: it shows such a note as open. Enter on a note in Search Everywhere opens it in Notes. Seen in a test window with a layout and notes from before: the place, the view beside the Board and both rooms, and three notes of two Projects that reached a stand-in agent as one prompt, by mouse and by keys (2026-12-12).

The Operator said the part is done on 2026-12-12.

## 8. The Board of cards

**Done when:** the Operator writes, sorts, approves and follows their notes on
the Board alone, a card shows its true state with no update by hand, agents
start only what stands in Ready, and the Operator says the part is done.

A note is work for an agent, but the Notes place only keeps it and sends it:
what became of it is in a session, a Task or a pull request, and the open notes
pile up into one long list. This part makes each note a card that goes from
Inbox to Done on a Board of its own; the place that had this name is the
Overview (see 38). It is drawn in `design/mockup/board-cards.html`;
its design is in [design.md](design.md#the-board). The cards came first, since
the core before them deleted a closed note after 14 days.

- [x] Cards in the core: the notes become cards with the same text, the sent and the done ones too. A card has a title, a column, a topic, a goal, a Done when, and a link to its kalfa Task or pull request. A closed card leaves Done after 14 days for an archive in a file of its own, and is deleted only by the Operator's hand. The first start keeps a copy of `notes.json` as it was, and an older build that reads the folder afterwards loses nothing. Agents list, read, shape and link cards with the `booster card` command; what the Operator gave a card is marked as theirs, and the core refuses an agent's change of it, and every move, close and delete that does not come from the window ([design.md](design.md#the-cards)).
- [x] Project marks: letters that no other Project has and a colour, given once and stored with the Project, so that a new Project or a new order changes none. The same mark stands in the Agents tree, in the lists that name a Project and in the note box's own Project picker, with the name on hover; it keeps clear of the colours of the agents' states and of the current place, in every theme ([design.md](design.md#project-marks)). The cards and the filter chips of the Board page get it with that page.
- [x] The Board page, as in the mockup: Inbox in groups with one open at a time, Ready, and Done with Today, This week and Last week and the archive at its foot, which Search Everywhere also finds; Put back from Done and from the archive. A card that the Operator confirms as a duplicate or as already built goes straight to the archive. A card opens on hover and a click keeps it open. The New note box has a title, and the Cards view (Ctrl+Shift+5) took the Notes view's place in the side slot. The window opens on the Board (Ctrl+Shift+B), and the Notes place went; what it could do beside, to send one card or several to a running session or to a new one, is in the card's menu and for the picked cards, over `/api/cards`. The place that had the name Board is the Overview (Ctrl+Shift+O), with `booster overview` and `/api/overview`; `booster board` and `/api/board` answer the same ([design.md](design.md#the-board)). Several cards as one, and a whole topic to Ready as one Plan, came with the start from Ready.
- [x] The link to the work: In work and For you fill from kalfa's Tasks and the sessions, and cannot be set by hand. Each Task with a live session has a card, and a card leads to its session; only a question is amber, and a result waits quietly until the Operator accepts it into Done or sends it back. The card shows what its session does now, or the question or the result that waits ([design.md](design.md#in-work-and-for-you)).
- [x] The sort: five minutes after the last new note a headless read-only run, on the Operator's Claude subscription as Ask about code (see 31), puts the cards in topics, gives them a title, a goal and a Done when, and marks duplicates and what is already built for the Operator to confirm. It uses the topics that exist before it makes a new one, never changes a place or a name that the Operator gave, and never starts work. The core checks each proof in git itself, and Settings switches the sort off and sets its model and effort ([design.md](design.md#the-sort)). Sort now and the state of the last sort are in the core's API and feed; the Board page shows them.
- [x] Start from Ready: booster gives a card in Ready to the main session of its Project's Agent, as a prompt through the queue. That session gives the card a goal and a Done when if it has none, starts a worker and links the card. A topic in Ready is one Plan with its cards as the steps, and every note is kept. There is no limit on how many cards are in work at one time and no setting for one, so each card in Ready is given at once; a card that needs another's result, or changes the same files, may wait, and then says so. An agent says with `booster card wait` that a card waits. The card says what became of the yes, and Give again gives it once more ([design.md](design.md#from-ready-to-a-session)). Picked cards become one card or one Plan from their bar, a topic goes to Ready by its menu, by a drag or by a key, a Plan's card shows its steps and how many are done, and Split, the way back to Inbox and Undo take each of these back ([design.md](design.md#cards-that-become-one)).
- [x] The Operator's check in daily use: the install of `df82bd5` on 2026-12-14 made a card of each note with the same text, and one real card went from Ready to Done by a worker (PR #81).

The Operator said the part is done on 2026-12-18.

## 9. macOS

**Done when:** the Operator installs booster on a Mac from the README, the
window opens, a Claude Code session starts there and survives a closed window, a
worker that kalfa started shows in the Agents tree, a notice arrives, and
`make check build` passes there on the commit of a release.

booster is one program with two systems under it. What differs stands in small
files with build tags behind one function each, so a change for one system does
not touch the other, and both are tested (see 39 and 40): Linux by CI on each
pull request, macOS on a Mac once per release, on its commit. This part goes on
beside Part 8.

- [x] The core, the commands and the build: the core's start, its folders and its socket; the commands of a shell from the system's process list; the watch of a large folder within the limit of open files; `make build`, `make install` and `make check` with the tools that macOS has; `booster.app`; the README's steps; and the CI job, which opens the installed app and proves that the core and a shell's command outlive it.
- [x] The window as a Mac has it: a table of keys per system, with Cmd for booster's own commands and the editor's and Ctrl left to the program, and every label from it (see 41); the notifications through macOS' service, sent by the core (see 42); Cmd+Q, Quit in the Dock and a logout that save as closing the window does (see 43); the icon, a menu bar with only what booster has, a title bar in the page's colour, and a hidden window that keeps up with its programs (see 44). CI proves it on the installed app with real keys.
- [ ] The Operator's check on their Mac: the install from the README, the app from Spotlight, a Claude Code session before and after a closed window and after `booster stop`, a worker of kalfa in the tree, a notice and its click, and the keys in a day of work; the faults they name are fixed within this step.

## 10. The cards and the Projects on more than one machine

**Done when:** a note that the Operator writes on one of their machines is a card
on the other one after kalfa's sync, nothing of a Project that stays on one
machine is in a file that leaves it, no card is started, sorted or archived by two
machines, a Project whose repository the second machine does not have is one
click away, and the Operator says the part is done.

kalfa carries its memory to the Operator's other machines: each repository is a
Shared project, whose layer syncs, or a Local one, whose layer never leaves the
machine. booster's cards are to travel with it, so kalfa names a folder for the
notes of each Project (`kalfa notes`), commits what lies there and never reads
it. The Project list does not travel, since its paths are per machine, but the
Agent registry does, and it names every repository. No machine syncs yet, and
nothing in kalfa waits for this part. What the steps build on:

- **One file per card**, at the place that kalfa names for the card's Project. A
  folder in booster's state folder has the same form. It is the place while kalfa
  gives no answer, and always in an instance that is not main. A path is never
  guessed, and no folder is made from an old answer, since `kalfa sync add` moves
  a Project's files while booster runs.
- **A file in a Project's layer holds no word of another Project**, also while the
  layer is Local: `kalfa sync add` moves the files as they are and commits them,
  before booster could clean one. Two Shared Projects may be joined, since they are
  in one home. What joins several Local ones lies at the place for notes of no
  Project, which is never shared. What a card cannot say in its file, such as what
  the window showed of another Project, stays on the machine.
- **A topic is a file of its own**, and a card names it by its id alone. A topic
  or a mark joins only cards that all travel or all stay. When kalfa takes their
  Projects to the Shared home, the cards keep the topic and it follows the last one.
- **Nothing is written by the passing of time.** The archive follows from the time
  of the close, so two machines that see the same day write nothing. Else both
  change one file and the sync stops.
- **A card names two machines**: where it was written and where the Operator moved
  it to Ready. Only the first sorts it by itself, and only the second gives it to
  an agent. The place in Ready is a rank on the card, so that one move writes one
  file.
- **The sort has two runs**, one for the cards of the Shared Projects, which sees
  nothing of a Local one, and one for the others.
- **From a Local Project to a Shared one goes a card only with the Operator's
  yes**, under its whole text. No agent can give it.

Rejected: a sync of booster's own (a second remote, key and boundary); the rule
on words for Shared places alone, which comes too late when a Project becomes
Shared; the topic's name in each card, which would carry it from one Project to
the next and make a rename write every card; the archive as a write of the day it
falls due; a sort per Project (its cost); and a clone or a Project that is added
by itself.

- [x] The cards at kalfa's places: the files, what may lie in which, the watch of what a sync brings, the two runs of the sort, the start from Ready on one machine, the question before a card becomes Shared, and the move of the cards and notes that are there now, with copies kept and no card lost or twice. With no kalfa, an older one or one that fails, the cards lie in booster's state folder and move later. From an older booster that runs again in between only what is new comes in ([design.md](design.md#the-cards-on-more-than-one-machine)).
- [x] The repositories of the registry: booster offers those that its Project list does not have, to add where a checkout lies beside the other Projects and to clone where none does. Nothing is cloned, added or started without the Operator's click. One quiet line in the Agents tree and the Projects view leads to them; a clone shows how far it is, can be stopped and leaves no half folder; an offer can be put away on this machine and taken back ([the design](design.md#the-places)).
- [ ] The Operator's check: the cards that are there now after the install, and a note, a topic and a card of Ready on two machines once kalfa's sync runs there; the faults they name are fixed within this step.

## 11. The island

**Done when:** every place of the window has the look of
[design.md](design.md#the-look) in each of the six themes, on Linux and on the
Mac, with the motion of its mockup; the launcher has the new icon; and the
Operator says the part is done.

Each step goes through the whole window for one thing, and booster can be
installed after each. `make demo` shows a step before that, with stand-in agents.

- [x] The window: glass with round corners on Linux, the well, the island at rest, the views' buttons on the glass in place of the bars, and the six themes. Seen by changing the theme and dragging the window (2026-12-23, PR #116).
- [x] The Mac: the system's glass behind the page with the window's three buttons on it, blurred and bent by slow water, with sliders for each. First the proof that the page can be seen through there. Seen on the Operator's Mac (2026-12-30, PR #203).
- [x] The island opens: a question with its answer, the search, a note, a new session, and a word when work is done, each in a form of its own. Seen when an agent asks (2026-12-23, PR #118).
- [x] The Agents tree and Activity as in the mockup: marks, the plate that glides, and the light along the branch. Seen when a worker starts and ends (2026-12-23, PR #119).
- [x] The map: the tree unfolds into every Agent with its sessions and threads, and folds again. Seen with one key (2026-12-24, PR #120).
- [x] The card on hover: what the work of a session is for and where it stands, in two sentences of a small model. Seen on a row of the tree and on the map (2026-12-24, PR #121).
- [x] The Board, the Overview, Settings, the dialogs and the code room in the new look, light in Frost. Seen place by place (2026-12-24, PRs #122 to #129).
- [x] The icon in the launcher and in the app, the opening, and the end of what only the old look used. Seen at a start (2026-12-25, PRs #131 to #135).

## 12. The syncs between the machines

**Done when:** a Task that stopped on one machine goes on on the other with one click
and no sync command, in both directions; a sync that is blocked says why in less than a
minute after a wake; and both are proved on the Operator's two machines.

kalfa does the sync and has the Plan of the whole (`docs/plan-sync-in-booster.md` in its
repository). These are booster's steps, asked for in the request thread
`booster-starts-the-memory-syncs-by-itself-shows-their-state`. The Operator picks from
pictures before a step with a screen is built.

- [x] (a) The syncs start by themselves: at the core's start, a wake, the network, the focus and a card, and every two minutes while a window is open ([design.md](design.md#the-memory-sync)). Seen in `GET /api/sync`, with a stopped core in place of a sleep (2026-12-26, PR #137).
- [x] (b) The state in the island: in step, syncing, offline, or blocked with its reason; one notification for each block, and "Update kalfa" with one click ([design.md](design.md#what-the-operator-is-told)). Seen with an old kalfa in an instance of its own (2026-12-26, PR #141).
- [x] (c) Continue here: the work that a session on the other machine holds, with what comes and what stays behind, and one click that goes on with it ([the picked form](design.md#continue-here)). Seen in both directions between two scratch homes with a real core and the real kalfa on each (2026-12-26, PR #143).
- [ ] (d) Before sleep: the machine's signal starts a run that takes unfinished code too, and holds the sleep until it ends. Seen by closing the lid of each machine: the Mac did it (2026-12-30), the Linux laptop is open.

## 13. Releases, updates and the takeover

**Done when:** a release is made by the pipeline and can be got from GitHub; booster
updates itself from it, by a command and by itself, with a way back; a restart after a
local build is one action that waits for nobody and ends no program; and what nobody saw
on a Mac is named.

`develop → release pull request → the Operator's yes → checks and review → main → release → this machine gets it → the running booster takes it over → it stays, or the version before comes back`

1. A version is one build of booster, window, core and command together, and names its commit.
2. It comes from one of `[release, develop, branch, local]`: the pipeline made it from `main`, for Linux and for macOS together; the machine built it itself, from a commit of `develop` or, as a try, from a branch; or `make install` built it on the machine from any branch.
3. A release is made only after the Operator's yes to its pull request, from exactly the commit whose full checks and review are good, and nobody changes it later. Its number is `major.minor.patch`: a patch for a fault or a small improvement, which the pipeline raises by itself; a minor for a new feature, which the change that completes it raises on purpose; a major for a large change, on the Operator's word.
4. In a takeover the running version gives the next one all that it holds, and no program ends.
5. A takeover waits for no agent, only for booster's own short work, a minute at most, and for the Operator's hands: an open window saves, closes and opens again.
6. It is started by one of `[command, click, by itself]`. By itself booster looks for a new version, each hour for a release and each minute for a commit of `develop`, and takes it over when nobody touched the window for five minutes; a setting turns that off.
7. A release never replaces a local version by itself. A commit of `develop` does, on a machine that follows `dev`.
8. Each new version is on trial. Before the takeover it must be able to read all that it will get; after it, it must answer and hold all sessions for a minute, or the version before takes its place.
9. The version before stays on the machine, and the way back is a takeover too. A version that was taken back does not come again by itself.
10. booster's own files have forms with a number, and a version reads its own form and every older one.
11. A new form is written only when the version before reads it too, so the way back always finds files that it can read. A session is never lost on it.
12. A build that cannot read the files is refused before the takeover.
13. An old kalfa stops no update.
14. A crash of the core and a reboot are no takeover.
15. A machine follows one of `[release, dev]`. The default is `release`. `dev` is for the machines of those who work on booster, and one command sets it, once on each machine. A machine that follows `release` never sees a commit of `develop`.
16. What a machine on `dev` takes is the newest commit of `develop` whose CI is good. It builds that one itself, from a copy of the source in which nobody works. A change of pages alone makes no build, and one that does not build or that fell does not come again by itself.
17. A try is a build of a branch before its merge, on one machine that follows `dev`. One command starts it. It ends when `develop` has the branch, or with a click, and `develop` replaces it only then. The build of a try that ended with a click stays on the machine, marked as left, until the next build comes, and no fall goes back to it.
18. kalfa can follow its own `develop` on a machine, and kalfa's own document says whether it does. booster then brings kalfa up to date first, syncs the memory next and looks for its own version last: at its start, after a wake and when the network returns. That sync waits for kalfa five minutes at most and comes whatever kalfa answers. A window that gets the focus and a card share it meanwhile; a click on the sync and a sleep wait for nothing.

- [x] (a) The takeover, by `booster takeover`: an agent in a turn, one with an open question and a shell with a running command go on. Seen with Claude Code in an instance of its own on Linux.
- [x] (b) `make install` takes over; the trial, the version before and the way back; the window opens again as the new version. Seen with a version that brings a new form, falls and goes back with all sessions, and with a window on a display of its own.
- [x] (c) The pipeline, up to the first public release, 0.1.0. Seen on Linux in a closed box with the file from GitHub: the install in an empty home, `booster update` from an older number, and the way back, while a command in a shell ran on. The file for macOS was built and checked on a Mac of GitHub, and its core did the same on a Mac of a person (2026-12-29). On the same day two releases came by themselves there with a window open: the window was connected to the new version within three seconds, and the programs of all sessions ran on.
- [x] (d) `booster update` from a release. Seen on Linux with two builds in a home of their own and a stand-in for GitHub: a command in a session ran on through the update and the way back.
- [x] (e) The update by itself, with its setting, which is on since the first real update by command worked. Seen on Linux with a real window on a display of its own: the release waited while the pointer moved, took over once it rested, and the window opened again as the new version while a command in a shell ran on. The page's five minutes were ten seconds there.
- [x] (f) What the window shows of it, picked from pictures: the number beside booster's name, two jellyfish in the island, the word after it, and the rows in Settings. Seen on Linux in a window on a hidden desktop, with builds of three numbers and a stand-in for GitHub: the update by a click, the way back, a refusal and a version that fell.
- [x] (g) The docs for people who install booster, and the first update of the daily booster: 0.1.0 took over from a local build with 35 sessions at work in 0.9 s, and no program ended.
- [x] (h) The builds of `develop` on a machine that follows `dev`, with a version that gives no answer as a second kind of fall, and the try of a branch. Seen on a Mac with a real core in homes of their own, a local repository and a stand-in for GitHub's API, while counters ran in sessions and lost no number. A commit came by a click, and the next by itself once the hands rested. A red CI and a page alone made no build. A version that was broken on purpose and one that gave no answer both fell, and neither came back after a restart of the core. A try ended with a click, and another once `develop` had its branch. A home that follows `release` asked for releases alone. A look came every five seconds there, a trial took ten seconds and silence ten.
- [x] (i) kalfa first. Seen on a Mac with a real core and a real kalfa in homes of their own, with a local repository in place of GitHub. A home with an old kalfa had the new one before its first sync, at the start, after a wake and when the network returned; the sync came 1.4 to 1.6 s after the switch. It came with the kalfa that ran when the new one was broken on purpose, when the repository was gone, and after the limit when the update took longer. In the look of each minute a sync ran while a kalfa was built. The window told a block, a fall and what kalfa installed, once each and not again after a restart of the core, and a click brought the kalfa before, also when the live one gave no answer. A takeover of booster in the middle of an update left it to its end. A home whose kalfa follows its releases and one with a kalfa from before the command were as before. A sleep was a core that was stopped for 17 seconds, the network's address came from a file, and the limit was 20 seconds in the one case that passes it.
- [x] (j) A wake with the window open, and the whole on one build. Seen on a Mac in one home where booster and kalfa both follow `develop`, with a core that looks at itself and the page in a browser. At the start, and after a wake with a focus in the same moment, the order was the switch of kalfa, the sync by the new kalfa and booster's look at itself, all within three seconds, and no older kalfa synced in between. A commit of booster's `develop` took over after a click and the next one once the hands rested. One that was broken on purpose fell, and did not come back after a restart of the core. A try began with one command and ended once `develop` had its branch. A click on a new version ended the wait for a kalfa that was still being built. A counter in a session lost no number through the takeovers and the fall. Local repositories stood in for GitHub, a core that was stopped for 17 seconds for the sleep, and a word of the page for the five quiet minutes.

## 14. The Desk

**Done when:** the Operator does a day of their talks and of their supervised code on the
Desk, with no terminal multiplexer beside booster; the list of Conversations is gone; and
the Operator says the part is done.

`the Operator opens a tab → says in which folder and with which words it begins → the agent works while they watch → they close the tab`

1. The Desk is a place of the window with one row of tabs, and the terminal of one tab below it.
2. A tab holds one agent, `[Claude Code, pi]`, in one folder, and has a name.
3. A new tab begins in the prompt bar. The first words start the agent. Esc shows the terminal at once.
4. The folder is `[its own, a chosen one]`.
   - Its own: for a talk. booster makes it in `~/Conversations`, a place that is a setting.
   - A chosen one: for work, such as a repository that no Agent owns.
5. The Operator arranges the tabs: names, moves and closes them. A tab stays until it is closed, also after a restart, and it does not sleep. The search finds a closed one.
6. The agent does only what the Operator types in its tab. It starts no workers, takes no cards, and sends a request to an Agent only when they say so. The answer starts no turn: it is a plate in the bar of the tab, and the agent reads it with the next prompt.
7. Claude Code asks for permission as in any terminal. booster does not change that mode.
8. A repository belongs to one of two ways of work, `[Agents, Desk]`. When an Agent owns it, the prompt bar leads to that Agent, and supervised work there is in the session of its worker. All other folders are for the Desk.
9. A tab is on the Desk alone, and not in the Agents tree. One that waits counts in the amber bead and stands in For you.
10. On the Desk the Agents tree and Activity are away, and come back when the Operator leaves. Shells stays below, in the folder of the tab, open or folded as it was.
11. One key opens the Desk and leads back. The keys for a new tab, the next one and a close are those of the sessions.
12. A tab of the Desk and a thread of an Agent ([part 17](#17-threads-owners-and-reports)) have one form: the same row of tabs, prompt bar and keys. A thread gives work to others; the agent on the Desk does the work itself while the Operator watches.

The Operator said yes to the statements and to the picture on 2026-12-30. The form in the
window and the reasons are in [design.md](design.md#the-desk). The steps (a) and (b) are of
Conversations, the design before it, and its other steps are not built. Of these two stay the
prompt bar, a talk's own folder, the key, the first prompt that is kept, and the sleep, which
the threads need. What goes is the list with its days and Closed, the row in the tree, and
the command `booster sleep`. kalfa changes nothing for this part; that an answer starts no
turn comes with step (a) of part 17.

- [x] (a) The riskiest slice, with kalfa's part: a conversation that a command starts in a folder of its own sends one request, sleeps, and gets the result back ([agents.md](agents.md#a-talk)). Seen in an instance of its own with a real core and the real kalfa, and a stand-in for Claude Code: a question and an answer each woke the conversation and came once, over a takeover and over a restart of the core, and the answer for a closed one stayed in kalfa (2026-12-29).
- [x] (b) The place in the tree, the list and the prompt bar with its way into the terminal; Folders is gone. Seen in instances of their own: with the real Claude Code a start that asked whether the folder can be trusted and one whose bar went into the terminal, and with a stand-in two conversations, a rename and the close of each. The Operator tried it in a window apart and said yes (2026-12-29).
- [x] (c) The Desk for talks: the switch, and a row of tabs to open, name, move and close, with the left side and Activity away. The list, its row and `booster sleep` are gone (#193). The Operator opened two talks with the real Claude Code in a window apart, moved one and said yes; the close, the names and the order after a restart of the core were seen with a stand-in (2026-12-30).
- [x] (d) The folder that the Operator chooses, in the prompt bar, and a setting for the place of the talks. "New session in a folder" is gone from Search Everywhere (#196). The Operator began a talk with the real Claude Code in a window apart, found that the + did nothing beside an open new tab, and said yes once each click opened one more. A tab in a repository that no Agent owns, its close, and a repository that leads to its Agent were seen with a stand-in, in Chrome; the tab in WebKit too (2026-12-30).

## 15. Autonomous cards

**Done when:** the Operator marks a small card in the note box and next touches it in For
you, with its brief; the two limits hold; a refused decision and an undo are carried out;
five real cards of booster went that way; and the Operator says the part is done.

`the Operator marks a card → it gets a goal and a proof → it waits for its turn → an agent works and decides → one end, with a brief → the Operator accepts, changes or undoes`

1. A card has a mode, one of `[guided, autonomous]`. Guided is the way of today, and the default.
2. Only the Operator sets the mode. The mark is their yes to the work, so the card needs no move to Ready. An agent can suggest it.
3. A Project is `[open, closed]` to the mode, and closed until the Operator opens it. A card of a closed Project, or of no Project, cannot get the mark.
4. A marked card needs a goal, a kind, and a Done when that a check can prove. The sort writes what is missing. When it cannot, the card stays in Inbox and says what it needs.
5. A card that has all three stands in Ready and shows its goal. It starts after 15 minutes at the earliest, and a change of its words starts them again. Until the start one move takes it back. The mark also goes when the card is deferred or moves to another Project.
6. A card can be held by one of `[the 15 minutes, two autonomous cards in work in its Project, five ends that wait, a card that it depends on, the pause, the limit of the plan]`, and says by which. Start now passes all of them.
7. The machine where the Operator set the mark starts the owner of the card itself, as for a move to Ready ([part 17](#17-threads-owners-and-reports), step (c)). With a kalfa that cannot do that yet, it gives the card to the main session of its Project, which starts a worker.
8. The agent asks nothing. It takes its own recommendation, and writes down each decision with its alternative. It repairs only what the card asks and what has the same cause. Other finds become guided cards.
9. The work comes to one end of `[done, design, stopped]`.
   - Done: the Done when holds, and the change is merged with main green. For research the answer is the result.
   - Design: the design is ready and nothing is built. Screen and structure work stops here first. After the Operator's yes the same card goes on to done.
   - Stopped: it needs the Operator, for one of `[payment, infrastructure, install, secret, loss of data, goal not clear, tried and cannot be done]`. Their answer sends it on.
10. Each end has a brief of one screen: what changed, the decisions, how to see it and in which version, the proof and its gaps, and how to undo it.
11. An end waits in For you until the Operator does one of `[accept, change, undo]`.
    - Change: they refuse a decision, and the card goes on before new ones. What is merged stays until then. The refusal goes to memory.
    - Undo: an agent takes the merge back, and the card is in Inbox again, guided.
12. The Operator can make a card guided at any time, also in work.
13. In booster a merge of an autonomous card makes no release, as no merge does. It goes out with the next release that the Operator says yes to. An urgent repair, of a booster that does not work or loses data, is proposed for a release at once.
14. The pause holds each start on this machine, of guided cards too. Work that runs goes on to its end. The pause of [part 20](#20-a-pause-of-all-work) stops that too.

The form in the window, the border with kalfa and the reasons are in
[design.md](design.md#autonomous-cards). The Operator said yes to the statements and to the
pictures on 2026-12-29; statement 13 follows their decision of 2026-12-30 on releases.

- [x] (a) The thinnest way through, with kalfa's part in one request: the switch in the note box, the fifteen minutes, the start, and the brief in the card. Seen in an instance of its own with the real kalfa.
- [x] (b) The answers: a decision refused, an undo, and a stopped card with its reason and its question; each goes on before new work. Seen with one card of each in that instance.
- [x] (c) What holds a card, and says so: two in work, five ends, a card that it depends on, the pause, the plan's limit; and Start now. Seen with six cards marked at once, a stand-in agent and the real kalfa (`holds-run.mjs`); the five ends and the limit were made for it.
- [x] (d) The first real cards: the new kalfa on both machines, the changed words of the rules with the Operator's yes, booster opened. Seen with five small cards of the Board, marked by the Operator on 2026-12-31, which all reached For you as done, two at a time (pull requests 244, 246, 247, 252, 253 and 256).
- [x] (e) Cards that are there already: the switch on the open card, what the sort writes for a marked one, what it asks, and a closed Project opened from the note box. Seen with the words of two raw cards of last week in an instance of its own, with the real kalfa and the real sort; `autonomous-later-run.mjs` shows the way with stand-ins.
- [ ] (f) Screen and structure work: the end Design, its brief with the pictures, and the same card that goes on after the yes. Seen with one real card of the kind screen.
- [ ] (g) Releases: a merge of an autonomous card waits for the next release that the Operator says yes to, and an urgent repair is proposed at once. Seen in two releases on GitHub, one of each sort.

## 16. The walkthrough

**Done when:** the Operator starts a walk through the last merged work from the code room,
asks a question in the middle of it, gets the answer on the same stage, and keeps an idea
from it as a card; that is so on both machines, with the voice; and the Operator says the
part is done.

`code → one real case → it plays on a stage by itself → the Operator asks, it answers, it goes on → an idea becomes a card`

1. A walk shows one piece of code: `[work that is just done, any part of a system]`.
2. It follows one case through that code: somebody does something, and something comes back.
3. The case plays on a stage: `[drawing, real page?]`.
   - Drawing: a box for each part that works. It comes when the case reaches it.
   - Real page: the running app, for a change that one can see. Not tried yet.
4. A voice tells the case as one story. A question opens it, each sentence grows out of the one before, and the end comes back to the first scene. It talks as a calm colleague thinks aloud, and does not read a text.
5. The story is cut into beats: `[something moves on the stage, words in the code light up]`. A beat begins with its first word, so the picture follows the voice.
6. The stage shows no sentence while the voice speaks. The sentence stands there at a pause, and when the voice is off.
7. A beat names its lines of code. A program checks that they exist.
8. It goes on by itself, with one breath between two parts. A pause inside a part follows the meaning. It never asks the Operator to do something: the agent's own cursor clicks and closes things.
9. The beats make parts, in this order: the whole, what breaks in it, then the inside of a box beside its code, and what breaks there.
10. To break means to take a part of the code away and see what goes wrong. That is how a safeguard or an abstraction explains itself.
11. Only the Operator stops it: `[ask, pause]`.
    - Ask: typing at any moment, or a click on a box or a line of code. It stops at once.
    - Pause: Space. At a pause it offers a question that is worth it, and Tab asks it.
12. An answer is one to three beats, told in the same way on the same stage. Then the walk goes on by itself, from the sentence where it was stopped.
13. An idea of the Operator is answered in the same way: it is drawn, with an honest verdict and its price.
14. An idea that they like becomes a card on the Board.

The reasons and what the trial showed are in [walkthrough.md](walkthrough.md). The Operator
said yes to the statements on 2026-12-29, and expects them to change with use.

- [x] (a) One walk, on the Mac: a button beside the changes of the last merged work; a run writes it, and it plays beside the real editor, with the voice from a folder there. Seen on a merge of that week. (PR #187)
- [ ] (b) The question: typing or a click stops the walk, the answer comes on the same stage, and it goes on from the sentence. Seen with three real questions.
- [ ] (c) The idea: its verdict and its price, and one key that makes the card. Seen with an idea in Inbox. Then it is [measured](walkthrough.md#how-to-tell-that-it-is-used) before the next steps.
- [ ] (d) The voice on each machine: fetched after a click, its checksum compared, run without network, and the times of the words on Linux. Seen on both machines.
- [ ] (e) Any part of a system: a walk from a folder, a file or a question. Seen on a part that the Operator picks.
- [ ] (f) The real page as the stage: first a trial on a change that one sees, then the build. Seen on a change of booster's own window.
- [ ] (g) Ask about code goes, once the walkthrough answers what it did. Seen when a selected line can be asked about without it.

## 17. Threads, owners and reports

**Done when:** for one week no report starts a turn in a session that the Operator talks to,
each Task has one owner that asks and answers for it, everything that waits stands in For
you, and two threads of one Agent went on side by side; and the Operator says the part is
done.

`the Operator talks in a thread → a yes makes a Task → one owner does it to the end → its report lies beside the thread → a yes starts the next Task`

The work:

1. A thread is one session of an Agent, in which the Operator talks about one subject. An Agent has several side by side. Together they take the place of the one main session.
2. A thread does `[talk, look up, keep memory and cards, give work away]`. It changes no file of a repository.
3. Work becomes a Task with the Operator's yes. A Task has one owner, `[worker, orchestrator, another Agent]`.
   - Worker: the work has one part.
   - Orchestrator: it has several. The orchestrator starts the workers, sends the requests and gets all the answers.
   - Another Agent: all of the work is in its repository. The thread sends it as a request.
4. A worker that finds a second part becomes the orchestrator of its Task. Its session, its short id and its talk stay.
5. The owner of a Task that runs holds all talk about it. A part asks its owner, and only the owner asks the Operator, who reads and answers it in the [global session](#21-the-global-session) too (since 2026-12-31).
6. A remark about that Task can also be made in a thread. The thread sends the words to the owner and says in one line who got them. The answer comes back to where the remark was made (since 2026-12-31; until then it came in the owner's session).
7. A Task that runs is `[in work, waits, asks, stuck]`.
   - Waits: the owner names what it waits for, such as CI, a part or another Agent.
   - Stuck: the owner stopped and names nothing, or its program ended.
8. A Task ends with a report: `[done, not done]`, the proof, what nobody checked, what is left, and what comes next: a continuation, with which the owner goes on, or an idea as a question ([part 19](#19-agents-go-on-and-inbox-is-the-operators), statements 1 to 7).
9. A report starts no turn. It lies beside the thread that started the Task, and the agent there reads it with the Operator's next prompt.
10. The Operator does one of `[seen, answer an idea, talk about it]`. The answer Now gives the idea to a new owner, as a move to Ready does, and the thread stays quiet.
11. After the end the thread answers questions from the record of the Task. A change is a new Task.
12. For you is one list for all Agents, `[question, stuck Task, report]`, the oldest question first. The amber bead opens it and counts the questions and the stuck Tasks.

The threads:

13. A thread begins `[with a key, with a proposal]`. Proposal: the words start another subject, and booster offers a new thread for them. It moves nobody by itself.
14. A new thread knows the memory of the Agent, its open Tasks, and the name and one sentence of each other thread. It reads the talk of another one only when asked.
15. A thread is `[awake, asleep, closed]`. It sleeps after an hour with no word, and the next word wakes it. It stays until the Operator closes it, and the search finds a closed one.
16. When the thread of a report is closed, the report lies at the Agent and in For you.
17. A thread and a tab of the Desk ([part 14](#14-the-desk)) have one form: a tab with a name and a state, one session, and the prompt bar as the start.
18. booster and kalfa hold all of this. A harness must only start, resume and take a prompt.

Added while step (d) was built, on 2026-12-31:

- a. The first thread begins when the Operator opens the Agent, and each further one with the key of a new tab, in the prompt bar.
- b. Threads stand in the order in which they began, until the Operator moves one. The one that has lived longest is the first thread.
- c. A report is `[a thread's, the Agent's]`. A thread's: the thread that started the Task lives. The Agent's: no thread started it, as with a card moved to Ready, or that thread is closed.
- d. A report of the Agent lies beside each of its threads and once in For you. One "Seen" takes it from all, and the Operator's next prompt in any thread tells the agent there of it, once.
- e. A prompt that booster sends to an Agent and to no certain session goes to its first thread.
- f. An Agent with one thread has no row of tabs and works as before.

Added while step (e) was built, on 2026-12-31:

- g. A part is work that was started by a session which has work of its own that goes on. That session is its owner, and what a part asks at the end of a turn goes to the owner as a prompt.
- h. What a program asks by itself, such as a permission, is the Operator's, also in a part: no agent may answer it.
- i. A part that is stuck is told to its owner once for each stop. When the owner rests too, the whole is stuck, in one row that names the part.
- j. An owner names what it waits for with `[a card, a part that goes on, a background task, a planned wakeup]`. After a minute at rest with none of these it is stuck. In a pause of all work, on the screen and on another machine nothing is.
- k. A request on which no session works is stuck too.
- l. The Operator can leave a stuck one. It comes back with the next stop.

Added while step (f) was built, on 2026-12-31:

- m. The offer names the other subject. It is `[taken, left]`. Taken: a new thread begins with the same words, and the turn that they began in the old one stops. Left: by "Stay here" or by the next words.
- n. booster makes every offer, in one form and in one place. In a thread it notices the new subject itself, after the words went to the agent. In the [global session](#21-the-global-session) the agent asks booster for the offer.
- o. Only words that the Operator typed are judged, never a prompt of a program or of another agent.
- p. A thread is in use while `[a turn runs, its program asks, a background task or a planned wakeup is left, text is not sent, the window stands in it]`. The hour begins after the last of these.
- q. The words that wake a thread are the Operator's own, as if typed in its terminal.

The form in the window, what changes from today and the reasons are in
[design.md](design.md#threads-owners-and-reports). The Operator said yes to the statements
and to the picture on 2026-12-30. Each step names who builds it; kalfa's part is asked for
in a request when its step begins.

- [x] (a) kalfa: a report starts no turn. It waits, booster says so as it does today for a result that no session took, and the next prompt brings it. Seen when a worker ends while the Operator writes. (kalfa PR #164)
- [x] (b) booster: the report beside the main session, in the column that folds and as the plate, and For you behind the bead. Seen with a question, a report and a session of no Task that asks. (PR #201)
- [x] (c) Both: Start on a report, and a move to Ready, give the card to a new owner directly, and no turn starts in the main session. Seen with one card of each. (PR #208)
- [x] (d) Both: a second thread in an Agent, as a tab in the row that step (c) of part 14 builds, with the prompt bar; each report goes to its own thread. Seen with two threads that each start a worker. (kalfa PR #191, PR #232 and #234; `frontend/scripts/threads-run.mjs`)
- [x] (e) Both: only the owner asks, and a stuck Task stands in For you. Seen with one case of each. That a remark reaches the owner is step (d) of [part 21](#21-the-global-session), and that a worker leads its Task is step (h). (kalfa PR #202, PR #274; `frontend/scripts/stuck-run.mjs`)
- [x] (f) booster: a thread sleeps and wakes, and booster proposes a new one when the subject changes. Seen in a day with three subjects. (PR #276; `frontend/scripts/thread-sleeps-run.mjs`, and with the real Claude Code and a rest of 25 s)
- [x] (g) kalfa: a hook refuses a file change, a commit and a merge in a thread, and the rules and skills say thread and owner. Seen when an edit is refused and a card is still written. (kalfa PR #198; `frontend/scripts/leads-run.mjs`)
- [x] (h) Both: a worker that finds a second part starts it and leads its Task. It gets the result as a prompt, booster shows its parts below it, and they end with it. Seen with a worker that leads a part and a request. (kalfa PR #199, PR #255; `frontend/scripts/leads-run.mjs`)

## 18. The calm Agents tree

**Done when:** for one week no row stood in the tree whose Task was closed, and it fitted the
Operator's window without scrolling; they could say what each worker in sight does without
opening it; and they say the part is done.

`work that goes on or needs the Operator has a row → the row says its type, for whom it is and what goes on → its Task closes and the row goes → the report tells the result → Seen ends the session, and Past has it`

1. The tree shows work, and not each session that lives. The Agent on the screen is open, and each other one is its header. Its arrow opens one more, until another Agent comes on the screen.
2. A header is the Agent's main session: the mark with its state, and what it asks or does. A shut one also counts its rows that ask and that work.
3. A row is one piece of work, held by one session: `[worker, orchestrator, request, the Operator's own]`. The workers of an orchestrator and of a request hang below it.
4. The mark of a row has three parts. The sign is the type, the colour is the Agent that the work is for, and the dot is the state.
5. The second line says in at most five words what goes on: `[does, asks, waits for]`.
   - Does: made anew every five minutes while the agent works and the row is in sight.
   - Asks: the question itself, in amber.
   - Waits for: a part, another Agent or CI, as its owner names it ([part 17](#17-threads-owners-and-reports), statement 7).
6. A row goes when its work is over: `[its Task closed, its request ended, the Operator closed the session]`. An open clause of the Done when does not keep it. When its agent works or asks again, the row is there again.
7. The report tells what came of the work. Its session lives until the report is seen, asleep after an hour. A part of an orchestrator or of a request ends with the whole.
8. After that the session is a past one, and Bring it back starts it again.
9. A request has a row only at the Agent that does the work. One that waits for the Operator's release has a row too, in amber.
10. An Agent is at rest when it has no row and its main session asks nothing and did nothing for an hour: a mark on one line at the foot. The Agent on the screen is never at rest.
11. Rows stand in the order in which their work began. No change of state moves a row or an Agent.
12. The order of the Agents is the Operator's, and a new Agent comes after all others.
13. The Operator hides an Agent and brings it back. A hidden one is a mark on the line at the foot, with its state, and stands in its place while it is on the screen. Hiding changes nothing of what its sessions do or ask.

The reasons and what was rejected are in [design.md](design.md#the-calm-tree), and the form is
in `design/mockup/tree-calm.html?picked`. The Operator picked the form, the end of a row and
the marks on 2026-12-30. Statements 12 and 13 come from a card of theirs of that evening. How
they are met, with [the form of the foot](design.md#the-order-of-the-agents-and-the-hidden-ones),
was decided in the night after it, while they had asked for work without questions, and waits
for their look.

- [x] (a) Both: the row goes when its Task closes, also with a clause open, and its session lives until Seen and is then in Past. Seen with one Task closed "not met" and one that holds, in a run with the real kalfa (#226).
- [x] (b) booster: the Agent on the screen is open, the others are headers with counts, and those at rest join the hidden ones of (f) at the foot. Seen with twelve Agents, by mouse and keys, 900 px high (`frontend/scripts/one-open-run.mjs`). (PR #245)
- [x] (c) booster: the marks with sign, colour and state, and a request as one row with no line at its sender. Seen with each type, with a worker of a request, and with a request before and after its release (`frontend/scripts/row-marks-run.mjs`). (PR #266)
- [ ] (d) booster: the second line. Seen in a day of real work, with the runs of that day counted beside the estimate in the design.
- [x] (e) booster: the same marks on the map, in Recent and in For you, and the entry in CHANGELOG.md for the whole. Seen in each place with the same session, for each type (`frontend/scripts/same-marks-run.mjs`). (PR #270 and #278)
- [x] (f) booster: the Operator's order of the Agents, and the hidden ones as marks at the foot. Seen with twelve Agents, by mouse and by keys, over a restart of the core and of the window. (PR #233)

## 19. Agents go on, and Inbox is the Operator's

**Done when:** for one week no work with the Operator's yes stood still because its next step
lay in Inbox; the Operator says that outside From agents Inbox has only cards that they know; and
they say the part is done.

`the Operator says yes to work → agents go on with its next steps to the end → what needs the Operator is a question in For you → Inbox has the Operator's cards, and one row for what agents found`

1. What an agent names beside its work is one of `[continuation, find, idea]`.
   - Continuation: it belongs to a goal that has the Operator's yes. It is the next step of the design, or what is left of the Done when.
   - Find: a fault that the agent proved, outside that goal.
   - Idea: new work that no yes covers.
2. The Operator's yes to work is a yes to all its continuations. Agents start them and do not ask.
3. A continuation is no new card. The card of the work stays open, shows its steps, and goes from one to the next.
4. A continuation can wait for a thing that it names, such as a release or a machine. It goes on when that is there.
5. It stops only for one of `[payment, infrastructure, install, secret, loss of data, goal not clear, tried and cannot be done]`. Then the card stands in For you with the question, and never in Inbox.
6. Each step is seen: In work shows it, and the report says what ended and what began. The Operator can stop the work at any time. Its card is then in Inbox, as the Operator's.
7. An idea is a question to the Operator, `[now, later, not]`, in the session where they talk about the work, else in the report. It waits there for an answer. Only Later makes a card.
8. A find becomes a card, and no work waits for it. The report names it.
9. A card in Inbox is `[the Operator's, an agent's]`.
   - The Operator's: they wrote it, asked for it, put it off with Later, or took it.
   - An agent's: each other one, of any size and kind. A quote of the Operator's words does not change that.
10. The Operator's cards stand in New, the topics and Deferred, as before. The agents' cards stand in one row, From agents, directly under New: by Project, the newest first, those that are put off at its foot. They count in no topic and not in the number of Inbox.
11. With one card of From agents, with several or with all of a Project the Operator does one of `[start, take, close]`. Start is the move to Ready, and Take makes it the Operator's.
12. All that an agent writes on a card has one form: a title of 8 words at most, one sentence on what is wrong for the Operator, and one on how they see that it is done, each of 20 words at most. The proof and the places in the code are folded, for the agent that does the work.

The reasons and what was rejected are in [design.md](design.md#cards-from-agents), and
the form is in `design/mockup/inbox-apart.html?picked`. The Operator gave the base,
statements 1 to 3, on 2026-12-30. The rest and the form were decided in the night after it,
while they had asked for work without questions, and wait for their look. Two of their
standing rules say the opposite of statement 2, that a next step waits as a card and that each
step needs a yes; they change with the Operator's word, before step (b).

- [x] (a) booster: the row From agents, with Start, Take and Close for one card, several, or a Project. Seen with a copy of real cards, by mouse and by keys. (PR #230)
- [ ] (b) Both: a close names what comes next by its kind, a continuation starts by itself, and the card of the work stays and shows its steps. Seen with a card of three steps that needs one move by hand.
- [ ] (c) Both: a continuation that waits, one that stops with a question, and one that the Operator stops. Seen with a card of each.
- [ ] (d) Both: an idea on a report and in a session, with Now, Later and Not. Seen with one of each.
- [ ] (e) Both: the short form. kalfa refuses a longer card, the sort writes it too, and the open card folds the rest. Seen with a refused card and with a find of real work.
- [ ] (f) The cards that are there: an agent shortens them once with the old text in the fold, and those that are continuations join the card of their work. Seen on the Operator's Board, after their yes.

## 20. A pause of all work

**Done when:** with real agents at work the Operator pauses all of it from any screen, nothing
starts by itself until they say Go on, also over a restart of booster, and each agent that was
stopped then goes on where it was; and they say the part is done.

`the Operator pauses → each agent stops at a safe point → nothing starts by itself → the Operator says Go on → each stopped agent goes on where it was`

1. A pause has an extent, one of `[starts, all]`.
   - Starts: no card starts, and running work goes on ([part 15](#15-autonomous-cards), statement 14).
   - All: no card starts, and running work stops too.
2. Only the Operator pauses and goes on. No agent can. The pause stays after a restart or an update of booster, and it is for one machine.
3. In a pause of all a session is one of `[stops, paused]`.
   - Stops: a command of its agent still runs. The agent stops when that command ends. Cut off now ends the command at once.
   - Paused: no turn runs.
4. An agent that thinks or writes stops at once. An agent that asks the Operator keeps its question open.
5. Background tasks, such as a server or a test run, go on to their end. When one ends, it wakes its agent, and booster stops that turn too. A background subagent stops when its command ends, and its agent starts it again after Go on.
6. What programs send to a session waits in its line: results, requests, woken cards. A worker that an agent starts waits with its first prompt.
7. The Operator's own word passes the pause. The agent does that one prompt, then stands still again.
8. Go on ends the pause. Each session that was stopped is told to go on, and the lines move again.

The reasons and what was rejected are in [design.md](design.md#a-pause-of-all-work), and the
form is A in `design/mockup/pause.html`: in the island, on every screen. The Operator said yes
to the statements and picked the form on 2026-12-31, with form C, the same list beside the talk
of the global session, for when that session is built.

The Operator said on 2026-12-31 that the pause is done as a whole. Steps (e) and (f) are cards of their own.

- [x] (a) The thinnest way through, in the island: Pause all and Go on, for an agent that thinks and one that runs a command, kept over a restart. Seen with three real Claude Code sessions in an instance of its own.
- [x] (b) Nothing starts by itself: the end of a background task, a planned wakeup, a background subagent, a prompt that a program sends, and a worker that an agent starts. Seen with one case of each, with real Claude Code sessions (`pause-run.mjs`, `pause-starts-run.mjs`).
- [x] (c) The list in the pause: what still ends a command with Cut off now, what is paused, what asks and what waits, and the two bars on the rows of the tree. Seen with six sessions of a stand-in agent (`pause-list-run.mjs`), and Cut off now with a real one.
- [x] (d) pi stops and goes on in the same way. Seen with three sessions of the installed pi and a scripted model (`pause-pi-run.mjs`).
- [ ] (e) Form C, once the global session is built: the list beside its talk. Seen when the Operator asks for a pause there and clicks it.
- [x] (f) castro, which has the same extension as pi, also when the Operator hands a paused session off to a new conversation. Seen with castro 0.12.0 and a scripted model (`pause-pi-run.mjs <empty folder> castro`).

## 21. The global session

**Done when:** for one week the Operator gave their words and their answers for all Agents in
one session, and no session sent them to another one to type; no step that pays ran without an
answer that they typed to its own question; and they say the part is done.

`the Operator writes in one session → the owner of the work gets the words → its answer, question or report comes back beside that session → the Operator answers there`

1. The global session is the way in to all Agents. There is one. It belongs to no Agent, knows every Agent, Task and live session, and changes no repository.
2. It keeps nothing of its own. What lasts is in `[Task, card, request, memory]`, so it can begin anew at any time.
3. The Operator's words are `[question, remark, new work, answer]`.
   - Question: it answers from the records.
   - Remark: the owner of that Task gets it.
   - New work: the Agent that owns the repository gets it as a request. For a repository of no Agent it offers a tab of the Desk.
   - Answer: statements 7 to 9.
4. It says in one line who got the words. When two owners fit, it asks which one.
5. What comes back is `[answer, question, report]`. It stands beside the talk and starts no turn; the agent there reads it with the Operator's next prompt.
   - Answer: what an owner says at the end of the turn that a remark began.
   - Question and report: those of For you ([part 17](#17-threads-owners-and-reports), statements 8 to 12), of all Agents.
   - From another machine: what the last sync brought (how an answer gets there?).
6. A question is `[choice, yes, payment]`, and the owner names which.
   - Choice: each answer lets the work go on.
   - Yes: it allows one step that is hard to take back, such as a release, an install or a change of a live system.
   - Payment: statement 10.
7. An answer is `[typed, carried]`.
   - Typed: the Operator types it under the question. booster gives it to the owner as it is and adds nothing. No agent takes part.
   - Carried: the agent of the global session passes on what the Operator said in the talk. It counts for a choice alone.
8. A typed answer belongs to one question. When the owner asks something else by then, booster does not give it and says so.
9. What an agent sends to a session says which session sent it. No agent has a way to give a typed answer; the window alone has one.
10. A payment question names `[what, from whom, the amount, whether it repeats]` and the exact step. The answer typed to it lets this step run once. No other yes includes it: not one yes to several things, not a card in Ready, not the mark autonomous.
11. A guard in each agent's session holds this. It refuses every step that it knows as a payment and that has no such answer, and it refuses too when it fails itself.
12. The guard knows a payment by a list of commands and tools that can buy. It does not catch `[a way that is not on the list, a cost that comes later, a program outside an agent's session, an amount that the agent named wrongly, an agent that means to get round it]`. For these, no agent has a key that can buy. The Operator unlocks one for each purchase.
13. No session tells the Operator to type in another one. What a program asks by itself, such as a permission, opens over the talk and goes with its answer.
14. A thread stays for a long talk about one project. The global session offers one and gives it the first words. Its agent asks booster for the offer, which has the form of the one in a thread ([part 17](#17-threads-owners-and-reports), since 2026-12-31).
15. A switch of booster's, such as the pause of all work, stands in the same place, and no agent presses it.

The reasons, what the guard does not catch and what was rejected are in
[design.md](design.md#the-global-session). The form in the window comes from pictures, before
step (c). The Operator said yes to the statements on 2026-12-31. kalfa's guard is asked for in a
request; its other parts are, when their step begins.

- [ ] (a) booster: an answer typed under a question in For you reaches its owner unchanged, from the window alone. An agent's prompt says who sent it. Seen with a yes that the check takes, and an agent's, refused. Built, and seen with a choice in the real Claude Code and with an agent's call that is refused (`frontend/scripts/answer-run.mjs`). The first prompt of a session says it too, and one from a card in Ready, a marked card or Continue here says that. What is left is a yes that the Operator types in this field.
- [ ] (b) Both: the payment question and the guard with its list. Seen with an invented shop: refused, asked, run once after the typed yes, refused the second time, and refused after a yes to something else.
- [ ] (c) Both: the global session with what waits of all Agents beside it. It changes no file. Seen with a question that it answers and with new work for two Agents.
- [ ] (d) Both: a remark reaches the owner, and the answer comes back beside the talk, also beside a thread. It takes this over from step (e) of part 17. Seen with two owners at once.
- [ ] (e) booster: what a program asks by itself opens over the talk. Seen with a permission and with the question whether a folder is trusted.
- [ ] (f) Both: the rules and skills say it: no session sends the Operator to another one, and a long talk is offered a thread, by a command that asks booster for the offer of step (f) of part 17. Seen in a day of work.
- [ ] (g) Each Agent with a key that can buy: the key goes to where only the Operator unlocks it, and the daily work gets one that cannot. Seen when a purchase fails with the daily key.

## Later parts

Each is shaped when it comes, with its own Done when line: Actions with the
first default Action ("Generate run configuration"), agentic config, usage
analytics from kalfa's meter with optional Langfuse export, the classic IDE
services (debugger, run configurations), the File system view that Part 5's
mockup draws, pull requests in the Activity feed, the plugin API (see 34),
version control beyond the review, MCP servers, a flow that makes a new Project,
and Windows. kalfa's booster Module, which reaches booster's sessions as the
herdr Module reaches Herdr's, is a Plan in the kalfa repository (see 35).
