# Agents and sessions

An agent runs in a session: its program in a terminal that the core keeps, with a
place in the Agents tree. This page tells how sessions start, what booster knows of
them, and what happens at their end.

## Main sessions

The main session of a kalfa Agent is a Claude Code session with the Agent and
the role `main`, in the main checkout of the Agent's store (`kalfa agents list`)
from the Project list. It lives from when the Operator opens the Agent until
they close it, and an Agent that nobody opened has none, so an Agent new in the
registry starts nothing. The Operator opens an Agent with a click on its header
in the Agents tree, on its mark at the tree's foot, or on its Project's mark in Switch Project. Each asks `POST
/api/agents/<name>/main`, which answers the main session that lives and starts
one only when none does, so two clicks or two windows get the same one. When
none can start, the window says why, for example that the Project list has no
checkout of the store.

A main session whose program ends by itself (a crash or `/exit`) comes back at once
in its conversation. One that ended within a minute of its start keeps its place
and waits for the Operator, and one with no conversation yet begins one anew, at
the latest with the next round, which comes every five minutes. A core restart brings back the main
sessions that were open and no other: one the Operator closed stays closed until
they open the Agent again. Which ones are open stands only in the saved session
list above, which keeps a main session also while its program is down.
`core.log` says of each start why it came: the Operator opened the Agent, the
last one is down and was not closed, or it was open when the last core stopped.
Every instance keeps the ones that were opened in it.

### Several threads

