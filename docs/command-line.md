# The core and the command line

One binary has every role. `booster` opens the window and starts the core
when none runs; closing the window leaves the core and its sessions running.
An instance has one window: a second start brings it to the front.

## The commands

```sh
bin/booster                         # the window; -session <id> shows that session
bin/booster core                    # the core in the foreground; -updates-every sets how often it looks for a release (1h in the main instance, 0 for never in any other; see An update); -nudge nudges the kalfa Agents that have not taken a request (on in the main instance); -sort-after sets the wait before a sort of Inbox (5m in the main instance, 0 for never in any other); -autonomous-after sets the wait before an autonomous card starts by itself (15m; the main instance takes no other time); -kalfa-places keeps the cards in the folders that kalfa names (on in the main instance; see The files of the cards); -syncs starts kalfa's memory sync with your other machines (on in the main instance; see The memory sync); -kalfa-first brings a kalfa that follows its develop up to date before a sync, and sets how long the sync waits for that (5m in the main instance, 0 for never in any other; see kalfa comes first); -temporary-after sets how long a temporary shell stays with no command that runs (10m); -rest-after sets how long a thread that nobody uses, or a session whose work is over, rests before it sleeps, and one of which no report tells before it ends (1h; see Several threads and Finished sessions); -stuck-after sets how long a session rests with its work open and nothing named that it waits for before it shows as stuck (1m); -conversations sets where the talks get their folders while the setting `desk.talks` names no place (~/Conversations in the main instance, `conversations` in the state folder of any other); -name-sessions names the main sessions by the Operator's prompts and offers a new thread for another subject, and -brief-sessions says what each session is about (both on in the main instance, since each run takes a little of the Claude plan)
bin/booster list                    # the core's sessions, with the short id of the work that each one does (-json for programs)
bin/booster new -kind claude -dir ~/code/booster
bin/booster new -kind claude -dir <store> -agent kalfa -role main -prompt 'text'   # a session of a kalfa Agent (KALFA_AGENT, KALFA_AGENT_ROLE: main, orchestrator, request or worker), with its first prompt and a line below it that says who sent that (see Prompts that wait)
bin/booster new -kind claude -role conversation -prompt 'text'   # a talk on the Desk, for no Agent and in a new folder of its own (see The Desk)
bin/booster new -temp -dir ~/code/booster   # a temporary shell, which closes by itself ten minutes after its last command; it needs zsh (see Across a restart)
bin/booster prompt <id> 'text'      # an Action prompt as the agent's next turn, never into text the Operator has not sent, with a line below it that says which session sent it; -now types it at once, but not into a question or a menu, -if-ready at once or not at all, -submit=false types it only
bin/booster result -agent <name> 'text'   # the result of a kalfa Agent's work waits for the session that started it (-session <id>), else for each thread of the Agent (see Results that wait); -repository <key> names the repository of its Task; with no -agent, -session is a conversation
bin/booster transcript <id>         # the end of the talk in an agent's session, live or past, as plain text, for the agent of another one (see Several threads)
bin/booster rename <id> <name>      # an empty name takes it away
bin/booster close <id>              # -idle ends it once its agent's turn has ended, so a session can close itself; with -until-seen and -finished <task> or -request <thread> it lives until the Operator has seen the report on its work (see Finished sessions)
bin/booster restart                 # starts each agent's session again on the harness that is installed now, once nothing in it would be lost; -now does not wait, -cancel leaves those that still wait (see A new harness for every session)
bin/booster takeover                # this build takes the place of the core that runs, and the programs of all sessions run on (see An update)
bin/booster install <path>          # puts this build in the place of the booster at the path, keeps the one from before and takes over; make install runs it
bin/booster update                  # gets the newest release from GitHub and lets it take over; -back goes back to the version before (see An update)
bin/booster follow dev              # this machine builds and takes each good commit of develop by itself; release goes back to the releases, and with no word it says which (see The builds of develop)
bin/booster try feat/x              # builds the newest commit of a branch and lets it take over, before its merge, on a machine that follows develop (see A try of a branch)
bin/booster version                 # the number of the release and its commit, or a local build and its commit
bin/booster stop                    # ends the core and every session; an open window starts a core again
bin/booster project import          # each repository of a folder once: of the one that holds most of the Projects, else the home folder; -dir sets another
bin/booster project list            # each Project's worktrees, branches and kalfa project keys; -json
bin/booster project add [folder]    # the repository around a folder, by its main checkout; -name sets the name, -init makes the folder and a repository when there is none
bin/booster project remove <name>   # off the list; the files stay
bin/booster project move <name> <place>  # put it at a place in the rail, 1 the first
bin/booster card list               # the Operator's notes as cards, for agents: list, show, shape and link them, say who does the work, and that one waits (booster card help; see The cards for agents)
bin/booster icon set <file.svg>     # the icon of the Project around the folder; help has the style, check says what is wrong with a drawing, show prints the one that is kept (see The icon of an Agent)
bin/booster overview                # every Project's Tasks, Plans and deferred items, and the kalfa Agents; -refresh, -json; `booster board`, its name from before, does the same
```

