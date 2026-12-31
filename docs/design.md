---
title: "booster: the design of the window"
description: "The places of booster's full window (the Board of cards, the Overview of every Project, the agents' room and the code room, and Settings), the Agents tree, the past sessions, the cards and their Board, the views in slots, what the agents wrote, how an agent asks for attention, the look and its themes, settings and plugins, the keys, and what the core needs for it."
type: design
status: active
topics: [ide, ui]
---

The window is built for the Operator's day: most of the time agents work in
several Projects at once, and the Operator moves between watching them,
answering them and reading their code. The design was shaped in three rounds
of a clickable mockup with the Operator (2026-12-01 and 2026-12-02); the
mockup in [`design/mockup/`](../design/mockup/index.html) is the reference for
the places this page names. It shows real material: the Operator's Projects,
booster's own sessions, Tasks and notes. Part 5's layout, Sessions, notes,
settings and themes were shaped in a fourth round (2026-12-04), drawn in
[`design/mockup/part5.html`](../design/mockup/part5.html) with the page's own
styles. The Agents tree, the agents' room with its Activity feed and the
Shells panel were shaped in a fifth round (2026-12-12), drawn in
[`design/mockup/agents-tree.html`](../design/mockup/agents-tree.html), and the
Overview in a sixth the same day, in
[`design/mockup/board-overview.html`](../design/mockup/board-overview.html).
The Board of cards has a mockup of its own, shaped in two rounds
(2026-12-12 and 2026-12-13), in
[`design/mockup/board-cards.html`](../design/mockup/board-cards.html). The look
of the whole window came last, in two rounds on 2026-12-22, and is told in
[The look](#the-look), with the logo and the opening, which were shaped in five
rounds of their own (2026-12-25). For the places the older mockups still hold; their
colours and their bars do not, so they keep the styles they were drawn with, in
[`design/mockup/page-before`](../design/mockup/page-before/tokens.css). The
values of today's themes begin in
[`frontend/src/theme/tokens.css`](../frontend/src/theme/tokens.css).

## The places

The window opens on the **Board**, the one place where the Operator writes
their notes down, sorts and approves them and follows what becomes of each. It
is described [below](#the-board).

The **Overview of every Project**, one key away, is the big picture of the
work: what was done, what is under way and what comes next. Who works and who
waits is the Agents tree's to say, and the Overview does not say it again. It
was named the Board until the notes became cards, which got a board of their
own (decision 38 of [plan.md](plan.md)); the mockups before that, and the
decisions before 38, name it so. `booster overview` prints it.

Each Project has one row under its mark, and time runs through it from left to
right in three columns whose headings stay at the top. No line parts the rows,
and only the present is lit, so the eye finds it first: a Plan under way is a
**bar of light**, filled as far as its steps are done. It is amber while a Task of
it waits for the Operator, blue while an agent works on it, and dim otherwise.
**Done** covers fourteen days: a bar per day, on one scale for every Project, so
that a quiet week and a busy one can be told apart; the Plans that ended; and the
last closed Tasks. **Now** holds the Plans under way and the open Tasks. A Plan is
under way when a Task on it is open, a step of it is done or its status is active,
since "proposed" stays on Plans that are nearly finished; it is bold when a Task of
it moved in the last seven days, and work that no one touched for longer says since
when. **Next** has each Plan's next step beside that Plan, then the Plans not begun
and the deferred items.

A row is short, so that every Project stands on one screen. A click on a Plan, or
on the Project's mark, which becomes an arrow under the pointer, opens it in place
to all of it; one button opens or folds every row, and what is open stays so while
the window runs. In a short row the Plans come first, those with a Task
that waits for the Operator before the others, and the Tasks on no Plan share
its last line ("3 Tasks: Night mode, Print view, …") however many Plans there
are, so that neither hides the other. The Task that waits or works stands first
on that line, with its mark, its time and its next step, and a click on the line
opens the row. Where more Plans wait than the row has lines, "2 more Plans under
way" has the waiting mark too. Apart from that the Plans keep the order in which
they were last touched, as they do in an open row.

The Project the Operator came from is first, the others keep the rail's order, the personal deferred items have a row at the end, and the
Projects with nothing to tell share one line at the foot. A filter narrows
every column and opens what it finds. "Read again" forces a new read from kalfa
past the core's 60 s cache, and a read that failed stands in red under its
Project.

A Task has its name from its id, since a goal is often a whole prompt. A click
on one opens its **card**: what its Sections did, its next step and its goal,
and for an open Task the way to its session, or to a new one in its checkout.
An agent's mark stands on the one Task that the Agents tree gives its session,
not on every Task of its branch, since several Tasks on the default branch
share it. Where the window is narrow, the Project's name and Done stand over
Now and Next. Done has no column there, so it says its own name, and in a short
row it is only the bars of the days.

It was chosen in a sixth round of the mockup
([`design/mockup/board-overview.html`](../design/mockup/board-overview.html)).
The one before it had a tile per live session, a band of the Agents with
their request threads, and a block of Plans per Project; the tree had taken
over the first two, and the third did not show what was done. Rejected for the
new one: the tree's spine drawn through it (it repeats the tree and adds
nothing), a time line per Plan, and the three columns once for all Projects
together, which loses where each Project stands.

The way in is an Agent, not a Project: the Operator talks to an Agent's main
session, which starts workers when the work needs them, and watches the other
sessions. An Agent has one Project, the repository that is its store (kalfa's
ADR 0005), but a list of Projects still leaves open which of a Project's
sessions to ask and who started the others. On the left, the **Agents tree**
(the Agents view) therefore takes the place the Project rail had, with the
Board and the Overview as its first rows. It is described [below](#the-agents-tree).

The **Project rail** (the Projects view) stays as a view for the work that
starts from a code base: every Project in the Operator's own order, and the
way to put them in that order. A row moves by drag, or by
Alt+Shift+Up and Down when it has the focus, and a new Project goes to the
end. Rows never move by themselves. Each row carries the strongest agent state
of the Project, its [mark](#project-marks) and a count of its open cards. Switch
Project and the Overview keep the same order, so there is one order to learn. A +
in the rail's header, the last tile of Switch Project and a command of Search Everywhere
open **Add a Project**: a path with New session's folder completion and,
under it, a line that says what Enter does, from the core's plan before
anything changes (add the repository, make a repository, make the folder and a
repository, or open the Project the folder is in, or why it cannot be one).
The new Project opens with New session.

**The setup** is the first place on a machine with no Projects, where the Board
would lead nowhere: one page with the steps to a first session, each with what it
gives, its real state and its controls. An index at the left names every step with
its state and stays in view, and a click there goes to the step; it is a list and no
wizard, since every section is on the page. Each step is a raised section with a
head that holds its state, its name and its Skip. The step to do now has a head and
an edge in the accent and the one button that stands out, which for a missing tool is
the Copy of its command. A done step folds to one line that says what is there, such
as "3 Projects: harbour, pier and reef", with its main action where it has one, and
opens in place; what is open is not stored. The tools stay open when the last needed
one comes while another is missing, since a person is then in the middle of the list.
A skipped step is its name and the way to take it up again, and one that does not
apply is not there. Tools, Agents and Modules are rows in columns, and what is to copy
or to confirm is a deep band from edge to edge of its section, so that nothing is a
box in a box. The page is at most 1360 px wide, which the longest command needs to
stay on one line; below 860 px the index is a row of marks at the top.

The other places and all that opens in the island work as ever over the setup, and what
the setup opened leads back to it. It has the open views of Settings, since an
older booster refuses a settings file that names a place it does not know. A tool that
is missing has a command to copy and a shell one button away, and turns to found while
the page is open. Rejected: a wizard, which hides what comes and holds the user at one
step; sections split into a title at the left and the controls at the right, where a
step of one button leaves most of its width empty; hints in each empty place, which
show no way through; ticks that are stored, which stay after the thing is gone; and an
install by booster, which would run a script of others in the user's name.

**Import Projects** is the way for several at once: a folder, the marks of the
repositories that lie in it, a tick for each one that is wanted, and one yes. Nothing is
ticked at first. A click ticks, and the pointer alone chooses nothing, since the way to
the chosen one's switch leads over other marks. The folders beside the repositories stand
below them, so that the next one is a click away. With no Projects the empty room leads
there, to Add a Project and to the missing repositories, and names no command to type.
Rejected: ticking all at first, since a home folder also holds repositories that nobody
works on.

**New Agent** is the way to an Agent from a folder, new or already there: the + in the
header of the Agents view, and a command of Search Everywhere. Whoever wants an Agent
thinks of what it is for and not of the Project, the repository and kalfa's setup that
it needs, so one dialog holds them all. It asks for the folder, the name and what the
Agent is for, and lists each step before the yes: the folder, the git repository,
kalfa's setup, a commit of it, the Project, the private repository on GitHub with the
push to it, the Agent in kalfa's list and its main session. The steps stand beside the
words for the Agent, so that what is typed and what it leads to are seen together, and below
them in a narrow window. While the path has the keys, the folders that complete it stand
where the words go: each has the whole place in its turn, and nothing covers the steps. What
is in place already has a full dot and is not done again. A repository that has an Agent
leads to that Agent.

A choice beside the path says where the Agent comes from: a folder, or a repository that
is on GitHub. The second lists the repositories of the login, takes the address of any
other, and puts the clone beside the other Projects unless another folder is typed. One
that has a checkout here leads to that checkout. Rejected: one field for both, where
nothing says that a folder's field also takes a repository; and the switch for GitHub
inside the list of steps, which leaves no place for the repository's name.

What the Agent is for goes to its main session as the first prompt, with a request to
read the repository first or, in a new one, to propose the stack and the first docs
and settle them with the Operator, and then to have a worker write them, since a main session
[changes no file](#threads-owners-and-reports). booster has no templates: the Agent that has to
live with a stack chooses it together with the person who wants it.

The steps are a list in the core ([`internal/newagent`](../internal/newagent/steps.go)),
each with what it says and what it does, and the window draws any step that it gets, so
another tool can add one there. The GitHub repository comes before the Agent goes into
kalfa's list: kalfa names a repository by its remote, and one without a remote by its
folder. An Agent made without a remote is on this machine only and does not fit the
repository once it gets one, which the dialog says.

**GitHub** is reached through `gh`, the person's own program, with the login that it has
for the folder: a tool such as git-idm gives each folder its own. gh therefore runs in the
folder, or in the nearest one above it that is there, and the dialog names the owner before
the yes. Right before the repository is made, the login is asked again and must be the one
that was shown. booster reads, shows and keeps no token. Without gh, without a login or
without a network the switch is off and says why and what to do, the Agent is made on this
machine alone, and the dialog looks again when the person comes back to the window.

The repository is private, and it gets one branch, the one that is checked out. The step
says how many commits go there and what stays: other branches, and files that are not
committed. The switch is on at first, except where the history holds a file whose name can
be that of a secret, such as `.env` or a `.pem`; the names stand there, and the person turns
it on. It is a look at names, not at what is in the files. A repository that has a remote
gets no other one, and no push unless it is private and empty there, so after a clone the
commit of kalfa's setup stays here for the person or the Agent to push. A name that is in
use is refused before the yes, and an empty private repository of that name is taken.

For a clone the dialog asks GitHub for the few files that kalfa's setup reads, so that
kalfa's own words are there before anything is cloned. The clone is that of an
**offer** (below) and leaves nothing when it is stopped or fails.

The plan is read from the disk, and from GitHub, each time and is kept nowhere. A step
that fails names its reason in the words of the program that stopped it, what was done
stays, and a second try is a new plan with fewer steps. After a push that failed the
repository on GitHub is there and empty, so the next try only pushes. When GitHub goes away
after a yes that had it, the yes is held until GitHub answers or the person turns the switch
off: an Agent that is made without its remote must be their choice. booster deletes no
repository there. The core compares the steps that the window showed with those of now,
and does nothing when they differ. For a folder that has no repository
yet, kalfa's dry runs work in a throwaway repository with the folder's name and links to
its files, so that the dialog shows kalfa's own answer and the folder stays untouched.

The commit takes only what kalfa's setup wrote. A file that held uncommitted changes of
the person before, such as .gitignore, is left for them to commit, and the step says so.
git's own checks and the identity of the folder hold: a hook that refuses stops the
dialog at that step. Rejected: one column, which grew taller with each step; a commit of all that lies in the folder; and a dialog that
closes at the yes and reports later, since the next thing a person does is talk to the
new Agent.

**Make it an Agent** stands where a person sees that a Project has none: in its
header in the tree, in the setup, and as a switch for a repository that is added or
imported. It is never on for them, because many repositories need no Agent, such as
the code of an employer. What kalfa would write stands above the yes, and the Agent
is in the tree at once. When kalfa refuses, the Project stays and the reason shows.
Removing one is in the menu of the Agent, not in its header, since it is rare.

The setup shows kalfa's **Modules** as switches in booster's own short words, since
kalfa's descriptions are written for its maintainers. The ones that are on by default come
first, then those that kalfa recommends, with its reason. What kalfa writes in the
settings of the coding agents has a yes of its own below the switches, because it
changes every session on the machine. The many commands that it lets agents run
unasked are counted and folded, so that the few other changes are read. Rejected: one
yes for all of it, which nobody can read; and a switch that writes at the first
click.

A repository that a kalfa Agent owns and that no Project has is an **offer**.
On a second machine these are the first thing that is missing: the Agent registry
comes with kalfa's memory, and the Project list stays behind, since its paths are
per machine. The tree and the rail then end with one faint line, "Clone or add 2
missing repositories", and with nothing missing there is no line. It opens the marks of
the offers. For the chosen one the core's plan says what a yes does before anything
changes: a checkout that already lies beside the other Projects, found by its
kalfa key whatever its folder is called, is added; else the repository is cloned,
from an address that is shown and into a folder that can be changed. The folder
proposed is the one that holds most of the Projects, and the address follows the
way the other Projects of that host are reached, with a switch between SSH and
HTTPS for a machine where that is not known yet. A clone fills its mark from the
bottom, goes on when the island closes, where the line tells of it, and can be
stopped. One that fails has a cross, and says why in git's own words. Several offers
can be ticked and come in one yes.
An offer that was put away counts in the line no more, on this
machine only, and stays among the marks to be taken back. They are also reached
from the Agent whose repository is missing, from Switch Project, which names the
offer where no Project has the typed name, and from Search Everywhere. Once the
chosen offer is a Project no other is chosen, so one Enter too many takes
nothing. Rejected: a clone or an add that booster makes by itself, since it
writes to the disk and lets sessions start there; a notification, for something
that can wait; and the offers among the Projects in the rail, where they would
look like ones that can be opened.

What the Operator does with an agent by hand has its place on [the Desk](#the-desk), one
switch away from the Agents. It has tabs with a terminal and no code room.

The selected Agent fills the window with one of two rooms, one key apart:

- The **agents' room** belongs to the Agent's main session: its terminal has
  the room, and the [Activity feed](#the-activity-feed) beside it lists what
  the Agent's sessions did. It has no tab strip, since the tree already lists
  the sessions: a click in the tree or in the feed puts another session in the
  main session's place, under a bar that names it and leads back, as Alt+1
  does. When that session ends, the main session returns. A session is renamed
  in place in the tree (Ctrl+Shift+R), or in the bar when the tree does not
  show it, and a right click opens its menu: Rename, Close, and a new session
  in the same checkout. New session (Ctrl+Shift+T) opens in the
  [island](#the-look): the checkouts of the Agent's repositories, the one on the
  screen first, each with the marks of the agents that run in it, then what the
  session should do, and what runs, Claude Code, pi or castro. For a folder of no Project
  a folder field takes the place of the text and the checkouts, completed as it is
  typed and with the folders used before; a folder that holds a repository offers to
  become a Project. It was a menu before, chosen from
  four variants
  ([`design/mockup/new-session.html`](../design/mockup/new-session.html)). A
  button at the end of the session's bar counts the worktree's changes ("4
  files +26 -6") and opens their review in the code room.
- The **code room** is for the checkout of the session on the screen. One line
  stands over the code: a button with the checkout, which lists every one of the
  Agent's repository, and the open files, each a round plate that keeps its
  whole name. The path of the file is at the foot, and each of its folders shows
  itself in Files. The Operator chose this over a second line with the path
  (2026-12-24). The repository's mark or name in the tree opens its main
  checkout here. In this room Files, Changes and the shell are of the picked
  checkout. The room switch goes back to the session, which a pick leaves as it
  is, and then to the picked checkout again, so the file that was open last is
  there. Another session brings its own checkout. Until 2026-12-29 the room came
  back with the session's checkout, whose tabs are others, and the file seemed
  lost. Files and Changes are its views. Changes runs from where the checkout's branch left
  main to the disk, untracked files included (the main checkout: what is not
  committed), and names the agent sessions of the checkout ("since main, by the
  session …"), not one per file: the core cannot tell which agent wrote a line.
  A file of Changes opens in review, a mode of its own tab rather than a second
  tab, so a file has one text, one autosave and one conflict bar: a split diff
  of the base against the disk, read-only so that a stray key is never saved
  unseen. The way through it is a small black island over the last lines: the
  file, "change 2 of 6", F7 and Shift+F7 between changes and on to the next
  file, and F4 to the file's editor at the same line, as JetBrains' Jump to
  Source. The cursor stops above it, and the foot says since when the file is
  changed. Reviews share one preview tab, as in VS Code: the next review takes
  it until the file is edited or the tab is kept with a double click. A changed
  line gets a light band, its changed words a stronger ground and a bar beside
  its number, and the lines no change touches recede, so the eye goes to the
  change while the syntax stays readable. A file new or removed since the base
  shows its one side alone, every line marked, rather than a split against one
  empty line.
  Ctrl+Shift+Y asks about its selected lines, as in the editor.
  The editor edits and saves; a file that an agent changes on disk reloads
  in its tab, unless the tab holds unsaved edits, which it then marks.
  Go to definition, usages, hover, highlights, errors, completion and the
  Symbols of Search Everywhere come from language servers (gopls and
  typescript-language-server first), one per checkout and language. A server
  starts with the first file of its language, or with a search of Symbols,
  and ends ten minutes after the last such tab closes. Only the reading
  features are on: nothing lets a server edit files (rename, code actions,
  formatting), since the agents write the code. A definition outside the
  checkout, in the module cache or the standard library, opens in a
  read-only tab that the same server follows. The usages of a symbol show
  as find in files does, in lines with their code below. Back and forward walk
  the checkout's jumps, to a definition, a usage, a hit or another file, as
  the cursor was when it left.

The switch between the two rooms is in the [island](#the-look), and the tip of
each side says what that room holds: how many agents wait, or how many files
changed. The name in the island is Switch Project, where a Project's mark is its
Agent's too, since an Agent has one, and its tip has the branch and the folder.
Search, Note, New session and Settings are buttons at the top right. The foot of
the code names the cursor, the language and the language server. A server that is
not installed shows so, and a click copies the command that installs it; one
that ended shows why, and the next file of its language starts it again.

Over any place the [island](#the-look) opens for **Search Everywhere**, the
**note box**, **Switch Project** and **Recent** (sessions and files
together, with a Changed view). Search Everywhere has JetBrains' tabs (All, Projects, Files, Symbols,
Sessions, Cards, Settings, Actions and Output), Tab moves to the next, and each
place shows only the tabs it has: its Files are those of the checkout on the
screen, so the Overview and a talk on the Desk have none. Every group matches with VS
Code's fuzzyScorer, which the editor's packages carry. Symbols are the
checkout's own, from its language servers; they show only in their own tab,
since a search starts the servers it asks. Settings finds each setting, and
Enter on a switch flips it there; All shows settings only for a query. Cards are
those of the Board and of its archive, and Enter opens one on the Board. Output
searches what the place's sessions said and were told, from their transcripts,
since a fullscreen agent leaves no scrollback in its terminal, and Enter opens
the transcript read-only at the hit. The place's sessions are those of the Agent
whose room it is, and every agent's on the Overview; the hits show only in their
own tab, the last said first. Prefixes in the field were rejected for the tabs.
The Changed view is what the agents touched last: the changed files of every
checkout with a session, newest first. **Find in files** is JetBrains': the text
with Match case, Words, Regex and a file mask, each line that holds it with the
match marked, its file and its number, and the code of the selected one below them;
Enter opens the file at the match, and the next Ctrl+Shift+F shows the last search.

**Ask about code** answers in its view, at the right by default and narrow,
since it is used less than the others. Ctrl+Shift+Y on a selection opens it with
the selected code as a quote: a selection inside one line as it is, more lines
whole. booster runs headless Claude Code (`claude -p --restricted`) in the
checkout with Read, Grep, Glob and Claude Code's own read-only commands
(read-only git among them), Opus at medium effort, and streams the answer into
its view as markdown, with what it reads while it works. A checkout has one
thread, which the core keeps: a follow-up goes on in the same run, the run ends
ten minutes after its last answer or at Stop, and a later follow-up resumes the
conversation; a new quote starts a new thread. The run is not an Agent session:
it has no tab and no mark, and the sessions that work in the checkout are not
touched. An answer is kept as a note, which lands in Inbox as any other, or sent
to an agent of the checkout as a draft in its prompt, without Enter, and the
window then shows that session.
Once the [walkthrough](walkthrough.md) answers what it is asked, it takes the place of
Ask about code.

Rejected on the way: a Projects home of live blocks with terminal previews
(too much per Project, "unintuitive and cluttered"), Project tabs on top like
Herdr workspaces, the Overview and the notes as tool windows hidden on a stripe,
the notes as a column of the Overview, as tabs of the main area, as a third room
of a Project and as a place with a list and one note whole (it stood until the
Board, and only kept what was written), and find in files as a tool window or as
a popup that pins to one. For search: every Project's files in Search Everywhere
(after the current one's), and Recent's Changed view cut to the shown
checkout. For the Overview itself: a table with Tasks and Plans in separate
columns (a Task's Plan did not show), a card per Project with the Tasks under
their Plans (clear, but tall), and every Task by when it was last worked on
(Plans only as a fold). For its look, the Overview with Now as one lit sheet from
top to foot, as the mockup draws it, and one with a sheet per Project (2026-12-24).

## The Desk

An Agent works by itself: it takes a Task, starts others and comes back with a result. Some
work is wanted the other way round. A talk about a heating or a holiday belongs to no
repository, and in some code the Operator wants to see each step and to say yes to it. That
work stayed in a terminal multiplexer beside booster, with a tab for each piece of it. **The
Desk** is the place for this second way of work, designed with the Operator on 2026-12-30:
tabs that they arrange, with an agent in each that does what is typed there and nothing
else. What it is made of stands as statements in [plan.md](plan.md#14-the-desk), and the
mockup [`design/mockup/desk.html`](../design/mockup/desk.html) has the three forms that were
drawn, of which the Operator chose the first.

It took the place of **Conversations**, a design of 2026-12-28 of which two steps were built.
How the Desk works for the Operator is in [agents.md](agents.md#the-desk). Conversations
put a list with days and states beside the tree, and planned a plate for each request, a
switch between Shared and Local and dialogs that a talk fills in. With the window's views
open the terminal had a quarter of it, and the same names stood in the list and in Activity.
The Operator took their yes back: a simple place to talk with an agent had become a second
tree.

**In the window** a switch at the top left, Agents or Desk, says which of the two ways of
work is on the screen, and leads to the other one as it was left; one key does the same. On
the Desk the left side and Activity are away, and the terminal has the whole width under one
row of tabs. The switch takes the place of the row under the Board and the Overview. The bar
between the tabs and the terminal has the folder, and the tab of a chosen folder also has its
name, since two pieces of work can have like names. Shells opens below, in the folder of the
tab, by its key or its button at the top right, also when the Operator moved that view to a
side. The Desk is no place of its own in the saved layout: a booster from before it refuses a
settings file that names one, and Shells is open or folded there as in the agents' room. Rejected: a narrow column with the places at
the left, one more thing that stands there for a click a day, and a terminal of 110
characters in the middle, which reads well in a talk and wraps the output of a test.

**A tab** holds one agent in one folder, and the Operator names it, moves it and closes it.
It has the form of a [thread](#threads-owners-and-reports): the same row, the same keys and
the same start, so the two ways of work differ in what an agent may do and not in how the
window is used. A tab stays until it is closed, also over a restart of the core, and a closed
one is a [past session](#the-past-sessions), which the search finds. The order of the row is
the core's: each session keeps its place in it, so the row is the same after a restart and in
another window, and the threads can keep theirs in the same way. It does not sleep as a
thread does. A resumed Claude Code has lost the approvals that were given for the session,
and work under supervision is made of these. An agent's session that something else started,
of no Project and no Agent, gets a tab too, so none is without a place. Left out until they
are missed: groups of tabs, which one row does not need before it is full, a split, of which
the multiplexer had none in use, and a tab with a plain shell, which stands in Shells.

**The prompt bar** is how a tab begins: a field in the middle of the empty well, with what
runs and the folder below the words. After the first prompt it goes into the terminal. Its
ground shrinks to the line of that prompt, the words go along, and the terminal comes up
round them. The Operator chose it on 2026-12-28 and kept it. Esc shows the terminal at once,
for the program's own commands, and so does a question that the program asks by itself, such
as whether the folder can be trusted. No hook tells of that one, so the bar opens the
terminal once the screen of a program that starts has stood still for 0.7 seconds; the core
would know it only after ten. The words leave the bar only when the program has taken them,
and stay there with the reason when it has not. The main session of an Agent was to begin in
the same bar; that comes with the threads, each of which begins in it.

Each tab that has not begun has a bar of its own, with its words, its program and its folder,
and the + opens one more at every click. At first there was one bar for the whole Desk, so
the + beside an open new tab did nothing. In the trial of 2026-12-30 the Operator took that
for a fault: a row of tabs promises what a browser does. These tabs are the window's alone and
end with it, since the core knows only sessions.

**The folder** is its own or a chosen one. A talk gets its own, named by the date and the
first words, in `~/Conversations`, where it is found without booster; booster's state folder
would have hidden it. The files that the talk makes stay there after the close. The location
is a setting, and a new one counts for new talks only, because Claude Code finds a talk by
its folder. It must lie in no git repository, or kalfa would take the talk for a session of
that repository; the setting refuses such a place, and one where nothing can be written.
Work has a folder that the Operator chooses, from those used before or by its path. The Desk
keeps its own list of these, since the general one fills with the worktrees of the workers.
The choice counts for one tab, and the next one begins with a folder of its own again, so
that no talk lands in a repository by accident.

A repository that an Agent owns is not taken: there the bar says so and Enter leads to that
Agent's main session, since its rules have the Operator's session give the work away, and
supervised work in it goes on in the session of its worker. The words stay in the bar. The
owner is that of the whole repository, so a linked worktree and a folder below the root
count too. The core decides it, at the choice and again at the start, and takes the folder
when kalfa gives no answer: a Desk that stands still with kalfa would be worse than a tab
that kalfa's own rules still hold back. A tab stands on the Desk alone, also when booster has
the repository as a Project; the code room of that Project is reached as always.

**What the agent does** is what the Operator types. It starts no worker and takes no card,
nothing types into its tab, and booster sets no mode for its permissions, so Claude Code asks
as it does in any terminal. A tab that waits counts in the amber bead and stands in For you.
A talk can still send a request to an Agent when the Operator asks for one in words. The
answer starts no turn, as a report starts none in a thread: it is a plate in the bar, and the
agent reads it with the next prompt.

**The border with kalfa** needs no change for the Desk. kalfa knows a talk by the role
`conversation`, settled in the request thread
`a-conversation-in-booster-that-has-no-agent-sends-requests`: it works for no Agent, is
refused workers, and counts as Shared, which booster says with `KALFA_PLACE=shared`, since a
session outside every repository is Local otherwise and could write neither to the shared
Personal memory nor to a thread of a Shared Agent. booster's core runs kalfa without both
variables, since it reads both homes. A tab in a chosen folder starts without the role. For a
conversation kalfa leaves out what it remembers of the repository, which work on code needs.
Without the role it is a session as in any terminal: kalfa refuses it workers, and requests
too. That a session stands on the Desk is therefore a mark of booster's own. Only the window
can set it, so no agent opens a tab in a folder of its choice.

## Threads, owners and reports

An Agent had one main session, and until this design everything came into it: what the
Operator wanted to talk about, and the result of each worker, orchestrator and request, as a
prompt of its own. In two weeks of booster's own main sessions 21 results came in, 11 of them within ten
minutes of the Operator's last turn. Each started a turn, 18 of these ended with the
question whether a next step may begin, and none began one. So the chat was a queue of
questions with a yes or a no, between which the talk had to find its way. The design of
2026-12-30 takes the two apart. Its statements and its steps stand in
[plan.md](plan.md#17-threads-owners-and-reports). Built are the report that starts no turn, the
column with its plate, For you with what is stuck, the threads with their tabs, their sleep and
the offer of a new one, and the owner that alone asks. The mockup
[`design/mockup/threads.html`](../design/mockup/threads.html) has the three forms that were
drawn, and with `?picked` the one that the Operator chose.

**A thread** is a session of an Agent about one subject, and the threads of an Agent are
what its main session was. One long session mixes the subjects in one context, and a new
one for each subject had no place to stand. Rejected: branches in one session, of which only
one can work at a time and which only pi has, and labels on the parts of one chat, whose
context stays mixed. A thread that was idle for an hour goes to sleep: its program ends, which
gives back the 130 to 190 MB that Claude Code takes, and the next message starts it again in
its talk. After an hour the prompt cache is gone too, so the new start costs no more tokens
than the message would. A background task, a planned wakeup, text that is not sent and a
question of the program itself keep it awake, and so does the window while the thread stands in
it with the keys, since a program that stops under the eyes looks like a fault. An open question
at the end of an answer does not: the question is still there after the sleep, and a thread
would else stay awake for days over one that nobody means to answer. A thread
and a tab of [the Desk](#the-desk) look the same and begin in the same prompt bar. The
difference is what they may do: a thread gives work to owners, and the agent on the Desk does
the work itself while the Operator watches.

**The words that wake a thread** go into a field under its terminal. The terminal itself cannot
take them: its program is gone, and what is typed there would reach the new one while it still
starts. booster holds the words of the field until the agent can take them, and they count as
typed by the Operator, so the thread is named and judged by them as by any others. The field
stands under every session that sleeps, also under a worker whose work is over, because the way
back is the same.

**The offer of a new thread** comes from booster and not from the agent in the thread. After
each longer prompt of the Operator a small model says whether it opens another subject. It
first has to write in a few words what the talk and the prompt are about, and then judges. Over
16 real prompts, asked twice, this form found 13 of 14 new subjects and offered one thread too
many; forms that asked for the verdict alone offered two to five too many. The prompts that
measure it are the ones that shaped it, so the true share is lower. Rejected: an instruction
in each agent to offer a thread by itself, which costs every turn a part of its attention, needs
a form for each harness, and is forgotten in a long talk, the one place where it is needed.

The offer comes some three seconds after the words, when the agent has them already. Holding each
prompt back until it is judged would delay all of them for the few that open a subject. So a
yes begins the new thread with the same words and stops the turn that they began in the old one,
since two agents would else do the same work. What the old agent did in these seconds stays in
its talk. The offer names the subject and stands in the bar over the terminal, in the place of
the plain button for a new thread; it takes no keys and moves nobody. The [global
session](#the-global-session) is to use the same offer. There its agent asks booster for one,
because that session holds no subject from which a small model could tell a new one.

**An owner** holds one Task from its start to its report, so there is one session to ask and
one that asks. An orchestrator for every Task was the first idea. It does not remove the
clutter, since its result comes back all the same, and for work with one part it is a
session that only waits for another. So a small Task belongs to its worker, and a worker that
finds a second part starts it and is an orchestrator from then on. Rejected: a new
orchestrator that takes over, which loses the context and moves the talk to a session that
the Operator has to find. Work that is wholly in another Agent's repository goes there from
the thread as a request, and a question about it goes to a request session on this side, as
today. Rejected: an owner on this side that does nothing but wait. When a part of an
orchestrator has a question, the orchestrator answers it or asks the Operator itself; two
sessions that both showed as waiting for one answer were seen, and only one could take it.

The core carries that question, and no agent has to think of it: it knows each question at the
end of a turn already, for the mark in the window. Rejected: a command with which a part asks
its owner, since a part that forgets it would ask the Operator as before. What the program of a
part asks by itself, such as a permission, goes to the Operator all the same. An agent that
answered it for another one would take away the only check that it has.

**A report** is what comes back, and it starts no turn. That was so once before, for a day,
and was given up because the work then stood still until the Operator wrote. What was missing
was the owner: it now goes on with every step that has a yes, and what has none is a card in
the report, one click from its start. The click is a move to Ready, and both give the card to
a [new owner](#from-ready-to-a-session) and not to the thread. The agent of
the thread gets the report with the next prompt, so that it can talk about it. It no longer
checks the proof in a turn of its own: kalfa checks at the close what a program can check,
such as the merge, and the report says what nobody checked, in the words of the close. A
close that says nothing of it leaves the line out of the report, which does not guess.

This is how it is built today; by [a later design](#cards-from-agents) work with a yes goes
on without a card, and only an idea is asked for here.
The next step is a card and not a text, so that Start needs nobody who writes a goal first:
kalfa takes only a card with a goal, a Done when and a kind as the next one. A report can
name several. It goes by itself, as by "Seen", when one of them was started from it and none
is left to start, since nothing in it waits for the Operator then. A card that was started
from the Board alone leaves the report where it is, because that says nothing of whether the
Operator has read it.

A report goes when the Operator has seen it and not when the agent has read it. The two
are apart: the next prompt can be about something else, and then the agent knows of the
end while the Operator still does not. "Seen" is no yes to the result. That one is on the
Board, and it takes the report away because it says more. So does each other answer that
ends the matter of the last Task: Change, Answer, Undo the work and Put it back. Who gives one
has read on the card what came of the work, and the report would soon be wrong beside it: it
says "stopped: a payment" while the next Task is done, or calls a work done that was taken
back. Rejected: to keep the report after a Change, since the first work stays merged. That is
true, but the brief of the next Task covers the one before it, and the old session is in Past
for a question. Rejected as well: to keep it until the next Task has its result, since the card
says how far that is, and the old session has no part in it. Rejected too: to bring the report
back when an Accept is undone, since the card is in For you with its result then, and the old
session may have ended. Make it guided answers nothing,
and Send back gives the old session more to do, so both leave the report. The session of the
work lives until the same look and ends with it ([The calm tree](#the-calm-tree)). It has no
row by then, so the report has the one quiet way to it, for a question before "Seen".

**For you** is the one list of what waits, for all Agents and the Desk: questions, stuck Tasks and
reports. Before it the amber bead only counted and led to the next one, the column For you of
the Board has no session without a Task, and a session could wait for days without being seen.
The bead opens the list in the island. It counts the questions and the stuck Tasks and not
the reports, since amber is what asks the Operator to act. Stuck is a Task whose owner
stopped and names nothing that it waits for. Before that a session that was idle looked the
same whether it waited for CI or had given up. On the day it was built two orchestrators had
rested for hours and for two days, each with a last text that wanted something of the
Operator and that no rule over the words had found.

What an owner waits for is read from what is there, and no agent writes it down for this: a
card, a part, a background task, a planned wakeup. So a sentence such as "I go on when the
machine is back" counts as nothing named, which is right, since nothing would wake the agent
then. A part that is stuck goes to its owner first, because an agent can often set it going,
and a row for the part beside one for the whole would show one matter twice. This costs a
turn of the owner for each stop. "Leave it" is there for work that waits for something that
the Operator knows of: amber that stands for days is not seen any more. Rejected: an open
Task with no session as stuck. To close a session is a choice of the Operator's, and old Tasks
would fill the list.

**In the window** the threads are tabs over the terminal. At the right of the terminal a
column shows what runs for this thread and its reports, each with its proof and the button
for its next step. One button folds the column. Folded, a report comes as a plate into the
bar over the terminal, and a click opens it there. The column is open at first, the window
remembers the choice, and it never opens by itself: the terminal would get narrower and its
text wrap anew while the Operator writes. It stands beside a thread, and every other session
has the plate alone, as a worker or a tab of the Desk gives
away little. It needs room: when less than 820 pixels are left for the terminal and the
column, as with a view at each side of a small window, the plate comes in its place, so that
the terminal keeps some 60 letters in a line. That is no choice of the Operator, and the
window does not remember it. The Operator joined two of the forms that were
drawn, the tabs with the plate alone and the tabs with a column that always stands there.
An Agent with one thread shows no row of tabs, since one tab says nothing that the island does
not say, and a small button in the bar over the terminal begins the second one. The key of a
new session begins a thread in the room of an Agent, because a subject of its own is what the
Operator opens most there; New session stays behind the + at the top right. The header in the
tree stands for all threads: it names the one that was on the screen last, and is amber when
any of them asks. A report that belongs to no live thread lies beside each of them. Rejected:
to lay it beside the first thread alone, where nobody who talks in another one sees it.
Rejected: threads and reports as rows of the [Agents tree](#the-agents-tree), where one Agent
with four threads takes the height of three, and an open report lies over the line in which
the Operator writes.

**The border with kalfa.** kalfa holds the Tasks, their owners and the reports, and booster
the threads, their sleep and the list. Neither asks more of a harness than to start, to
resume and to take a prompt, so the design holds for Claude Code, for pi and for one that
comes later. A harness with no hook for prompts brings no report with the next prompt; there
the agent reads it through kalfa when the talk turns to it.

**The guard** keeps a thread from work. kalfa refuses there, before it runs, a change of a file
in a checkout, a commit, a merge and a push, and the refusal names the way to a worker. Cards,
Memory, Tasks, requests, plan drafts and all that only reads stay free. It holds for the
subagents of a thread too, which would be the way round it. It holds only where an owner can be
started: with no booster, the session that the Operator opened does the work itself. A session
that they opened with no role is free as well, since they can want to work by hand there. A
shell command that writes a file by itself, such as `sed -i`, gets through, because no reader of
a command line can tell each one for certain, and a guess would refuse a card or a question.
Rejected: the rule as text alone. The main sessions kept to it in the two weeks that were
measured, but the Operator wants to rely on it, and an agent can forget a text.

## A pause of all work

The pause beside Ready holds the starts of cards, and work that runs goes on to its end. With ten
agents at work that is no pause: the laptop stays busy and the limit of the plan goes on falling.
The statements of a pause that stops running work too, and its steps, stand in
[plan.md](plan.md#20-a-pause-of-all-work). The pause of the starts
stays beside it, since it lets running work finish while nothing new begins.

**An agent stops between two steps.** Four ways to stop a turn were tried on 2026-12-31 with
Claude Code 2.1.354. Esc ends the turn within a second and with it the command in the
foreground, and the prompt "Go on" brought the agent back to its work, but it ran the cut command
again from its start. So a command that runs ends first, and the Operator can cut it off. An agent
that thinks or writes loses little and stops at once. Esc goes only into a turn: in a session at
rest it would take back the wakeup that a loop planned for itself, and in a question it would
answer it.

**A stopped agent can wake itself.** Background tasks run on after Esc, and the end of one began a
turn while the session stood still. That turn is stopped like any other. What the task said stands
in the conversation by then, so the agent has it after Go on. Rejected: a hook that refuses the
turn, because what the task said would be lost.

Whose word began a turn decides whether it is stopped. The title of Claude Code says that it works
a moment before its hook says whose prompt it was, so the pause gives a turn of which it has heard
nothing ten seconds. Without them it cut off what the Operator had typed. A wakeup that an agent
planned and the report of a subagent come as plain prompts, which look like typed ones. So the
pause takes nothing from the prompt itself: the Operator's word is an Enter in a terminal of
booster or a send from its window, at most a minute before the turn. A prompt from another way
into Claude Code is not known as theirs, and its turn is stopped.

**A background subagent has no Esc.** Claude Code stops all of a session's subagents with Ctrl+X
Ctrl+K, pressed twice, and cuts their commands. The pause waits for the command that ran when it
began, and a subagent that calls several at once begins the next one in the same moment, so only
those from before the pause may end. The stop wakes the agent. That turn is stopped as well, with
a second between Esc and the next key, since a terminal reads the two together as one. The agent
hears that the user stopped its subagents and does not start them again by itself, so Go on says
that it was the pause. Rejected: to let subagents run to their end, since they use the plan's
limit for as long as an agent does.

`node frontend/scripts/pause-run.mjs <empty folder>`, after `make build`, shows the pause with
four real sessions, on the login of the person who runs it. `pause-starts-run.mjs` beside it shows
what would begin by itself: a subagent, a planned wakeup, a prompt from an agent and a worker that
an agent starts.

**Rejected: to freeze the programs.** Stopping the processes of a session for twenty seconds lost
nothing, not even the command that ran, and it would free the processor at once. But a frozen
agent cannot be asked anything, its terminal looks broken, and a frozen git or kalfa keeps its
lock and blocks the Operator's own work.

**Rejected: a hook that holds each tool call.** An agent stood at its next step for twenty
seconds and went on with nothing lost. It needs a process that every tool call waits for, all day,
for a pause that is rare. It is also bound to Claude Code, and a hook that runs into its time
limit lets the call through.

**In the window** the pause is in the island, since it holds for all work and has to be seen on
every screen. Two bars at the top right open it, and before the yes it says which agents stop at
once and which first end a command. In the pause the island says so, with Go on in it. Rejected:
the head of the Agents tree, which is not seen when the left side is shut or shows another view.
An agent that was cut off in its turn cannot say which background tasks it began there, since Claude
Code names them only at the end of a turn, so the list shows those of the turns before. A command
that is cut off runs again after Go on when its agent finds it unfinished. `pause-list-run.mjs`
shows the list with six sessions of a stand-in agent.

pi takes the same Esc. Its extension names the command that runs, so that the pause waits for it, and no
other tool: a turn that is in one of those stops at once. `pause-pi-run.mjs` shows it with the installed
pi and a scripted model, which costs nothing, and with castro when that is named after the folder.

castro writes a handoff in a turn that looks like one that began by itself, also when the Operator
typed `/handoff`. The extension reports which of the two it is, since the pause stopped both before.
It also reports that a handoff began from rest. The pause stops such a turn, but Go on tells the agent
nothing, since it had no work and a turn on its large context is expensive. A handoff after the limit of an
account is the exception: it comes in the middle of the work, so its agent is told to go on.

The global session gets the same list beside its talk once it is built. A pause that is asked for
in words there needs a click too, since no agent can pause the work.

## The global session

The [threads](#threads-owners-and-reports) made each piece of work ask in the session of its
owner. With several pieces of work at once the Operator then went from one session to the
next to type a yes in each, and main sessions told them to. In practice they had stopped doing
so: they typed into one main session, which passed the words on, also to sessions of other
Projects. The global session, designed on 2026-12-31, makes a place of that habit. Its
statements and steps are in [plan.md](plan.md#21-the-global-session).

**One place** needs a session that belongs to nobody. The main session of one Agent, as the
habit had it, brings the memory and the rules of its own repository into the work of all
others. An Agent of its own for this would need a repository and would own nothing in it. The
base is the talk with the role `conversation`, which has no Agent and already sends requests
and gets their reports. One session for all subjects was rejected twice, for the threads and
for the [Desk](#the-desk), because its context mixes them. Here it holds no subject: it gives
words to owners, and all that lasts is in the records, so it can begin anew at any time. A long
talk about one Project stays in a thread for the same reason.

Rejected: fields for an answer in For you with no global session. They end the walk for a yes,
and are the first step for that reason, but a remark and new work would still need the Operator
to find the right session.

**Who said it** decides what an owner may do. Claude Code's own check in auto mode judges a
step by what the user wrote in that session, by its documents, and wants the step and its target
named. A yes that another agent passed on was refused in three cases of three. So an answer that
allows something goes from the window through the core to the owner, and no agent has a part in
it. The core adds nothing to the words. A frame with the agent's question round them was
rejected: the text of an agent would then stand where the check reads the user.

This was tried on 2026-12-31 with Claude Code 2.1.354 in auto mode, in an instance of its own.
The check refused a force push to `main` of a scratch repository, the agent asked, and the
Operator typed "yes" under the question in the window. The core gave that one word to the
session, and the check let the same command through. It is one case, of one kind of step.

An answer belongs to the words of its question and to the moment it was asked, so the same words
asked again are another question. "Shall I go on?" can mean two things within a minute, and a
refused answer costs a second Enter, where one that goes to the wrong question can allow a step.
For the same reason the keys never go from a question that went away to the next one in the list.

The other half is that a text from an agent [says so](agents.md#prompts-that-wait). Claude Code
(2.1.354) records the prompt of `booster prompt` as typed by a human, just as the Operator's, so
nothing but the words themselves can tell them apart. The way in for agents takes no keys of a terminal either, which no
command of booster uses. So an agent cannot answer the question whether a folder is trusted for a
session that it started. The terminal is no proof of the
Operator's words for one more reason: Claude Code proposes a next prompt there, a yes among
them, that one key accepts. The field under a question proposes nothing.

The first prompt of a session needed more than that line. A worker's comes from kalfa in both
cases: when an agent gives work away, and when the Operator moved a card to Ready. "Not by the
user" would deny the yes of the second. So the line has a third form, for a start that booster makes
itself, and it says what the Operator did: moved a card to Ready, marked one as autonomous, or chose
Continue here. The core has that from its own card or click. What it cannot see is which of the
calls on its socket comes from its own run of kalfa, since each one looks like that of any program.
A key in the environment of that run says it. kalfa hands its environment on to the booster that it
runs, so it needs no part in this, and a session never gets the key, because its environment comes
from the core. A key that fails gives the line of a program, which claims too little and never too
much.

Rejected: no line for these starts, since nothing would then tell them from the Operator's own
words. Rejected too: a card's id that kalfa names in its call, which the core looks up. It needs a
change in kalfa, and any agent could name a card that has a yes. The line names a card by its id
alone and a Task not at all, because the name of a Task comes from a branch, which an agent chooses.

**A payment** has a question of its own because a yes in general is how one slips through. The
question holds the exact step, and the guard lets that step run once. It takes the yes from the
core, which has it from the field, and never from a line of the talk. The guard is a hook of
kalfa before a tool runs, and it asks the core at that moment. With no core to ask, it refuses. It refuses, and does not ask: a dialog in the owner's session can be
closed with one Enter and shows a command, not an amount. It gives no permission either, so
Claude Code's check still judges the step after it. That check has a rule against purchases
too, which a model applies and which the words of the user can lift, so it is a second look and
no guarantee.

What the guard does not catch, in plain words:

- A way to pay that is not on its list: a script, a web request, a new tool, or a click in a
  page of the browser, where the hook sees a click and no price.
- A cost that comes later: a price by use, a size that grows by itself, a merge whose deploy
  buys.
- A program outside an agent's session: CI, a timer, an automation, and a harness with no hook
  before a tool.
- An amount that the agent read wrongly. The guard compares the step and not the bill.
- An agent that means to get round it. It runs as the same user as booster, so it can read the
  key of the window and change the hook. The guard stops a mistake and no attack.

What holds in these cases is outside of both programs: no agent has a key that can buy, and the
Operator unlocks one for each purchase. An agent can then create no server without them, which
is the price that they chose. A price by use needs a limit at the provider beside it.

**What it changes.** Of decision 37 the way in goes from the Agent's main session to the global
one; the tree, the room and the threads stay. Of [part 17](plan.md#17-threads-owners-and-reports)
statement 5 keeps that the owner alone holds the talk of its Task and asks, and loses that the
Operator has to be in its session for it. By statement 6 the answer to a remark came in the
owner's session; it now comes back to where the remark was made, also beside a thread.

## castro and its handoffs

castro is built on pi and moves a session to a new conversation by itself, also while nobody looks.
Until 2026-12-31 booster knew that only as a cleared conversation: the results that waited counted as
given, an open question in the text of the handoff marked the session as waiting for the Operator, and
the transcript began anew. These statements hold since:

A session runs one program, the program keeps a conversation, and castro moves its session to a new
conversation by itself; booster's session follows it.

1. The program of an agent's session is one of [Claude Code, pi, castro]. Each is a kind, and a
   session keeps its kind for life.
2. castro is built on pi, so booster speaks with it as with pi: the same extension, program status, first
   prompt and set-aside key. Its own are the name of the program, the place of its conversations and its
   version.
3. The Operator chooses the kind where a session starts: [New session, the bar of a new tab, the
   setting "New session starts", `booster new -kind castro`]. What starts by itself (a main session, what
   kalfa starts) is Claude Code.
4. A session has one current conversation. The next one comes in one of two ways, [cleared, handed off].
   - cleared: a new talk begins, as after `/clear`.
   - handed off: the first entry of the new conversation names the one that it goes on from, and that is
     the one booster has for the session. Everything else is cleared.
5. After a handoff the session is the same one: its id, place, name, short id, Task, sentences, files,
   waiting prompts and waiting results. Only the conversation is new, and that one comes back after a
   restart.
6. The turn that writes the handoff is castro's own. No prompt began it, so it brings no result to the
   agent, and its text asks the Operator nothing.
7. The transcript of a session is its handed-off conversations one after the other, back to the first
   that was not handed off.
8. Without castro on the machine a start says that it is not installed, and "Set up booster" has a line
   for it, never a needed one. A castro whose handoff has no such entry looks cleared.
9. A first prompt that the system or the program does not take as an argument waits in the session and is
   typed when the agent is ready. That holds for every kind.

The entry `castro-handoff` in the conversation is read, and not castro's record of its open sessions,
since the entry is there in every release and the record names the earlier conversation only from
[a later one](https://github.com/kinesium/castro/pull/147) on. A handoff reaches the core as the
report `renewed` with the new id, which a compaction of Claude Code uses too, so the core has no event for
castro alone. Rejected was castro as pi under another program name: the versions, the transcripts and the
choice would then be those of pi. The harness of the main sessions and of kalfa's workers stays Claude
Code, because kalfa names it when it starts one.

## The Agents tree

A calmer form of the tree has the Operator's yes (2026-12-30) and is built in
steps: [The calm tree](#the-calm-tree). All of them are there: the row of a session goes with
its work, one Agent is open while the others are headers or marks at the foot, the
Agents stand in the Operator's own order, the mark of a row says its type and for whom the
work is, also outside the tree, and a second line says what goes on.

The tree answers two questions: whom to talk to, and who started what. Each
Agent of kalfa's registry is one group, and its header is its main session:
the Agent's name, then under it the name of the main session or, in amber, what that asks. A click on the
header goes to the main session, so an Agent has one entry and no separate row
for it. A shut group ends its header with how many of its rows ask and how many
work; in an open one the rows say it. An inbox mark
stands there while a result waits that the Operator has not seen, with the number
of more than one.

An Agent has a main session from when the Operator opens the Agent until they
close it. Before that the Agent is a mark at the foot, and in the first hour one line, its name in the grey of things that
are off. A click on either starts the session and shows it; so does the mark of its
Project in Switch Project. The card beside that line says what the Agent keeps,
that no main session runs, and what a click does about it.
A word at the line's end names only what is out of the ordinary: that the
session starts now, that the Agent has no store, or that its repository is not
on this machine. In that last case the header leads to [its offer](#the-places),
since no session could start. Where other sessions run and no main one does, the
second line stays and says "no main session runs", and the Agent's mark is paler.
The Projects view, the
Overview and Search Everywhere start none, so a look at a Project's code costs
no agent. What was opened stays: a main session that ends by itself comes
back in its conversation, and a restart of the core brings back the ones that were open, also one
with no turn yet. booster's own saved session list alone says which they are. At
first every Agent with a store had a main session at all times. With an Agent
per repository that is about ten Claude Code processes of 130 to 190 MB each,
most of them where nothing happens, so a quiet Agent now costs a start on its
first click instead. Rejected: names in booster's settings and a mark in kalfa's
registry, each a second list of what the session list already says. A request
waits for none of this, since its thread has sessions of its own.

Under the header come the workers that the main session started, then the
Agent's orchestrators, then each request that the Agent received, over the workers that
its request session started, and last the sessions that the Operator opened. What a row
is and for whom stands in [its mark](#the-calm-tree), so no heading says it. The Agent's
repository, a way into the
code room, is a small button at the header's lower end, which comes with the
pointer and the keys; an Agent with several has their names on one line at the
group's foot instead. A request shows only under
the Agent that received it, and a running subagent has no row.

An **orchestrator** holds one piece of work with several parts together: workers
of its own Agent, and requests to others. Its row stands on the Agent's own line,
whoever started it, with the workers it started below it. The requests that it sent
have no line there, since threads under both Agents made the tree too full to read. For
some weeks an orchestrator was the exception and had a line for each of them; with
[one row for each piece of work](#the-calm-tree) its own row says that it waits.

A worker that found a second part and started it [leads its
Task](#threads-owners-and-reports) and has the same row, with its parts below it. The
parts that kalfa lists for its Task say so. The role that booster gave the session at its
start stays `worker`, since the environment of a program that runs cannot change. Its row goes
once from its place among the workers to the orchestrators, at the moment when it starts its
first part. Rejected: a command with which kalfa gives a session another role, which would
tell booster a second time what the Task says already.

A session's Task is the one that names the session in kalfa's answer, else the
one of its checkout's branch. kalfa names the session where the branch says
nothing: for an orchestrator, and for a worker whose work has no file of the
repository as its result, such as a diagnosis or a measurement. Both run in the
main checkout, any number of them beside the main session. A worker with a branch
has a worktree of its own, so one in the main checkout that no Task names shows
without a Task, as an orchestrator does, and never with the Task of the main
branch, which is someone else's. Nothing is guessed from a title or a time.

A row holds a mark, a name and at most one word at its end: that it asks, that a
prompt waits for the Operator, how many tasks it has in the background, or the
repository, when it is not the Agent's store. One whose work is over has no
row ([The calm tree](#the-calm-tree)). The account's limits sit once, as two rings at the foot of the left side.
Claude Code gives them only to its status line command, so booster puts a tap in
front of the Operator's own command, whose line shows as before.

What a row leaves out is on its **card**, on hover and on focus: what the work is
for, in one short sentence, and below it
[where that stands](#what-a-session-is-about) in another, with the mark and in the
colour of the state. It has nothing else. The first card had a row for each fact:
who started the session, the checkout, the Task, the changes, the model, the
context, the subagents. The Operator hardly ever opened it, since it began with the
whole goal of the Task and left it to the reader to find out how the work went. What
is left out has its own place where it is needed: the lines of the tree, the bar
over the session, the changes, the agent's own status line. A past
session, a thread, an Agent with no session and a Project with no Agent have the
same card, so it is read in one way. Two other forms were tried beside it over the
window: where the work stands as the headline, with the task small below it, which
answers before it says what it is about; and the way so far, with what is done,
where it stands and what comes next, which is more than a glance takes.

The card opens over what the Operator reads, so it is small: 236 px wide, with two
to four short lines. It stands beside its row and level with it, and a short line in
the colour of the state goes from the one to the other. So it hides no row, and the
pointer can go down the tree while the card answers for each. On the map it looks
like one more branch, and opens under the box where the sessions that this one
started, or the window's edge, take that side. The Operator chose the place and the
size from pictures over the window, after a first build that was a third wider, with
longer sentences, and too large for them. Under its row, and as wide as it, the card
was nearest to the pointer, but it hid the next three or four rows. In the island's
place it hid nothing, but it was far from the pointer, and the island is in use
while an agent asks something.

The card is a piece of the window's own [glass](#the-glass), a little lighter than
what is round it and in the light of the state, as a box of the map is. So it has
the tone of its place, and still hides the words that it lies on. It was black at
first, as the island is, and did not fit the rest of the window. In the colour of
the state the card was loud, and in the theme's solid colour, as a menu, it was cold
over a warm part of the desktop.

**Lines** hold each group together. They run from the Agent's mark down to each
row, and from the mark of an orchestrator or a request to its workers, so the line
itself shows who started what. A session that starts gets a light along these lines from
the one that started it, and one whose work is over sends a light up as its row goes
([the motion](#the-motion)).

The Agent's [mark](#project-marks) stands over both lines of the header, 26 px
wide, so that its colour is what the eye finds first, with the state of the main
session in its corner. Under the pointer and the keys it is the arrow that folds
the group, where there is something to fold. An Agent whose store is no Project
here has its first letters without a colour. The session on the screen lies on a
**plate**, a piece of the glass that is only a little lighter than the rest, with
no edge and no shadow, and goes to the next one. Names
start at one edge, whatever the size of the mark before them, and a branch moves
both 20 px in: the Agent's name in 13.5 px and bold, a session's in 13 px, and
what stands beside a name in 12 px. The name comes first: what follows it, such
as what came of a past session, shows only where some words of it fit.

A **Project that no Agent owns** has a group of its own, after the
Agents, by its name and mark. It is there from the moment the Project is added,
also with no session, because a person who adds a repository looks for it by its
name; at first its sessions stood with those of no Project, where nobody looked. The page makes
these groups from the feed, so they do not wait for a read of kalfa, and without
kalfa the tree is the list of the Projects. A small heading over them, "Projects
with no Agent", says once what they have in common, and the card on hover says
that its sessions work without one: some have none on purpose, so nothing here
looks like a fault. A click on the name shows the Project, and
opens New session where it has none, as a click on a quiet Agent starts its main
session. The header ends with Make it an Agent, New session and the way into the code
room, and Right goes from one to the next. An action on the Project gets its place there.
The group has no lines, since no main session holds it together.

Many such Projects must not hide the rest. They come after the Agents, and one where
nothing went on for an hour is a mark at the foot, as an Agent is
([The calm tree](#the-calm-tree)). A Project just added stands with its name for its first
hour. With no Agents there is nothing to make room for, and all are listed. Before the
marks, the first five with no session were listed and a line opened the others, which said
the same with more lines. Rejected: one fold over all of them, which hides a session at work.

The tree is dense, so that ten Agents need little scrolling. A header with a
main session is 42 px high, one line for the name and one for what the session
does, and an Agent with no session at all is one line of 27 px. A session's row
has two lines too and 39 px; a past one and a heading are 24 px, and nothing that takes a click is lower than 22 px.
What tells one Agent from the next is its mark, with no rule or box, and 9 px of
space; the Agents of one line read as a list, with none. The heights stand once,
at the top of the tree's styles, because the lines, the mark and the lights are
placed by them.

At first the groups stood 24 px apart, each with a header of 52 px and a line
for its repository, so an Agent where nothing ran took 104 px to say two things,
and a tree of ten Agents, three of them at work, was 1469 px high; half of that
is enough. Rejected on the way: the same parts with less space, where a quiet
Agent still has three lines; the main session beside the Agent's name on one
line, which cuts its title, the one text that says what the Agent does, to two
words; and, for the present look, rows of 28 px as in its mockup, and the first
line kept, which ran through the marks from the main session down like a metro
line, with a ring round the mark of the session on the screen. The way to the
repository stood in sight in every header, where it said nothing that changes. It
has a place of its own under the count, so that no click on the count meets it.

The tree takes the keys as a JetBrains tool window does: Ctrl+Shift+1 opens it
on the row of the session on the screen, and pressed again there it folds and
gives the keys back. On a header Left shuts the group and Right opens it, and
Right once more goes to the mark of the repository, so a quiet Agent is one stop
on the way down. A click does not take the keys, so the Operator types on in the
session a click opened. The Projects view has no key of its own.

A request that waits for the Operator's release has its row in amber, and its card
has the command that releases it. A session that asks the Operator something in
its last text waits as one whose program asks does
([why](#a-question-in-the-last-text)).

A prompt for an agent's next turn never joins text that stands unsent in its
input. It waits, and the window says so in the two places where the Operator
looks: the bar over the session has the count, the reason in a few words and
**Deliver now**, and the row in the tree ends with "prompt waits". Both are in
amber only when the Operator alone can let the prompt go on, by sending or
clearing their text or by closing a menu; a prompt that waits for the end of a
turn is grey in the bar and has no word in the tree, since it needs nobody.
Deliver now keeps the text: the agent sets it aside for the prompt and puts it
back. The tip on the bar has how the first prompt starts, and the card beside the
row says that it waits and why.

The result of a worker starts no turn in a session that the Operator talks to: it
comes with their next prompt there. An orchestrator and a request session go on by
themselves, and a result that waited would stop them, so only they get it typed as a
prompt of its own. Their turn says it, and the bar over the session while the prompt
waits for its turn. In the Operator's session nothing moves, and it must be said
elsewhere. Two things say it, for two moments. The mark in the tree and the
notification are for an Operator who looks somewhere else, and go once they open
the session. The mark is on the Agent's header, which shows also when its group
is shut or no main session runs, and on the session's row when the result is
not for the main one. The [report](#threads-owners-and-reports) beside the
session says "Your next prompt tells the agent of it" until that prompt, also
when the Operator was there when the result came. Neither is amber: the mark has
the green of work that is done and the line is grey, since the result asks for
nothing and comes with whatever the Operator writes next. A session that is closed
leaves its results to the main session, where they are new again.

Rejected: the same amber as a question, which would make each finished worker
look like one that is stuck; one notification per result, since GNOME Shell
keeps only three of an application and several workers would push out the
questions; and a mark that stays until the prompt, which would tell the Operator
again what they have read.

A layout from before the tree names Projects and not Agents. The tree then
takes the place of Projects in its slot, and opens where Projects was open;
the rest of the Operator's layout stays.

Rejected: the first, nested tree (the main session as a row of its own, each
thread under both its Agents, subagents as rows, and bordered pills for roles
and states), which was too cluttered to tell one Agent from the next. To set
the Agents apart: a rule between them, and a panel round each. For the lines:
one at the group's left edge, and a bracket round the group. The
[map](#the-look) shows all Agents and their threads at once.

### The calm tree

With daily use the tree overwhelmed the Operator: old sessions stayed in it, there were
too many to move between, and only a blue dot told of the work. A look at one evening
gave the reasons, and the mockup has that evening with invented names. Of its 34 rows for
24 sessions, six are of sessions at work. Four belonged
to Tasks that were closed hours before: a clause of their Done when was still open, though
the Operator had taken the result, and only a Task whose Done when holds ended its session.
Requests stood under both Agents, six Agents with nothing to do had a line each, and what
an agent was doing stood only on the card, which needs the pointer. The statements and the
steps are in [plan.md](plan.md#18-the-calm-agents-tree), and
[`design/mockup/tree-calm.html`](../design/mockup/tree-calm.html?picked) has the form that
the Operator picked, with `?picked`, beside the ones that were rejected.

The tree shows **work that goes on or needs the Operator**, and no longer each session that
lives. The Agent on the screen is open, and each other one is its header, with the question
of its main session and with how many of its rows ask and work. So the eye has one Agent
to read, as the talk is with one at a time, and the questions of all of them are in
[For you](#threads-owners-and-reports). The open one is the Agent that was on the screen
last, so a look at the Board or the Overview shuts nothing. An arrow opens one more, for a
look at another Agent beside the talk, until the next one comes on the screen. The window
keeps none of this for its next start, since a tree that remembers what was once opened
grows long again by itself. A row counts as asking for whatever it says in amber, also a prompt that waits
and a program that ended, and a row that is idle is in no count. The question takes the place of the session's
name, since the mark and the Agent's name already say whose it is. On that evening 34 rows and 1084 px became 10 rows
and 563 px, which a window of 900 px shows without scrolling. Two other forms were drawn
with the same evening. All Agents open, with only their live work, shows each worker without
a click, but was 893 px high. A list by state, with the work on top, was 676 px high, had
rows that jump at each change of a state, did not say who started what, and repeated For
you.

**A row goes when its Task closes**, whether or not each clause of the Done when holds,
since the Operator reads the difference in the [report](#threads-owners-and-reports). A row
that stayed until the result was seen had been their wish of 2026-12-13, when nothing else
told them that a worker was done. The report does so now, beside the main session and in For
you, and it has the proof and the next step too. The session outlives its row: it can still
be asked about its work until the report is seen, and is then one of the [past
sessions](#the-past-sessions). Rejected: a row with a check until the report is seen, which
makes the tree as long as the reports are unread, and the rule of before, which leaves each
such session to be closed by hand.

The end itself still shows: the word in the island, the light from the row to the session that
started the work, and the line in Activity. The word says how the work ended and no longer that
it is done, since a Task that does not hold takes its row away as well. The row comes back for
what the Operator has to see, an agent that works or asks, and a text of theirs that keeps the
session from its end. A session that waited for them with no row would wait for days.

**A part ends with the whole.** Its result is a prompt in the session of an orchestrator or of
a request, so no report tells of it, and the orchestrator can still ask it. Rejected: an end at
its own close, since the whole often finds a fault in a part, and a report for each part, which
would show the Operator what the orchestrator is there to put together. A session that no
report and no whole would ever end has an hour at rest, and it is in Past then with its
transcript.

booster decides over the end, and kalfa only says that the work is over. kalfa ended the
sessions itself before, but it knows neither what the Operator has seen nor what stands unsent
in a terminal. The word can be missing, as with an older kalfa, so the end follows from kalfa's
records too. A record that was read before the close says that the Task is open; only one that
was read after it opens the work again.

**The second line of a row says what goes on** in at most five words: what the agent does,
what it asks, in amber, or what it waits for. The run that writes [the
brief](#what-a-session-is-about) gives these words as well, since the brief has whole
sentences, of which a row shows half. A turn can last an hour, so the words of a row in
sight are made anew every five minutes while its agent works. With three such rows in sight
for eight hours that is some 290 runs a day, where the briefs take about 116: an estimate,
to be measured in a day of real work. The 116 are old by now: on 2026-12-30, before any row had
such words, the core's log had 948 briefs. With no run, the words are those of the agent's
program, such as the command that it runs.

A question of ten words does not fit in five, and its first five say little ("Do you want a
list…"), so the model says what is asked ("a list of old tours?"). The whole question is in the
card, in Activity and in For you. What a row waits for is taken from what is certain first: the card
that its own card waits for, by the short id of the session that works on it. Then come the
agent's own words, when they name a wait, and then its parts: the one worker, the Agent that has
the request, or how many there are. The words at the end of a row, "asks" and "prompt waits", went,
since the line below says more.

The window says which rows it shows, once a minute and when another Agent opens, and the core
decides which of them get a run. So a window that is hidden, a group that is shut, a tree under
the map and a row below the edge cost nothing. In the first minute of a turn there is no run, so a
short one costs one run, at its end, and not two. The words carry the state that they were
written in, and a new prompt clears them. A comparison of times did not do: of some 50 live
sessions ten had a brief some tenths of a second older than their state, since the report of the end
comes before the state, and a new version of the core sets that moment anew for all.
`node frontend/scripts/second-line-run.mjs <empty folder>` shows the line in headless Chrome after
`make build`, first with no run and then with a stand-in for the model.

**The mark of a row says what type of session it is.** The tree told an orchestrator only by
a bold name and a worker by nothing, and the Operator asked for a difference that the eye
finds. The sign is the type: a hammer for a worker, a plan for an orchestrator, an arrow for
a request, a speech bubble for a session that the Operator opened. The colour is that of the
Agent that the work is for, so a worker for another Agent has the hammer in that Agent's
colour, and the state is the dot in the corner, as on an Agent's own mark. The main session
has no sign, since the header is its row. Three ways were drawn: these marks; a heading for
each type, which adds three lines; and the type as the first word of the second line, which
cuts what goes on. Of six sets of marks the others were the tools in grey, robots, and
letters, which do not show the worker of a request; and signs or plain shapes in the colour
of the state, which do not say which Agent asked. The pills for roles of the first tree
stay rejected.

A heading over the Operator's own sessions said the type a second time, so they stand on the
Agent's line as the other rows do. A worker is a circle, and what can have workers below it has
corners. A row whose Agent booster does not have on this machine has no colour, and the name of
that Agent is in the tip of the mark and for a screen reader, as for every other one.

An orchestrator or a request session whose turn has ended while its workers or its requests go
on is not idle, so its dot is the ring of work in the background. For what it waits comes with
the second line.

A session has **the same mark on the map, in Recent and in For you**, so what the eye learned in
the tree holds there too, and one rule works all of them out. A main session has no sign there either: it
has the mark of its Agent, as its header does. The map shows each request, so one on which nobody
works has its arrow with no dot. The word "yours" is gone from the boxes, since the speech bubble
says it. The chosen row of Recent had a lit dot in the place of its state. That would hide what the
row is, so the mark stays and gets a lit ring. A session that the tree does not have shows its
state alone.

The map has **the same second line** too. It had words of its own, the tool and the file of an agent
at work, so an orchestrator at rest said "idle" beside a mark that says it waits. A request on
which nobody works has no row in the tree, and its box says what happened last and how long ago.

For you had the mark of the Project in that place. The mark of the session says for whom the work
is and not where it is done, so the Project stands beside the name, as it does in Recent. A request
that waits for the release, or on which nobody works, has its arrow. A report has the mark of the
session that did the work, since that one can still be asked, and once it has ended the mark of
the Project.

**A request is one row**, at the Agent that does the work, and the line under the
orchestrator that sent it is gone. The row is that of the request session, with its name, its
state and its workers. That orchestrator says in its own row that it waits. A
request on which no session works has no row, but one that waits for the Operator's release has
one from the start, since only they can let it go on. The map shows each request, and one on
which nobody works stands under Stuck in For you after ten minutes. When the workers of such a request go on, they
stand on the Agent's line. A request that the main session or an orchestrator took itself has
no second row, since a session is in one place only.

`node frontend/scripts/row-marks-run.mjs <empty folder>` shows both in headless Chrome after
`make build`, with each type of session, a request that is released, and its sender.
`same-marks-run.mjs` beside it compares the marks of the same sessions in each place, and their
second lines on the map.

**Agents at rest** are marks on one line at the foot, with the name on hover. A click opens
the Agent as before. An Agent is at rest when it has no row and its main session asks nothing
and has done nothing for an hour, so none jumps to the foot at the end of a turn, and the one on the
screen never does. The Projects that no Agent owns follow the same rule. Rows stand in the
order in which their work began, and Agents in [the Operator's
own](#the-order-of-the-agents-and-the-hidden-ones), so a change of state moves neither. An Agent
moves for two reasons only: an hour with nothing, and the first thing that goes on in it after that.

The hour counts from the last thing known of the Agent: a turn or a start of its main session, the
end of a session's work, and what [Activity](#the-activity-feed) has of it. A session that was
closed by hand leaves no such trace, and neither does a Project that was just added, so the
window also remembers when it last saw a row there. The hidden Agents and
those at rest share the line and the order, and the tip of a mark says which of the two it is. When the hour ends while
the keys are on a header, they go to the mark with it. A result that was not seen keeps no
Agent from its rest, since For you has it.
`node frontend/scripts/one-open-run.mjs <empty folder>` shows this step in headless Chrome after
`make build`, with twelve invented Agents, two Projects and a clock that the run moves.

### The order of the Agents, and the hidden ones

With twelve Agents the Operator wanted those of the day on top and the others out of the
way. The registry's order is that of the days on which the Agents were made, and says nothing
of either.

`the Operator orders the Agents and hides some → the tree shows the others in that order → the foot has the hidden ones as marks → what asks there is seen as before`

**The order changes by the Operator's hand alone**: a drag of a header, or Alt+Shift with Up
and Down, the same two ways as in the rail of the Projects. An order by the last use or by the
state was rejected, since a row that jumps is not found by its place. A new Agent comes after
all others and is shown. It then moves none of them, and it is on the screen at once, since
the window opens what it has just made. The registry's place for it was no better, as after
the first move that order is not the one on the screen.

**A hidden Agent is at the foot**, on the line where the calm tree puts the Agents at rest.
Three forms of the foot were drawn in the tree of that day, and
[`tree-calm.html?foot`](../design/mockup/tree-calm.html?foot) has them. One line with the
number alone is the shortest, but does not say which Agent asks. A list of names takes a line
for each, so the tree is hardly shorter than before. The marks with their states were taken:
they say who asks, one click opens an Agent, and those at rest can join the line. The
line over them opens the hidden Agents as headers, since a mark has no place for the way
back, and a name is read faster than two letters.

**Hiding is about the place and not about the work.** The sessions go on, and a question is as
loud as before in the bead, in For you and in the island. An Agent that comes back by itself
when it asks was rejected: it would be the change of state that moves an Agent, and with the
questions of a normal evening most of the hidden ones would be back.

**A hidden Agent on the screen stands in its place**, whichever way led there: For you, Switch
Project, the map or its mark. The tree must show where the Operator is. The choice to hide it
stays, and it goes to the foot when another one comes on the screen, so a look at one question
does not fill the tree again. Rejected: an end of the hiding with the first visit, and a
session on the screen that the tree does not show.

The map keeps all Agents, since it is the place that shows everything at once. Projects with
no Agent have an order of their own and go to the foot once nothing goes on in them, so they
cannot be hidden.

The core keeps both in `agents-tree.json` in its state folder, by the Agents' names, so they
outlive a restart and a new window. They are not in the settings, whose file is for what a
person writes, and not in kalfa's registry, which all machines share, while the Agents of the
day differ from one to the next. Only the window can change them: an agent that hides another
one, or itself, would take away what the Operator looks at. A name has to be one of the
registry's. A name in the file that is no Agent's is left out, and a file that cannot be read
is not replaced: the Agents then stand in the registry's order, none is hidden, and the foot
of the tree says why. An Agent that the registry leaves out for a while keeps its place, and
one that was removed in the window comes again as a new one.

The Agents at rest join the hidden ones on this line
([`?foot=later`](../design/mockup/tree-calm.html?foot=later)). A hidden Agent goes back to the
foot as soon as the Operator leaves it, also for the Board, and one at rest only when another
Agent comes on the screen: the one was sent away, and the other was not.
`node frontend/scripts/arrange-run.mjs <empty folder>` shows all of it in headless Chrome
after `make build`, with twelve invented Agents and a restart of the core.

### The name of a session

A session goes by the work that it does now. Claude Code names a conversation
once, by its first prompt, and never again, so a main session that lives for
days kept the subject of its first hour. The core keeps a name of the work
beside that title, and every place shows the first one that a session has: the
Operator's own name for it, the name of its work, the program's title.

Where kalfa knows the work, its name comes from there and costs nothing: the
title of the card that is tied to the session's Task, else the Task's own name,
and for a request session what its thread asks. The worker below it goes by its
Task's name, which still says something, since the thread asks in a whole sentence
and the Task names the piece of it. A main session, and one that the Operator
opened with no Task, goes by what the Operator asks it. Each of their prompts of
four words or more starts a short run of the smallest model, with no tool. It
gets the last three of these prompts, the end of the agent's last answer and the
present name, and says that the name still fits or gives another one. A prompt
that a program typed starts none, so only the Operator's own words rename a
session; once they talk on about the result of a worker, the name follows.

The run was judged against two ways without one, on 229 prompts of 51 sessions.
Its name fitted the work of the moment 83 times in 100, Claude Code's title 54
times, and a name from the work that the session started last, or else from the
first words of the prompt, 27 times: most prompts approve something or ask on,
and do not say what it is about. A name that changes at each prompt is as hard
to find as an old one, so the run is asked first whether the present name still
fits. It then gives another one for one prompt in eight, where it gave one for
two in five before.

A run takes some 3 seconds and 1,500 tokens of the Operator's plan. One runs at
a time, and none from 95 % of one of the account's limits on: the prompt waits
until there is room again. A run that fails leaves the name as it is and says
nothing, since the next prompt brings the next one. The names are made from the
Operator's prompts, so the core's log has neither.

A name has at most 20 characters, which is what a line of the [Activity
feed](#the-activity-feed) shows whole beside what happened. The titles that kalfa gives are
sentences: of 162 sessions that had ended, 114 had a longer name, and half had 29 characters
or more. So a longer title gets a short form, "Stuck work shows" for "Threads, step (e):
stuck work shows itself", from one more run for each title, and that is the session's name in
every place. The whole title stays beside it: Search Everywhere finds a session by both, and
the card, the report and the Board have it as before. A small model miscounts characters.
Asked for one name of 18, it gave a longer one for 15 titles of 32. Asked for three, each
shorter than the one before, it gave one that fits for all of them, and the core takes the
first that does. Until the run has ended, and while the switch is off or a limit is near, the
session goes by its whole title. A run that gave no name is tried again after ten minutes,
then after twenty, and so on.

Rejected: a short name for Activity alone, since the Operator would have to match two names
of one session; the title cut at a word, which leaves "The calm Agents tree" for each of its
steps; and the short id in the place of the name, which does not say what the work is.

### The short id of a session's work

A name says what a session does, but it is long and it changes, so it is a poor word
for a worker in a talk with an agent. Kalfa gives each piece of work a short id, and the
window shows it after the name in the quiet colour of a second word. Where the row is
narrow the name is cut and the id is not, since a part of an id says nothing. It stands
in the tree, on the map, in the island, in Recent and in Search everywhere. The dialogs
and Activity go by the name alone: they tell of one session at a time, or have no room.
The rows are buttons, in which no text can be selected, so the id is copied with a click
in the island or from the menu of the row.

The core joins the id to the sessions each time it tells of them and writes it nowhere,
because kalfa owns it. Only the three roles that have work of their own get one. A
session of the Operator's on the branch of a Task would else show the id of the worker
beside it.

### What a session is about

The card on a session says in one sentence what its work is for, and in another
where that stands. Nothing that the core holds says it so. The goal of a Task is a
page of rules: 996 characters on average over 193 Tasks, and 5,555 in the longest.
Eight of the Operator's 17 live sessions had nothing at all that named their work,
and what an agent said last tells what it did, not how far the work is. So the
smallest model writes both, in a run with no tool, as it does the name.

The run reads what kalfa says of the work (the goal, what the thread asks, the
closed Sections), the last prompts, the last answers with most of the newest one,
what the agent asks at this moment, and the recap that Claude Code writes of a
conversation that is left alone. It also gets the sentence on the task that the card
has, and gives that back word for word while it fits, since a card that words the
same work in a new way each time is hard to know again. The second sentence begins
with what the Operator has to do, where there is such a thing. The first may have
eight words and the second ten, so that each fits in two lines of the card. With the
same limit in characters the model at times said "the owner" to the Operator.

What is older than the agent's last words misleads the model: it took the Next of a
Task for what was left to do, also after the agent had said that it was done, and a
recap for the state of an hour later. So the Next goes along only while nothing was
said yet, and an older recap only as what the work is for. The run has medium effort
too, since at the low one the model at times did not think at all.

A run starts when a turn ends and when the agent asks something in the middle of
one, and once in the first turn, which is often all that a worker has. That is not
enough: three quarters of the time that the agents work is in turns longer than ten
minutes. So the card asks for new words when it opens on old ones: older than the
state of the agent, or than two minutes while it works. For an agent at rest the time
does not count, since the state comes some tenths of a second after the report that
starts the run, and a new core sets its moment anew. The words of the end of a turn stay
good until a prompt begins the next one, also a prompt that comes while they are
written. A run for the card goes before those that wait. Until its words are there, the
card has the old ones in a weaker light.
Where the state changed since, or ten minutes of work went by, they could be false,
and the card says what the agent does in the words of its program: that it runs a
command, or asks for a yes to one. The same stands there for good while the switch
is off or a limit is near, below the first sentence of the goal or the name of the
session.

The sentences were judged on the 17 live sessions, against the last words of each
agent. Fifteen said where the work stood; one told the Operator to try what a worker
was still building, and one left out a decision that was theirs. In two more runs
the sentence on the task stayed the same 33 times out of 34. A run took 4 seconds
and 3,100 tokens. On a mean day 116 turns end, so the runs take some 0.04 % of what
the sessions use.

Rejected as the only source: Claude Code's recap, which 13 of 19 sessions had and
which comes minutes after a turn and never while an agent works; a field that the
agents write through kalfa, since only a session with a Task has a record; and no
model at all, which leaves the goal's first sentence and the name of a command.

A brief stays with its session over a restart of the core, and with a
past one. A run that began before the session ended still gives it its last words,
which are what the Operator reads on the card of the past session. It is made from what
the Operator and the agents said, so the core's log has none of it.

## The past sessions

A session that ended is kept, so the Operator can see later what a worker did.
Two ways lead to one. A button in the tree's header, or P with the keys in the
tree, shows the **recent** ones where they belong; **All past sessions**, a row
that comes with them under the Overview, opens the list of every one. Both are
also in Search Everywhere. The tree does not show them at first and is then as
high as before. The window remembers the switch itself, and not in the settings
file, which an older booster would refuse for a key that it does not know.

In the tree a past session stands under the orchestrator, the thread or the
session of the Operator's own that started it, while that has a place there.
The others come last in their Agent's group, under a small heading **Past** that
says how many there are in all and leads to them in the list. A row is one line
and quiet: how the Task was closed (a check, or a cross where its
Done when did not hold), the name, one line on what came of it, and the time.

Recent is at most five for each Agent and none older than three days. The number
is for the busy Agent, which can end dozens of workers in a day, and the time
for the one at rest, whose old work would fill its group for weeks. With ten
Agents, six of them with past work, the tree goes from 804 px to 1592 px; seven
days make it 1688 px, and three rows instead of five 1424 px, too few to see one
piece of work with its parts. The tree has workers, orchestrators and request
sessions. A main session and the Operator's own say little in one line of a tree
that is about work given away, so these are only in the list, which the count
beside **Past** includes.

Three forms were drawn in the window with the same tree, five rows and seven
days. Two were lower than the chosen one (1688 px) and rejected all the same:
past rows on the spine itself, right after the live workers (1624 px), where
five old rows stand between the main session and its orchestrators, and the line
that shows who started what runs through sessions whose starter is gone; and one
group for all Agents at the foot of the tree (1536 px), where each row has to
name its Agent, which cuts its own name, and which is below the fold just when
the tree is full.

The list covers the main area, and the views beside it stay. It is no place of
its own that the window could open on or that has a layout: an older booster
would not know it, and the Operator only looks and goes back. Esc leads back one
step, from a session to its row in the list and from the list to what it
covered; any other place takes it away. The list has every session, the last
ended first, under the day it ended. A filter takes words of the name, the Task,
the result, the branch or the folder, and the Agents stand beside it, each with
how many the words find. The core finds and counts, and the window gets a
hundred rows at a time, since there are thousands after a year. A shell is no
agent, so it is in neither.

A past session opens read-only: first the short answer (the result, what was
done, the Task with its Done when, when it ran and for how long, who started it,
and its checkout, also when that is gone), then its
[transcript](#what-the-agents-wrote). Rejected: the transcript alone with the
Task in a card, since the result is what the Operator mostly came for; and its
row in the tree as a tab of the session's room, since nothing runs there.

**Bring it back**, at the top of that page, starts the session again in its
conversation. It is the same session as before: its id, name, Agent, role,
starter and place in the tree, and so its Task and the results that wait for it,
since kalfa knows a session by that id. A Task that was closed stays closed. When
its checkout is gone and the branch is still there, booster makes the checkout
again at the same path, and the page says so before the click. Where no way back
exists the button is not there, and the page says why: the conversation was
deleted or goes on in another session, the branch is gone too, or the Agent has
another main session now. Rejected: a new checkout from the main branch when the
branch is gone, since the conversation would speak of files that are not there.

kalfa names the Task of a session that had no branch, and the branch, after
which kalfa also names the worktree, tells a worker's. What came of it is how
that Task was closed, so it is shown for a worker and an orchestrator only.
Where the transcript is the session's own only by a guess, or Claude Code has
deleted it, the window says so and shows none.

## The Activity feed

The feed is the **Activity** view, at the right by default. It lists what the
selected Agent's sessions did, newest first: a started worker, a closed Section,
a closed Task, a thread's move. The Operator so follows the events and not the
screens while they talk to the main session. A click on a line opens its
session. Merged pull requests come later, since they need a read of GitHub.

What waits for the Operator stands on top until it is answered, each a card in
amber with its question or its command. Every event under them has one
line of 26 px: a sign for its kind, what happened, then who did it, and the time.
What happened comes first and in bold, because it is what the Operator looks for:
the title of the Section or the Task, the name of the new session, or "harbour
asked ledger". Who did it keeps its width, for which the names of the sessions
[are short](#the-name-of-a-session), and a long title gives way. Only a name that
the Operator gave, or a title with no short form yet, can be too long for that. The
whole sentence is in the line's tip. `node frontend/scripts/short-names-run.mjs <empty folder>
<kalfa.mjs>` measures this in headless Chrome after a `make build`, at the 340 px
of the right side and the 276 px of the left one. An event that comes opens its line at the top of
the day, and the card of a question that is answered closes. One button in the
view's head narrows the feed to what waits, Sections, Tasks or threads; it stays
pressed, and the title names the kind.

At first each line was a sentence ("main started a worker in harbour: Reminders")
that ran over two or three lines, so most words on the screen were the same, and
a row of chips stood over them. Rejected: the same events on two lines each, with
what happened over who did it, and those two lines on a line of time like the
tree's. Both say who did it in full, and show about half as many events. Until
2026-12-31 the title had the room first and who did it showed only where some
words of it fitted, so most lines did not say it.

An orchestrator goes by its name, and by its role as well in the tip, since an
Agent may have several. Where kalfa names the session of a Task, an
orchestrator's or that of a worker with no branch, it names only the last one
that had it, so a Section from before that session started, or with no known
time, stands without one.

A thread's move shows under both its Agents, and the feed follows the Agent of
the session on the screen in every place. An event keeps only a time that the
core saw or kalfa wrote down: without one it stands under its day, or under
none. The line of a session that ended stays, dimmed, and opens nothing. The
feed has no read of its own, since each read runs kalfa for every Project: it
comes with the tree, so a closed Section shows at the tree's next read, while a
start and a question show at once.

A closed Task has a green check only where its Done when holds, a cross where it
does not, as its report has, and a dash where booster does not know it or the
close does not say it; the tip says which. kalfa's list of the Tasks has no answer
to that, so the core takes it from the closes that it reads for the cards and the
reports, and reads each other one once, in the background, after a read of the
Tasks. The activity log keeps the answers for as long as the feed goes back. Until
2026-12-31 every closed Task had the check. Rejected: only the closes that booster
reads anyway, with a dash for the others, since those of a worker on a request
thread and of a main session are not among them, and they were about half of those
that did not hold.

A layout from before the feed names Ask about code and not Activity. Activity
then goes first in the right top slot and opens in the agents' room unless
another view is open there; the rest stays.

It was chosen from six ways for the main session and its workers to share the
room. Rejected: tabs with the main session first (the tree and the tabs list
the same sessions, and a look at a worker leaves the main session), a column of
cards, a drawer over the terminal, a split that follows the session that
changed last, and the main session docked at the right.

## The shells

Shells are for the Operator's own commands and not for an Agent's work, so they
are not in the tree. The **Shells** view, in the bottom panel, has one shell per
checkout, made the first time it is used, and one in `~` that is always there,
on the Overview too. The panel follows the session on the screen: it shows the
shell of that session's checkout, or offers to open one. A click on another
shell pins that one, until the panel is set to follow again. Rejected: shells
among the sessions, as the tabs had them, and one shell for everything, which
cannot follow the session on the screen to another checkout.

The panel itself never makes a second shell in a checkout, but `booster new`
can, and so did the builds before it. Each one has a tab of its own, beside the
first and with a number or the Operator's name for it, so no running shell is
out of reach; the panel follows to the one of them that showed last. The shell
in `~` starts when the panel first shows it, and again after it ends. One that
ends within three seconds of its start waits for a click, since a fault in the
shell's own files would start it without end. A shell takes the keys only when
the Operator opens or picks it, and an agent that ends does not take them from
it. A folded panel attaches no shell, and neither does one whose tab was not
opened yet.

One or two commands often want a shell of their own, and such shells pile up,
since nobody goes back to close them. So a shell can be **temporary**: it closes
by itself ten minutes after its last command, or after its first prompt when none
came. The clock at the end of the tabs opens one in the place that the panel
shows, and the tab of a temporary shell has that clock in place of the terminal's
sign. It is always one more tab and never the shell of its checkout, which would
otherwise close under an Operator who meant to keep it: the panel shows it only
while it is the picked one, goes back to the session on the screen when it ends,
and still offers a shell in a checkout that has only temporary ones. A command
keeps it for as long as it runs, also one in the background or a stopped one,
which a server left running would be.

zsh says when a command starts and when it ended, since booster gives it a
startup file that makes it do so before the Operator's own files. Another shell
says nothing, so it cannot be temporary: `booster new -temp` refuses it, and the
panel has no clock there. An agent is refused too, since its session is work that
has an end of its own. The Operator chose these rules, and the clock from three
pictures (2026-12-30). Rejected: a shell that starts all the same and says that it
stays, which would pile up again; a startup file for bash, which is more to keep
right for a shell of version 4.4 or newer only; a button with words, which takes
the width of two tabs; and the time that is left on the tab, which would change
every minute at the edge of the eye.

A shell at its prompt ends at once when the Operator closes it. While a command
runs in it, also one in the background or a stopped one, the window asks first
and names the command; it asks too when the core cannot tell. A loop of only the
shell's own commands has no process that the core could see, so it asks nothing.

A window that closes leaves the shells as they are, and the pin is not kept.
The core's end is theirs too: the next core starts each one new in its folder,
and its screen begins with a line that says so.

A layout from before the panel names Ask about code and not Shells. Shells then
goes first in the bottom panel, and opens in the agents' room unless another
view is open there. `sessions.kind` may still say `shell` from when New session
started one; it means Claude Code now, and the file stays as it is.

## The cards

The Operator's notes are work for agents, and a note that only lies in a list
does not say what became of it. So the core keeps each one as a **card**, the
unit of the [Board](#the-board). A card has
the Operator's own words as a list of notes, each with when it was written and
what the window showed, since several notes may become one card. Around them
stands what an agent adds: a title, a goal, a Done when, a topic, and a mark
when it finds that the card says the same as another one or is built already.
Links tie it to its kalfa Task and its pull request.

Three columns are stored. **Inbox** has what was written down, **Ready** what
the Operator said yes to, in the order in which it is to start, and **Done**
what is closed, with how (sent to a session, done by hand, a confirmed mark, an
accepted result), when, and the result. Two more follow from the work itself
(see [In work and For you](#in-work-and-for-you)).

What is whose is the core's to hold, not the page's or the command's. The
Operator's words are never changed by an agent. A title, a goal, a Done when, a
place in Inbox or a topic's name that the Operator gave is listed with the card
or the topic as theirs, a mark that they refused is too, and an agent's change
of one of them is refused whole. Emptying a title gives it back to the agents.
To add, move, merge, give again, close, put back or delete a card takes the
window, which has the core's token; on the Unix socket, which agents reach, the
core refuses it, so a program that goes past `booster card` gets no further.

A closed card leaves Done after fourteen days for the **archive**, which keeps
it with its words, its result and its links, and from which it can be put back.
One that the Operator confirmed as a duplicate or as built goes there at once,
since it says nothing of what was done lately. A card that is put back stands in
Inbox and needs a new yes; an agent's mark that closed it was wrong then and goes,
but stays where the close was a slip that Undo takes back. Nothing deletes a card
but the Operator's hand.

Ready is the way to a Task. Beside it the Operator can hand a card to an agent
themselves, as a **prompt**: one card or several go to a running session through
the queue, or to a new one as its first prompt. Each card's words stand there in
a frame that says whose they are and what the window showed, with the title, the
goal and the Done when under them where the card has these. Cards of two
Projects may go together, to an agent of any of their Projects or to a new
session in the first one's. All of them are closed as sent or none, and a card
that was closed or whose work began in the meantime stops the whole prompt.

Each card is a file of its own, in the folder that kalfa names for its Project
(see [The cards on more than one machine](#the-cards-on-more-than-one-machine)).

### In work and For you

These columns are no part of a card. They are worked out each time the cards are
read, from the card's kalfa Task and from the session that the Agents tree gives
that Task to (`internal/cardwork`), so they need no upkeep and no request can set
them. An open Task is **In work**. When its session asks the Operator, the card
is **For you** with the question, and goes back with the answer. An open Task
with no session stays In work and says so, with the checkout in which one could
start. A closed Task puts its card in For you with the result: what was done, and
whether its Done when holds, with the proof.

The Operator accepts a result, which closes the card with it, or sends it back.
Their words then go through the queue as the next turn of the session that knows
the work best: the Task's own, else the one that started the Task, else the main
session of the Agent that owns the Project, which starts when none lives. This
holds however long ago the Task was closed: the Overview and the Agents tree drop
a closed Task after 14 days, but its card keeps its result and its session. A
worker whose Task is closed is about to end with its turn, so the words take that
close back. kalfa closes a Task once, so the prompt asks for a new Task and for
the card to be tied to it; the card is In work with the words on it until that
one gives a result.

A card whose work has begun refuses the Operator a move, an edit and done by hand,
and anybody a mark, and says what it waits for: a column set by hand would say
something else than the work does. With the link taken away it stands in its stored column again. A Task
that kalfa does not know holds no card; the card stands in its stored column and
says so. While kalfa fails, a card stays as the last good read had it.

A tie does not always say that the card is the Task's work. A worker writes what else it
finds as a Note, and can name its own Task there as the place of the find; the find then stood
in For you as a second result, and an Accept closed it unread. So a card is taken for a find
when an agent wrote it after its Task had begun, and the Task is autonomous or has a card from
before. An autonomous Task starts from its card, so what is written later is never that card.
What the Operator wrote keeps its tie, and so does the only card of a guided Task, which an
agent may write for work that goes on already. A find shows in Inbox at once, and the machine
that it was written on then takes the tie off its Note, since kalfa starts no Note that has a
Task. Rejected: the first tied card alone as the work, since that one gets a new Task with an
answer, and the find would come back as a result.

kalfa archives the record of a closed Task after a few days in which the
repository was worked on, and names that Task no more, while a result may wait for
weeks. So the core keeps the Task and how it was closed as soon as it has read
them (`internal/closings`, `card-results.json`), and the card stays in For you
with its result, over a restart too, until the Operator accepts it or sends it
back. The results of the last hundred closed cards of a Project stay as well, for
an Undo. A Task that was never there is in no such file, so its card still says
that kalfa does not know it. The file belongs to the machine: in the card's own
file both machines would write the same result, and two that change one card stop
the sync. A machine that did not run between the close and the archive has no
result to show, and says that kalfa does not know the Task; the card starts on no
machine again, since one that is tied to a Task is never given.

An open Task that a session works on and that no open card is tied to shows as a
card too, so that nothing is in work beside the Board. The core makes it for each
answer and keeps it nowhere: it takes no change, and it goes away with the Task
or the session.

A run of kalfa costs about 0.3 s of CPU, so nothing polls it. The core reads the
Tasks of one Project again at a sign that they changed: a session of an agent
there starts, ends or leaves its turn, a command that writes a Task Record ends
in it, kalfa reports a close or a result, or a card gets a link. Signs that come
together make one read, two reads of a Project are at least three seconds apart,
and the Overview and the Agents tree use the same ones. With ten Projects nothing
runs at rest, and ten sessions with turns of 20 seconds make 20 runs a minute,
7 % of one processor core. What changes with no agent, as by a command in a
shell, shows with the next read. Rejected: a watch on the files of the Task
Records, since kalfa's commands are the only way in which booster reads them.

### From Ready to a session

The Operator's move of a card to Ready is their yes to its work, and nobody has
to pass it on: the core starts a new session that owns the work from its first line
to its merge (`internal/cardwork`, the Giver). It does so with kalfa's command,
which makes the Task, ties the Note to it in the same step and starts the session
through booster. The main session has no part in it, so no turn starts there and
none is opened. It had one until 2026-12-30: it read each card and passed it on,
which filled the one talk of the Operator with the starts of other work.

What the main session knew has another place now. Who does the work stands on the
card, `[worker, orchestrator]`: the sort or an agent writes it where the work has
several parts that need each other, a topic as one Plan has an orchestrator, and
any other card a worker. A raw card gets its goal and its Done when from its owner,
before anything else, and also its title, which booster's part of the first prompt asks
for: without one the work has only the id of the card as its name, in the tree, in
Activity and in its report. Which work changes the same files is looked up by the owner
too, since it is the first one that knows which files those are. Rejected: a look by
the core before the start, which could only compare words, and one owner at a time
in a repository, which would hold work that has nothing in common.

The branch has the words of the title where an agent wrote that, and else the id of
the card. A branch is public in a public repository, and the Operator's own words
must not get there.

**An owner that waits.** The first prompt says how: the owner names the other card
and why, leaves its Task open and ends its turn. Its card stays in In work and says
what it waits for. When the other card has its result or is closed, booster wakes
the session with a prompt. A ring is refused, also one over a card that still stands
in Ready, so two owners never wait for each other. This part of the prompt comes
first, because kalfa keeps only the beginning of a long text in the Task, and it has
to last over a compaction of the talk.

The wait belongs to the Task and not to the card, since the owner sleeps until booster
wakes it. When kalfa's own command takes the Task off the card, ties the card to another
one, or closes or removes its Note, the wait goes on under the name of the Task. The card
that booster then shows for that Task says what it waits for, and the card that lost the
Task is free to start again. The wait goes back when the card is tied to the Task again,
and it ends when the Task has a result, or when booster itself takes the Task off the card.

**What comes next.** The first prompt also says that the close names each next step as a
card, since the report has Start only for those. kalfa's skill for a worker says the same,
but Claude Code decides by itself whether it loads a skill: in a trial with real sessions
the owners closed without it, and one told of the next card only in its last words, which
no report shows.

**One card has one owner**, also when a core stops in the middle of a start, or ends
one that took longer than two minutes. The core writes down the role, the name of the
branch and the session that gets the report before the call. The next try is the same
call, and kalfa goes on with the Task of that name, or says that its session lives. One
start runs at a time, answers before marked cards and those before the others, since
kalfa puts the starts in a line in any case.

The Operator can pause every start on the machine. A card that moves to Ready then stands
there and says so, and one whose start was cut off before it had a Task does too; a start
with a Task goes on, since its work has begun
([what else holds an autonomous card](#what-is-there-of-the-autonomous-cards)).

What kalfa refuses stands on the card in kalfa's words. Where the reason can pass,
such as another start that is at work, the core tries again when a session starts or
ends or the card changes, three times at most for one yes. Where it lasts, such as a
Project that booster does not have, the core waits for a change of the registry or
of the card. The Operator can have it tried at once with Give again.

**The way before.** kalfa's list of Agents says whether it can start an owner. With
an older kalfa, and for a card that is no Note, the core gives the card to the main
session of the Agent that owns its Project, which starts when none lives, as a
prompt of its own. The prompt has all that the card says, what the yes is for and
what it is not for (a payment, infrastructure, a secret), and the way from there:
look that the yes still holds, give a raw card a goal and a Done when, start a
worker or an orchestrator, and tie the card to the Task. It goes through the queue,
so it disturbs neither a turn nor a text that the Operator is typing. The rest of
this part up to the machines is about that way.

There is no limit on the guided cards in work and no setting for one. But a session has
one card in its line at a time, and gets the next one when its agent took that.
Ten cards that move together all arrive, one turn after the other, which is how a
queue would hand them over in any case. What the one place gains is that their
order stays the one of Ready until the last moment, that any other prompt
comes between two cards and not behind ten, and that cards never fill the line,
which has room for 32 prompts. Rejected: one prompt with all the cards, since an
agent that reads ten at once starts some and forgets the others, and none of them
could be taken back alone.

While a card stands in Ready it says what became of the yes: given to which
session and when; in that session's line; behind how many other cards; waiting
for which card and why; or not given and why. What could not be given waits for a
sign that it can be, so nothing is tried in a loop: an Agent for the Project in
the registry as booster read it last, a main session of the Agent that lives, or
room in its line. A start of the core tries all of it once more, and so does the
Operator with Give again. A card whose session took it and then ended is not
given again by itself, since its work may have begun without the link; it says
that the session has ended, and the Operator decides.

Where the work needs the result of another card, or changes the same files as
work that runs, an agent says so on the card and forgets it: the core gives the
card again when the other one has its result or is closed. Two cards cannot wait
for each other.

A card that goes back to Inbox leaves the line. Where the agent took it already,
the session is told that the yes is gone, and so it is when the card is closed,
deleted, merged, sent by hand to another session or put into another Project
before a Task is tied to it.

No card is given twice, also not over a stop of the core between two steps. The
core writes down the session and the time before the prompt goes to the line, the
prompt waits there under a key made of both, and the saved line keeps that key.
So the next core sees which of the two has it: a prompt that never reached the
line is given anew, one that waits there stays, and one that left it was taken.
The line types nothing more once the core begins to stop, since a prompt that is
typed after the last save would be typed again by the next core. A card that
stood in Ready before booster did this is given at the first start of the new
version. In both ways no two machines start one card: it names the machine on which the
Operator moved it to Ready, and only the core there gives it. On another one the
card says which machine starts it, and Start it here moves the yes to that one,
for when the first will not come to it.

### Cards that become one

Cards of one Project that are one piece of work can be **merged**: the one card
has every note, the newest first, stands in Inbox with the place and the topic of
the first one, and gets its title from an agent like any other, since the titles
of the parts name only parts. A whole topic can go to Ready as **one Plan**: one
card with the topic's name and its cards as the steps, in the Project that most
of them are of. What stands in the topic deferred or with a mark stays behind.

Both are undone until their work begins, and then each card is as it was, also
with its column. For a topic that needs no control of its own: in Inbox its card
would say the same as the topic, so a move back to Inbox gives the cards back.
Accepted, both go to Done and the archive as one card that keeps every note.

On the Board picked cards are merged from their bar, into one card or into one
whose work is a Plan. Where the core would refuse, the two controls stay and say
why: one card alone, cards of two Projects, a whole topic, a card that is tied to
a Task. The merged card has the edge of a second one behind it and says how many
notes it has; until it gets a title its name is the first words of the newest
one. Open, it shows each part with what that one said, and the way to split it.
A topic goes to Ready from its row, and the line at the foot says how many steps
the Plan has, that an agent starts it now, and what stays behind. In Ready the
card names its first steps, open it shows each step with its Done when and the
words that it came from, and from In work on how many steps are done. While the
Plan page was not read it says nothing of that. Its words are the topic's, so it
is not edited there.

A part has no place of its own on the Board. A search that finds it, or a link to
it from a duplicate or from a card that waits for it, leads to the card that
holds it. A filter by Project finds a Plan by each Project of its steps.

Undo takes back each of these, also after another one: a card that Undo has to
make anew gets another id, and what is older in Undo finds it under that. The
words of an agent come back as an agent's, so that agents may still change them.
To undo can be a yes: where it puts a card in Ready again, an agent gets it at
once, and the line at the foot says so before and after. Rejected: to merge by a
drop of one card on another, since in Ready that is how the order changes, and in
Inbox how a card gets into a group.

The session that gets a Plan card writes the Plan as a part of the repository's
Plan page under the card's title, and starts the work as one piece. The card then
shows how many of its steps are done, which kalfa counts. The page is read in the
checkout of the card's Task, in those of the workers that its orchestrator
started, and in the main one, and the one that is the furthest counts, since a
step is ticked on a branch before the main checkout has it. A page that has no
part with that title yet counts whole, and the card says so. After a restart of
the core a main checkout that is behind can show fewer steps than were done,
until it is pulled.

What the one card was made of stands in its own file, so the parts travel with
it. The new file is written before the parts lose theirs. A stop between the two,
or a sync that brings only half of it, leaves a card both as a file and as a part;
it shows as the part, and nothing is taken away for it.

### The sort

Inbox piles up when nobody tidies it, so the core does: five minutes after the
last new note it has an agent **sort** what came in since the last time. The
sort puts each new card in a topic, the ones that exist first, gives it a title,
a goal and a Done when, and marks it when it repeats another card or is built
already. It starts no work, closes nothing and puts nothing off: a card that its
words or the Project's Plan set to a later time stays in Inbox, since to defer is
the Operator's word. A mark waits for the Operator.

It is one headless run of Claude Code on the Operator's subscription, with what
Ask about code has in common with it in `internal/headless`: read-only tools, no
settings, hooks or MCP servers, and no API key from the environment, which
`claude -p` would take without asking. One run sees the checkouts of several
Projects with a new card, since topics and duplicates cross Projects. But the
cards that go to the Operator's other machines have a run of their own, which
sees no card, topic, checkout or name of a Project that stays, since a title that
it writes is in a file that leaves. A kind with no new card has no run. The cards
go in on its standard input and the answer comes back as JSON, so the run has no
way to write and no word of a card stands in the process list, in the log or in
a transcript.

The core applies the answer by the rules that hold for every agent, and by three
more. A sort fills only what is empty, so it undoes neither the Operator's hand
nor another agent's. It leaves a card whose work has begun as it is. A new topic
needs two cards, else its card stands alone. And for a card that is built
already the run names only a commit: the core looks it up on the Project's main
line and writes the proof itself, as the pull request and its day, so a branch
that is still open or an invented commit proves nothing. What is refused leaves
its card as it was and does not stop the rest.

A card is new until a sort has read it, and each machine keeps which cards its sorts
read, with the newest note that each had then. So a note that was not there when the
run read the cards is new for the next one, also when its own time is before that
moment: kalfa gives a Note its time first, and the core sees it later. The time of the
last sort alone would call such a note read, and no sort would ever get it. A restart
of the core neither forgets a wait nor sorts twice. By itself a core sorts only the
cards that were written on its machine, else two would shape one card at the same
time; Sort now takes the new cards of every machine. A run that fails (no login, the
plan's limit, no answer in ten minutes, an answer in another form) changes no
card and says why in a few fixed words. It is tried again at the next new note,
or after an hour, which doubles with each failure up to a day.

Only the main instance sorts by itself, since a test instance often holds copied
notes and each sort takes some of the Operator's plan. Sonnet at medium effort is
the default: over the same twenty notes it found the groups and the marks that
Opus found for less than half of the cost, in about a minute. Rejected: a run per
Project; and a run that writes with `booster card`, which would need a way out of
its read-only tools.

### Autonomous cards

This is a design with the Operator's yes (2026-12-29), and most of it is built: the switch
in the note box, the fifteen minutes, the start and the brief, the answers to a card that
came back, what holds a card, and the mark on a card that is there already ([what is
there](#what-is-there-of-the-autonomous-cards)). The rest of this section says how it is
to be. Its statements stand on top of [its part of the Plan](plan.md#15-autonomous-cards);
here are the form in the window and the reasons.

Cards pile up in Inbox because each one needs the Operator's hand to start and their
answers on the way. So a card gets a **mode**. A guided card goes the way that this page
tells. An **autonomous** one starts by itself, its agent decides alone, and it comes
back once, with a **brief** of one screen. Four small repairs were worked that way before
the design, with nothing built for it. Each brief fitted one screen, and each agent had
taken three to five decisions that the Operator would else have been asked about.

**The mark is the yes.** It takes the place of the move to Ready, so only the window can
set it, and an agent may take it away but never give it. It can come before the card has
a goal, and then an agent writes the finish line by which the work is judged. That is
what the fifteen minutes before a start are for, and why the brief shows the Operator's
words beside the goal. A mark goes away where the yes would be an old one: when the card
is deferred or moves to another Project. A Project is closed until the Operator opens
it, so that one nobody thought of does not run alone.

**What holds a card back** is always one thing that the card names. Two cards in work
per Project keep the changes of agents that do not know of each other apart. Five ends
that wait, over all Projects, hold new starts, since work that nobody looks at is no
work done; an end of a guided card does not count, unless an agent made it guided. The numbers follow from what the
machine knows, so two machines that did not sync yet can go over them for a while. The
start itself is the one of [Ready](#from-ready-to-a-session), with the machine of the
mark in place of the machine of the move.

**Three ends, and all of them wait.** Done is work with its merge. Screen and structure
work ends at the design first, because what is in doubt there is the form, and that is
the Operator's. A card that cannot go on stops with one reason of a closed list, and what
it did so far stays on its branch. In each of the three the same card goes on after the
Operator's word, before any new autonomous one, so no new work that starts by itself takes
the place of an answer.

**The decisions are a list**, each with its alternative, so that one of them can be
refused alone. A refusal takes nothing back by itself: what is merged stays until the
new brief, and Undo is a word of its own, which an agent carries out by a pull request.
The refusal becomes a record in the Project's memory, else the next agent decides the
same again.

**In the window.** The note box has a switch, Guided or Autonomous, beside the Project,
and each new note begins as Guided. The same switch stands under the name of an open
card of Inbox and Ready. For a closed Project it cannot be chosen, and the line below
says so with the way to open it, which asks once. A small arrow marks an autonomous card
in every column. In Inbox its second line says what it needs from the Operator; in Ready
the foot says when it starts or what holds it, and the open card has Start now. For you
begins each of these cards with its end in a word, and only a stopped one is amber. The
brief opens in the sheet of the card: what changed, the decisions with Change beside
each, how to see it, the proof with what is not proved, how to undo it, and the
Operator's words. Change shows the other way and a field for more, and one Send gives
all of it back. The pause stands beside the name of Ready. It is drawn in
[`design/mockup/autonomous.html`](../design/mockup/autonomous.html), the picked form with
its other states under `?sheet=a`, and what was built of the holds beside it under
`?sheet=holds`.

**Releases.** An update reaches the Operator's running booster by itself, and each is a
risk for the sessions at work. With agents that merge alone a release after each merge
would be many a day. So each release needs the Operator's yes, and a merge of an
autonomous card waits for the next one. A repair of a booster that does not work or that
loses data cannot wait, so a release with it is proposed at once. A machine that [follows
develop](command-line.md#the-builds-of-develop) has no such gate: each merge is built
there, and takes over at a click or in five quiet minutes, with its minute on trial and the
way back. The yes to a release guards every other machine.

**What kalfa holds**, by its answer of the same day: the mode on the Note, with the time
and the machine, set only for the Operator; the mode and the end on the Task; the parts
See and Undo in the close, beside those that it has; and on the Agent whether its
Project is open. A Note with the mark stays in kalfa's inbox until its Task exists,
since no program may write the Operator's yes to Ready, and since a booster without the
mode starts nothing from there. The start names the Note, and kalfa reads the mode from
it and refuses one without the mark, so no agent can give itself the yes. An older kalfa
cannot read these fields, so both machines get the new one before the first mark.

Rejected: a second button to keep a note, with a ring that fills until the start and a
page of its own for the briefs, and a note box with two ways out of it, with groups in
the columns and the briefs in the island (the Operator picked the smallest change); a
branch that collects the repairs of a day, since what goes out would not be what was
tested; and the word supervised for the guided mode, which means that the Operator
[writes the code](supervised.md).

#### What is there of the autonomous cards

booster reads from kalfa's list of Agents which Projects are open. With a kalfa that does
not say it there is no switch, and everything is as it was before. For a closed Project the
switch is there and cannot be chosen, with the way to open it beside it. That opens the
Agent in kalfa, with every Project it owns, so it asks once and names them all. Only the
window can do it, as with the mark; `kalfa agents change <name> --autonomous open` does the
same in a terminal.

A marked card stands in Ready by booster's own reading: it has the mark, a goal, a Done
when and a kind, and no Task. Nothing is written for it, so a booster without the mode
sees a card of Inbox and starts nothing. In Inbox it names what it still needs. The sort
writes the kind for a marked card too; the question it gets for guided cards alone is the
one of before, word for word. The marked cards stand first in Ready, by their time, and
have no turn that a drag could change.

The time counts from the last change of the card's words, which kalfa writes beside the
mark, and not from a clock in the core. So a core that stops within the wait goes on with
the same time, and one that was away longer starts the card at once. The start itself goes
the way of every card of Ready, with the session written down before the prompt leaves:
that is what keeps it from a second start. The prompt names the card alone, and kalfa
takes the goal, the Done when and the kind from it. When kalfa refuses, the session puts
kalfa's words on the card and starts nothing in another way. The card then waits for the
Operator, who can have it given again. A payment that the work needs, or another yes of its
own, is no such refusal. A main session that sees the need in the repository would keep the
question in its own conversation, where the card has no field for the answer, so the prompt
has it start the work all the same. The session of the Task stops there and brings the
question to the card.

A card that is there already gets the mark on the open card. A card of Ready leaves the
Operator's own order and stands there by the mark alone, so a way back to Guided puts it in
Inbox: the earlier yes is not kept beside the mark. The mark makes an old card new for the
sort, which else passes over what it has read, and the sort writes only what is missing.

What the words leave open the sort asks: one question, with the goal and the kind written
already where it could. The question lies in booster's part of the Note, so every machine
shows it, and it goes when nothing is missing any more. The answer is one more note of the
Operator's with the question as its context, and not a field of its own: the next sort and
the agent of the work both find it among the Operator's words. Rejected: a guess of the
sort that the brief then shows as a decision, since the work would be judged by a finish
line that nobody chose.

Only the machine of the mark writes the words of a marked card. kalfa keeps the time of
their last change in the mark, so two machines that change them would both write it, and
the sync stops until a person has repaired the card. So a sort leaves a card alone whose
mark is of another machine, also one that gets the mark while the sort runs, and an agent
there is refused its title, goal, Done when and kind. An edit by the Operator's own hand
on the other machine stays allowed, and is the one way left into that stop.

Back to Inbox takes the mark away as well as the card. An Undo of that move brings neither
back, since a mark is a yes and only the Operator's own click gives one.

The end and the brief come from the Task's close and are kept with the other results,
since kalfa does not name a Task once it is archived. The brief takes the place of the goal
and the Done when in the open card.

The Operator answers in the card. Change beside a decision shows the other way as what
they want, with a field for more, and one Send gives all of it. Undo the work asks why,
and the reason may stay empty. A stopped card shows its reason and its question first, and
Answer, Make it guided and Put it back stand under them. Only the window can answer, as
with the mark. An older kalfa does not take these answers, and neither does a Project that
was closed since. There the card has Accept and Send back, as every result does, and so
has a card that ended at a design, until the step of the Plan that builds after one.

An answer is kept in the card's own Note. kalfa writes it as the newest of the Operator's
words, under a first line that says what it is and to which Task, and renews the mark with
it. So a waiting answer needs no store of its own, and a core that stops before the start
finds it again. That first line is for the programs: booster shows it nowhere, not in a
name, a sort or a prompt, and gives it back whole when it writes the words.

An answered card stands in In work, since its work has begun, and its next owner starts at
once: before every new autonomous card always, and before a guided one as long as nothing
holds the answer. With a kalfa that cannot start one, the card goes to the
main session instead: a new card that waits in the line there steps back behind it, and one
whose prompt was typed already does not. Until the next Task has
started an agent is refused the card's title, goal, Done when and kind, so that the Task
gets the goal that the Operator answered. An answer is the yes to what its words say, also
to a payment that was the question, and to nothing else. The start is the same
command as the first one, with a new branch: kalfa reads from the Note whether it is a
change, an answer or an undo, and from where the branch starts. The next Task has the
Operator's words, and its brief also shows what the Tasks before it did. A card whose work
was undone is in Inbox again, guided and with no Task.

A card that is made guided while an agent works on it keeps its Task. kalfa says what
changes for that agent, and booster types it into the session of the Task. Where it was not
done in booster's window, the card also keeps its place among the two in work until its Task
has a result, since its owner still changes the repository. That result then counts among the
five ends, and the card keeps its Task, until the Operator answers it: the count is there for
the one person who reads the results, so no agent lowers it. The same holds for a result that is
there already, and for one whose answer goes away with the mark. Each machine writes down the
cards that have a mark and a Task while it sees the mark. So it does not matter whether `booster
card shape`, kalfa's own command or another machine takes the mark away, and a find or a wrong
link of a guided card never counts. A card that the Operator makes guided in the window or sends
back as a guided one is out of both counts, and its Note says so to the other machines. kalfa
does not keep who took a mark away, so its command frees no place for the Operator either. The
window is the way for that: the core says of each card in work whether it counts, and one that
does has the button, as Make it guided while it has the mark and as Free its place after that.
The click asks nothing first, since no work is lost by it.

kalfa's own command can also take the Task off such a card, tie the card to another Task, or
close or remove its Note, and booster cannot refuse that. So each machine writes down the Task
beside the card (`ties` in the file of the starts), and the place belongs to that Task until it
has a result. A Task that booster itself takes off a card, on the Operator's word, keeps none.
Nothing is left for the five ends, since a result with no card has nobody who answers it. A
Task that the kalfa of this machine does not know, such as one of another machine, keeps no
place either: nothing here would say when it ends. The way out is the close of the Task, or
Start now on the card that is held.
Rejected: to refuse the command on a card in work or with a result, since that takes away a way
that works today; and to read the mode of the open Task from kalfa, which cannot tell a wrong
link from the card itself.

**One thing holds a card**, and the card names it. Several can hold it at once, so they have
an order: the pause, the other card, the limit of the plan, five ends, the fifteen minutes,
two in work. It begins with what the Operator can change or has to know, and ends with what
passes by itself. A guided card is held by the pause alone, since the move to Ready is a yes
to that work now.

- *Two in work* counts the autonomous cards of the Project with an open Task or a start under
  way, also one that asks something and one that a main session got and has not begun. It
  counts what could change the same repository, not what is busy at the moment. Two cards
  with one Task count once.
- *Five ends* counts the results in For you of all Projects, since one person reads them.
- *Another card* holds until that one is done or closed. A stopped card and a design have
  nothing yet that the next one could build on.
- *The limit of the plan* holds from 95 % on, as for every run that booster starts by itself,
  until the limit begins anew. It is the limit of Claude Code, which the owners run in. A
  harness that reports no limit is held by none.
- *The pause* is kept with the starts of the machine, so it lasts over a restart of the core.
  It holds each start and nothing else: an owner that waits is still woken, and an answer or
  words that go back to a session still arrive.

What holds a card on the machine lies in `cards-holds.json`, apart from what became of the
starts in `cards-starts.json`. An older booster writes a file that it knows again whole, with
its own fields alone, so a pause beside the starts was gone after a way back to 0.5.0 and
forward again, and cards started with no word of it. A file that the older one does not know
stays as it is. The same goes for each later field that has to outlive the way back.

An answer is no new work, so an answered card waits neither for the five ends nor for the
fifteen minutes. It takes the next place among the two before any new autonomous card, and a
new card that waits in the line of a main session gives its place up for it. While the two
places are taken a guided card can still start before it, since it takes none of them.

Two owners could wait for two cards that are held because these two are in work, and all four
would stand for ever. So a new card that one in work waits for, directly or over another one,
starts in the place of the one that waits, while fewer than two others work. Never more than
two work at once, but In work can then show a third and a fourth card, which say what they
wait for. So an autonomous card whose place is taken cannot take its wait back or aim it at
another card where three could then work: booster names the cards that have the places, and
the owner leaves its Task open until it is woken. For the same reason no agent unties an
autonomous card from its Task, or ties it to another one, before that Task has a result: the
place would be free while the owner still works. A Task that kalfa does not know is a wrong
link and can be taken back, and so can any link of a guided card. The rule of the wait looks
at one Project. Owners of two Projects that wait for held cards of each other still stand, and Start
now is the way out.

Who writes down that a card depends on another one is the sort, for a marked card alone and
only where the note says so or the work needs what the other one makes, and any agent with
`booster card wait`. Two cards about one subject do not wait for each other by that alone. The
wait is kept from the moment the sort names it, also while the card still needs a goal.
Rejected: a field in kalfa's Note, since the wait of today is kept beside the starts already
and both would have to agree.

Start now is a yes to one card as it stands. It passes every hold and lasts over a restart,
and it ends when the words of the card change, as the mark's own time does. The window alone
gives it, and the pause too: the socket refuses both, so no agent gets its work before its
turn. On a guided card that waits for another one Give again does the same, as before.

The mark can be given with kalfa too, in a terminal that is no agent's: `kalfa planner note
change <card> --mode autonomous --operator`. booster takes it as one of the window, and the
order of the marks is the order of the starts. Not there yet are the pictures in the brief of
a design, the card that goes on after the yes to one, and what a release says of the cards.

### The cards on more than one machine

kalfa carries its memory to the Operator's other machines: a repository is a
**Shared** Project, whose memory goes there, or a **Local** one, whose memory never
leaves the machine. The cards travel the same way. `kalfa notes` names a folder for
each Project, commits what lies there and never reads it, so the form of the files
is booster's. A card is the file `<id>.json` in the folder of its Project, and a
topic is `topic-<id>.json`. A Project in no repository, one whose folder is gone and
what belongs to no Project have one folder together, which is never shared.

No path is made up. While kalfa is missing, too old or fails, a card lies in a
folder of the same form in booster's state folder (`cards/`), and moves when kalfa
answers. An instance that is not main has its cards there unless it is told otherwise
and has a data folder of its own, so a build that is tried out cannot reach the
Operator's. The core asks at its start, when the Project
list changes and when a folder is gone, and again after a while when kalfa failed or
told of a problem. It also asks when the folder that a Project has left holds other files
than at the last question: kalfa can answer between its copy and its removal, and the core
itself takes the old file of a card away once it sees both, so no later change of kalfa's
would show that the answer is old. It makes a folder only right after an answer: `kalfa sync add` takes a Project's files to the shared folder while booster
runs, and a card that is written to the old one would come to life there.

**What may lie where.** A file in the folder of a Project has no word of another
one, unless both are Shared. This holds also while the Project is Local, since kalfa
moves the files as they are and commits them when the Project becomes Shared, before
booster could clean one. So:

- A card names its topic by the id alone. The topic lies with its Project while all
  its cards are of one, and with what belongs to no Project when they are of several
  Local ones, and so does the Plan card of such a topic, which has its name.
- A topic or a mark joins only cards that all travel or cards that all stay. When a
  Project becomes Shared, a mark that would join both kinds is taken off.
- A topic of several Local Projects follows its cards. kalfa does not take it, since
  it is of no one Project, and takes the Projects one after another, so for a while
  the topic has cards of both kinds. They all keep it: the link is an id and no word
  of the topic. Once every card of it is Shared, also the closed ones, booster moves
  the topic to the folder of one of them, with the same id. It stays when its name or
  what it is about names a Project that is Local, until it is renamed. While the two
  are apart, the window names the topic, the reason and the cards that the other
  machines show without it. Only a change by hand takes a card out. An empty topic
  whose words may go takes cards of either kind again. What the check cannot see is a
  word of a Local Project that is not its name.
- A mark between two Local Projects keeps its kind and the other card's id without
  the reason; the window names the other card from its id.
- What a card has of another Project stays on the machine, in `cards-here.json`: what
  the window showed when the note was written, the title of a session, a link to a
  Task or a pull request, a result. The card shows it here and is without it
  elsewhere, also when that Project becomes Shared later: nobody was asked about it.
- A file names a Project by its kalfa key, since the names are per machine. The name
  stands beside it only where two Projects have one key.

The rules are plain functions (`internal/cards/boundary.go`), and a test that makes
changes in any order looks for foreign words in every file after each one. One rest
stays: the sort reads all the Local Projects in one run, so a title that it wrote can
have a word of another one, and goes along when the Project becomes Shared.

**The Operator's yes.** A card goes from a Local Project to a Shared one only when the
Operator has read what goes. The core refuses the change and answers with the whole
text and with what stays here; the window shows both and asks. The yes is tied to
that text: when a word changed in between, it asks anew. It stands behind every way
that leads there, also behind an edit, a split, a merge, a topic's way to Ready, a
closed Plan that is put back as its cards, and an Undo, and an agent cannot give it.
A card that is made of others is shown whole when one of them had stayed here. What
goes by kalfa's own move of a Project is no matter of the change that comes next. It is given by Ctrl+Enter, since an Enter that was meant for the list before must
not send anything.

**Changes from outside.** A sync brings, changes and removes files while booster
runs. The core watches the folders, and looks at them once a minute for what a watch
can miss. Before it writes a card it looks whether the file is still as it read it;
if not, it reads the file and makes the change anew on that. It writes only the files
that differ, each whole under a hidden name first, and keeps the fields that it does
not know, since the machines may have two versions of booster. A file that it cannot
read stays as it is and is named in the window.

Two machines that change one card between two syncs stop the sync, and the Operator
has to repair it. So nothing is written by the passing of time: the archive follows
from the time of the close, with no write on the day it falls due. The place in Ready
is a number on the card between those of its neighbours, so a move writes one file.
And a card names the machine that it was written on, which alone
[sorts](#the-sort) it by itself, and the one that [starts](#from-ready-to-a-session)
it. That name is the host's as it was at the first start, so a new host name changes
nothing.

**The cards of before.** The first start makes the files from what an older booster
has in the state folder: `notes.json` from before the cards, or the three files that
held the cards together. Those stay as they are, with a copy beside each, and the
core writes down which ids came in, so a start that is stopped in the middle goes on
and makes no card twice. An older booster that runs there again finds its files as it
left them. The next start of the newer one takes from it only what is new: what it
changed on a card that is here already does not come over, since its state can be the
older one. Rejected: to write the old files too, which would have two places with the
last word.

**Cards that kalfa keeps as Notes.** kalfa is the one source of the work data, and
booster a consumer. A home of kalfa whose form is 2 has no card files of booster's: it
has Notes, which the deferred items and the words of other tools are too. `kalfa planner
note list` tells the form of each place, and the form alone decides, per home: with 1 all
of the above holds as it is, and with 2 booster writes only with `kalfa planner note
apply`. The two homes can differ, and one can change while booster runs, by
`kalfa planner note migrate` and its way back.

- A card and its Note are the same thing under one id (`internal/cards/noteform.go`).
  What only the Board knows of it stands in the Note's block `booster`, with a number
  of its own form. The rules on what may lie where hold as before; what they leave out
  and what an agent got stay on the machine under the card's id, so a card that was
  given before the move is not given again after it.
- A change names the version that it was made on and sends only the fields that it
  touches. When somebody was faster, it is made anew on the Note as it is then.
- A change of the Operator shows at once and goes to `cards-waiting.json` before kalfa
  gets it. It stays there until kalfa has answered, over a restart too, so a kalfa that
  fails or hangs costs no word; the window says what waits. A new card has its id from
  the start, so a write that was made and never answered makes no second Note. What
  kalfa refuses goes back to the Operator, and the card is as it was. An agent's change
  does not wait: it fails, and the agent can ask again.
- A home can go back to files while a change waits for it. What waits gets its card file
  then (`internal/cards/waiting.go`), with what the Operator changed put on the file as
  it is now, and is forgotten only once the file is written. It goes on waiting where
  kalfa does not say the places, where the card is a deferred item, which has no card
  file, and where Local words would come to a Project that went to the Shared home.
- A change names a Project by its key, and kalfa puts the Note in the home that the
  Project has in that moment. So words that are there already go to a Local Project, as a Note or a file, only
  on an answer of now to where the Projects lie: after a `kalfa sync add` the Operator
  is asked first, also when booster has not looked since. What waited while the Project
  went stays on the machine until they choose the Project again.
- One question gives the Notes and the places: `kalfa planner note list` takes the folder
  of each registered Project and names the place of each, also of one with no Note, no
  Agent or no repository. So the two cannot be of different moments, and each list is an
  answer of now. `kalfa notes` is asked only of a kalfa that does not know `--folder`;
  there the places are a question of their own, asked anew when the list has a Project
  at another place than the last answer.
- booster says `--operator` only for what the Operator did in the window, never for the
  sort or for an agent that runs `booster card`.
- A change of a file in the folder is only the sign to ask kalfa for the list again, and
  the list costs one run of kalfa, so nothing polls it. After a list that failed kalfa is
  asked again in a second, and each time after twice as long, up to a minute. When a home
  changes its form in that time, it is asked at once, and until it answers the Board
  shows the cards as they were last.
- What only kalfa writes shows too: a Note with no words of the Operator's by its title
  and text, one of no Project, and one that was dropped or done elsewhere in Done.
  **Deferred** is kalfa's state of that name, with the condition that it waits for. A
  time that kalfa knows only by its day shows as the day, and stays so in the Note.
- A topic that would follow its cards to the Shared home waits for a click there, which
  shows its name and what it is about, since the text goes to the other machines.

kalfa has its commands in modules now (`kalfa agents worker`), and an older one knows
only the short names (`kalfa worker`). booster says the new name, takes the old one when
kalfa does not know it, and keeps what it learnt until that program changes. A prompt and
the window name each command as the kalfa here knows it. Rejected: to read or write the
files of the Notes, whose form is kalfa's, and to keep a copy of the cards, which would
be a second place with the last word.

Rejected also: a sync of booster's own (a second remote, key and boundary); the rule
on words for the Shared folders alone, which comes too late when a Project becomes
Shared; and the topic's name in each card, which would carry it from one Project to
the next and have a rename write every card.

## The memory sync

The Operator changes machines at any time and wants the work to be there already,
with no thought of a sync. kalfa has the sync: the homes, the merge, the scan for
secrets. booster's core says when it runs, because the core runs also when no agent's
session starts or ends (`internal/memsync`). There is no second sync engine.

A run comes at the core's start, after a wake from sleep, when the network comes back,
when a window gets the focus, when the Operator opens the sync or the list of the other
machine's work, after a card that booster itself changed, after an update of kalfa, at
the end of a turn of the agent that joins two texts, every two minutes while a window is
open, and before the machine sleeps. The timer is there for a window that stays in the
focus and so raises no event, while the other machine sends something. Each run takes
unfinished code too (`--code`), so that code which the Operator edited with no agent is
sent as well; kalfa looks through 41 checkouts for it in less than a second (2026-12-26).
Events within a second share one run, and there is one run at a time. An event during a
run asks for one more after it, since the run may be past what changed.

**A look** is the focus or the opened sync. The Operator can look many times in a minute,
so a machine that is in step runs for a look twenty seconds after its last run at the
earliest. A look that comes before that, or during a run, waits for this moment and is not
dropped: the other machine may have sent something right after the last run, and only the
timer would bring it. Many looks share the one run, and a run that comes for another
reason meanwhile is for them too. With two real cores the list was wrong for 19.5 s after
such a focus, and for 116.9 s while it was dropped (2026-12-26). A machine that is offline
or blocked runs at once, since the Operator may come from the repair.

**A wake and the network** are found in the same way on Linux and macOS, with nothing of
the system's to listen to. The core looks every five seconds. When a look comes more
than ten seconds late by the time of day, the machine slept. The address with which the
machine would reach the internet is looked up without sending anything; a new one, or
one after none, is the network that came back.

**kalfa comes first** where it follows its own `develop` (`internal/kalfabuilds`). A sync
with an old kalfa can be blocked by what a newer one wrote on the other machine, so the run
for the start, a wake and the network waits until `kalfa setup update` has ended. kalfa
builds, tries and switches itself, and booster reads its document alone. A document whose
`live.program` or `live.since` is another one than before means a switch: booster then reads
again all that it has from kalfa, and only then the sync comes.

- Events that come together share one wait, which ends after five minutes. The run comes then
  with the kalfa that is live, and one more comes when the new kalfa is there.
- A focus and a card meanwhile wait too, and share that run. A machine that wakes has booster's
  window open and in focus, and a window that opens with the core says its focus at once, so
  else the first sync would nearly always run with the old kalfa. A focus can also come before
  the core has seen the wake. The core looks for one before each run, and what is due then
  waits as well. Until the run comes the window shows the memory of before the sleep: about two
  seconds when there is no new kalfa, and the time of a build when there is one.
- The run before a sleep waits for nothing, and neither does a click: the one that opens the
  sync or the list of the other machine's work, and the end of a turn of the agent that joins
  two texts. What waits is not lost by such a run, and has its own after it.
- The two minutes and the wait after a failed run hold back meanwhile, and look for a wake
  first, because they can be over in the seconds before a wake is seen.
- booster's look for its own version waits for the sync, and so for kalfa, on every machine. It
  looks for a wake first too. A click on **Look now** or on the new version ends that wait.

While a window is open kalfa is asked each minute, and every ten minutes with none; no sync
waits for that run. A kalfa that follows its releases, or that has no such command, builds
nothing, so it is asked each ten minutes in both cases.

**The window tells three things of it:** a block, a fall, and what the new kalfa changed in
the settings of the coding agents (`live.installed`), which nobody was asked about. Each has a
key: the kind and `since` of a block, the time of a fall, the time of the switch. The state
folder keeps the key of the last one that was told (`kalfa-builds.json`), so neither the next
look nor a restart of the core tells it again. A block and a fall stay in the island until they
are closed; what was changed passes, once the window has had the focus for long enough. A fall
that is the Operator's own way back is no news. The desktop says nothing of any of them, since
the kalfa of before runs on.

`GET /api/kalfa/builds` and the event `builds` have kalfa's document as `builds`, `runs` while
an update goes on, `fault` when kalfa gave no answer, and `news`, what is still to tell.
`builds` is there only where kalfa follows its `develop`. `POST /api/kalfa/builds/back` brings
the kalfa before: it asks the one that is live, and where that one gives no answer the one
before itself, by its path. `POST /api/kalfa/builds/shown` takes one of the `news`. An agent
gets a 403 from both.

A build of kalfa takes minutes, and booster itself can take over in between. The run is in a
process group of its own with its output in files, so it goes on. The next version sees in
kalfa's document that a run is `busy`, asks `kalfa setup update state` every three seconds
until it is not, and its first sync waits for that. A core that stops for good ends the run:
kalfa switches in one step at the end, so nothing half is live.

**Before a sleep** the machine waits for a run of its own (`internal/sleep`). Every
system tells its programs of a sleep and waits a while for those that asked for it. On
Linux that is logind's delay inhibitor, which is used up by each sleep and is taken anew
after the wake; on macOS the program answers the notice of IOKit, within thirty seconds.
The run gets what the system gives less a second, which is four seconds by logind's
default, and never more than the twenty of any other run. A run that went on already
ends first, inside that time. What hangs is waited for half a second longer and then
left. No sleep waits for a machine that does not sync, for a kalfa that is old or
missing, or where the system refuses, which the log says once. A shutdown and a logout
are not held.

On Linux the lid is held too, because that signal is too late for the network. logind
tells all programs at the same moment, and NetworkManager takes the Wi-Fi down at once
and waits for nobody's inhibitor: on the Operator's laptop it was off 0.15 to 0.19 s
after the signal in nine of ten sleeps, and after 0.53 s in the tenth (journal,
2026-11-24 to 2026-12-23). Only a device with wake-on-LAN stays up. Nine of the ten came
after a closed lid. So the core has logind's inhibitor for the lid, the one that GNOME
takes for an external monitor. logind then leaves a closed lid alone, the core sees it
within a second, the run goes out while the Wi-Fi is up, and the machine sleeps as soon
as the core lets go. logind sets no time for this one, so the run has its twenty seconds
on every machine. The lid is held only while it is known to be open or the run goes on,
and any fault lets it go, since a laptop must not stay awake in a bag.

Three things stay. A core that freezes, and does not end, keeps a laptop with a closed
lid awake. The screen locks when the sleep begins, so a lid that is opened again during
the run finds it unlocked. And a sleep from the menu goes past the lid: its run finds no
network, and what was edited by hand is then as old as the last run, two minutes at the
most while a window is open. The Operator chose this (2026-12-26) over a script of root's
that NetworkManager would wait for, which covers each sleep and needs `sudo` on each
machine, and over the runs in between alone.

**After a run** the state decides. Offline, something that still waits, a sync of
another process or no answer at all repair themselves, so the run comes again after five
seconds, and each time after twice as long, up to thirty seconds while a window is open
and up to five minutes with none. A wake or the network begins that anew. An internet
that comes back behind a Wi-Fi with the same address is no event, so only the next try
finds it: it begins less than a minute later, also when a try that takes its whole limit
had just begun. A shorter wait would only cost more, since each try offline is 26 short
git processes (2026-12-30). A window that opens in a long wait has its run within thirty
seconds too. What blocks a sync needs a person, so only the usual events and the timer
try it again.

Each run has a limit of twenty seconds. kalfa keeps it for the network and not for its
git on this machine, so a run on a busy machine can pass it. booster ends such a run
five seconds later, with SIGTERM to all its programs and after two more seconds with
SIGKILL to what still lives. A git that gets SIGKILL at once leaves its lock file or a
half-made worktree in the Shared home. kalfa removes a lock of the index after a minute,
but one of a branch and such a worktree block each later run until a person removes
them. After SIGTERM git takes them away itself, but for a lock that is not 0.1 ms old:
of twelve runs that were ended while git held one, none left any, and the next run was
in step (2026-12-30).

The limit also keeps the reason of a block near to a wake. With a stand-in for kalfa,
and a core that was stopped for a while in place of a sleep, the reason was there after
1.3 s, after 6.6 s when the first run found no network, and after 26.3 s when a run from
before the sleep had to come to its limit first; with the kalfa of 2026-12-26 and a
remote on the same disk it was 1.5 s, and 1.6 s until the window's island had it on the
screen. A Mac whose lid was closed for 26 minutes said that it was offline 4 s after the wake,
and was in step after 17 s (2026-12-30).

**`core.log` has a line for each run after a wake or the network,** up to the first one
that does not fail: what started it, how long it took, how it ended, and when the next
one comes. A state that stays the same writes no line of its own, so without these
nobody could read later why a machine was offline for minutes after a wake. A block ends
them too, since it is not tried again by itself; the line has its kind and not its
reason, which can name what the Operator wrote. A usual run has no line.

**Only booster's own change of a card starts a run,** never a file that a sync brought,
nor what a look at the folders repairs in it. Else two machines would answer each other
for ever. A change that waits for kalfa counts once kalfa has it.

What a run brought is read again: the cards, the Tasks of the Projects whose files
changed, and the registry of the Agents with its threads. The rest of the Overview is
read when it is next asked for.

No sync holds anything up here. A machine that does not sync shows none and starts
none, and a kalfa from before the commands leaves booster as it was; both are asked
about again when the Operator comes back to the window, once a minute at most.

**An instance that is not main starts no sync**, holds no sleep and brings no kalfa up to
date, because it would send and change the Operator's memory, or change the kalfa of their
sessions. `booster core -syncs` and `-kalfa-first 5m` turn these on for a trial and are
refused without an `XDG_DATA_HOME` beside the Operator's. That is no guard against a
copy: a copied Shared home still has its remote, which has to be taken off it first.
Such a trial holds the sleep only where `DBUS_SYSTEM_BUS_ADDRESS` names a bus, so that
it cannot keep the real laptop awake.

`GET /api/sync` gives how the machine stands, and the window's events have the same as
`sync`, at once and at each change:

- `stand` is `on` where there is a sync to tell of. The others are `asking` (kalfa has
  not answered yet), `off`, `old` (this kalfa has no command for it) and `missing`.
- `sync`, only with `on`, is kalfa's document: `state`, `reason` (why it is offline or
  something waits), `busy` (a run of booster's or of another process goes on), `synced`,
  `tried`, `taken`, `waiting`, `oldKalfaOn` (the other machines whose kalfa is too old)
  and `codeHeld`, the checkouts whose unfinished code stays here, each with its reason.
  Such code changes no state, so a machine can be in step and still keep some of it.
- `block` is what a person has to repair, with its `kind`, `reason`, `wayOut`, `since`,
  `files` and `shown`. A kind that this booster does not know is `other`.
- `machines` are the names of the others, which kalfa is asked for at the first run and
  again when a sync brought something. The state folder keeps them (`sync-machines.json`),
  so a new core has them, and the window its sign, also while the stand is `asking`; each
  answer of kalfa's replaces them, one with none too. That call may take thirty seconds: it
  took up to 24 s on a Mac with a load of 216, and a limit of ten let none through for more
  than half an hour (2026-12-31).
- `fault` is why the last run gave no answer; `sync` is then the one before it.
- `updating` says that kalfa is updated at the Operator's click, up to the end of the first
  run with the new one, since only that shows what the update repaired.

`POST /api/sync/opened` says that the Operator opened the sync. An agent gets a 403.

### What the Operator is told

Only a block needs them; the rest repairs itself, and code that stays here is only shown.
An offline sync says in plain words what is wrong, one of [no way to the internet, no
answer, a connection that broke off], when the machine was in step last, and that booster
tries again. What ssh said is on the pointer. A Note that two machines changed has its
title in place of its file.
**One block is told once**, however many runs it stops. `kind` and `since` name it, and
the state folder keeps what was told (`sync-told.json`), so a restart of the core tells
nothing again. A window with the focus shows a block in its island and says so with
`POST /api/sync/shown`. When none did after three seconds the desktop tells of it, and a
click there opens the window, whose island shows the block by itself. A word that the
desktop did not take comes again after a minute, and each time after twice as long: the
core can be up before the desktop, and macOS takes no notification before the Operator
allows them. The notification goes away once a window showed the block or it is repaired.

A kalfa from before the command that booster starts blocks a machine too, where that one
shares its memory by hand: kalfa says so itself with the names of the other machines. The
block is then booster's own, with no time, until kalfa is updated.

**Update kalfa** (`POST /api/kalfa/update`) does what kalfa's own notes say: `git pull`,
`npm ci` and `npm run build` in the checkout that `kalfa` runs from. What is built there is
the kalfa of every session at once, so it comes only at the Operator's click. Where kalfa
follows its `develop` there is no such checkout, and the click runs `kalfa setup update
--again`, which also tries a commit again that did not build. The other way is refused
with its reason where kalfa runs from no checkout, on another branch than main, with
changes that are not committed, and where main cannot simply go forward. kalfa writes its
build at the end, so a step that fails leaves the kalfa of before, and the same click goes
on. A sync starts at once after it. From a real kalfa of four days before, that was 3.3 s
from the click (2026-12-26). Settings of a harness that wait then are not installed unseen:
the island says that they wait and leads to the setup.

**Join them** (`POST /api/sync/join`) starts an agent in the Project that the text is
about. It shows both texts and asks which words stay; a second click leads to the same
agent while it lives. A sync runs at the end of each of its turns for as long as the texts
block one, or the sign could say for two minutes the opposite of what the agent has just
said. No other kind of block has a click: the window shows kalfa's reason and way out.

### Continue here

The Operator picked the form from three on 2026-12-26 ("A: the line"), for this and for
the state of the sync. It is look A of
[`design/mockup/sync.html`](../design/mockup/sync.html), which has a picture for each
case below. kalfa's part is `kalfa agents continue`: it brings the code, moves the Task and
has a session go on with it, and booster shows what it says and starts it at the click.

Work on the other machine → what the Operator sees of it here → one click → a session here
goes on with it.

1. **Work** is an open Task whose session or code is on another machine. kalfa lists it
   from this machine's own files, so the list is as new as the last sync.
2. **The list** opens from the sign of the two machines, left of the island, while there is
   work; without any the sign opens the state of the sync. One line on the sync is in the
   list, so that no state is hidden by the work: quiet at its foot, such as "In step with
   macbook" or "Code in 2 checkouts stays here", where a click opens the rest, and above the
   list while the sync asks for the Operator, with the way out. The list has the
   form of a new session: the other machine in the place of the Agent, its work below it,
   each with its Project's mark, and a lit line through the chosen one to the dot where it
   goes on here. Work on which a session was busy when the machine was last heard of has
   the mark of work.
3. **Beside the dot** stand the name of the chosen work, its next step, and what the
   Operator has to know before the click:
   - when the machine was last heard of, and whether a session was in work on it then. If
     so, what that one did since does not come along, and the words say it. An idle one did
     nothing since, so it has no such words and no mark of work; a kalfa that does not say
     what the session did counts each open one as in work. Where kalfa does not know,
     nothing is said of a session.
   - the code, one of [comes, none, held, unknown]: how many commits and changed files
     come, or why none do. With none, kalfa can know that the other machine has the same
     code as this one (`same`), and the words say that nothing has to come; an older kalfa
     does not say it, and then no unfinished code is known there.
   - how many files stay there, because git does not track them or kalfa left them out.
4. **The button** is one of [Continue here, Go to it, Show how to join them, off].
   - Go to it, in amber: the session here that had this work before still asks something.
     Only the Operator can answer that, so the click leads there, and after the answer the
     work goes on in that session with the usual click.
   - Off, with kalfa's reason in red: the click would be refused now, as far as this
     machine knows without the remote. While this machine cannot take anything in, every
     Task has the same reason (`sync-blocked`, `old-kalfa`): it stands once, as one line
     above the list with its way out, such as Update kalfa, and at no Task. A sync that is
     blocked for the sending alone refuses nothing.
   - Show how to join them: both machines committed on the branch (`both-went-on`), and
     kalfa joins no code by itself. While its message ends with `kalfa agents continue`,
     the button is that command, which therefore does not stand there. The click is the
     usual one, but nothing goes on by it: it keeps what the other machine has beside the
     branch and is refused with git's command for the two. That is what the Operator asked
     for, so nothing about it is red, and the word after it says that the work can be joined.
   - Off, with a command to copy: the message ends with git's command, and no click can
     help before the Operator ran it. The reason stands with all its lines, and the command
     as it is, with Copy beside it.
5. **An orchestrator** has its parts below it, those whose `partOf` names it. The light goes
   through all of them, each says whether a session was in work on it there, and the button
   says how many go on, since the click is the yes for the parts too. It comes alone at
   first: its agent then brings each part with kalfa's command. The words say so before the
   click, the word after it names the parts that are still to come, and so does each of
   them in the list. A part whose two branches are to be joined first does not count: the
   button says "Continue 2 of 3 here", and the part has its own way in the list.
6. **The click** is the Operator's yes to what is shown. Nothing goes on by itself. It can
   take two minutes; the light runs along the line meanwhile, and closing the island stops
   nothing. The same click twice does nothing more.
7. **A click can be refused too**, since some reasons are known only once kalfa has
   asked the remote or the checkout: the remote does not answer while something is still
   missing here, another run is at work, the branch has changes here, the Task was
   closed meanwhile. The reason stands in red where the facts are, and the work stays
   chosen with its button on, so the same click tries again. Sometimes the code is here
   already by then, as when the session here is at work or did not start. The Task is
   still the other machine's; the line on the code says that it is here, and the same
   click finishes it.
8. **After it** the line is full and green, and a word says what came and what stayed. The
   row of the session comes into the tree as that of a new worker does.
9. **A session whose work went on elsewhere** keeps its row, quiet, with the sign of a
   machine and its name. A strip under its terminal says which machine has the work, since
   when where kalfa knows it, and that what is typed here is no part of it, with Close it
   and Continue here. That button opens the list at this work, so that the facts stand
   before the click here too.

10. **Other code** is unfinished code there that no work in the list shows, such as files
    that were edited by hand with no Task. It stands below the work, with the sign of a
    branch and the branch's name in the place of a title, and alone where there is no work.
    Beside the dot stand its repository, how much of it is there and not here and how old it
    is, what stays there, and the command of kalfa's that brings it. No session goes on
    with it, so nothing says "Continue here": the button copies the command, and once it ran
    the code leaves the list. Where the code did not go out from there, or kalfa would refuse
    the command now, the reason stands in its place. It lights the sign as work does
    while a command can bring it, and a reason that keeps all work away does not keep this
    code away.

The core reads the list after each sync and again when the island opens it, and keeps
what became of the last ten clicks. It runs one click at a time, apart from every window,
which is why closing the island stops nothing. After a click it reads the Tasks and the
cards again, since kalfa's sync in the click may have brought more than this work.

- `GET /api/elsewhere` gives the list and the clicks, and the window's events have the same
  as `elsewhere`. With `?refresh=1` the core reads the list again and does not wait for it.
  `stand` is that of the sync, and `old` for a kalfa without the command; `works` is empty
  then, and nothing in the window is other than before. `code` is the other code, each with
  its `command` as kalfa gives it, which can have more than the branch, such as the project;
  it is empty for a kalfa that does not tell of it.
- `POST /api/elsewhere/continue` with `project` and `task` is the click. It answers at once;
  the events say what became of it. An agent gets a 403, since the click is the Operator's
  yes.

kalfa's reasons grow with it, so booster knows only the few that it treats in a way of
their own (`asks`, `sync-blocked`, `old-kalfa`, `both-went-on`) and shows any other one by
its message. In each message a line that begins with `git` or `kalfa`, after one that ends
with a colon, is a command to copy. A session of this machine stands in a message by its id,
as in `booster session <id>`, which the Operator never sees: the window puts the name and
the short id of the Agents tree in its place, or "a session" where it does not have that one.
The reason of a refused click stands beside the work for ten minutes and leaves the button
on, also where the list has the same reason by then: only the click can say that it is over.
That two branches are to join is the exception, as the list says when it is over: the
reason of the click follows the list then. When the other machine sends more, git's command
is an old one and the list has kalfa's again, so the button is on again; and once the list
has the reason no more, that of the click goes too.

Rejected: a call for each piece of work, in the form of an agent's question, which shows
one at a time; and a button in the tree with the facts in the card on hover, where the
Operator could click before reading them.

## The Board

The Board has the five columns of a card: **Inbox**, **Ready**, **In work**, **For
you** and **Done**. In a narrow window Inbox keeps its side and the others stand
under each other beside it, For you first, since that is what waits for the
Operator.

Only what needs the Operator's hand is a **card**: a note to sort, a card in its
turn, a question, a result. Work that goes on is a line as in the Agents tree, with
its agent's state before the name and below it what the agent does now, and what is
done is a line too. For you has a little more room than the others. A card has three
parts wherever it stands: its name, the words, and a foot with the Project's mark,
the age and what can be done with it. That stands there as words, which get a ground
only under the pointer, and a question's plate is a quiet amber. The first cards of
For you were larger, in a strong amber and with a filled button, and stood out too
much; the same button on a smaller card looked cluttered (2026-12-24).

Inbox does not grow into a list to scroll through, which is how the notes piled
up before. It is in **groups**, each one row that opens in place, one at a time:
**New**, with when the next sort comes, a way to sort now and in quiet words why
one failed; a row per **topic**, with the marks of its Projects, how many cards it
has and what it is about; the cards that belong to none, each by itself; **To
close**, with the duplicates and what is built already, to confirm one by one or
all at once; and **Deferred** at the foot. With about thirty cards the rows fit in a
window of 900 px, also with one group open, and in a wide window the cards of an
open group stand in two columns. The topics and the cards beside them stand by
their newest note. Done has its groups too, **Today**, **This week** (the last seven
days) and **Last week** (the seven before), and the **archive** at its foot with a
shelf per Project and the topics in it.

A field narrows the Board by words and a chip by Project. The groups with a hit
open as long as all of it fits without a scroll; else they stay closed and each
row says how many of its cards are meant, since a filter that answers with a
long list has not narrowed anything.

In Inbox a card is two lines. The pointer shows it whole beside itself, and a
click or Enter keeps it open there until Esc or a click beside it, with the
Operator's words, what an agent added, its links, what its session does now and
the ways out of it. A card that no agent has shaped shows the Operator's own
words behind an outline, a shaped one its title on a ground of its own, so the
two are told apart without a label. A card of Ready has one quiet line on what
became of the yes, and open it says the same in sentences: which session has it,
since when, and what comes next, with the way to that session, to the card that
it waits for, or to give it again. Where no agent has the card, because its
session ended or none could get it, that line is red. Amber means on the Board
what it means everywhere: an agent asks. A result waits with a quiet sign, and
only a Done when that does not hold is said in red. The columns In work and For
you take no card from a hand, and a card that is asked to leave them says what
it waits for.

While there is something to know about where the cards lie, a button at the right end
of the line above the columns says it: what kalfa tells, a file that cannot be read,
or cards that wait for their folder. Where a change would bring the text of a card to
the Operator's other machines, the window shows that text and
[asks first](#the-cards-on-more-than-one-machine), and the list of topics has only
those that the card may join.

Every move goes by drag, by the card's menu and by a key, and a word at the foot
says what it did, with Undo. After a key the next card has the focus, so that
several can be judged in a row. Several cards can be picked, and moved together or
[made one](#cards-that-become-one): what they offer together stands in a small
island at the foot. A card that changes its column by itself glides there, as when
its agent asks: its old place closes and the new one opens.
What the Operator places is theirs: the open card says that agents leave it
there. Deleting for good is only in the menu of a closed card, and asks first.

A **new note** is written in a box over any place, with the words, the Project and
a title that may stay empty. Its draft is kept through a closed box and a closed
window, and it lands in New. The **Cards view** lists the cards of the Project on
the screen beside a room, with the same groups as single lines, For you first, and
marks the card that the session on the screen works on.

The page at rest is drawn again only when an age on it changes, once a minute at
most, and a change of one session draws one card. The marks of the working agents
therefore stand still while the Board shows, also those in the tree: each change of a dot has the whole window drawn, and the Board may
stay open all day. Rejected: in Inbox a group per Project
(most cards can be of one) and one by age (it only hides), lanes per Project
(they hide For you in a narrow window), a card in a popup or in a side panel (both
cover columns), and a list of the closed cards that hides what is older than some
number (the groups say how old they are). Rejected for the look: five columns of the
same cards, in which a question is one among many, and what waits laid out on top
with the way of the rest below it, which moves the whole Board when an agent asks.

### Cards from agents

This is a design of 2026-12-30. Its statements and its steps stand in
[part 19 of the Plan](plan.md#19-agents-go-on-and-inbox-is-the-operators); here are the
reasons and the form in the window. The row From agents is built ([how it
works](board.md#cards-from-agents)); that work goes on by itself, and the short form, are not.

**What was wrong.** Inbox was made for the Operator's notes. In the last days of 2026 the
agents wrote more cards than the Operator, since each next step and each fault that they came
across became one. On 2026-12-30 it held 107 cards, 63 of them by agents, with titles of 15
words in the middle and texts of a hundred. The Operator could not read their own Inbox any
more. And work stood still: a next step lay between the others as a card that the Operator had
not made, often did not know of, and had to drag to Ready.

**The next step is no card.** Of the seven agents' cards that the Operator had moved to Ready
by hand, five were the next step of work that had their yes. So that yes now covers the whole
of the work, and the agents go on until something on the closed list of
[autonomous cards](#autonomous-cards) needs a person. A stop is then a question in For you,
which is where the Operator looks, and the card of the work shows its steps as a Plan's card
does already. Rejected: a question for each next step, which is the same wait in another
place; and a card for each next step with a notice, which the Operator would still have to
drag.

**A find is a card, and waits.** By a reading of the agents' 28 open cards that were not
deferred, 18 were faults outside the work that found them, 7 were continuations and 3 ideas. A
fault is worth keeping, nothing stands still while it waits, and no yes covers it. So it is
the one card that an agent writes by itself. Rejected for now: finds that start by themselves
within the limits of the autonomous cards. It can be added as one statement when a week shows
that they pile up.

**Whose a card is follows from who decided on it**, and not from its size or kind. A split by
size would bring the agents' larger cards back between the Operator's. It needs no new field:
kalfa takes the Operator's words from the Operator alone, and the core already lists a place
that they gave a card as theirs, which is what Take does. A card with neither is an agent's.
How a card says that the Operator asked for it in a talk, or put it off there with Later, is
open: kalfa must hold that answer, since no agent can write the Operator's words.
Rejected: a tag or a filter, with which the cards still stand between each other until one
thinks of it.

**In the window** the agents' cards are one more group of Inbox, From agents, directly under
New. Closed, it is one row with its number and how many are new since it was last open. It
opens in place as the others do: by Project, each card with its name and its one sentence, and
Start, Take and Close under the pointer. What is put off stands at its foot. The search, the
chips and the keys work on it as on each group, and the number beside the name of Inbox counts
the Operator's cards alone. From Ready on nothing tells the two apart. It is drawn in
[`design/mockup/inbox-apart.html`](../design/mockup/inbox-apart.html) beside the two forms that
were not taken. A switch under the name of Inbox, with a side for each, gives the agents' cards
the whole height, but it is a second place to look at, with a state and keys of its own; it was
taken first, against a row at the foot, which lies under the edge of the window when the
Operator's own groups fill it. Directly under New the row is in sight without that. Two halves,
one above the other, show both at all times and give neither enough room.

**The short form** holds for all that an agent writes on a card, also for what the sort adds
to the Operator's. Its limits, 8 and 20 words, are numbers of this design with no proof behind
them. A program has to hold them, since agents write long when only a rule asks them not to, so
kalfa refuses a longer card and says which part is too long.

## Views in slots

Every side panel is a **view** in a **slot**, as in JetBrains. Each side has a
top slot and a bottom slot, and a bottom panel lies under the main area. A slot
shows one view at a time, so a side shows at most two views, split by a line
that drags; a side's inner edge drags to its width. A view is a button on the glass: those of the left side and of the
bottom panel at the foot of the left side, those of the right side at the top
right. When the left side is folded, its buttons stay as a narrow column. A
click opens or folds the view; a drag moves its button to another slot's group,
and its menu (a right click, or the view's own menu) moves it to any of the five
slots. The buttons in the head of a view at a side come with the pointer or the
keys, and leave their room to its title until then; one that is pressed stays,
since it says something. A view keeps its slot in every place, and each place remembers which views are open: the agents' room
opens with Agents, Activity and Shells, the code room with Files, the Board and
the Overview with Agents, Settings with none. A view that serves only a Project
(Files, Changes, Ask about code) has no button on the Board, on the Overview
and in Settings. The layout is the `layout` key of the settings file: the window
writes it when a view moves, a hand edit moves the view, and Reset the layout
brings back the defaults. The file names the Overview `board` and the Board and
its Cards view `notes`, the names that these had before, so a layout from then
keeps its open views, and an older booster reads the file too: its schema
refuses the whole file for a place that it does not know. A new place therefore
takes the name of a place that goes. A faulty hand edit shows its fault in the
window and moves nothing; until the file is fixed, the window saves no change to
it, a move or Reset the layout included.

| Slot | Its views, at the start |
|---|---|
| Left, top | Agents, Projects, Files, Changes |
| Left, bottom | File system |
| Right, top | Activity, Cards, Ask about code |
| Right, bottom | none |
| The bottom panel | Shells |

One view of the mockup is built after Part 5: **File system**, a tree from
`~` (its start folder a setting) for the folders that sessions of no Project work
in. Its Terminal view, a shell in `~`, became part of Shells, and its Sessions
view, every Project's sessions with a card on hover, became the Agents tree.
Rejected: VS Code's containers of stacked
sections that fold, and fixed slots that only the settings file names.

## What the agents wrote

What the agents wrote shows where the files are. In Files and Changes, the
file an agent wrote last carries a small mark in the working colour. Written
order, a switch in the view's header, numbers the files that a session wrote,
1 the first, and dims the rest; a bar over the list names the session and
changes it. The editor never follows an agent: the Operator reads what they
choose.

The switch holds for both views, and a setting turns it on at the start. The
bar begins with the session on the screen when it wrote in the checkout, else
with the one that started last, not with the one that wrote last: with two
agents at work the numbers would jump between them. A folder that holds a
written file is not dimmed, so a folded one still leads to it. The order is
that of each file's first write, and a file that is gone leaves it.

What an agent said is in its transcript, which Search Everywhere's Output finds.
The transcript takes the terminal's place in the session's room, at the hit and
as it was when it opened, until Esc or another session, room or place. That of a
session that ended shows with [its Task](#the-past-sessions). It holds the
Operator's prompts and the agent's texts with the tools it used; its thinking,
the tools' output and the agent program's own messages are left out, since they
are most of the file and nobody said them. Transcripts can hold private text, so
the core reads one only for a session it has, keeps no copy or index, and the
page draws it as text.

Rejected: a view of its own, and Changes sorted by time.

## Attention

An agent's state has one shape and one colour wherever it shows: in the tree,
on the rail, the Overview, Search and the island.

| State | Mark | Colour |
|---|---|---|
| Working | a dot that breathes slowly | sky blue |
| Waiting for the Operator | a dot with a wide halo | amber |
| Works in the background | a ring, still | sky blue |
| Idle | a thin ring | grey |
| Shell | a square ring | grey |

Amber is the one state that asks the Operator to act, so nothing else in the
window is amber. Working has a calm colour of its own because agents work most
of the day: in the accent it would sit on many rows at once and look like the
current place. Only its dot moves for as long as the state lasts
([how](#the-motion)). An idle session is a ring and no dot, so that a full dot
always means that something goes on. The accent marks only where the Operator is
(the pressed room, the selected tab, the focus), the one primary action of a
panel, and for a moment the light to a session that starts. Ctrl+Shift+J
goes to the next waiting agent from anywhere, and the core's notifications cover
the window when it is closed or not in focus. The notification of a result asks
the desktop to keep it (`resident`), since GNOME Shell takes the others away as
soon as any window of booster gets the focus.

### A question in the last text

An agent mostly asks in prose: its turn ends with "Shall I merge it?", and its
program asks nothing. At first booster showed that as idle, because nothing
should guess at a text and an agent has its program's question to ask with. In
use this hid most of the questions. Of 1168 turns in two weeks about 450 ended with
something that the Operator had to answer, and each of them looked like work
that was done. So the last text is read, and a turn that asks makes its session
wait as a permission does: amber, a notification with sound, Ctrl+Shift+J, the
counts, and For you on the Board.

The rule is plain, costs nothing and answers at once (`QuestionIn` in
`internal/agentstate`). It takes the last question in the agent's own prose,
wherever it stands in the last text, else a request in the last three paragraphs
or list items, such as "Tell me when it is installed". Code, quoted words,
headings and tables are not the agent's own prose, and "If it fails, tell me"
asks for nothing now. It was measured on 2812 turns of real use, with samples
judged by hand: all of 120 marked questions were real, 4 of 50 marked requests
were not, and 6 of 120 unmarked turns did want an answer. A question in the last
paragraph alone would miss a quarter of them, since a note or a source often
follows. Rejected: a model that judges each turn, which would take a part of the
Operator's plan at every turn, and come seconds later, for the few that the rule
gets wrong.

The mark goes with the Operator's own next prompt, or with **Needs no answer**
in the bar over the session, where the question stands. A prompt that a program
typed, such as the result of a worker in an orchestrator, is no answer: the
question outlives that turn, unless the turn ends with one of its own. A look is
no answer either. It takes the notification away, as for every other state, and
leaves the mark, since an Operator who reads a question and goes on to the next
session would lose it otherwise. The question also outlives a restart of the core, which does
not notify of it again.

The worker of a stopped card asks twice: on the card, and in its last words. The Operator
answers the card, and a new session goes on with that answer, so the answer settles the old
session too. The agent closes its Task before its turn ends, and the answer can come between
the two. So it also covers the question with which that turn ends, and no later one. Only a
session that was started for the work is settled: a main session that closed a Task itself may
ask about something else.

An answer that was given on another machine settles the old session here too. No click tells this
core of it, but the card does: kalfa keeps each answer in its words, with the Task that it is for
and its time, also once the next Task is tied to the card. So the core compares that time with
the begin of the turn that asked, at each look at the cards. Such a look can come late, after a
restart, or twice, and gives the same. Rejected: to settle once when a new answer shows, which
would miss one that came while no core ran, and would take away a question that is newer than an
answer whose sync was late.

Put it back has no words that kalfa could keep, and it takes the Task off the card, as an agent can
do too. So the card keeps in booster's own block which Task was settled so, and when. A card that was
accepted and then put back from Done keeps the time of its Accept there, since its close is gone. Only
the last such Task is kept: a second one before the next sync is rare, and costs a question that waits
for "Seen". Rejected: a word of kalfa beside those of the answers, since only booster reads this one.

The same look takes the report on that work away for good, by the time at which its result came.
Rejected: to leave the report out for as long as the card says that it was answered, as a closed
card does until the next look, since the report would come back when the card is deleted. An answer
whose card is gone before the sync cannot be known here, and that report waits for "Seen".

A dialog, such as Claude Code's question with its options or a permission, does
not outlive its program: the resumed agent stands at an empty input, in the
middle of a turn that never ended, and asks nothing. Such a session looked idle,
and nobody was told that it waits. So what an open dialog asks is kept from the
moment it opens, and it stands after a restart as a question of the last text
does. The answer is then a prompt, for a permission a plain "yes",
after which the agent asks for it again. Rejected: to find such a session in the
agent's own transcript, which ends there with a use of a tool that has no
result. That form is not documented, and the hooks say the same.

A session that ends itself when its turn is over, as that of a worker whose Task
is done, is not marked: what is left to ask comes from the session that gets its
result.

### Work in the background

A turn can end while a shell, a monitor or a subagent that it started runs on.
That was idle with a count at first, since the agent itself does nothing. But the
Operator looks at the tree to see where something still goes on, so it counts as
work: the colour of work, with a ring in place of the dot and the number of tasks
at the end of the row, which tell it from an agent that works. A question goes
before it, since that one needs the Operator. The ring does not move, because it
can stand for days, beside a server that an agent left running, and each draw of
the window costs. Such a server does show as work for as long as it runs.

Claude Code names its background tasks when a turn ends, and one that ends by
itself or is killed wakes the agent, whose next report is right again. One that
the Operator stops in its `/tasks` panel reports nothing. So the core looks at
the processes of the tasks every two seconds, one system call for each, and
counts those that live; a subagent has no process of its own, and there the
report stands. The tasks end with their agent when the core stops, so none is
left on the list after a restart.

A command in the Operator's own shell has no such mark. zsh does say when one
starts, for the [temporary shells](#the-shells), but other shells report nothing,
so the core would have to search the processes of every shell again and again,
for a command that the Operator started and knows of.

### What is shown, and what the program does

The two cases above change only what the Operator is shown. What booster does
with an agent goes by what its program does: an agent that asks in its text, or
left a shell running, has ended its turn and takes the next prompt at once. With
one state for both, the result of a worker would wait for ever behind a
question of its orchestrator. The core therefore keeps the two apart (`Status`
and `Shown` in `internal/agentstate`): prompts, closes, `booster wait` and the
reads of kalfa go by the first, and all that the Operator sees goes by the second.

### A session that ended

Ctrl+C twice, `/exit` and a crash all end the agent's program and not its work.
At first the session went with its program: the window showed the main session
instead, nothing said why, and nothing led back. Now a session whose program
ended keeps its place. Its last screen stays, dimmed, its row ends with "ended"
in amber, and a strip under the terminal says when it ended and whether its Task
is still open, with **Bring it back** (Enter) and **Close it**. It waits for the
Operator as a question does, with the notification, the counts and Ctrl+Shift+J.
A program that ends again at once leaves the strip with the reason.

One end is meant: `/exit` in a session of the Operator's own, or in one whose
Task is closed, takes it away as before. A worker with an open Task stays also
then, since its starter still waits for a result. A main session comes back by
itself, unless it ran for less than a minute, which would start a program that
fails over and over. `/clear` ends nothing, and `/resume` leads back from it.
kalfa and the starter are not told of the end: the session stays in the list as
one that waits, and it is back with its Task when the Operator, the next core or
a restart of all sessions brings it back.

Three forms were drawn in the window. Rejected: only a word in the tree,
while the window goes on to the main session, where an
Operator who looks at the terminal misses it; and one line with a way back over
the main session, which is gone with the next click.

booster does not hold back the second Ctrl+C. The keys belong to the program in
the terminal. booster would have to guess from the screen when that key means the
end, and a wrong guess, or a new version of the agent, would block the key just
when it has to stop something. With the way back at hand the slip costs one Enter.

## Project marks

A name must be read, a colour is seen, and with more than ten Projects the
lists are long. Each Project therefore has a **mark**: two small letters on a
colour, 20 by 16 px, or [an icon](#an-icon-in-place-of-the-letters) on that colour. The letters are the initials of a name of two words, else
the first two letters, else the next pair that is free, so no two Projects have
the same. The colour is the one that the fewest Projects have; after twelve it
comes again, with other letters. In an Agent's header the mark is 26 px wide, with
a little light from above, as much as leaves its letters at 4.5 to 1.

A mark helps only when it stays, so a Project gets it once. A new Project, a
new order, another name or another folder changes none, and a removed Project's
letters stay reserved for its return. The core keeps the marks in a file beside
the Project list and not in the list itself: an older build writes the whole
list and drops what it does not know, which would deal the marks anew after
each way back.

The mark stands wherever a list names a Project: the Agents tree, the Overview,
Switch Project, the Projects view, the Board and its chips, Search Everywhere,
Recent, the checkout picker and the Project picker of the note box. It tells the
Project's name on hover, and to a screen reader where the name does not stand
beside it. The tree's session rows and the island have none, since one name already
stands over them.

The twelve colours are six hues, each in a middle and a deep tone, kept away
from the hues of working and waiting and darker than both. They are not roles of a theme: a mark brings its own ground and ink, at
least 5.4 to 1 in every theme, so it is the same sign in each and a theme of the
Operator's own needs no word about it. Rejected: the colour alone, which twelve
Projects exhaust and which some eyes do not tell apart.

### An icon in place of the letters

Letters tell Projects apart but do not say what they are. An Agent whose Project is
established therefore has an **icon**, which an agent draws from what the repository says
of itself, and a new Project keeps its letters, since there is nothing yet to depict.

`an established Project → an agent reads what it is → it draws one thing by the recipe → the core checks the drawing → the icon stands where the letters stood → the Operator keeps it, asks for another one, or takes the letters back`

1. The icon takes the place of the two letters and of nothing else. The ground stays the
   Project's colour, and the dot in the corner stays the state.
2. A Project is established with 20 commits on 5 different days, up to the commit of its
   main checkout. Git alone answers that, also for a Project that no Agent owns.
3. The agent is a run of its own in the Project's folder, which reads and changes nothing. It
   starts on the Operator's click, or by itself where the setting says so, and never takes a
   turn in a session.
4. The drawing is one thing in three tones: `[ink, light, deep]`. The page makes them from
   the Project's colour, so a drawing names no colour.
5. booster draws the water in which each thing stands, the same in every icon.
6. The core refuses a drawing with anything in it that is not on a short list, one that
   cannot be read at 16 px, and one with nearly the outline of another Project's icon. The
   agent gets the reasons and tries again, three times at most. When none passes, the
   letters stay.
7. A Project keeps its icon and the one before it. The letters are one click away, and once
   the Operator took them back, only the Operator brings an icon again.

**The style is "in the same water".** Each icon is one solid thing, cut like paper, that
stands or floats in one sea, as the jellyfish of the [logo](#the-logo-and-the-opening) does.
The recipe is in `internal/icon/prompt/style.md`, which the run is given and `booster icon
help` prints, so there is one text of it. Its fixed parts are a grid of 16 by 16, one unit a
pixel in the smallest mark; no line, no gradient and no letter; ink for the thing, light for
a side in the shade, deep for an opening; and the wave at y = 11. Two of these do most of the
work of making a family out of drawings by agents that never see each other's: the water,
which is not theirs to draw, and the tones, which are not theirs to choose. The water also
keeps the lower corner free of what matters, which is where the state stands.

Three styles were drawn with the same six invented Projects, at 46, 26, 18 and 16 px on dark
and on light glass ([`design/mockup/agent-icons.html`](../design/mockup/agent-icons.html)).
Rejected: two halves, one in the light and one in the shade, which reads as well but looks
like many a flat icon; and one line with a dot, which is thin at 16 px and cannot be told
from the window's own signs. The mockup also has what six agents drew by the recipe, each
with no knowledge of the others, in 23 to 38 seconds.

**The run looks at its own drawing.** A model that writes a shape as numbers does not see it.
So the core paints the drawing at the sizes of the window as a picture, which the run reads
and then either improves or calls good.

**No markup of an agent reaches the page.** The SVG is input from outside. The core reads it
into tones and numbers, writes its own paths from these, and keeps nothing else, so a script,
a link, a style or a foreign element has no place to be in. It checks a kept icon again when
it reads the file, and the page draws elements of its own and leaves the letters where a path
has anything but steps and numbers. Rejected: the SVG cleaned and shown as an image, where
one gap in the cleaning is enough.

The icon is kept beside the marks, in a file of its own, on this machine alone, as the
letters and the colour are. Rejected: a file in the repository, since a picture of booster's
is no part of somebody's code; and kalfa's shared folder, which has a place for notes only.
Rejected for the question whether a Project is established: its age, which an old repository
with one commit has; its closed Tasks, which only an Agent has; and a README, which some long
lived Projects lack.

The **Project picker** of the note box is booster's own, since the desktop's
list can show no marks: a button with the Project, and under it a field that
narrows the list. A letter typed on the button starts the search, Enter takes a
row, and Esc closes the list and leaves the box.

## The look

The window is **the island**: one pane of glass, a dark sheet in it for what is
read, and a black pill at the top that says where the window is and becomes
what it has to ask. The Operator chose it from three directions and then saw it
in six colour schemes (2026-12-22). The mockup
[`design/mockup/whole-ui.html`](../design/mockup/whole-ui.html) is the reference
for its measures, its colours and its motion, though not for the well, which is
solid there, nor for the tree and Activity, which are denser in the window, and
[plan.md](plan.md#11-the-island) says how far the build is. The look is
booster's own and takes nothing from the Operator's home page, so the tosak
theme of decision 29, with its magenta and its one dark ground, ends with it.

What leads somewhere lies on the **glass**: the Agents tree and the other views
at the left, Activity and its neighbours at the right, and the buttons of them
all. What is read for long lies in the **well**, the sheet in the middle. It is
smoked glass, darker and calmer than the rest: the first well was solid, and with
so large a part of it closed, the window did not look like glass to the Operator.
What floats over both is a piece of the window's own glass that hides what it lies
on: the card on hover, an open card of the Board, a menu and every other list that
drops from a button. The editor's own boxes (what it finds, offers and says) are solid,
in the theme's colours. There is no title bar, no top bar and no
status bar. What these said went to where it is looked for: the place to the
island, the cursor and the language server to the foot of the code, and the
account's limits to two rings at the foot of the left side, whose tip has the
numbers. A fault that lasts, such as notifications that the system holds back, is a
button beside the rings for as long as it lasts. The version that runs is a small grey line
under booster's name, with its kind in one word. The Operator picked it on 2026-12-31 over
the same line beside the name, which takes more of the island's room, and over a tip alone,
which has to be known to be found.

**The island** at rest names the place and the session on the screen, with its
state, and holds the switch between the agent and the code. An agent's question
opens it, with the answer one click away. What the Operator opens is in it too, from
the search and a new note to the questions whose yes cannot be taken back. A word
that work is done passes through it; then it is the pill again. An amber bead beside
it counts the agents that wait, and a click goes to the next one. Amber means only
that something waits for the Operator.

**The sign of the machines** stands at the other side of the island where this machine
shares kalfa's memory: two lights on one thread, in the manner of the arms of booster's
jellyfish, this machine at the left and the Operator's other one at the right. The thread is
whole while they are in step, and a light goes along it while a sync runs. While something
waits or the remote does not answer it is a line of dots, and the other light is out. An
amber knot cuts it where the sync needs the Operator. An open ring is another machine whose
kalfa is too old, and a number in place of this machine counts the checkouts whose code
stays here. The other light, or its ring, is blue while work of that machine [can go on
here](#continue-here): the blue of an agent's work, as in the list that a click opens. It is
white again when nothing there can go on, such as with a checkout that another session uses.
These parts do not depend on each other, but for the knot, which stands with no blue: it is
the one that needs the Operator. How many pieces of work there are is in the tip. The
Operator picked the blue on 2026-12-28, over the sign without it and over a number at that
light, which would stand near the count of the bead and in the place of the ring. Bead and
sign go along with the ends of the open island. In a window too narrow for that they
would lie over the strip's buttons, so there they are not seen until it is the pill again;
a question says itself how many more ask.

Each action has a form of its own, tied to what it does, and a light of its own,
so that it is known before a word of it is read:

- **The search** is a light that looks. What is typed stands large on a line of
  light in the colour of the theme; the light falls from it on the list, and what
  fits the words is lit.
- **A note** is written on the card that it becomes in Inbox, with its Project at
  the card's foot, in the cream of paper.
- **A new session** is the branch that it becomes: its Agent with the checkouts
  below it, as in the Agents tree, and a lit line through the chosen one to the
  dot where the session begins, in the blue of work.
- **A question** is a call: the mark of the Agent's Project with an amber ring, who
  asks and what, and the way to it at the right.
- **Work that is done** is that mark with a green tick, whose work it was, and what
  came of it.
- **What cannot be taken back** is the same call in red, from the Operator to
  themselves: what ends (a session, a file with edits that cannot be saved, a card
  that goes for good, an Agent's place in the list), and what that costs on a line
  below, such as the command that still runs in a shell.
- **Switch Project** is the Projects' [marks](#project-marks), large, each with the
  state of its agents, in the light of the chosen one's mark. A line at the foot
  says what runs in it.
- **Send** is the card itself with a line to each agent that can take it, the lit one
  to who does, from the cream of the card to the blue of work. Where the text of a
  card would go to the Operator's other machines, the same line leads out to them,
  and all of that text stands on the card.
- **Recent** is one line from now into the past, lit as far as the chosen session or
  file, each with its time. The key that opened it goes further back.
- **Find in files** is the light of the search on lines of code, with the code of the
  chosen one below them. The usages of a symbol have the same form.
- **The restart of the agents** is a ring with one part for each session, lit for
  those that restart at once. What waits, and what for, stands beside them.
- **A new Project and a new Agent** are the mark that a path becomes: it stands beside the
  path, takes the letters of the name as it is typed, and has no colour until the Project
  is there. An Agent's steps hang on a line of light that ends at its session.
- **Import Projects and the missing repositories** are such marks side by side, as in
  Switch Project, with a tick at the corner of the ones that are wanted and one place
  below them for what belongs to the chosen one. What came gets its colour where it
  stands and stays until the island closes, so no mark moves under the hand while
  others still come.
- **The memory sync** is the line between the two machines, lit up to the place where it
  stops, with a knot there that says why: a kalfa that has to go up, two texts, or a fault.
  Below it stand what stops it and the click that repairs it, where there is one. It is
  amber while it asks, blue during an update, green after it, and pale while nothing needs
  the Operator.
- **Another version of booster** is two jellyfish, this version and the other one, with the
  sessions as lights on the threads between them. The lit one has the sessions: the new
  one from the offer on, and this one again when the other did not take over or did not
  hold. It is violet, since it is news and asks for nothing. The word after it is the
  jellyfish with a green tick.

The island stays black and the light is a thin rim, so the colour is a sign and
no ground; blue, amber, green and red are those of the states and the same in every
theme. The first five had one form at first, a heading over a field or a line, and
a note and a new session could not be told apart.

What opens is one of two kinds. What the Operator opens is their own: it has the
keys, the window under it goes dim, and Esc or a click beside it closes it. An
agent's question, what blocks the memory sync and a word come by themselves, so they
take no keys and dim nothing, and what the Operator types goes on where it went.
A new version never opens by itself; one that did not hold does, and stays until it is
closed.
A question or a block stays 8 seconds and a word 3.4, longer while the pointer is on it,
and in a window without the focus their time begins when the focus comes back. What left
still waits: the bead counts a question, and a block keeps its knot on the sign.

A question opens the island once, when it is asked: not when its session is on
the screen, where it can be read, and not for those that stood when the window
opened. It names the session and its Agent and has the question in the agent's
words, or the command that it wants a yes for. **Go to it**, or Ctrl+Shift+J,
shows the session; **Later** closes it. The answer itself is given in the
session, where all that the agent said before stands. One question at a time is
open, and the next one waits behind it, since one that took its place under the
pointer would get a click that was meant for the other. It also waits while the
Operator has something open. A word that work is done, which is the session's name
and what came of it, gives way to all of these, since the row in the tree says the
same for longer.

A new session begins with the question what it should do. The text is its first
prompt, and Enter starts it; with no text it starts and waits. While the text is
empty a digit starts what runs and the arrows choose, up and down the checkout,
left and right what runs, so the usual start is still Ctrl+Shift+T and 1.

The pill grows into what it holds, and the open island lies over the window, so
nothing in the strip moves for it. A box in it stands 14 px from its edge, where
the round corners of both run side by side, and its lines begin at 22 px, so
what takes the place of another stands on the same lines.

The tree unfolds into the **map**: each Agent with its sessions and the threads
between the Agents, all at once on the glass of the whole window. Ctrl+Shift+M
opens it from any place, as does Map beside the title of the tree. Only the strip
and the dock stay. Lines branch off from an Agent to its sessions, and from an
orchestrator on to its workers; a thread hangs in the tree of the Agent that was
asked, and a line of dots comes to it from the one that asks. An Agent with no
session is a name at the foot, and a Project that no Agent owns stands there only
while it has one.

A box is clear glass in the light of its session's state, which falls from the
[mark](#the-calm-tree) that its row in the tree has; the one that waits for the Operator is amber as a whole. Under its name
stands the [second line](#the-calm-tree) of that row. The box under the pointer keeps its light, with
its branch and the other ends of its threads, while the rest steps back; a moment
later its card opens, as in the tree. The glass near the pointer shines.

A click on a box goes where a click on its row goes, and the map folds back into
the tree. So does every other way to a place: a view's key, its button in the dock,
the search. Esc and the key fold it with nothing changed. The arrows go from box
to box, Enter opens one, and the right button has the menu of the row. In a larger
window the boxes get wider before they stand in more columns; in a low one each
has a single line, and then the map scrolls.

### The themes

Six themes ship. **Deep water** is the standard one, blue with a green-blue
light. **Agent light** takes the colour of the Agent on the screen, so the place
is known before a word is read; the Board, the Overview and the map belong to no
Agent, and there it has no hue. **Smoke** has no colour of its own, **Plum** is
violet and **Ember** warm. **Frost** is light glass for a bright room, in which
the pages of the well are light too: the Board, the Overview, Settings, the past
sessions and the setup. Such a page is a light sheet on the glass, and its words are
the glass' own. The terminal, the code and the island, with
what drops from a button in it, stay dark in every theme; the
well of Frost is nearly solid for them, since bright glass under it would make it
grey. The six took the place of tosak Dark, Dusk and
Contrast; a settings file or a theme that names one of those gets Deep water.

A theme is a file with the colours of two grounds, since a word needs another
ink on light glass than in a dark well:

| Part | Meaning |
|---|---|
| `colors` | the well, the popups and the island: `paper-deep` is the ground, `paper` to `paper-4` rise from it over a popup and a hover to the selected row, and in the well they are plates of light on the glass; then `ink` to `faint`, the rules, `edge` as the 3:1 edge of a field, the states, and git's and the review's marks |
| `glass` | what lies on the glass: `tint` is the colour of the glass where nothing behind it has one, as strong as its alpha, `light-a` and `light-b` are the lights in its corners, and `well` is the smoke of the well at the standard transparency, `paper-deep` at 54 % unless named; then its own inks, hover, chosen row, lines, accent and states |
| `agent` | what of `glass` changes while an Agent is on the screen, each colour turned by the Agent's hue; only Agent light has it |
| `ground` | `dark` or `light`: how bright the desktop behind the glass is held |
| `terminal`, `syntax` | the terminal's 16 colours, which follow the roles unless named, and the editor's |

In every theme amber is waiting and the cool blue is working, `accent` is the
current place, the focus and a primary action, and `unsaved` is a violet that no
other mark uses. A theme of the Operator's own is a file in
`~/.config/booster/themes`, which Settings makes from the current theme, and an
edit shows at once. VS Code themes are not read, since their colours have no map
to booster's roles.

The interface is set in Inter on Linux and in the system's face on macOS, code
in JetBrains Mono. The scale is dense and fixed for a desktop tool: rows 28 px,
the head of a view 36 px, the line of open files 44 px, the strip with the
island 54 px, a side 300 px, and Ask about code 280 px. Rows below the 32 px
that touch screens need are waived on purpose: booster runs with keys and a
mouse at JetBrains' density.

### The glass

The glass is what lies behind the window, blurred and in the theme's tone, under
a soft light from two corners and a fine grain. The Operator wants it on every
system, and each has its own way there.

On macOS (from 26 on) the system draws what lies behind the window, so other windows shine
through as well, and it keeps that in step with a move. Apple documents none of the parts:
WebKit's switch for a page that can be seen through, the layer with what lies behind
(`CABackdropLayer`) and its filters (`CAFilter`). That is no loss to an app outside Apple's
store (decision 44). On a macOS without the layer or its filters the window has a plain
ground and the title bar of the system; a macOS that changes what they do is noticed only on
the screen.

Apple's own glass (`NSGlassEffectView`) was built first, and the Operator saw a window that
is "just transparent, not a glass effect". Its blur is weak, and it bends light only at its
edge. The older material (`NSVisualEffectView`) puts a grey of its own over what lies behind.
So booster sets the blur itself, and lays water on the glass: the picture of a surface of
waves says for each point how far what lies behind it moves. A soft picture has little left
to bend, so what makes it water to the eye is the light. Rays that fall evenly on the same
waves gather in lines, and where they do, what lies behind is brighter, and darker between
them. The light adds nothing of its own: over black it is black. Two waters flow over each
other, by a tile in a minute, so that the whole never looks the same.

Over all of it lies the tone of the theme as one see-through colour. Whatever the water does,
what lies below the tone is between black and white, so the tone alone decides whether a
word can be read, and the test of the themes' contrast holds it as on Linux.

The sliders Blur and Refraction go in steps that look alike. The eye sees a blur by its
share, so the radius grows with the square of the slider: with equal steps the first tenth
made a third of the whole change, and the rest seemed dead. The bend grows with the blur too,
since a soft picture hides a small one.

GNOME blurs nothing behind a window, so on Linux booster makes the glass itself.
On X11 the desktop keeps each window whole, also where another one covers it, so
booster asks the X server for the windows below its own, as one picture at an
eighth of the size. It lays them on the desktop's picture, which it reads from
the file that the desktop's settings name, and blurs the whole. The glass shows
that and nothing else, so over a dark window it is dark, and has only the light
of its own corners. A window that fills its screen or a half of it has the light
of the desktop's picture alone, much softer: nobody sees what lies behind it, and
so it stays calm. Under Wayland a program sees neither the windows of others nor
its own place, so there the glass is the desktop's picture and stands still.
Where booster can read no picture, the desktop's own colour lies behind.

The window draws the glass below the page, whose ground is clear. The page itself
heard of a move a tenth of a second late, and its glass slid along behind the
window. GTK draws the small picture at the window's new place, which the graphics
card makes large, and over it the page as it was drawn last, since WebKit would
draw all of it anew. This does not wait for GTK's clock, which goes on only when
the desktop has shown the last picture. So the glass is about one picture of the
screen late: 9 px off on average in a drag of 600 px a second at 60 pictures a
second, where it was 58. What changes behind the window comes in over some
pictures, as does another theme.

What booster takes of another window is that small picture, blurred until no line
of text in it can be read. It stays in memory, for booster's own page, and goes to
no file and no agent.

A theme's tone keeps what lies behind true to itself. Bright stays brighter than
dark, a colour keeps its hue, and what has none takes the theme's tint. Only warm
colours change in a dark theme, a little towards red and paler, because a dark
yellow looks olive and a dark red brown. The lightness is held within a band,
which keeps the quietest text of every theme readable over any desktop, black or
white: 4.5:1 or more on the glass and in the well, and 4:1 on a card or a lit
row. A test holds the themes to that. The terminal and the code lie on the same
glass, with no ground of their own.

How much shows through is the Operator's to set, on one scale for every theme. At
50, the standard, the window looks as told above. Down to 0 the band closes and
the well fills, until the window is solid and booster looks at nothing behind it.
Up to 100 the glass gets sharper on Linux, a dark window behind it stays as dark as it is,
the theme's tint fades, and the well has a third less smoke. That end is for a
dark desktop: over a white window a quiet word has only 3:1 there, which the same
test holds. The well of Frost gets no clearer than its own. A window with no glass
has no such setting.

On the laptop that this was built for (AMD graphics, 144 Hz, GNOME on X11) all
programs that take part need 0.8 % of one core at rest, since nothing is drawn
without a change. The glass follows what lies behind it at once after a rest, and
more slowly the longer the change goes on, down to twice a second: with a
terminal behind that writes ten lines a second, all of them with that terminal
need 9 %, and a window that fills its screen costs nothing more. Ten lines a
second in booster's own terminal take 19 %, and took 13 to 23 % before the glass.
A drag that does not stop takes 27 %.

The page has no picture of what lies behind the window, so a blur in the page
(`backdrop-filter`) cannot hide what scrolls below a heading. A heading that
stays while its list scrolls is solid for that reason, and those of the Overview
stand above the list.

What floats over the page is glass and hides the words below it all the same. As a
card or a menu opens, the page asks the window for the small picture of the glass
that it lies on (`/glass.png`), and lays it in the box where the glass itself is. The
answer takes 5 ms. Only the first box waits for it, since a later one has the last
picture until then. It is a picture of one moment, and what changes behind the
window while the box is open does not show in it. The box has light of its own, less
of it where it is read for longer, so the window darkens the picture where the
desktop is bright, and the words keep their 4:1 there too. In a window with no glass
it has the plain ground. So it has on macOS, where the system gives a program a picture of
the windows behind only with the permission to record the screen, which booster does not
ask for.

The window on Linux has no frame of the system, and is still a window like any
other. It is given an empty title bar, so GTK goes on drawing its shadow and
holding its edges for the resize, and half-screen tiles, the maximised window
and the menu of the title bar work as before. The page draws the round corners
and the window's buttons, those that the desktop's settings name. The corners
are square where the window fills the screen or a half of it. Where WebKit has no
way to draw a page with a clear ground, as on a computer whose only graphics card
is NVIDIA's, the corners are square too, and the ground is the theme's own with
nothing behind it.

### The motion

Motion says what came from where. Light runs down the tree's line to a worker
that starts and up from one that is done; a question sends its light from its
row to the island, which opens as the light comes in, and ends as the ring round
the mark; the plate of the chosen row goes to the next one, and so does that of a
Project's mark, with its light in the new hue on the way; a
thin rim of light lies round what is open in the island. No light has a step in
it: one that runs is a bright head with a tail that fades evenly, and the rim is
one pixel all the way round.

Each movement waits for the one that it follows from. The row of a new worker
opens, then the light comes down to it, and only when it is there does the
worker's mark spring in, with a ring that goes out from it. When a worker is
done, its check springs in, a green light goes up to the session that got the
result and ends there as a ring, and then the island says it. A start in a shut
group has no light, and no light runs for what the tree shows at first.

The plate is one piece on one curve, with a soft start and a soft end, and it
leaves when the button goes down, before the click changes the session. Where no
click comes of the press, it goes back. In the mockup its front edge ran ahead of
the one behind, so it stretched on the way; in the window the Operator found that
unnatural, the plate too bright, and its way not smooth. The way was drawn by the
page, at 31 pictures a second, and stood still while the page changed the
terminal. WebKit moves a layer without the page, at about 48 on the same screen,
but only a transform along a cubic-bezier that stands on the keyframe: a curve of
the kind `linear()` is left to the page, and one in the options of `animate()` is
dropped.

The names go the way from the tree to the map: each leaves its row and comes to its
box, those with the longest way first, while all else fades. The boxes and the
lines come when the names are nearly there. The way back is the same and shorter,
and it can turn round at any moment. A card of the Board that changes its column goes
as a picture of itself over the others, for 0.6 s, while its old place closes and the
new one opens under it. When the Overview opens, the light runs into the bars of its
Plans, once and in the same time.

The map moves more than any other place, since it is there to be looked at. Each
light on it still says something. Work goes out from an Agent along the branch,
around the box and on to the workers of an orchestrator. A message is a letter,
which leaves the box of one Agent and is taken in by that of the other: a request,
a question or an answer. A question sends its light up to the bead that counts the
ones that wait, and finished work goes home in green. When a session starts, the
others make room, and its box opens where the light arrives. Beside what happens,
each Agent sends out its work again every few seconds, and each thread shows whose
turn it is; with nobody at the window all of them go together, once in 20 s.

What moves on the map has a layer of its own from the start. Where a movement makes
or drops one, WebKitGTK shows nothing in its place for one or two pictures, and the
same holds for the well, whose layer therefore stays too. Each box fades alone: a
fade of all as one group held the page for 120 ms.

While a name is on its way its row does not show it a second time. The words of the row
are cut away for that with `clip-path`: words that end in dots and come back from
`visibility: hidden` are not painted again by WebKitGTK 2.50.4, so rows stood empty after
the map had folded until something else drew them.

In the rest of the window all of it is one movement that ends. Only the mark of a
working session moves without end. WebKitGTK on GTK 3 draws the whole window for each change of the
smallest dot, so what counts is how often one changes. A breath goes down and up
in 1.2 s along an even curve, in 56 steps that are too small to see, and then
rests for 1.6 s, and all marks keep one clock. The window is so drawn 14 times a
second for any number of marks, for about 9 % of one core. In two steps, as at
first, each breath was seen as a stutter, and marks that fell out of step cost
more than that; a mark that changes with each refresh of the screen costs four
times as much. With reduced motion set in the system, things change place with no
movement.

### The logo and the opening

booster's logo is a jellyfish of clear glass on its way up: a bell with a warm
light in it, and three arms that end in the blue of work, the amber of a question
and the green of work that is done. The Operator chose it out of seven icons, then
five logos, then six ways to draw this one. The first ones came from the window,
such as the island stood up as a "b" and a tree of three lights, and they were too
plain: a logo has to be known by its form among all the others of a dock. The name
booster stayed.

One drawing makes every form of it (`design/logo`). The icon has the rounded square
and the margin of macOS on every system, since macOS 26 lays an icon of another
shape on a grey plate. At 32 px and below it has fewer and stronger parts. At the
start of the strip the jellyfish stands alone as booster's mark, drawn once for dark
glass and once for light. It looks the same in every theme and says nothing: that an
agent waits is said by the amber bead alone.

At a start the jellyfish brings the window. The first picture waits for no page. It
is bare glass, with the place, the shape and the colours that the window had last,
and the jellyfish comes up in it with one stroke of its bell while the page is made.
Once the page is complete, a second stroke carries it to the top left, where it
becomes the mark. Its lights leave it on the way: the amber one goes to the bead of
the agents that wait, the two others to the first two Agents of the tree. The window
comes with them. The well rises, the island opens from its middle, and the tree
grows out from those two Agents. It is the tree of the core's last read of kalfa,
since a new read takes seconds.

Nobody waits longer for it. In the demonstration, with 17 sessions on the laptop that
this was built for, the jellyfish is there 0.4 s after the start, the window begins
to come after 1.0 s, and all of it stands after 2.3 s, the tree too. Before, the
window came after 1.4 to 1.6 s and its tree after 2.9 s, since every session's
terminal opened with it; now one opens when its session is shown first.

A key or a click ends the opening at once. The click does nothing else, since it
could meet a button that nobody sees yet. With reduced motion there is no opening,
and the window comes with its page. A page that is not complete after two seconds, as
when the core does not answer, is shown as it is.

### What was rejected

- **The tree laid open** as the map, each Agent with its rows on a plate, and **the
  Agents side by side**, with their threads as arcs over them.
- **Plain plates, dark glass, and glass in the Agent's colour** for the boxes of the
  map. The plates were too dull.
- **One line**, a flat and dense window in which one line of light joined the
  tree, the session and the feed. Some of its motion lives on in the island.
- **The working model**, sessions as blocks on their Agent's slab. It drew on
  the Operator's home page.
- **Solid colour in the place of glass on Linux.**
- **Glass from the desktop's picture alone.** Over another window it showed what
  was not there, and the Operator saw neither glass nor a see-through window.
- **The desktop's light through the windows on it**, so that the glass has some
  over a dark window too. The bright horizon of a desktop's picture lay as two
  lines across booster, wherever it stood.
- **Glass that the page draws**, on a canvas that it shifts against each move of
  the window. It came too late, and by another time at each step.
- **A see-through window with no blur**, in which another window's words stand
  behind one's own.
- **Other openings**: a night over the whole window from which a light takes off,
  and the jellyfish that becomes the island in place of the mark.
- **Other looks of the memory sync**: a call from the other machine in the form of an
  agent's question, and that machine with a place at the foot of the tree. Its sign was also
  drawn as a bead whose line runs into the island, and as two laptops.
- **Other looks of an update**: a line of the versions with what each one brought, which a
  look has to read before it knows how far behind it is, and a plain row in Settings with
  a word at the foot of the window, which nobody finds who does not look for it.
- **One scale for the blur and another for the smoke.** Neither alone makes a
  window more see-through.
- **An extension of GNOME that blurs behind windows**: one more thing to install,
  which breaks when GNOME gets a new version.

## An update in the window

The core looks for a release each hour, also where none takes over by itself and for a
local build, and tells each window how the versions stand (`internal/updates`, the event
`update`). The window draws that and has three clicks for it: `POST /api/update`,
`/api/update/back` and `/api/update/look`, for the Operator alone.

- **The sign** is the number of the new version beside booster's name, until it is
  installed. A version that was taken back or did not take over has none; Settings has it
  still. For a local build, which has no number to compare, a release is new when it came
  out after the build was made and is of another commit.
- **The click answers at once** and the event says the rest. A takeover waits until each
  accepted request is answered, so a request that waited for the takeover would wait for
  itself.
- **During a takeover that the Operator asked for** the core is silent for a moment. The
  window then does not say that it is lost, unless that takes longer than ten seconds. Its
  successor opens as soon as no field holds unsent text, without the wait for a rest.
- **What came of it** is kept in the state folder until a window has told it: the window
  that asked is gone by then, and the core that did it too. `versions.json` has the last
  change, and the process of an install writes it as well; that it was told is in a file
  that the core alone writes. The old window does not tell it, since it is about to close.

## Settings and plugins

booster's settings live in one JSON file, `~/.config/booster/settings.json`, which
the core keeps and watches: a change in the window writes it at once, and a hand
edit shows in the window at once. **Settings** is a place of its own: its groups
on the left (Appearance, Layout, Agents, Ask about code, Inbox, Updates, Files,
Editor, Terminal, and a group only once a setting of it works), a search field, and each
setting with its name, a line that says what it does, its key in the file, and its
control (a switch, a choice, a number, a slider, a path). Each group is one sheet
with its heading over it, on which a line parts the settings, and the six themes
that ship stand in one row; the steps of the setup are sheets of the same kind.
The plate of the chosen group goes to the next one as in the Agents tree. Open the
file shows the JSON in an editor in the place of the list, with completion and
checks from its schema, and a theme's file opens there too. Esc goes back one
step, from the file to the list and from the list to the view before; inside the
text Esc is the editor's own, as in the code room. Rejected: the file alone, the
page alone, and for the look the groups as sheets side by side over the whole
width (2026-12-24).

A **setting** chooses among what booster ships: a switch, a value, a choice, a
path, a theme, the slot of a view. It brings no code, and its default works. A
**plugin** adds what booster does not ship: a view, a kind of Search
Everywhere hit, a kind of agent, an Action, or data from outside the laptop's
agents, such as a feedback inbox. A plugin brings code, and its settings sit
under its name. What daily work uses ships built in, from data booster
already has: so the subagents, from Claude Code's hooks, are built in, while
an MCP view or a feedback inbox is a plugin or a later part. The plugin API is
a part of its own, after Part 5.

## Keys

The terminal owns Ctrl+letter, since shells and agents use it, so booster's
own commands are Ctrl+Shift+letter, the same in both rooms and caught before
the terminal sees them. The physical key counts, not its character, so the
keys hold with a Cyrillic layout. While the editor has the focus it also takes
JetBrains' editor keys; the terminal keeps all of its own.

The keys in this document are those of Linux. macOS has a table of its own, with
Cmd where Linux has Ctrl (decision 41 in [plan.md](plan.md)); the
[page on the keys](keys.md) has both.

| Keys | Command |
|---|---|
| Ctrl+Shift+Space | switch the room |
| Ctrl+Shift+B | the Board, and back to the same Project and room |
| Ctrl+Shift+O | the Overview, and back in the same way |
| Ctrl+Shift+K | the Desk, and back to the place before |
| Ctrl+Shift+P | Switch Project, which also starts the main session of its Agent when none runs |
| Ctrl+Shift+T, Ctrl+Shift+W | a new thread of the Agent, a new tab on the Desk, else a new session; close the session, the file or the transcript |
| Ctrl+Shift+R | rename the session, in the tree |
| Alt+1 | the Agent's thread that was on the screen last |
| Alt+2 to 9, Ctrl+Tab, Ctrl+Shift+Tab | the Agent's other sessions in the tree's order, the next, the one before, its threads first; in the code room the files |
| Ctrl+Shift+J | the next waiting agent, also one that asks in its last text |
| Ctrl+Shift+D | deliver the waiting prompt now, the text in the input kept |
| Ctrl+Shift+N | write a note (Ctrl+Enter saves, Esc keeps the draft) |
| Ctrl+Shift+E | Recent; again goes further back |
| Ctrl+Shift+F | search here: the scrollback in a terminal, find in files in the code room, the filter on the Board and over the past sessions |
| Ctrl+Shift+Y | ask about the selected code |
| Ctrl+Shift+M | unfold the Agents tree into the map, and fold it again |
| Ctrl+Shift+1 to 5 | the views Agents, Files, Changes, Activity and Cards |
| Ctrl+Shift+` | Shells |
| Ctrl+, | Settings, GNOME's key for Preferences |
| Ctrl+Shift+C, Ctrl+Shift+V | copy and paste in a terminal |
| Shift Shift | Search Everywhere |
| Esc | close the overlay or the menu, then fold the map, then leave a transcript, the past sessions or Settings; outside a terminal, back to the main session |
| Alt+Shift+Up, Alt+Shift+Down | move the focused rail row |

| Keys, on the Board | Command |
|---|---|
| the arrows | the next card or row in that direction, also while a card is open |
| Enter, Space | a row: open or close it; a card: keep it open, pick it with others |
| Alt+Shift+Right, Alt+Shift+Left | a card of Inbox, or a whole topic as one Plan, to Ready, a result accepted; a card of Ready back to Inbox |
| Alt+Shift+Up, Alt+Shift+Down | a card of Ready up, down |
| T, L | move to a topic, to Deferred and out of it; on a topic's row all its cards |
| F2 | edit the card, rename the topic |
| Ctrl+Enter | the card's session, or a new one where none lives |
| Ctrl+Z | undo the last change |
| Esc | close the card, end the choice, empty the filter |
| Menu, Shift+F10 | the menu of the card or the row |

| Keys, in the editor | Command |
|---|---|
| Ctrl+B, Ctrl+click | go to the definition; on the definition itself, its usages |
| Alt+F7 | the usages |
| Ctrl+Q | the documentation |
| Ctrl+F, Ctrl+G | find in the file, go to a line |
| Ctrl+S | save the files now; they also save on their own, as in JetBrains |
| Ctrl+E | Recent |
| Ctrl+Alt+Left, Ctrl+Alt+Right | back, forward |
| F7, Shift+F7 | the next change, the one before, in a review |
| F4 | the review's file in the editor, at the same line |

The full JetBrains keymap in the code room was rejected: Alt+1 would open a
tab in one room and a view in the other. GNOME takes Ctrl+Alt+Left
and Right for its workspaces, so back and forward need that pair removed
from GNOME's keys; the mouse's side buttons wait for the shell, since
WebKitGTK gives them to the page as the left button.

## States

Every place has a loading, an empty and a "core lost" state besides its full
one. Loading draws grey bars in the shape of the content. An empty place says
what will fill it and how ("Ctrl+Shift+N writes one from anywhere"). When the
core does not answer, a banner over the main area says so, counts down to the
window's next start of the core with a Try now button, and the island
says Core lost; the sessions come back when the core does.

A part of the window that fails to draw (a view, the main area, a bar, a
dialog, or the whole window) shows in its place what
failed, with Try again and Reload the window, and the rest of the window goes
on. Another place, such as another session or file, draws the part again. The
terminals and the editor live in elements that outlive the part, so Try again
gets them back as they were, and a reload saves the files with edits first.

## What the core needs

Most of the frame reads what the core already serves: Projects, sessions and
their state, the Overview, the cards and notifications. New in the core:

- for the frame: the rail's order, saved in the Project registry and changed
  through the API; each Task's last Section on the Overview, which kalfa's JSON
  has (`sectionTitles`) and the core's kalfa types drop today;
- for the code room: a worktree's files (the tree, a file's text, a save) and
  a watch that reports the files the agents change; the git state of the
  checkout the window shows (changed files with their counts since the merge
  base with main, and a file's text at that base), read again when an
  agent's turn ends, while it works and after a save, for the room switch,
  the Changes view and the review; language servers, one per worktree and
  language, from a table that maps a language to its command;
- for the offers: the repositories of kalfa's registry that no Project has, in the
  event feed with how each clone goes, from the registry as the core read it last
  and with no read of their own; what a yes would do, with a folder and a way to
  reach the host or with none (`GET /api/offers/plan`); and the yes, a stop, and
  an offer put away or taken back (`POST /api/offers/take`, `/stop`, `/away`),
  which only the window may ask, as with the cards. The registry is a file that
  other machines write too, so only a key of the plain form host/owner/name is
  offered, and it never becomes an option of git or a path outside the chosen
  folder. A clone is made in a hidden folder beside its place and moved there when
  it is whole, so a half one is never seen and no folder that exists is written
  to; git gets no terminal and no prompt, and what a killed core leaves of a clone
  goes at the next start;
- for the overlays: a checkout's paths and text search through ripgrep, the
  changed files of every checkout with a session, the folders on disk whose
  path starts with what New session's field holds, and the recent list of
  sessions, files and folders, kept across a restart of the window;
- for Ask: one thread per checkout and one headless Claude Code run for it
  at a time, read-only, its output streamed to the page over a WebSocket, and
  resumed with `--resume` for a follow-up after the run ended;
- for Part 5: the settings file and its schema, with the layout under
  `layout`, and the theme files, presets and the Operator's own, each written
  on a change from the window and watched for a hand edit; a tap in front of
  the Operator's Claude Code status line command that hands the core each
  session's model, effort and context and the account's limits; each agent's
  running subagents and the files it wrote, in order, from Claude Code's hooks
  and booster's pi extension; and a search over the sessions' transcripts,
  with a transcript served read-only at a hit;
- for the Overview (`GET /api/overview`): the Plans that ended, each with its
  title, where a closed Task that it still shows worked on it; kalfa keeps
  every Plan it ever had, and the rest of them would only make the answer
  large;
- for the Agents tree: kalfa's registry and its live request threads, read with
  the Overview, and for each session the one that started it, joined into one
  answer that puts each session in one place (`GET /api/agents`); and the main
  session of an Agent the Operator opens, the one that lives or else a new one
  (`POST /api/agents/<name>/main`); and the Operator's order of the Agents with the
  hidden ones, which only the window may change (`POST /api/agents/<name>/move` and
  `/hidden`); and the results that wait and the sessions
  whose work is over, which kalfa gives with `booster result` and
  `booster close -idle -until-seen`;
- for the Activity feed: one list of events per Agent, joined from the
  sessions' states and starts, which the core sees itself, and kalfa's
  Sections, Tasks and threads; pull requests come later, from GitHub;
- for the past sessions: each session that ended, with the id of the agent's own
  session, which names its transcript, its Task and how that was closed, in a file
  that only grows (`past-sessions.jsonl`). The log of the Activity feed keeps its
  fourteen days and its form, so an older booster still reads the folder, and each
  start takes over what that log has and the file has not, also from an older
  booster that ran in between. Of a session from before the file the transcript
  is the one that began in its folder within its first seconds, if there is
  exactly one. The list (`GET /api/past`), one with how its Task was closed
  (`/api/past/<id>`), and the recent ones with the tree (`?past=1`); whether and
  how one can come back (`/api/past/<id>/back`), and the way back itself, also for
  a session that ended and keeps its place (`POST /api/sessions/<id>/back`);
- for Shells: one shell per checkout, kept across a restart of the window and
  apart from the Agent sessions (`perCheckout` in `POST /api/sessions` answers
  the one that runs there, else starts it), and beside it any number of temporary
  ones (`temporary` there, and `temporaryAfter` in the feed where one can start);
- for the Board: its cards, the archive and one card (`GET /api/cards`,
  `/api/cards/archive`, `/api/cards/<id>`), the topics (`/api/topics`), a
  request for each change, and one each that sends cards to a session
  (`POST /api/cards/send`) or to a new one (`/api/cards/start`), with what became
  of each card of Ready (`start`), how far a Plan is (`work.plan`), the topics,
  the state of the sort and what is wrong with the cards' files (`cardProblems`)
  in the event feed. A change that would bring text to the Operator's other
  machines gets a 409 with that text (`share`), and is made when it comes again
  with the `yes` of that answer;
- for the memory sync: when it runs, and how this machine stands with the others
  (`GET /api/sync`, and `sync` in the window's events; see [The memory
  sync](#the-memory-sync)), and the work of those others with the click that goes on with
  it here (`/api/elsewhere`; see [Continue here](#continue-here));
- from kalfa: a worker that a main session starts for the Operator's own
  request, since kalfa starts a worker only for a request thread today.