An Agent can have several main sessions at once, each for a subject of its own: its
threads. The first begins when the Operator opens the Agent, and each further one with
its first words, by `POST /api/agents/<name>/threads` with `kind`, `prompt` and `size`,
which only the window may ask. It runs Claude Code, pi or castro in the same main
checkout of the store. Each thread is kept as above on its own: over the end of its
program, a restart and a takeover of the core it stays the same session, with its name,
its place in [the row of tabs](window.md#the-agents-room) (`PUT /api/tabs`) and the words that its agent has not taken
yet. A thread that the Operator closes is a [past session](#past-sessions), and Bring it
back works while others live.

The thread that has lived longest is the first one. What is meant for the Agent and for no
certain session goes there: a prompt about a card, and the click that opens an Agent none
of whose threads was on the screen yet. A result that no live thread started waits for all
of them, and the Operator's next prompt in any one brings it, once.

The agent of one thread knows nothing of the talk in the others. kalfa's session start names
the ones that live then, each with the command that reads it. When the Operator asks an agent
to go on from another thread, `booster transcript <id>` gives it the end of that talk as plain
text: the last 20 turns that say something, at most 20,000 characters, without the tools that
ran.

A thread that nobody uses for an hour sleeps: its program stops, which gives its memory back,
and the tab shows a moon. The hour begins with the last word, the end of the last turn or the
last look at it, whichever came last. A turn, a question of the program itself, a background
task, a planned wakeup and text that is not sent keep it awake, and so does the window while
the thread stands in it and the window has the keys. An open question at the end of an
answer does not. `booster core -rest-after 10s` makes the hour shorter for a trial.

The next words wake it in the same talk. A session that sleeps has [a field](window.md#a-session-that-sleeps)
under its terminal for them, and a prompt of booster's or of another agent wakes it as well.
Claude Code then asks anew for the permissions that were given for that session alone.

When the Operator's words open another subject than the talk had, booster offers a new thread
for them in [the bar over the terminal](window.md#the-agents-room). The agent has the words
already, and nothing waits for the answer. New thread begins one with the same words and stops
the turn that they began in the old one. Stay here, or the next words, take the offer away. A
short run of Claude Code's `haiku` judges each prompt of 12 words or more that the Operator
typed in a thread, some 1,500 tokens each. A prompt over 4,000 bytes and one with a picture
get no offer, since they could not go along whole. "Offer a new thread for another subject"
in Settings turns it off. Like [the names](#the-name-of-a-session), it rests from 95 % of a
limit of the account on, and runs outside the main instance only with `-name-sessions`.
An offer does not outlive the core.

A thread that is down stands among the past sessions meanwhile. That matters for a core from
before 0.6, which knows one main session: when it takes over while two threads of an Agent
are down, it starts a new session for one of them and drops the other from its list. Both are
then in Past, and Bring it back starts each in its talk. Such a core wants the Agent's live
main session closed first.

`node frontend/scripts/threads-run.mjs <empty folder> <kalfa.mjs>`, after `make build`, runs
it with a real core, the real kalfa and a stand-in for Claude Code: two threads that each
start a worker, the report of a card and of a closed thread, one that comes back, and a
restart of the core. `older` behind a kalfa from before it knew several threads leaves out
what its session start says of them. `frontend/scripts/thread-sleeps-run.mjs`, run in the
same way, has a day with three subjects: the offers, the sleep, the words that wake a thread
and a restart of the core while two sleep.

## A new Agent

New Agent (the + in the view's header, or Search Everywhere) makes an Agent from a new
folder or from one that is there. It asks for the folder, the name and what the Agent is
for, and lists what it will do before you say yes: make the folder and the git
repository where they are missing, set up kalfa in it, commit that setup and nothing
else, add the Project, make a private repository on GitHub and push to it, add the Agent
to kalfa's list, and open its main session with what you wrote as its first prompt. A
step that fails says why; what was done stays, and Try again goes on from there.

The repository on GitHub needs `gh` with a login (`gh auth login`), and belongs to the
login that gh has for that folder. A switch turns it off, and it is off at first where the
history holds a file that can be a secret by its name. Without it, the Agent is on this
machine only. From GitHub, in the same dialog, clones a repository that is there and
makes its Agent; its commit of kalfa's setup is not pushed.

## Agents and Modules from the window

A Project becomes an Agent from its header in the Agents tree, from Search Everywhere
and from the setup. The dialog runs `kalfa agents add --dry-run` and shows the name,
which can be changed, whether the entry goes to the Operator's other machines, and
kalfa's notes; the yes runs the command. Add a Project and Import Projects have the same
as a switch for the chosen repository, never on at first, and the repository becomes a
Project also when kalfa refuses the Agent. The way back is in the menu of the Agent's
header or main session, and in the setup. kalfa refuses it while the Agent has live
threads.

The setup's step for the Modules has a switch for each, which shows what `kalfa setup
enable` or `disable` would write before it runs. When `kalfa setup doctor` names
changes for the settings of the coding agents, the page says in plain words what they
do, has kalfa's own lines folded below, and a yes of its own runs `kalfa setup
install`. The request carries the changes that were shown, and the core answers 409 when kalfa would now make others. A Module that needs a setup of
its own, such as sync, shows kalfa's command to copy.

| Route | What it does |
|---|---|
| `GET /api/kalfa` | How kalfa is set up here; `?renew=1` reads it again |
| `GET`, `POST /api/projects/{name}/agent` | Plan, then make the Agent |
| `GET /api/folders/agent?dir=&name=`, `POST /api/agents` | The steps from a folder to an Agent, then take them |
| `GET /api/agents/{name}/removal`, `DELETE /api/agents/{name}` | Plan, then remove it |
| `GET`, `POST /api/kalfa/modules/{name}/switch` | Plan, then turn a Module on or off |
| `POST /api/kalfa/install` | Make the changes that were shown |

kalfa refuses these changes in an agent's shell, so each route here that writes answers
403 on the core's Unix socket, where the agents are. A new one must do the same
(`operatorOnly`, and a line in the test of `internal/core/kalfa_test.go`).

With a kalfa from before these commands the window says that it needs an update, with
the command for it, and the rest works as before.

`node frontend/scripts/setup-run.mjs <empty folder> <kalfa.mjs> [<older kalfa.mjs>]`
runs the whole way in headless Chrome after `make build`, in a home of its own in that
folder, and leaves pictures there. The folder needs a short path, since the core's
socket lies in it. `node frontend/scripts/new-agent-run.mjs <empty folder> <kalfa.mjs>`
does the same for New Agent, and `new-agent-github-run.mjs` for its part on GitHub, with a
stand-in for gh and for the host (`internal/github/testdata`). They share
`scratch-kalfa.mjs`.
`BOOSTER_TEST_KALFA=<kalfa.mjs> go test ./internal/newagent` checks the words of kalfa
that booster reads there.

## The icon of an Agent

booster has [the icon of a Project](window.md#the-icon-of-a-project) drawn by a run of its own:
Claude Code with no screen in the Project's main checkout, which reads files, changes nothing
and is in no session. An agent in a session draws one only when the Operator asks for it there:

```sh
booster icon help                         # the style, and the form that is checked
booster icon check -picture out.png new.svg   # what is wrong with it, and how the window shows it
booster icon set new.svg                  # the icon of the Project around the folder
booster icon show                         # the icon that it keeps, as set takes it
```

`check` needs no core. `set` exits with 1 and says why when the drawing does not pass, when
the Project is new, and when the Operator has taken the letters back. An icon stays on this
machine: `show` on one and `set` on another one carry it over.

| Route | What it does |
|---|---|
| `GET /api/projects/{name}/icon` | The icon, the one before, whether the letters show, the commits and days, and how a run stands |
| `POST /api/projects/{name}/icon` | Have one drawn, with `words` of the Operator; the window alone |
| `PUT /api/projects/{name}/icon` | Hand one in, as `svg` |
| `POST /api/projects/{name}/icon/look` | Show the `letters`, the `icon` or the one `before`; the window alone |

`node frontend/scripts/icon-run.mjs <empty folder>` shows all of it in headless Chrome after
`make build`, with a stand-in for Claude Code; the path of the real `claude` after the folder
has that one draw. `BOOSTER_TEST_DRAW=<folder of repositories> go test -run ARealRunDraws
./internal/icon` draws one for each repository there and leaves the pictures beside them.

## What the agents report

Each agent reports its state to the core: starting, working, waiting for the
Operator (with what it asks) or idle (with the number of background tasks that
run on). The reporting is added on the agent's command line, so nothing goes into the
user's own settings, and an agent started elsewhere does not report. Claude
Code gets `--settings` with hooks that run `booster hook claude`, beside the
user's own hooks; pi and [castro](#castro) get an `--extension` and `PI_PROGRAM_STATUS=1`. The core
writes both files, `claude-settings.json` and `pi-agent-state.ts`, into its
state folder at each start. A hook prints nothing, never fails and ends within two seconds, also
when no core runs.

`booster list`, the tree, the Overview and the Board show two things on top of
that. An agent whose turn ended with something that the Operator has to answer
waits for them: a question anywhere in its last text, or a request near its end
such as "Tell me when it is installed". The mark goes with the Operator's next
prompt, or with Needs no answer in the bar over the session, which is also an
action of Search Everywhere; a prompt that a program typed leaves it, and so does
a restart. It goes too when the Operator answers the card of the session's closed Task on
the Board. A question or a permission that Claude Code has open in a dialog when
its program ends becomes such a mark too, since the resumed agent does not ask
again by itself. An agent whose turn ended while background tasks run on works, with a
mark and words of its own, until the last one ended; a server that it left
running shows as work for days. [docs/design.md](design.md) has the rule, how
well it does, and the reasons.

`booster list -json` has both: `status` is what the program does, and prompts,
`booster close -idle` and `booster wait` go by it; `shown` is what the Operator is
shown, with `question`, the question's text, and `background`, how many tasks
run.

A Claude Code session also reports its work, which `booster list -json` and
the feed show beside its state: `usage` (model, effort and context),
`subagents` (the running ones and the last twenty that ended),
`filesWritten`, the count of the files at `GET /api/sessions/<id>/files`,
`lastWrite`, when it wrote one last, and `tool`, what the agent runs now or
asks about, with its command, file or question. These come from the hooks. The hooks around a tool run in the
background, so no tool call waits for them, and only for the tools that can
take a while or write a file: a Read or a Grep ends before its report would
say anything. A file that a
shell command wrote counts only when Claude Code names it in the command's
result, which 2.1.346 does with Opus 5.5 and not with Sonnet 5.5. pi's
extension reports the files that its write and edit tools changed.
`GET /api/projects/<name>/written?dir=` joins the files of every live session
in one checkout: the one written last, and each session's own in the order of
their first writes.

`GET /api/output?text=&session=` (one `session` for each) gives the turns that
hold a text, at most 200, the last said first, and
`GET /api/sessions/<id>/transcript` a whole conversation. The core finds a
transcript by the agent's own session id in the folders of Claude Code, pi and castro,
so a request names a session and never a path, and one that the core does not
have is refused. It reads the file at each request, keeps no copy or index,
and logs none of the text. Claude Code's format is not documented: a line the
core does not know is skipped, and a session that said nothing yet has no
transcript.

The model, the effort, the context and the account's 5-hour and 7-day limits
reach only the status line command. When the user's Claude Code settings have
one, the session's `--settings` name `booster statusline claude` in its place:
it hands the input to the core, for 300 ms at most, and then becomes the
user's own command with the same input, environment and output, so that line
shows as before. The command is looked up at each run, in the project's
settings files too. Without a status line of the user's own there is no tap
and none of these numbers, since any status line takes a row of the terminal.
The limits belong to the account, so the feed has them once (`limits`), and a
window past its reset is left out. The work and the limits are kept across a
core restart.

A session started from inside another one, by `booster new` or by kalfa, keeps
which one it was (`startedBy`, from `BOOSTER_SESSION_ID`). `GET /api/agents`
joins that with kalfa's registry, threads and Tasks into the Agents tree: for
each Agent its [threads](#several-threads) (`main` is the first one, `mains` are all), its
workers, whichever thread started them, its orchestrators with their workers
and the ids of the live threads they sent, each live thread it received with
the session on it and that session's workers, the sessions the Operator
started themselves, and its repositories; last, the sessions no Agent owns.
Each session is in one place, by its id, with the sessions it started under
it; shells are left out. The tree uses the Overview's reads of kalfa, and
`?refresh=1` reads again; a window that shows it asks each minute while an
agent works and every ten minutes at rest, since a read runs kalfa three times
per Project. `GET /api/projects/<name>/changes?dir=` reads the
changes of one checkout once, for a session's card.

A request that a session sends does not wait for that minute. The core reads the request
threads again when a `kalfa agents request` command ends in a session, and when a request
session starts, ends or leaves its turn; the Tasks have signs of the same kind. The end of
a command comes from the report of the agent's tool, since the feed gathers the tools of a
second and would miss a shorter one. When kalfa then says something new, `kalfaSaid` in the
feed gets another number, and the window asks for `?known=1`: the tree with the newest read of
each part, which runs no kalfa.

The same answer has `activity`, what the sessions of each Agent did, so the
Activity view costs no read of its own. The core joins the starts it saw with
the closed Sections and Tasks and the moves of the request threads, at most a
hundred for an Agent from the last fourteen days. kalfa gives only a thread's
last move, and the session list forgets a session that ended, so the core keeps
both for that time in `activity.json` in its state folder. An event whose time kalfa does not
know has only its day, or neither. The sessions whose row stays after their end
are in that file too.

Claude Code fires no hook on Esc or when a permission is answered with No, so
its terminal title says whether it works (a spinner glyph, `✳` otherwise), and
a single Esc ends a question. After a No the session stays waiting until the
next prompt. A Claude Code that reported nothing for ten seconds is waiting at
its start, most likely at the question whether it may trust the folder.

pi says its state with the program status escape (OSC 7501), which the core
takes out of its output. pi's own prompt events for extensions cannot say it:
a panel that stays open, such as pi-status's sidebar, counts as a prompt there
and hides every real one. The question of rpiv-ask-user-question is not in the
status, so the extension reports it.

## castro

[castro](https://github.com/kinesium/castro) is a coding agent built on pi, and a kind of session
of its own beside Claude Code and pi. It is the third choice in New session and in the prompt
bar of a tab, `booster new -kind castro` starts it, and "New session starts" in Settings can name
it (`sessions.kind`). What starts by itself, a main session and what kalfa starts, is Claude Code.
booster speaks with castro as with pi: the same extension reports its state, its draft and the
files it writes.

castro moves a session to a new conversation by itself: when the context grows large, before the
prompt cache of an idle session expires, or at `/handoff`. The session in booster stays the
same one, with its place, its name, its Task, its files, and the prompts and results that wait for
it. Only the agent's own session id is new, and a restart goes on in the new conversation. The
turn that writes the handoff brings the agent no result that waits, and a question in its text
does not mark the session. The transcript shows all the conversations of such a session one
after the other. After `/new` the session has another conversation with a transcript of
its own, as after `/clear` in Claude Code. [docs/design.md](design.md#castro-and-its-handoffs) has
the statements behind it.

At its very first start castro asks whether its agents work with kalfa. booster shows a castro
that reported nothing for ten seconds as waiting at its start, and the first prompt goes in after the
answer. Its conversations are read from `~/.castro/agent`, or from the folders that
`CASTRO_CODING_AGENT_DIR` and `CASTRO_CODING_AGENT_SESSION_DIR` name. Without castro on the `PATH`
a start says that it is not installed, and "Set up booster" says how to get it. castro 0.12.0 is the
version that this was tried with, and it installs on macOS only.

`BOOSTER_TEST_KALFA=<kalfa.mjs> BOOSTER_TEST_CASTRO=<castro> go test -run WithARealCastro
./internal/cli` runs a worker of kalfa in a real castro over a handoff and a restart of the core, with a
scripted model that costs nothing and a home of its own. With `BOOSTER_TEST_PI=<pi>`,
`-run WithARealPi` gives a real pi a first prompt that begins with `@`.

## The Desk

The Desk is for work with an agent by hand: a row of tabs, each with one agent that does
only what is typed there. It is the place of every agent's session of no Project and no
Agent, whoever started it. The switch at the top left, **Agents** or **Desk**, leads there
and back to what was on the screen before, and so does Ctrl+Shift+K (Cmd+Shift+K on
macOS). On the Desk the left side and the views at the right are away. [Shells](window.md#shells)
opens below, in the folder of the tab.

A new tab (Ctrl+Shift+T, or the + in the row) begins at the prompt bar: type what you
want to talk about, Tab chooses Claude Code, pi or castro, Shift+Tab the folder, and Enter starts
it. The words stay in the bar until the program takes them and then go to their line in the
terminal. When the program first asks something by itself, or after Esc, the terminal shows
at once. A start that does not work leaves the words in the bar, with the reason.

Each click on the + opens one more tab, also beside an empty one, so several can wait for
their first words. Such a tab stands after those with an agent, has its first words as its
name, and keeps its words, its program and its folder until you start or close it, or close
the window.

The folder is one of its own, for [a talk](#a-talk), until you choose another one: Shift+Tab
or a click on it lists those that you used before, and "Another folder…" takes a path and
completes it (Alt+A there adds a repository as a Project). The choice counts for this tab
only. An agent in a chosen folder starts as in any terminal, with no role of kalfa's.
"New tab in this folder" in the menu of a tab begins one more beside it. When a kalfa Agent
owns the repository around the folder, the bar names that Agent, and Enter opens its main
session in place of a tab.

| To | Do this |
| --- | --- |
| Show a tab | A click, or Ctrl+Tab and the numbers, as for the [sessions of an Agent](keys.md) |
| Name it | A double click, or Ctrl+Shift+R |
| Move it | Drag it, or take Move left and Move right from its menu, a right click; with the keys on the tab, Alt+Shift+Left and Right |
| Close it | The cross, a click with the middle button, or Ctrl+Shift+W; an agent that works is asked about first |

A tab with an agent stays until you close it, and the row keeps its order when the core or
the window starts again. A new one stands after the others. A tab in a folder that is not
its own has the name of that folder beside its name, and one that waits for you is amber. A
closed one is among [the past sessions](#past-sessions).

`node frontend/scripts/desk-run.mjs <empty folder>` shows all of this in headless Chrome,
with a stand-in for Claude Code.

### A talk

A tab with a folder of its own is a talk: a session with the role `conversation`. A command
starts one too:

```sh
booster new -kind claude -role conversation -prompt 'Why does the fan run at night?'
booster prompt <id> 'And by day?'
```

The first command prints the id. booster makes the folder,
`~/Conversations/2026-12-29-why-does-the-fan-run-at-night`, from the day and the first
words. A name that is taken gets a number, so no two talks share a folder, and
the folder stays after the close. "Place of the talks" in Settings (`desk.talks`) names
another place than `~/Conversations`, for new talks only; it takes none in a git repository
and none where you cannot write. `-dir` and `-agent` are refused with this role.

At every start the program has `KALFA_AGENT_ROLE=conversation`, `KALFA_PLACE=shared`, no
`KALFA_AGENT`, and the same `BOOSTER_SESSION_ID` for the whole life of the talk.

Claude Code asks whether it can trust the new folder. booster does not answer for the
Operator: the talk waits, and its first prompt begins the first turn after the
yes. It is kept until then, also when the core restarts. The yes holds for the folders
below, so a yes for the place of the talks itself, given once in a Claude Code that runs there,
ends the question for all later ones. After a no the program has
ended, and Enter or a prompt brings the question back.

`booster prompt` exits with 0 as soon as booster has the prompt. For a talk that is closed
or unknown it exits with 1, says why and keeps nothing.

The core can also end the program of a talk that rests and start it again in the same talk
with the next prompt. No tab of the Desk uses this: a Claude Code that is resumed has lost
the approvals of the session. [Threads](#several-threads) sleep in this way.

Work that an Agent owns leaves a talk as a request, `kalfa agents request new --to
<agent>`, and kalfa starts the Agent's request session in booster. The question and the
answer wait at the talk as [reports](#reports) and start no turn. The Operator's next prompt
brings them to the agent, which then replies or ends the request itself. An answer for a talk
that is closed stays in kalfa, and its report stands in For you. This needs a kalfa from
2026-12-30 or later. `BOOSTER_TEST_KALFA=<kalfa.mjs> go test -run WithARealKalfa
./internal/cli` runs all of it with a real core and that kalfa.

## The name of a session

The core names each agent's session by the work that it does now, so a main
session that turns to another subject gets another name by itself. The name that
the Operator gave it stands before that, until they empty it.

| A session | Its name |
| --- | --- |
| with a kalfa Task: a worker, an orchestrator, one on the branch of a Task | The title of the card that is tied to the Task, else the Task's own name |
| on a request thread | What the thread asks, its first 60 characters |
| a main one, or one that the Operator opened with no Task | What the Operator's last prompts ask for, in 2 to 5 words |
| with none of these yet, and each shell | What its program calls itself |

For the third, each prompt of four words or more that the Operator typed starts
one run of Claude Code's `haiku` with no tool, which keeps the present name while
it fits. It uses the Claude subscription as [the sort](board.md#the-cards-for-agents)
does, some 1,500 tokens a run, and none starts while the 5-hour or the 7-day
limit of the account stands at 95 % or more. "Name sessions by your prompts" in
Settings turns both runs off: such a session has its program's title again, and the others
their whole title. An instance other than the main one names them only with `booster core
-name-sessions`. The core's log has a line for each run, with its time and
tokens and without the name. While booster judges or offers a new thread for a prompt, the
name waits, so that a thread does not take the name of a subject that leaves it.

A name of more than 20 characters, from any of the first three, gets [a short
form](design.md#the-name-of-a-session). One more run for each title makes it, some 1,100
tokens, and until it is there the session has the title, its first 60 characters.

The name is the same after a restart of the core. `booster list` shows it, and
`booster list -json` has it as `workName`, with the title that it shortens as `workTitle`,
beside the Operator's `name` and the program's `title`.

## The short id of a session's work

A worker, an orchestrator and a request session have a short id beside their name,
such as `m3e3`, by which you can speak of their work with any agent: `kalfa agents find
m3e3` finds it. It is kalfa's id of the Task, and for a request session that of its
side of the thread, so it stays the same when the name changes, after a restart and
after the work is closed. A main session, one that you started yourself and a shell
have none, and with an older kalfa nobody has one.

A click on the id in the island copies it, and so does "Copy m3e3" in the menu of a
session's row. Search everywhere finds a session by it. `booster list` shows it, and
`booster list -json` has it as `shortId`, as soon as the core has read the work from
kalfa. Two pieces of work can have the same id, though seldom, so a program goes by the
session's `id`.

## What a session is about

The card on a session, in the Agents tree and on the map, has two short sentences: what
its work is for, and where that stands, in the colour of its state and with how
long it has been so. Claude Code's `haiku` writes them, in a run with no tool, when
a turn ends, when the agent asks something, and once in the first turn, a minute
after it began. When the card opens on words that are older than the agent's state,
or older than two minutes while it works, new ones come while you look, in some 4
seconds. The same run writes the line below the name in the [Agents
tree](window.md#the-agents-tree), so a row that you can see gets a run every five minutes while
its agent works.

A run gets what kalfa says of the work, the end of the conversation and the present
sentence on the task, which stays the same while it fits. It takes some 3,000 tokens
of the Claude subscription, and none starts while the 5-hour or the 7-day limit of
the account stands at 95 % or more. "Say what each session is about" in Settings
turns it off (`sessions.briefs`). The card then has the first sentence of the Task's
goal, or the session's name, and what the agent does at the moment. An instance other
than the main one writes the sentences only with `booster core -brief-sessions`. The
core's log has a line for each run, with its cause (a turn, a card or a row), its time and its
tokens, and without the sentences. `booster list -json` has them as `brief`, and a past session
keeps the last ones.

## Prompts that wait

A prompt that `booster prompt` sends becomes the agent's next turn. Typed
while the agent works, it would land inside the turn; while the agent asks, its
Enter could answer the question; and while the Operator writes, it would join
their text and send it. So it waits in the session until the agent is idle, its
input is empty and it has been quiet for a second (no report, no change of
state, no key from the Operator), and the command says it was queued. Each
prompt that waits follows only once the agent took the one before: it began a
turn or a conversation (`/clear` keeps it idle, but reports a start), or it is
busy, or 15 seconds passed. At most 32 wait in one session. A program that is
no agent gets its prompt at once.

`booster prompt -if-ready` is for a prompt that is wrong a moment later, such as
a `/clear`: it is typed only where it would not have to wait. Otherwise nothing
is typed or kept, and the command exits with status 3 and says `not ready:`
with the reason on stderr: `turn`, `question`, `draft`, `panel` (a menu),
`quiet`, `queue` when other prompts wait before it, or `pause`.

Below such a prompt stands a line that says who sent it, such as `Sent by an agent, not by the
user in booster's window: worker m3e3 of harbor, session 1ab90b92.` Claude Code records what
booster types as typed by a person, so only the words can tell an agent's prompt from the
Operator's. The line has no name of a session, since an agent can choose one. A command that
stands alone, such as `/clear`, has no such line, and a shell gets none. What the Operator types under a question in [For
you](window.md#for-you) goes to the agent without one, and only the window can send it. For the
same reason a program on the core's socket sees the screen of a session and gives it no keys, and
its prompt with `-now` is refused while a question or a menu is open, which its Enter would
answer. Control characters are left out of every prompt.

The first prompt of a new session has the line too, by who gave it:

- The window: none. What the Operator typed or clicked there is their own.
- A program or an agent, with `booster new -prompt` or through kalfa: the line above, which names
  the session that did it.
- booster itself, for something that the Operator did. It has kalfa start the session, and the line
  says what it was: `Sent by booster, for the card 608f1264 that the user moved to Ready.`, the same
  with `marked as autonomous`, or `Sent by booster: the user chose in its window to go on with this
  work here.` after [Continue here](machines.md#continue-here).

The core knows a start of its own by a key, not by what the prompt says. Each run of kalfa that it
makes for a card or a click gets one in its environment (`BOOSTER_START`), `booster new` brings it
back, and it is void when that run ends. An agent that starts a card itself has no key, so the line
names the agent, and the Operator's yes stands on the card.

In a [pause of all work](window.md#pausing-all-work) every prompt that a program or an agent sends
waits, also one with `-now`, and only the Operator's own goes through. A worker that an agent
starts then begins with an empty input, and its first prompt waits as any other.

Whether text stands in the input is read where it is certain: for Claude Code
from its input box on the core's own screen of the session, where a hint is
faint and typed text is not, and for pi from booster's extension, which reports
it. Keys alone cannot say that a text was deleted by hand, so they count only
until the screen or the extension has spoken, and any doubt holds the prompt.
Text that booster typed without Enter counts as the Operator's. Focus, mouse
and scroll reports and the answer to a question are no text. An open menu, such
as `/model`, holds a prompt too.

The bar over the session says how many prompts wait and why, and Deliver now
(Ctrl+Shift+D) types the first one at once. The text in the input stays: the agent
sets it aside, the prompt goes in alone, and the text is back in the input after
it. With Claude Code this is its own Ctrl+S, which keeps one text only and drops
an earlier one, so booster does not use it after the Operator did, until the next
prompt has given their text back. Then, and where only the keys tell of a text,
the prompt waits on and the window says why. `booster prompt -now` and Send to a
session on the Board do the same with a text in the input, or fail and type
nothing. `booster close -idle` waits for unsent text as well, also for one that
was set aside. The first prompt of a new session is an argument of its program, so
nothing can stand before it. Two kinds of first prompt are no argument: one of 128 KiB or more
on Linux, which the system refuses, and one that begins with `@` for pi and castro, which would read
it as the name of a file. Such a prompt waits in the new session and is typed when the agent is ready.

The prompts that wait are kept with the sessions and go on waiting after a core
restart; a close that waits is not kept. When the program ends before they were
delivered, a notification says how many there were and how the first one
starts.

A `UserPromptSubmit` hook must not block a prompt that booster typed
(`"decision": "block"`): Claude Code (2.1.346) puts the text of a blocked prompt
back into the input, where it stands as text that the Operator has not sent and
holds every prompt after it until someone clears it. A hook that does not want
the prompt stops it with `"continue": false`. No turn begins then, the input
stays empty, and the next prompt follows.

## Results that wait

The result of an Agent's work (a worker's, an orchestrator's, the end of a
request) starts no turn in a session that the Operator talks to: a main session, a
talk, or one that they opened. It waits in kalfa, and their next prompt there brings
it to the agent. Only an orchestrator and a request session, which go on by
themselves, get it as a prompt. A kalfa from before 2026-12-30 typed it into each of
them. kalfa tells the core of each result that waits, so that the Operator sees it:

```sh
booster result -agent shop -session 1a2b3c4d -repository github.com/owner/shop 'Task fix-cart closed by its worker'
```

`-agent` is the kalfa Agent whose work ended, and `-session` the
`BOOSTER_SESSION_ID` of the session that started the work. Only a result for a
[talk](#a-talk), open or closed, has no `-agent`: its `-session` is
required, and since no main session stands behind it, it waits for that one alone.
`-repository` is kalfa's project key of the repository of a Task that ended: two
repositories of one Agent can have a Task with the same id, and only this tells them
apart. A booster older than it answers with status 2 and keeps nothing. The text says what
ended; `-` reads it from stdin. It is kept as one line of at most 300
characters: each run of blank space becomes one space, and a longer text is cut.
The result waits for that session while an agent lives in it. Otherwise it is the
Agent's: it lies at each of the Agent's threads, or waits for the next one that
starts, and the first prompt in any of them ends its wait. So a session
that has ended is no fault, and neither is a call without one. Who gets it is
worked out anew each time, as kalfa does it. Like `booster prompt`, the command
reaches the core that runs the calling session. It prints nothing when the core
took the result.

| Status | Meaning |
|---|---|
| 0 | The core keeps the result |
| 1 | It does not, and stderr says why: no core runs, or the core refused the Agent's name, a key that is none, an empty text, or a call with no Agent for a session that is no conversation |
| 2 | The command line is wrong; a booster older than the command answers 2 as well (`unknown command`) |

The notification names the text and comes also with no window open. There is one
for each session that results wait for, with their number and the last text, and
it stands beside that session's own notifications; what is the Agent's has one with
the Agent's name. It stays until the Operator
looks at the session, or at any thread of the Agent, and a click opens it; for an
Agent with no thread, the click starts one. The Agents tree marks the Agent's header, and the row of a
session that is not the main one, until the same moment. The result's
[report](#reports) says that the next prompt tells the agent of it, until a prompt
begins a turn. `/clear` and a turn that the end of a background task begins change
nothing there, since kalfa gives no result with them.

The core keeps what waits in `results.json` in its state folder, with the
session in which the Operator saw it. After a core restart the notifications of
those not seen come again. When a session ends, its results become the Agent's
and count as not seen. One that no prompt brought in 30 days is
dropped, as in kalfa. The feed has them as `results`, `POST /api/results` takes
one (`agent`, `session`, `repository`, `text`), and the core's log has none of the text.

## Reports

A result is one line, and its report is what the Operator reads: beside the session
that started the work and in For you ([Reports](window.md#reports)). The core keeps a
report from the moment when kalfa tells it of the result until the Operator has seen
it, also after a prompt gave the result to the agent. The line names the Task or the
request, and the core takes the rest from kalfa. For a Task that is its close: what is
there now, how the Done when was answered, with the proof or the reason, what nobody
checked, and the next step. For a request it is the last answer. A report is named by the
card or the Task. When kalfa no longer has the Task or the thread, the report is the line
alone. A close with an older kalfa does not say what nobody checked, and then the report
does not either.

An agent names the next step as cards: `kalfa planner task close --next-card <note>`, once
for each. The report shows them by their names, and Start is the Operator's move of one to
Ready. Once a card was started from the report and none of the others is left to start, the
core takes the report away as by "Seen". So does [an answer to the
card](#finished-sessions) with the report on its last Task. The report of a card that was
started from another one comes back to the same session.

The session that did the work has [no row](#finished-sessions) any more, so the report has the
way to it: "Ask it" shows it while it lives. It ends when the report goes.

A report whose starter lives lies beside that session. Any other is the Agent's, as that of
a card that the Operator moved to Ready or of a thread that is closed: it lies beside each
thread of the Agent and once in For you, and one "Seen" takes it from all. The work that
Start begins from it has no session as its starter either, so what comes back is again the
Agent's.

A later result of the same Task or request takes the place of the report before it. With
the repository in the result, a Task of the same id in another one is another Task, and its
report stays. Without it, a report whose id two repositories of the Agent have is the line
alone. A result whose card was closed on the Board after it came has none. One that comes
later, of a Task that was opened again, has its report, since the close said nothing of it.
After 30 days a report goes in any case. It lies beside none while its Agent has no thread.

The reports are in `results.json` too. The feed has them as `reports`, the oldest first:
`id`, `at`, `name`, `by` (the session that did the work, while it lives), `end` (`done`, `not-done`, or `asks` for a question on a request), and
where there is one `agent`, `session`, `ofAgent` (it lies at each thread, and `session` is the first), `task`, `shortId`, `project`, `to`, `says`,
`proof`, `notChecked`, `next`, `nextCards` (each with `id`, `name`, `project`, `state` of
`open`, `ready`, `begun` or `gone`, and its `start`), and `waits` until a prompt has brought
the result. `DELETE /api/reports/{id}` takes one away. `POST /api/reports/{id}/start` with
`card` moves one of its next cards to Ready, for the window alone.

`node frontend/scripts/reports-run.mjs <empty folder> <kalfa.mjs>` runs all of it with a
real core, the real kalfa and a stand-in for Claude Code.

## Finished sessions

The work of a worker or an orchestrator is over once its Task is closed, whether or not the
Done when holds, and that of a request session once its request has ended. Such a session has
no row in the Agents tree and no box on the map from then on. It lives until the Operator has
seen its [report](#reports), and until then it answers a prompt about its work. After that it
is one of the [past sessions](#past-sessions).

Its row is there again while its agent works, has a task in the background or asks something,
and while an unsent text, an open menu or a prompt that waits keeps it from its end, since
that needs the Operator. Such a text is never lost: the session ends once it is sent or
cleared. When kalfa says that the Task is open again, or that the session has a newer one,
nothing ends and the row is back. The agent can do that in any turn, so after one booster reads
the Tasks again before it ends the session.

A request ends when its asker says done or when a side drops it. A conversation that you closed
says nothing more, so the answer to its request is the end for the request session: that one goes
once you have seen the report. In kalfa the request stays answered. When you bring the
conversation back, it can still say done or reply, and for a reply kalfa starts a new request
session if the old one is gone. This is booster's to decide, since kalfa cannot tell a closed
conversation from one that sleeps. A question to a closed conversation ends nothing: its request
session waits until you bring the conversation back or drop the request (`kalfa agents request
drop <id> "<why>"`). The same holds for a conversation on another machine, of which booster does
not know here whether it is closed.

| When it ends | Which session |
|---|---|
| Its report is gone: by "Seen", by an answer to the card on the Board, by Start of its last next card, or after 30 days | One whose result went to a session that the Operator talks to |
| Together with the session that got its result as a prompt | A part: a worker of an orchestrator, of a worker that leads or of a request session, and a request session on a thread that one of them sent |
| After an hour at rest | One with neither, such as after a close that reached no session, or when you closed the conversation that asked after you had seen the answer |

What you do with the result of a [card](board.md#autonomous-cards) says whether you are done
with its last Task:

| On the card | The report on its last Task | The session of that Task |
|---|---|---|
| Accept, Change, Answer, Undo the work, Put it back | Goes with the click | Asks nothing any more, and ends |
| Send back | Stays until "Seen" | Gets your words as its next prompt while it lives, and goes on |
| Make it guided | Stays until "Seen" | Stays, and so does its question |

After Change, Answer and Undo the work the card gets a new Task, which may still wait for its
turn when the old session ends. That Task has a session and a report of its own, and its brief
on the card names the Task before it. Both stay until "Seen", also when an undone card is in
Inbox again, since the report says how the Undo went. The next cards of a report that goes stay
on the Board.

The report of an accepted card stays away when the card is deleted for good or put back from
Done, also by Undo: a card that is put back shows its result in For you again. A later result of
the same Task has a report of its own.

An answer that comes while the last turn of the old session still runs also covers the question
with which that turn ends. A question that it asks after a later prompt counts again.

Accept, Change, Answer, Undo the work and Put it back do the same for the report and the old
session when they were given on another of your machines, as soon as a sync brings the card. A sync
can come late, so the time of the answer decides: the report goes when its result had come by then,
and a question when its turn had begun by then. A later result of the same Task keeps its report.
An agent that takes the Task off a card answers nothing. After that, and when a card is deleted for
good before a sync has brought its answer, the report stays until "Seen", and the question until
"Needs no answer" or "Seen".

A session that has not ended after an hour at rest sleeps: its program stops, and a prompt or
Enter in its terminal starts it again in its conversation, with its Agent, its role and its
Task. The one on the screen neither sleeps nor ends by the hour. An end takes neither the
worktree of a session nor a change in it. `booster core -rest-after 10s` makes the hour
shorter for a trial.

kalfa says that the work is over with a close that waits for the report:

```sh
booster close -idle -until-seen -finished fix-cart 1a2b3c4d 'the cart adds up, merged as PR #12'
booster close -idle -until-seen -request price-of-a-berth 1a2b3c4d
```

The first form is for a Task, with one line on what came of it or `-` for stdin, and the
second for a request. `-finished` without `-until-seen`, which an older kalfa sends, means the
same as the first.

| Status | Meaning |
|---|---|
| 0 | booster keeps the session and ends it as above |
| 1 | It does not, and stderr says why: no core runs, no such session, or one that was started for no Task and no request |
| 2 | The command line is wrong; a booster older than the options answers 2 as well, and changes nothing |

With no such word booster takes the end from the result that kalfa leaves, else from kalfa's
list of the Tasks and the requests. So the rules hold beside an older kalfa too, though a row
can go some seconds later there, and that kalfa ends the sessions of a request itself.

`over.json` in the core's state folder holds which sessions these are, so all of it goes on
after a restart of the core and after an update. `GET /api/sessions` gives such a session an
`over`: `at`, `task` or `thread`, `text`, and `holds` for what keeps it from its end. `POST
/api/sessions/{id}/over` takes `task` and `text`, or `thread`.

`node frontend/scripts/calm-rows-run.mjs <empty folder> <kalfa.mjs>` runs all of it with a
real core, the real kalfa and a stand-in for Claude Code. `leads-run.mjs` beside it does the same
for a worker that leads a part and a request, and for what kalfa refuses in a thread. Its folder
cannot be a temporary one, since kalfa leaves those free.

## Parts and stuck work

A part is a worker or a request session that was started by a session with work of its own
that goes on: an orchestrator, a worker that leads, or a request session. That one is its
owner. It gets the result of the part as a prompt, and also what the part asks:

| A part | Its owner gets, as its next turn | You see |
|---|---|---|
| ends its turn with a question | `booster part <id> asks: …`, with the question and the way to answer | nothing, until the owner asks you |
| ends its turn with its work open, and names nothing that it waits for | `booster part <id> stopped: …`, once for each stop, after a minute | nothing, until the owner rests too |
| asks by its program, such as for a permission | nothing | the question, under the name of the part |

The owner answers with `booster prompt`, or asks you in its own words and passes your answer on.
Each prompt waits as [any other one](#prompts-that-wait) does. Each is one line of fewer
than 800 characters: Claude Code puts a longer paste, or one of more lines, in a tag of its own,
and kalfa knows these prompts by their first words. When the owner ends, or its
program does, the question of the part comes to you after all.

Work is stuck when its session has rested for a minute, the work is open and nothing says what
it waits for. These say it: a [card](board.md#the-cards-for-agents) that it waits for, a part
that goes on, a request on another machine, a background task, a planned wakeup and a prompt that
waits. Nothing gets stuck while it is on your screen or in a pause of all work, and the minute
begins anew with a start of the core. A request to an Agent of this machine is stuck when no
session has worked on it for ten minutes. All of these stand [in For you](window.md#for-you).
`booster core -stuck-after 10s` makes the minute shorter for a test.

`GET /api/sessions` and `booster list -json` give a part an `owner`: `session`, and `question`
while it waits for its answer. Its `shown` has no question then. The view of the window has
`stuck`, and `POST /api/stuck/leave` with the `key` of one puts it away until its session has
another turn; the window alone can do that. `owners.json` in the core's state folder keeps what
the owners were told and what you left, so no restart tells it twice.

`node frontend/scripts/stuck-run.mjs <empty folder> <kalfa.mjs>` runs one case of each with a real
core, the real kalfa and a stand-in for Claude Code.

## Past sessions

booster keeps every agent session that ended, with no limit in time. The clock in
the header of the Agents tree, or P with the keys in the tree, shows the recent
ones: at most five workers, orchestrators and request sessions of each Agent, of
the last three days, under what started them or under Past at the foot of their
Agent's group. The tree is without them until then, and the window remembers the
choice.

All past sessions, a row at the top of the tree while they show and a command of
Search Everywhere, lists every one by the day it ended: with its Agent, its Task
and what came of it, when it ended and how long it ran, also the main sessions
and the Operator's own. Words in the filter narrow the list (a name, a Task, a
result, a branch), and so does an Agent beside it; Past in an Agent's group opens
the list with that Agent. Down goes from the filter to the rows, and Enter or a
click opens one: its result, its Task, when it ran and who started it, then its
transcript, read-only. Esc leads back. The folder of the session may be gone.

**Bring it back** on that page starts the session again in its conversation, with
its Agent, its Task and its place in the tree. When its checkout is gone, booster
makes it again from the branch. Without the button the page says why: Claude Code
deleted the transcript, the branch is gone too, or the conversation goes on in
another session.

Claude Code deletes a transcript after some time (`cleanupPeriodDays` in its
settings); such a session says so and still shows its Task and its result. One
that ended before booster kept past sessions says so too, where it is not certain
which transcript is its own.

`past-sessions.jsonl` in the core's state folder holds them, a line for each
thing that became known, and no words of a transcript. A booster from before the
file leaves it alone, and the next start takes over what ended meanwhile. The line of a
session names its repository, so that it never shows the Task of another repository with
the same id. Where a line from before 2026-12-31 has none and two repositories of the Agent
have the id, the session shows the Task that names it or has its branch, else none. `GET
/api/past?text=&agent=&limit=` gives the list, where `agent=-` asks for those of
no Agent, `GET /api/past/<id>` one of them with how its Task was closed, and `GET
/api/sessions/<id>/transcript` its transcript.

## A session whose program ended

When the program of an agent's session ends before its work does (Ctrl+C twice, a
crash, or `/exit` in a worker with an open Task), the session keeps its place, with
its last screen and a strip that says when it ended. Enter in its terminal, or
**Bring it back**, starts it again in its conversation; **Close it** ends it as any
close does. `/exit` in a session of your own, or in one whose Task is closed, closes
it at once, and so does an end before the first prompt, since there is no
conversation to go on with. `GET /api/sessions` gives such a session as
`stopped`, with the time and, after a start that failed, the reason.

A session that was closed comes back from its page under
[Past sessions](#past-sessions).

`node frontend/scripts/bring-back-run.mjs <empty folder>` shows all of this in
headless Chrome after `make build`, with a stand-in for Claude Code. The folder
needs a short path, as for the setup's run.

## A new harness for every session

An agent's session keeps the version of Claude Code, pi or castro that it started with.
After an update, "Restart all Agent sessions" in Search Everywhere, or `booster
restart`, brings every session back in its conversation on the version that is
installed now. Shells run no harness and stay as they are, and booster installs no
update itself.

The question names the versions and gives each session a row: those that restart at
once, and beside them those that something holds, with what they wait for. A
session restarts once nothing in it would be lost: its turn has ended, it asks
nothing, no text stands unsent in its input, no menu is open, no background task
runs and it planned no wakeup of its own. The others wait, and a button at the
foot of the left side counts them; a click on it says what holds each, and can restart them now or leave
them as they are. "Restart all now" and `-now` do not wait: a turn is cut off where
it is and does not go on by itself, background tasks and planned wakeups end, and
unsent text is lost. Prompts that wait for delivery are kept in both cases and go
to the new program.

What Claude Code does not restore when it resumes is gone after any restart: the
approvals given for one session and the folders added with `/add-dir`.

Before anything ends, the core reads the login shell's `PATH` again and asks each
harness for its version; when one does not run, no session restarts. Then one
session of each kind goes first. Only when it is back do the others follow. When it
does not come back, the restart of the others of its kind is called off and they
run on as they were. The session itself stays in the list as one that waits for the
Operator, with what its program said last and its prompts kept, and Enter in its
terminal tries again.

A restart that still waits is not kept when the core ends, since the next core
starts every session on the installed version anyway.

`node frontend/scripts/restart-run.mjs <empty folder>` shows all of this in headless
Chrome after `make build`, with a stand-in harness that changes its version between
the start and the restart. The folder needs a short path, as for the setup's run.
