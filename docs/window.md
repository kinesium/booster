# The window

The window shows every agent at work beside the code that they write. This page
tells its places, from the island at the top to Settings.

## The island and the glass

The window is a pane of glass with a sheet of smoked glass, the well, in it: what leads
somewhere lies on the glass, and what is read lies in the well. The island, the black
pill at the top, names the place and the session on the screen, with its state; its tip
has the branch, the folder and how many agents work, and a click on it changes the
Project. The amber bead beside it counts what asks you something, and a click on it opens
[For you](#for-you), the list of it. The two lights at its other side say how this machine stands with your
others ([The memory sync](machines.md#the-memory-sync)).

The small line under booster's name is the version that runs, such as `0.6.0 · stable`
or `514c7a9 · dev`: the number of a release or the first seven signs of a commit, then
its kind. **stable** is a release, **dev** a [build of
develop](command-line.md#the-builds-of-develop) that the machine made, **try** a [try of
a branch](command-line.md#a-try-of-a-branch), and **local** a build that was installed
by hand or runs from a checkout. Its tip names the branch of a try, and says of a local
build whether `develop` has its commit, where a look at `develop` found that out. A
click on it opens **Settings, Updates**, whose first row says the same. In a narrow
window the line goes with the name, and the tip is on the jellyfish. A number beside the
name, in violet, is a new version: a click on it says what comes and has **Update now**
([An update](command-line.md#an-update)).

The island opens when an agent asks, with the question and the way to it, and for a
moment when a worker's work has ended. What the Operator opens is in it too, from the
search and a new note to the questions in red, whose yes cannot be taken back. At the
top right are the buttons of the views at the right, then the search, a new note, a new
session and Settings; the buttons of the other views are at the foot of the left side. A
drag of a view's button moves the view to another slot, and a right click has the slots
in a menu.

On Linux the page draws the frame of the window. A drag of the strip at the top
moves it, a double click and a right click there do what the desktop has for a
title bar, and the buttons at its end are those that GNOME's settings name. The
glass shows GNOME's desktop picture and, on X11, the windows behind booster's,
blurred until no line of text in them can be read; the picture of them stays in memory. A
window that fills its screen shows the desktop picture alone. So does one on
Wayland, which tells no window its place, and there it stands still. The ground is
plain on another desktop and on a computer whose only graphics card is NVIDIA's. A
screen that draws no window with see-through parts keeps the system's frame.

On macOS 26 the glass is soft and lies under slow water: the desktop and every window
behind booster's show through it, blurred, bent by the waves and lit by the lines of light
that they gather. With the system's setting for less motion the water stands still. The
window's three buttons are on the glass, at the left end of the strip, and the strip drags
the window. In full screen the buttons go, and the strip begins with booster's mark. An
older macOS has no such glass: the window keeps its title bar, and its ground is plain.

The window opens on the Board (Ctrl+Shift+B), the Operator's notes as cards from
Inbox to Done ([The Board](board.md)). On a machine with no Projects it opens on
[the setup](install.md#the-setup) instead.

## Pausing all work

The two bars at the top right, or "Pause all work, or go on" in Search Everywhere, open the
island with what a pause will do: which agents stop at once, which first end the command that
runs, and which ask you and keep their question open. **Pause all** (Enter) begins it, and
**Only the starts of cards** is the [pause of the Board](board.md).

In the pause the island says so on every screen, with how many agents still end a command and with
**Go on** beside it. A click on the word shows what stands: each command that still runs, with **Cut
off now** to end it at once, the agents that are paused, those that ask you, whose background tasks
run on, and what waits for Go on. In the [Agents tree](#the-agents-tree) two bars mark a session
that was stopped, and the row of one that still works names the command that it ends. No card
starts, and a turn that an agent begins by itself, for example at the end of a background task, is
stopped too. What you type in a session yourself still gets its answer; after it the agent stands
still again. Background tasks run on to their end. Go on tells each agent that was stopped to go on
where it was, and lets the cards start.

Subagents in the background stop as well, once the command that ran at the pause has ended, and
Go on tells their agent to start them again. Claude Code has one key for this. In that session the
key also ends the replies to comments on artifacts, and Claude Code says so there. While an agent
asks you something its subagents go on, since a key would answer the question.

What programs send waits in the line of its session until Go on: a prompt from another agent, the
result of a worker, a woken card, and the first prompt of a worker that an agent starts. The bar
over the session says that all work is paused, and Deliver now there is yours alone. An agent that
wakes itself at a time it planned is stopped like any other. Only what you type in a terminal and
end with Enter, or send from the window, counts as your word. A prompt from the Claude app on a
phone does not, so its turn is stopped too.

The pause is for this machine and stays over a restart of booster. Only the window pauses the
work, so no agent can do it.

All of this holds for Claude Code. pi and castro stop at the same points and go on in the same way. A
`/handoff` that you type in castro during the pause moves the session to a new conversation, which
stays paused until Go on. A handoff that castro begins by itself is stopped, and Go on does not wake
an agent that was at rest before it.

## The Overview

The Overview (Ctrl+Shift+O) has every Project: a row for each, with what was
done in the last 14 days, what is under way now and what comes next. Done has a
bar per day, the Plans that ended and the last closed Tasks. Now has the open Tasks
and the Plans under way, each Plan as a bar that is filled as far as its steps are
done: amber while a Task of it waits for you, blue while an agent works on it, and
bold when a Task of it moved in the last week; work that no one touched for longer
says since when. Next has each Plan's next step beside it, then the Plans not begun
and the deferred items. A click on a Plan or on the Project's mark opens the row in
place and folds it again, and "Open or fold all" does so for every row. The Project the Operator came from comes first, and
the Projects with nothing to show share one line at the foot. A click on a Task
opens its card: what its Sections did, its next step, its goal and, while it is
open, a button to its session or to a new one in its checkout. Tab reaches each
of these, Enter presses it and Esc closes the card. The field at the top
filters the Overview, and what kalfa could not read stands in red under its
Project.

## The Agents tree

On the left the Agents tree (Ctrl+Shift+1) has one group for each kalfa Agent.
Its header stands for the Agent's main session, or for all its [threads](#the-agents-room)
when it has several: it names the one that was on the screen last, a click opens that one, and
when any of them asks, the header has the question in amber in place of the name. The Agent
that was on the screen last is open. Each other one is its header alone, which counts its rows:
the number beside the amber dot asks you something, the one beside the blue dot works. The
Agent's mark is the arrow that opens one more, and that one shuts again when another Agent
comes on the screen. The button over the tree opens every group, and pressed again shuts all
but the one on the screen.

An Agent is at rest when it has no row, its main session asks nothing, and nothing went on in it for
an hour. It is then a mark at the foot of the tree, with its name on hover, and a click on
the mark opens the Agent, or starts its main session where none runs
([Main sessions](agents.md#main-sessions)). It stands in its place again as soon as something goes on
in it. The Agent that was on the screen last never goes to the foot by itself.

Lines run from the Agent's mark to its rows. A row is one piece of work with the session that
holds it, and its mark says three things:

- The sign is the type: a hammer for a worker, a plan for an orchestrator or a worker that
  started a part of its Task, an arrow for a request that the Agent received, and a speech
  bubble for a session that you opened.
- The colour is that of the Agent that the work is for. A request and its workers have the
  colour of the Agent that asked.
- The dot in the corner is the state: blue works, amber asks you, a grey ring is at rest, and a
  blue ring waits for work that it gave away, or for a task in the background.

The mark says the type and the Agent in words on hover. A session has the same mark on
[the map](#the-map), in Recent and in [For you](#for-you), where a main session has the mark of its
Agent.

Below the name stands in at most five words what goes on: what the agent does, what it asks you,
in amber, or what it waits for, such as another card (by its short id), a part, another Agent or the
checks. A part that [asks its owner](agents.md#parts-and-stuck-work) says whom, such as "asks
b2n9". At rest it says what is finished. A small model writes the words with [the
card](agents.md#what-a-session-is-about), and anew every five minutes while the agent works and
you can see its row. Without the model the line has the words of the agent's program, such as the
command that it runs or the start of its question.

The workers of an orchestrator and of a
request hang below it. A request has a row only at the Agent that does the work, and only while
a session works on it or it waits for your release, in amber. The Agent that sent it has no
line for it; the [map](#the-map) shows every request. A row names its repository when that is not
the Agent's store. It goes
when its Task is closed or its request has ended, and is there again while the agent
works or asks ([Finished sessions](agents.md#finished-sessions)). An Agent has one Project,
the repository that is its store; a button at its header's end, there with the
pointer and the keys, opens the main checkout in the code room. Then comes each Project that no Agent owns, under
"Projects with no Agent", with its sessions; it is there as soon as you add it. A
click on its name shows it, and opens New session when it has no session; the + at
its end does so always, and the button before it makes the Project an Agent
([Agents and Modules from the window](agents.md#agents-and-modules-from-the-window)). Such a Project opens, shuts and
rests as an Agent does. With no Agents at all the tree lists every Project.
Sessions of no Project and no Agent are the tabs of [the Desk](agents.md#the-desk) and have no
row here. A click on a row opens its session and leaves the keys
where they are; on a request that no session works on yet it opens the Agent's main one. A session is named by
what the Operator called it, else by its work ([The name of a session](agents.md#the-name-of-a-session)),
else by the program's title, and after the name stands
the [short id](agents.md#the-short-id-of-a-sessions-work) of its work:
Ctrl+Shift+R makes its name a field (Enter or a click beside it keeps the name,
Esc the old one, and an empty one gives it back to booster), and a right click opens its menu: the copy of the short id, Rename, Close (asked about
when the agent works or waits, or a prompt waits in it) and New session in the
same checkout. "a prompt waits for you" says that a prompt is held back by text you have not
sent there, or by an open menu. A small card beside a row says, on hover and on focus, what the work of
the session is for and where it stands ([What a session is about](agents.md#what-a-session-is-about)).
Ctrl+Shift+1 gives the tree the keys (Up, Down, Home and End move, Left and
Right shut and open a group, Right again goes to the buttons at its end, Enter opens,
P shows or hides the recent
[past sessions](agents.md#past-sessions), Esc goes back) and, pressed there, folds it.

The order of the Agents is yours. Drag a header to its new place, or press Alt+Shift+Up or
Down on it; its menu has both steps too. Nothing else moves an Agent, and a
new one comes after all others. An Agent that you do not work on now can be hidden: with the
button at its header's end, with H on the header, or in its menu. It is then a mark at the
foot of the tree too, among those at rest and in the same order, under a line that says how many are
at rest and how many are hidden. Hiding ends
no session and stops no work. The mark has the strongest state of the Agent's sessions, and
when one of them asks, the mark is in full colour with an amber dot, the line counts it, and
the bead and [For you](#for-you) have it as before. A click on the mark opens the Agent, and
a click on the line, or Right on it, shows what is at the foot as headers. The
eye at such a header, H on it or on the mark, and "Show … again" in the menu bring the Agent
back to its place. A hidden Agent whose session is on the screen, however you came there,
stands in its place with the word "hidden" and goes to the foot again when you leave it. The
map shows the hidden ones too. The core keeps the order and the hidden Agents on this machine
([why it is so](design.md#the-order-of-the-agents-and-the-hidden-ones)).

Two rings at the foot of the left side show how
much of the Claude account's 5-hour limit (the outer one) and 7-day limit is used; their tip
has the numbers and the resets.

## For you

For you is the one list of what waits for you, of every Agent and of the Desk. The amber bead
opens it in the island. A row has the [mark](#the-agents-tree) of its session, and its Project
beside the name. First come the questions, the oldest on top: each agent that asks,
also one with no Task, and each request that waits for your release. A part of a larger work
asks the session that holds the whole, so you read its question there, once. Under Stuck stand
the agents whose program ended and the work that [stands still](agents.md#parts-and-stuck-work)
while nothing says what it waits for. "Leave it", or L, takes such a row away until its session
has another turn. The bead counts these two. The reports come last and are not
counted, since amber is what asks you to act. Up and Down choose a row, and Enter or a click
goes to its session.

A question that an agent asks at the end of its turn has a field below it. What you type there
goes to the agent with Enter, as it is and with nothing added, and counts as your own word in its
session; Shift+Enter begins a new line. While the agent works, or your unsent text stands in its
terminal, the answer waits, and goes in as soon as it can. It answers only the question that stood
there when you began to type. When the agent asks something else by then, it does not get the
answer: the words stay in the field, or a notification gives them back. A permission and a menu of
the program take a choice and no words, so they have no field.

With nothing that asks there is no bead; "For you" in Search Everywhere
opens the list then too. Ctrl+Shift+J still goes from one agent that waits to the next.

## Reports

When work that a session gave away has ended, its report lies beside that session: what is
there now, the proof or the reason why it is not done, what nobody checked, and the next
step that the agent proposes. It starts no turn. The agent learns of it with your next
prompt, and until then the report says so. Where the next step is a card, Start beside its
name moves it to Ready, and a [new session](board.md#the-cards-for-agents) does the work
while this one stays quiet. The report goes once all of its cards have begun. "Ask it"
shows the session that did the work, which has no row in the Agents tree any more but
still answers a prompt. "Seen" takes the report away and ends that session; so does [your
answer to the card](agents.md#finished-sessions) on the Board. Of several reports one is open, and
a click on another opens that one. What a report is made from is in
[Reports](agents.md#reports) of the page on the agents.

Beside a thread of an Agent they lie in a column at the right of the terminal, under what
runs for that thread: its workers, its orchestrators and the requests that it sent, each with
its state. The button at the top of the column folds it, and the window remembers that. While
it is folded, or while the terminal would get too narrow beside it, the newest report is a
plate in the bar over the terminal. A click on the plate opens the reports over the terminal,
which keeps its width, and a click beside them shuts them. The column never opens by itself,
since the terminal would wrap its text anew while you write. Every other session has the plate
alone, a tab of the Desk too. The report of a session that is closed, or of a card that you
moved to Ready, belongs to the Agent: it lies beside each of its threads and once in For you,
and one "Seen" takes it from all. Where no thread runs, For you has it and opens it in the list.

## The map

Ctrl+Shift+M, or Map beside the tree's title, unfolds the tree into the map: every
Agent with its sessions and the threads between the Agents, over the whole window.
Each box has the mark and the second line of its row, in the colour of its state, and amber is
one that waits for you. A request that nobody works on yet has its arrow without a state, and
says what happened last. Lights go along the lines when an agent starts, asks, sends a
message to another one or has ended its work. The pointer on a box shows what belongs to it, and
then the card of its row. A click goes where a click on the row goes, the arrows and
Enter do the same, and a right click opens the row's menu. The map folds back when you
go anywhere, with Esc, and with the key again.

## The Projects

The Projects view, the button after the tree's, is the rail of Projects, and
the place to put them in order. It lists the Board and the Overview, as the
tree does, then the Projects in the Operator's own order, each with the
strongest state of its agents (waiting, working, working in the background,
idle) and its open cards. A row moves by drag, or by Alt+Shift+Up and Down when it
has the focus; the core keeps the order. Add a Project (the + in the rail's
header, Add one… in Switch Project, or Search Everywhere) takes the path of a
folder, with the folder completion of New session; a line under the path
says what Enter does before anything changes: add the repository around the
folder, make a repository in it (git init, with git's own default branch), make
the folder and a repository, or open the Project it is already in. A name in
use, a file or a new folder inside another repository is refused there. The new
Project opens with New session.

A repository that kalfa's Agent registry names and that no Project has is
[offered](machines.md#repositories-that-are-not-here) at the foot of both views. When the core is lost, the
island says so, while a banner counts down to the next try to reach it.

### The icon of a Project

A Project's mark, wherever a list names the Project, is two letters on a colour, or an icon
on that colour which shows what the Project is. An agent draws the icon from what the
repository says, and all of them have [one style](design.md#an-icon-in-place-of-the-letters).
**Icon…** in the menu of an Agent's header, a right click, opens it, and so does "The icon of
this Project" in Search Everywhere. Say in your words what it should show, or leave the field
empty, and press Enter: the drawing takes about half a minute of Claude Code and goes on when
you close the box. **Draw another one** takes another thing, **The one before** changes the
last two with each other, and **Back to the letters** takes the icon away until you ask for
one again; no agent brings it back.

A new Project keeps its letters until it has 20 commits on 5 different days. With "Agents draw
their own icons" in Settings (`agents.icons`, off at first) each established Agent draws one
by itself, one after another. None starts while a limit of the Claude plan is nearly used.

### Import Projects

Import Projects adds several repositories of one folder. It is on the empty room
and in the Projects view while there are no Projects, and in Search Everywhere at
any time. The path starts at the folder that holds most of the Projects, else at
the home folder, and the marks are the git repositories that lie directly in it:
main checkouts, not worktrees. Those that are Projects already stand in a line below, as
do the other folders, each one click away. The chosen mark says where it lies, and why
when it cannot be a Project. The arrows go from mark to mark, a click or Alt+T ticks one,
and nothing is added before the button or Enter. One that cannot be added any more stops
no other. `GET
/api/folders/repositories?dir=` gives the list and changes nothing, and `POST
/api/projects/import` with `picked` adds the ones named there.

A command opens it, `{ do: "importProjects" }`, and `{ do: "offers" }` opens the missing
repositories. Its `onDone` runs once, when they close, with the names of the Projects that
came while they were open, and with none when they were only closed. A clone that still
runs then goes on, and the feed tells of its end.

## The agents' room

The agents' room is the selected Agent's main session, with the Activity view
(Ctrl+Shift+4) at its right. Another session, opened from the tree or the feed,
takes its place, and the bar over it, which says where a session runs, leads back; when that session
ends, the main session returns.

An Agent can have several main sessions side by side, its threads, each for a subject of its
own. Ctrl+Shift+T, or New thread in the bar over the terminal, opens the prompt bar beside
the thread that runs: type what the thread is about, Tab changes what runs, and Enter starts
it in the Agent's store. From then on the threads are tabs over the terminal, with a name, a
state and the menu, the keys and the moves of the tabs of [the Desk](agents.md#the-desk), and
the column and the reports are those of the thread on the screen. A closed thread is a past
session, and with one left the row goes. What the threads share and what each one keeps is in
[Several threads](agents.md#several-threads).

When the words that were just sent open another subject, the bar over the terminal says which
one, with two buttons in the place of the plain New thread. New thread begins a thread with
these words and shows it, and Stay here takes the offer away.

### A session that sleeps

A thread sleeps after an hour without use, and so does a session whose work is over. Its
terminal keeps the last screen, and under it stands a field that has the keys. Enter there
sends the words and wakes the session, and Shift+Enter begins a new line. What is typed and
not sent stays with its session while the window is open. An empty field sends nothing.

Activity lists what the Agent's sessions did,
the newest first: the starts, the closed Sections and Tasks, and the moves of
its request threads, each with its time. What waits for the Operator stands on
top, with the question, until it is answered; a button in its head narrows the
list to one kind, and a click opens the session while it lives. Where no Agent owns the
Project, the room shows its sessions one at a time, the same keys
move between them, and Activity lists what the sessions of that Project did.

## The Desk

The switch beside booster's name says which of two ways of work is on the screen. Agents
has the Board, the Overview and the rooms of each Project. Desk has a row of tabs over one
terminal, each with an agent that you work with by hand, and nothing at its sides. A
click, or Ctrl+Shift+K, leads to the other one as you left it. The limits of the account
and the buttons of the views are at the sides, so they are on the Agents' side only; the
button of Shells is then at the top right. How a tab gets its folder, begins, moves and ends
is in [the Desk](agents.md#the-desk) of the page on the agents.

## Shells

Shells (Ctrl+Shift+`), in the bottom panel, holds the Operator's own shells,
apart from the agents' sessions: one for each checkout, and one in `~`. It
shows the shell of the checkout on the screen, or offers to open one; on the
Overview and in Settings it shows the one in `~`, which starts by itself. A
click on another tab pins that shell, until a click on Pinned lets the view
follow the session again. Every running shell has a tab: a second one in a
checkout, as `booster new` starts it, stands beside the first with a number,
and one in a folder outside every Project has the folder's name. The clock at
the end of the tabs opens a temporary shell there, for one or two commands: it
has the clock on its tab and closes by itself ten minutes after its last command.
It needs zsh, so there is no clock where your shell is another one. Ctrl+Shift+`
opens the view with the keys and, pressed there, folds it; Enter on the offer
opens the shell. With the keys in a shell, copy, paste, search, rename and
close are that shell's, and the code room's own keys go to its program.

## The code room

A Project has two rooms, one key apart (Ctrl+Shift+Space, or the switch in the
island): the agents' room with its sessions, and the code room with the files
of a checkout, at first the one of the session last chosen in the agents' room,
else the main checkout. The button before the file tabs names that checkout and
lists every checkout of the Agent's repository: the one picked there gives
the files, the changes and the shell, also with no session in it. The room
switch goes to the session and comes back to the picked checkout with the file
that was open there, until another session is chosen or a file of the session's
own checkout is opened. The code room's tool window is Files
(Ctrl+Shift+2): every file on disk, folders first, the ones git ignores dimmed.
A file opens as a tab in Monaco, with VS Code's grammars and the window's theme, and its path
stands under the code, where a click on a folder shows it in Files; each checkout
keeps its own tabs while the window runs, and the editor loads only when the
code room first shows. Edits save on their own, as in JetBrains (a setting
turns it off; then only Ctrl+S, a closing tab and a closing window save): when
the editor or the window loses the keys, at a switch of tab, room or checkout,
when a tab closes, when the window closes, 15 seconds after the last edit, and
on Ctrl+S. A save goes through only over the version the editor read, so the
core refuses it when the file changed on disk meanwhile. A file that an agent
changes reloads in its tab with the smallest edit, so the cursor and the undo
stay; a tab with unsaved edits is marked instead, and a bar asks whose text
stays.

### Review the changes

Changes (Ctrl+Shift+3) lists the files of the checkout that differ from where
its branch left the main one, untracked files included, with the lines each
adds and removes; in the main checkout it lists what is not committed. It names
the agent sessions that run in the checkout, not which of them changed which
file. The core reads the list again when an agent's turn ends, every three
seconds while one works, and after a save, and sends it only to a window that
shows that checkout. The Code side of the room switch counts the files, and a
button at the end of the session's bar ("7 files +13 -8") opens the review
of the first one. A review is a mode of the file's own tab: a split diff of the
base against the disk, read-only, so a stray key changes nothing; F4 turns it
into the file's editor at the same line. F7 and Shift+F7 go to the next change
and the one before; past the last change of a file F7 goes on to the next file
of the list, and binary files are passed over. A small island over the last lines
has the same as buttons and says which change the cursor is at. A review opens in a preview
tab, its name in italics, which the next review takes, as in VS Code: the tab
stays once the file is edited or the tab gets a double click. A file that is
new or removed since the base has one side only, so its review shows that side
alone with every line marked, as JetBrains does.

In both views a small dot marks the file that an agent wrote last in the
checkout. Written order, a switch in their headers, numbers the files that one
session wrote, 1 the first, and dims the rest. The bar over the list names the
session, at first the one on the screen, and a click on the name picks another
that wrote there. Without the mouse, Search Everywhere has both as actions:
Written order, and Number another session's writes.

### A walk through the last merged work

At the foot of Changes stands the work that was merged last into the main line, its title
and when. Prepare a walk has an agent read that change and write a
[walk](walkthrough.md) through it, in about three minutes; it changes nothing, and the row
says what it does and can stop it. Then Walk me through it plays the walk in the place of
the editor, as a video plays: a voice tells it, boxes come and move on a stage, and where
the walk is inside a part, the code stands beside the stage with the light on the words
that the voice is at.

Space stops it, and the sentence stands there until Space lets it go on. The left and the
right arrow go to the sentence before and the next one, and a click in the bar at the foot
goes to that moment. The bar has the speed and the voice too, and it goes away while the
mouse rests. Another voice needs up to a minute for its first part: its name has three dots
until then, and the walk goes on as it was. With the voice off, or on a machine that has none, the sentences stand on the
stage for as long as one needs to read them. Esc leaves the walk, as a file that opens does.
It keeps its place until the window closes, and it stops by itself when another room shows.

Each walk is kept. When newer work takes the place of the last one, its walk goes into Earlier
walks under it, with the walk's own title and the age of the merge, the newest merge on top,
and a click plays it. The list has the walks of the repository on the screen, and hovering
over one names the merge that it goes through.

`node frontend/scripts/walk-run.mjs <empty folder>` shows all of this in headless Chrome
after `make build`, with a stand-in agent and, on a Mac, a stand-in voice.

## Search

Search Everywhere (Shift twice, or the magnifier at the top right) finds the Projects, the
sessions, the cards of the Board and of its archive, the settings (Enter flips a
switch there) and the window's commands by name, and in a Project also the files
of the checkout on the screen; Tab narrows it to one group at a time. It matches
with VS Code's quick-open scorer and marks the letters that matched. A command whose whole
name is typed stands first, above every session, file or card that matches too. Its last tab,
Output, finds what the agents said and were told, in the transcripts that Claude
Code, pi and castro keep: the sessions of the Agent on the screen, or every agent's on the
Overview. Enter opens the transcript at that turn in the terminal's place,
read-only, and Esc goes back to the terminal. Find in files (Ctrl+Shift+F in the
code room) runs ripgrep in that checkout with Match case, Words and Regex (Alt+C,
Alt+W, Alt+X) and a file mask such as `*.go, !*_test.go`, lists at most 1000
lines, and previews the selected one in its file; Enter opens the file at the
match, and the next Ctrl+Shift+F shows the last search. Both leave out what git
ignores. Recent (Ctrl+Shift+E, Ctrl+E in the editor) lists the sessions and files
shown last, each session with its [mark](#the-agents-tree) and each with its time, the one
before the current one selected, and the same key goes further back; its Changed view lists the files the agents changed last in every
checkout with a session, and Enter there opens the file's review. A file of
another checkout opens with that checkout in the code room. The core keeps the
recent list in `$XDG_STATE_HOME/booster/recent.json`: the last 30 sessions, 50
files and 20 folders.

## New session

New session (the + at the top right, Search Everywhere, or Ctrl+Shift+T where no Agent owns
the Project) opens in the island as the
branch that it becomes: the checkouts of the Agent's repositories hang from the
Agent, the one on the screen first, each with the marks of the agents that run in
it, and a lit line goes through the chosen one (Tab picks the next) to a text
that says what the session should do. The text is its first prompt and may stay
empty. Enter starts the marked agent, a click any; while the text is empty, 1, 2
and 3 start Claude Code, pi or castro at once, Up and Down pick the checkout, and Left and
Right what runs. A session in a folder of no Project is a tab of
[the Desk](agents.md#the-desk), where the same key opens a new tab.

## Settings and themes

Settings (Ctrl+, or the gear at the top right) lists each setting with what it
does and its control, and writes it at once to
`~/.config/booster/settings.json`, which names only the settings that were
set. A hand edit of that file shows in the window at once, too; a faulty
one changes nothing, and the window names its place. A key that this version does not
know, as one that a newer booster wrote before a way back, stays in the file and is no
fault. Open the file edits it in
Settings, with completion and checks from its schema. Six themes ship,
each for the window, the editor and the terminals: Deep water, which is on at
first; Agent light, whose glass has the colour of the Agent on the screen; Smoke;
Plum; Ember; and Frost, which has light glass and light pages, while its terminals
and its code stay dark. The slider Transparency below them
sets how much of what lies behind the window shows through it, in every theme: at 0
the window is solid, 50 is the standard, and above that the glass gets clearer. A
window with a plain ground has no such slider. On macOS two more stand beside it: Blur,
from sharp to so soft that only colours are left, and Refraction, how much the water bends
and how strong its light is, from flat glass on.
Make a theme writes a file in `~/.config/booster/themes` that starts from the
theme in use and names only the colours that differ; each save of it shows at
once.

## Links and the clipboard

Ctrl and a click, on macOS Cmd and a click, open a link in the browser (`http`
and `https` only). A program may set the clipboard with OSC 52 and may not read
it.

## Notifications

On Linux the core notifies over D-Bus when an agent starts to wait for the Operator
or its turn ends with a question, with a sound, and when its turn ends without
one or a result waits (see Results that wait), in silence, unless the window has
the focus on that session. A state must hold
for a second to be told. A click on the notification opens the session, and the
notification goes when the session is looked at or goes on.