The sections that these comments name are [The files of the cards](board.md#the-files-of-the-cards),
[The memory sync](machines.md#the-memory-sync), [kalfa comes first](machines.md#kalfa-comes-first), [The Desk](agents.md#the-desk), [Results that wait](agents.md#results-that-wait),
[Finished sessions](agents.md#finished-sessions), [The icon of an Agent](agents.md#the-icon-of-an-agent), [A new harness for every session](agents.md#a-new-harness-for-every-session)
and [The cards for agents](board.md#the-cards-for-agents).

## The core

A window that loses its core (a crash, `booster stop`) asks for it again
through `core.json`, which the window serves beside the page, and keeps its
tabs: the window finds the core that answers, or starts one, and each socket
attaches to it, since the core starts the sessions again with the same ids.
So with a window open, `booster stop` restarts the core from the binary as it
is now; to end the core and every session, close the window first. The window does not start a core
while the old one's unit still runs (a core that stops keeps it until its
process ends): systemd-run refuses a unit name in use, and the fork that
would follow puts the core in the window's cgroup.

### An update

`booster update` gets the newest [release](releases.md) from GitHub, puts
it in place and lets the core that runs become the new version; `make install` does the
same with a build of the checkout. The release is unpacked only when its SHA-256 is the
one that GitHub names, and it replaces nothing until it has run on this system and said
its number. It also takes the place of an installed local build, but not of a build in a
checkout. No login is needed.

The window does the same. An installed booster looks for a release each hour, and the
number of a newer one stands beside booster's name; a click on it has **Update now**.
**Settings, Updates** has that too, with a look at once and the way back. Afterwards the
window says which version runs, or why the new one did not hold. After an update by a
click it opens again as soon as no text waits to be sent.

An update waits for no agent: turns, open questions, background tasks and
commands in a shell run on ([how](stack.md#another-build-takes-over)). It waits only
for short work of booster itself, as the clone of a repository or the memory sync that
goes on when it begins, for a minute at most, and says so.
An open window saves its files, closes, and opens again as the new version: in its
place, on its workspace, with the session that it showed, and without the keys when
another window had them. It does so once nobody touched it for three seconds. Text
that is typed in a field and not sent, or an open box, holds it for as long as it is
there; a minimized window waits until it is shown.

The core of an installed release also gets it by itself, unless the setting **Update by
itself** (`updates.auto`) is turned off. It takes over once nobody touched a window for
five minutes and no window holds text that is not sent or an open box; with no window
open it waits for nothing. A local build is never replaced by itself,
and neither does a version come again that was taken back, by a fall or by `-back`. One
that did not take over is left until the next start of the core or the next release.
`core.log` says each step.

A new version is on trial for a minute. One that cannot take over, or cannot read the
files of the version that runs, is refused and changes nothing. One that the system does
not start, or that cannot begin, gives way at once to the version before, and one that
gives no answer for 30 seconds does too; no program ends. When its core falls later in
that minute the programs end with it, and the next start brings the version before, with
the sessions in their conversations. The window says which version did not hold and why,
and so does a notice of the desktop, for whoever is not at the window. `core.log` has the
reason too.

`booster update -back` exchanges the installed version and the one before, in the same
way. One that was left comes on trial again, since it may be one that fell. A core from
before the takeover cannot give its place: `make install` then says that `booster stop`
starts the new version.

### The builds of develop

Those who work on booster can have each change as soon as it is merged, with no release in
between. `booster follow dev` sets that for the machine, once; every other machine follows
the releases and sees nothing of it. booster then looks at `develop` at its start, after a
wake, when the network returns, each minute while a window is open and every ten minutes
with none. It takes the newest commit whose CI is good, builds it on the machine and says in
the window that it is here, with the first seven signs of the commit in the place of a
number. With no window open it takes over as soon as it is built, so a commit runs some
eleven minutes and the time of a build after its CI ended, at the latest. From there on it is
[an update](#an-update) like any other: a click, or five quiet minutes with **Update by
itself** on, a minute on trial, and the way back. It also replaces a build that
`make install` put in place.

Of several new commits only the newest is built. A change of the pages alone makes no
build. A commit whose CI is red is not taken, but the newest good one below it is.
**Settings, Updates** says what a newer commit waits for: its CI, the build, or a repair
where it does not build on this machine. Such a build comes again after half an hour, or at
**Look now**. A commit that was taken back, by a fall or by the way back, does not come
again by itself, and an older one does not come in its place.

`core.log` says how often booster looks, and why, each time that this changes. A booster
that does not look at all says the reason there and in **Settings, Updates**.

The machine needs what a build [from the source](install.md#from-the-source) needs. The
builds are made in `devbuild` in the instance's state folder, at a low priority, from a
clone that is apart from every checkout, and no login is used. `booster follow release`
goes back: the build that runs stays until a click or `booster update` takes the newest
release.

### A try of a branch

`booster try <branch>`, on a machine that follows `develop`, builds the newest commit of a
branch at GitHub and lets it take over, with no wait for its CI or its merge. The command
works in a session of booster too, since the takeover ends no program. The same command
again takes what came into the branch since.

While a try runs, `develop` does not replace it. It ends by itself once `develop` has the
branch: from there on it is a build of `develop`, and the next good commit takes its place.
**End the try** in **Settings, Updates**, or `booster update -back`, ends it before that and
brings back the version that ran before the try. A branch that is merged in another form,
as one commit for all of its own, never comes into `develop` as itself, so its try ends only
with the click.

On Linux the core runs as its own systemd user service, `booster-core` (another
instance's is `booster-<instance>-core`), started with `systemd-run --user` and
the window's environment. So the core and the agents are not in the cgroup of
the program that started the window, which may end every process in it: GNOME
Shell's own service for a start from the app grid, a terminal's service
otherwise. Without a user systemd the window forks the core, and `core.log`
says why.

A core that was not started through a terminal (no `TERM`) runs the login
shell once and gives the environment it makes to the sessions and to kalfa,
since the desktop session's `PATH` may hold a Node that is too old for kalfa
and its hooks in the agents.
The shell has five seconds and sees `BOOSTER_RESOLVING_ENV=1`; when it fails,
`core.log` says so and the children get the core's own environment.
While a tool is missing, the setup has the core ask the login shell for its `PATH`
again, and each program that starts after that gets the new one. A core from a
terminal keeps that terminal's `PATH` and adds the folders that only the login
shell has.

### Across a restart

The agents end with the core, so the core keeps the session list in
`$XDG_STATE_HOME/booster/sessions.json` and the next core starts each session
again with the same id: Claude Code with `--resume` and pi with
`--session-id` on the agent's own session id, a shell new in its folder. The
core gives the agent that id at start, and when `/clear` or `/new` begins
another conversation the agent reports the new one. A Claude Code session that
got no message has nothing to resume and starts new with the same id. A
session the Operator closes leaves the list. One whose program ended and that
keeps its place stays in it, and comes back with the next core too, except a
[talk](agents.md#a-talk) that sleeps, which sleeps on.

A core that cannot read the list, since another version of booster wrote it or the
file is broken, starts none of its sessions and keeps the file beside the new one as
`sessions.json.bad-<time>`. The window and `core.log` say why and name that file. To
have the sessions back, run `booster stop`, move the file over `sessions.json` and
start the booster that wrote it; the sessions opened since then leave the list. Each
conversation can also be resumed by hand, with the id under `agent` in the folder
under `dir`.

What runs in a shell ends with the core, and the first line of the new shell
says so; a window that closes ends nothing, and the next one shows each shell's
screen as it was. The window asks for a shell with `perCheckout` in `POST /api/sessions`: the
core then answers the shell that runs in that folder's checkout, the first one
started, and starts one only when none does. A temporary shell is never the
answer; the window asks for one with `temporary` in the same call. It stays temporary
when the next core starts it again, and its quiet time goes on where it was when
another build takes over.

The core knows when a command of the shell ended from the marks that zsh writes (OSC
133). It points `ZDOTDIR` at a `.zshenv` of its own in the state folder, which sets the
marks, puts the user's `ZDOTDIR` back and reads the user's own files from there, so
nothing of theirs is changed. When the time is up the core looks once at the shell's
processes, since a job in the background has no mark, and waits the whole time again
while one runs. `node frontend/scripts/temporary-shells-run.mjs <empty folder>` shows
all of this in headless Chrome, with a real zsh in a home that has no setup for it.

Before it ends a shell it reads
`GET /api/sessions/{id}/commands`, which the core answers from the system's
processes at that moment; `booster close` and `booster stop` ask nothing.

### The priority of the agents

An agent and all that it starts run at a lower priority (`nice` 10): Claude
Code and pi in their sessions, and the headless runs of Ask about code, the
sort of Inbox and the walks. A command of an agent that fills every core, such as one test run
many times at once, so gets the CPU time that the desktop, booster's window and
core and the Operator's shells leave, and takes no longer than before when they
leave all of it. Measured on two cores with 40 busy processes of one agent:
4 ms of work at the normal priority, about what a window needs for a frame, are
done after 10 ms and at worst 14; at one priority for all it was 80 ms and at
worst 120, and with no load it is 4. Nice 19 and the scheduler's idle class
bring that to 7 and 4 ms, but beside a build of the Operator's that fills the
cores an agent's own program then needs 0.6 s and 2.4 s for those 4 ms of work,
against 80 ms at nice 10. A CPU share for the core's unit (`CPUWeight`) has no
effect on Ubuntu 22.04, whose systemd gives a user's units no cpu controller,
and would hold the core back with its agents. Language servers keep the normal
priority, since the Operator waits for their answers. What a service of the
system does for an agent, such as a Docker container, has the priority of that
service, and the disk is shared as before. Memory has a limit of its own:

### The memory of a session

On Linux all that one session runs may together take 40 % of the machine's memory,
and an eighth of that in the swap beside it. A command that needs more is ended by
the kernel, alone: in a shell it says `Killed` and its exit code is 137. The kernel
takes the largest program of the session, so when an agent itself is the largest one
it is the agent that ends, and its session keeps its place. The core, the window and
the other sessions go on. A full `make check` of booster with an empty Go cache needs
1.5 GB, and 40 % of a laptop with 16 GB is 6.

"Memory of a session" in Settings changes the limit (`sessions.memoryLimit`, 5 to
100 %), for the sessions that run too, and 100 takes it away. A lower limit than what
a session uses at that moment ends its largest program.

Each session runs in a systemd scope of its own for that
(`booster-session-<core>-<session>-<program>.scope`; `systemctl --user status` shows
what is in it). Closing a session ends all that is in its scope, also a program that
left the terminal, and what ends the core ends every scope. A program that ends by
itself leaves the others in its scope running until the session is closed or the core
ends. When the whole machine runs out of memory, systemd-oomd ends one scope and not
all of booster.

The limit holds for each session, not for all of them together, and not for what the
core runs itself, such as a language server. A program that an agent starts through
systemd or Docker is in no session's scope. Without a systemd of the user there is no
limit, and `core.log` says so. macOS has no groups of programs with a limit, so there
is none there: it compresses memory and asks which app to quit.

## Instances

Each build belongs to an instance with its own core and folders: the one
`make install` builds is the main instance, every other build is the dev
instance, so a booster built while working on booster never reaches the
daily core. `BOOSTER_INSTANCE=<name>` names another instance for one run, and
`BOOSTER_WINDOW_NAME=<name>` is what its title bar says; the main instance's says
`booster` in any case.
Outside the main instance each program the core starts has
`DISABLE_AUTOUPDATER=1`. Claude Code keeps its versions below `XDG_DATA_HOME`
and the link that starts it below `HOME`, so in an instance with a scratch
data folder its updater would point `~/.local/bin/claude` into that folder, and
`claude` would be gone when the folder is deleted.

## The folders

The main instance's folders are named `booster`, another instance's
`booster-<instance>`. The core's socket, `core.json` (its TCP address and
token) and `core.log` are in `$XDG_RUNTIME_DIR/booster` (on macOS in
`~/.local/state/booster/run`). The core keeps the
Projects in `$XDG_CONFIG_HOME/booster/projects.json` (each name and main
checkout, and when the import last ran) and reads it again on each request,
so an edit by hand counts at once. The worktrees come from `git worktree list`, and each
worktree's kalfa project key is computed as kalfa computes it. The core keeps both for a
repository until its files say that a worktree, a branch or the origin changed, and for a
minute at most, since the address of the origin also depends on git's own configuration.

Each Project's mark (two letters and a colour) is in `project-marks.json` in
the same folder. The core gives one to each Project that has none the next time
it reads the list, so the first start of this version marks them all, and never
changes one: a Project that is removed and added again gets its old mark back.
A booster from before the marks does not know the file and leaves it as it is.
When the file cannot be read, the window shows no marks and `core.log` says why;
without the file, every Project gets a new mark. The [icons](window.md#the-icon-of-a-project)
that stand in the place of the letters are in `project-icons.json` beside it, by those
letters, so an icon stays with its Project as the mark does. One that does not pass the
check there is not shown.

## What comes from kalfa

The Overview comes from [kalfa](https://github.com/kinesium/kalfa)'s `--json`
output (schema 1 or 2). The core keeps what it read of each Project and runs
kalfa again only when a client asks and the answer is older than 60 seconds, or
with `-refresh`. What kalfa cannot read is named on the Overview and hides
nothing else. `GET /api/overview` gives it; `GET /api/board` gives the same,
for the page of an older booster that is still open after an update. The Agents
and their threads (`kalfa agents list` and `kalfa agents request list --all`) are read
the same way, and in the main instance, or with `booster core -nudge`, each of
those reads first runs `kalfa agents request nudge`, which nudges again each Agent
that has not taken its request for five minutes. Such a nudge needs no main
session: it goes to the thread's own session, and kalfa starts a request
session where none lives. That start is why no other instance nudges, since two
would start two. With many Projects such a read takes seconds, so a window that
starts asks for `GET /api/agents?known=1` too: the tree by the last read, whatever
its age, with the sessions of now. The new one takes its place.
