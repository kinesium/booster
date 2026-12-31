# What is new in booster

An entry for each major and minor number of the [releases](docs/releases.md),
the newest on top. The change that completes a new feature adds the entry; faults and
small improvements need none, since they raise only the patch.

## 0.6

A card can start by itself. Mark a note as [Autonomous](docs/board.md#autonomous-cards), a new
one or one that lies in Inbox since last week, and the sort gives it a goal and a Done when, or
asks you the one thing that it cannot know. Fifteen minutes later an agent begins, decides on
its own, and brings the card back once: with what changed, what it decided for you and what else
was possible, the proof, and how to undo it. Change a decision, answer a stop, or have the work
taken back in the card. Two work at a time in a Project, and five results that wait for you hold
the next one. A Project is closed to such cards until you open it.

An icon for each Agent. In the place of its two letters an Agent can have [an
icon](docs/window.md#the-icon-of-a-project) that shows what its Project is: a ship for a
harbour, an owl for sounds in the night. An agent draws it from what the repository says, and
all of them stand in the same water, in the colour that the Project has already. Icon… in the
menu of an Agent's header has one drawn, takes another one, or brings the letters back; a new
Project keeps its letters. "Agents draw their own icons" in Settings has each of them do it by
itself.

[Pause all work](docs/window.md#pausing-all-work) from any screen, and go on later. The two bars at
the top right show which agents stop at once and which first end the command that runs; the yes
stops them, and nothing starts by itself until you say Go on, also over a restart: no card, no
planned wakeup, no subagent and no prompt from another agent. What you type yourself still gets its
answer. Go on tells each agent to take up its work where it was. It works with Claude Code, pi and
castro.

A question of an agent can be answered [where it stands](docs/window.md#for-you), under it in For
you, without a way to its session. The agent gets your words as you typed them, and only for the
question that you answered. No agent can send such an answer, and a prompt from another agent
[says who sent it](docs/agents.md#prompts-that-wait).

A [thread](docs/agents.md#several-threads) sleeps when you leave it for an hour, and gives its memory
back. Your next words wake it, in the talk where you left it: type them in the field under its
terminal. When your words open another subject, booster offers a new thread for them in the bar over
the terminal. New thread takes them there, and Stay here goes on. Nothing moves by itself.

Inbox is yours again. What agents wrote by themselves stands in one row under New,
[From agents](docs/board.md#cards-from-agents), by Project, and does not count as yours. Start,
Take or Close one card, several, or all of a Project.

An Agent has several [threads](docs/window.md#the-agents-room), each for a subject of its own.
Ctrl+Shift+T in the room of an Agent opens the prompt bar for a new one, and the threads stand
as tabs over the terminal. What a thread gives away comes back beside that thread, and the
report of a card or of a closed thread lies beside each of them. `booster transcript` gives
the end of a talk to the agent of another one.

A thread stays free for your talk, and no longer by its word alone: [kalfa refuses
work](docs/design.md#threads-owners-and-reports) there, such as a change of a file, a commit or a
merge, and names the way to a worker. A worker that finds a second part of its Task starts it
and leads both, and the [Agents tree](docs/window.md#the-agents-tree) shows its parts below it. You
get one report, on the whole. Both need the kalfa that has them.

You hear of each matter once. A part of a larger work asks the session that holds the whole, and
only that one asks you. [For you](docs/window.md#for-you) also has the work that stands still
while nothing says what it waits for, where an agent that had given up looked like one that
waits.

A calmer [Agents tree](docs/window.md#the-agents-tree), which shows the work that goes on or needs
you, and not each session that lives. The Agent on the screen is open, each other one is its header
with how many of its rows ask and work, and one with nothing to do is a mark at the foot. A row goes
when its Task is closed. Its mark says by the sign whether it is a worker, an orchestrator, a
request or a session of your own, by the colour for which Agent the work is, and by the dot its
state; the map, Recent and [For you](docs/window.md#for-you) have the same marks. Below the name
stands in at most five words what the agent does, what it asks or what it waits for. The order is
yours: drag an Agent to its place, or hide one that you do not work on now, which still works and
still tells you when it asks.

[castro](docs/agents.md#castro) is an agent of booster's own beside Claude Code and pi: in New
session, in the bar of a new tab, in Settings and in the setup. When castro hands its session
off to a new conversation, the session keeps its name, its Task and what waits for it, comes
back in the new conversation after a restart, and shows one transcript.

## 0.5

A card in Ready gets [an owner](docs/board.md#the-cards-for-agents): a new session that does
its work from the first line to the merge, while the main session stays free for your talk.
Start in a report does the same with the next step. An owner whose work changes the same
files as other work waits for that one, says so on its card, and is woken when it is its turn.
This needs a kalfa that starts owners; with an older one the main session gets the card as
before.

## 0.4

Reports and For you. When work that an agent gave away ends, no turn starts any more: the
[report](docs/window.md#reports) lies beside the main session, in a column that folds or as a
plate in the bar over the terminal, with the proof and the next step, until you have seen it.
The amber bead opens [For you](docs/window.md#for-you), the one list of what waits for you, of
every Agent and of the Desk.

## 0.3

The Desk, for work with an agent by hand. The switch beside booster's name, or
Ctrl+Shift+K, leads to it and back: a row of tabs that you open, name, move and close, each
with a Claude Code or a pi that does only what you type. A tab begins with your first words,
[in a folder of its own](docs/agents.md#a-talk) for a talk, or in one that you choose for
code that you want to supervise. The Desk takes the place of Folders, and of New session in
a folder.

On macOS 26 the window is [a pane of glass](docs/window.md#the-island-and-the-glass) under
slow water: what lies behind it shows through, blurred, bent and lit as at the bottom of a
pool. Three sliders in Settings say how much: Transparency, Blur and Refraction.

## 0.2

A walk through the last merged work. At the foot of Changes, an agent prepares it from the
code before and after the merge, and it plays in the code room like a video, with a drawing
that moves and the light on the code. On a Mac with the
[voice's folder](docs/walkthrough.md#the-voice) a voice tells it.

## 0.1

The first release: the window with the agents of all Projects, their questions and their
results in one place, the cards, the code room, the Overview, and the work of your other
machines. A click in the window or `booster update` gets a new version, which takes over
while the agents work on, and Settings or `booster update -back` goes back to the one
before.
