# booster

booster is an IDE for the agentic workflow: it hosts coding agents in full
terminals beside a classic IDE, so the developer works with agents and stays
close to the code.

## Language

**Operator**:
The person who directs the agents and owns every decision.
_Avoid_: user (in design text), owner

**Project**:
A code base the Operator works on, opened by name from booster, not by folder; it may span a main checkout and its worktrees.
_Avoid_: folder, workspace, repo (when the unit of work is meant)

**Project mark**:
Two letters on a colour that stand for a Project wherever a list names one, so that the Operator tells Projects apart without reading; no other Project has the letters, and a Project keeps its mark for good. An Icon can take the place of the letters.
_Avoid_: badge, avatar, tag

**Icon**:
What an agent drew to show what an established Project is: one thing that stands in the water, in tones of the Project's colour. It takes the place of the letters in the Project mark until the Operator takes them back.
_Avoid_: logo (that of booster), picture, sign (of a type of session)

**Offer**:
A repository that a kalfa Agent owns and that no Project on this machine has, which booster proposes to add or to clone. The Operator takes it or puts it away; booster never takes one by itself.
_Avoid_: missing Project (no Project was lost), suggestion, import (which adds what a folder holds)

**Setup**:
The page that leads a new Operator to their first Agent session: the tools, the Projects, the Offers, an Agent for a Project, the Modules and a session, each a step with its real state. A step can be skipped, and the whole can be put away; both hold on this machine only.
_Avoid_: onboarding, wizard, first run, install (booster installs no tool)

**Desk**:
The place where the Operator works with agents by hand, beside the kalfa Agents, which work by themselves: a row of tabs that they open, name, order and close, with the terminal of one below. Each tab is an Agent session of no kalfa Agent, in a folder that the Operator chooses or, for a Conversation, one of its own, and its agent does only what is typed there. A repository that a kalfa Agent owns is not worked on here.
_Avoid_: Conversations (the place that it replaces), Folders and Elsewhere (the older ones), workspace, terminal (the Desk has the agents' ones; the Operator's own are Shells)

**Conversation**:
A talk on the Desk about something of no repository, in a folder of its own that booster makes. kalfa knows it by the role `conversation`; it gives work to a kalfa Agent only as a request, when the Operator says so.
_Avoid_: chat, global session, topic (a group of Cards), thread (that of a kalfa Agent)

**Prompt bar**:
The field in the middle of the empty well in which a tab of the Desk, or a Thread, begins. After the first prompt it goes into the terminal.
_Avoid_: composer, chat box, input (the agent's own line in the terminal)

**Agent session**:
One running agent (Claude Code, pi or castro) in its own PTY, owned by the session host and shown in the window's terminal.
_Avoid_: pane, agent (when the running instance is meant)

**kalfa Agent**:
The named owner of one repository, its store, in kalfa's Agent registry (kalfa's ADR 0005), so an Agent has one Project; an Agent session may work for one, in the role main (the Operator's way in to the Agent, which booster starts when the Operator opens the Agent and keeps until they close it), orchestrator (a session that holds one piece of work with several parts together, through workers of its Agent and requests to others), request (one session per request thread, which kalfa starts and which works that thread only) or worker. booster passes both to the session as KALFA_AGENT and KALFA_AGENT_ROLE, keeps them across a core restart and lists them as `kalfaAgent` and `kalfaRole`, since `agent` holds the agent's own session id.
_Avoid_: Agent alone (an Agent session is meant), owner

**Module**:
A part of kalfa that does one thing in the Agent sessions, such as memory or sync, and that the Operator turns on or off for the machine. booster shows what a switch would write and has kalfa write it after a yes.
_Avoid_: plugin, feature, setting (booster's own)

**Agents tree**:
The view that groups the sessions by the kalfa Agent they work for, with the Agent's [threads](docs/agents.md#several-threads) behind the group's header and a line that shows which session started which. A Project that no Agent owns is a group of its own. A finished session has no row in it, unless its agent works or asks again.
_Avoid_: rail (the Projects view), Sessions view (its old name), map (every Agent at once)

**Hidden Agent**:
A kalfa Agent that the Operator put at the foot of the Agents tree, where it is a mark with its state. Its sessions work and ask as before, and only the Operator brings it back.
_Avoid_: at rest (nothing goes on in it), folded (its rows are shut, and its header stays in its place)

**At rest**:
Said of a kalfa Agent, or of a Project that no Agent owns, that has no row in the Agents tree, asks nothing and did nothing for an hour. It is a mark at the foot of the tree until something goes on in it, and the one that was on the screen last never is.
_Avoid_: hidden (the Operator's choice), idle (a session between two turns), asleep (a session whose program ended to give back its memory)

**Map**:
Every kalfa Agent with its sessions and the request threads between them, all at once over the whole window. The Agents tree unfolds into it and folds back.
_Avoid_: graph, flow, Overview (which is of the work, not of the sessions)

**Island**:
The black pill at the top of the window. At rest it names the place and the session on the screen and holds the switch between the two Rooms; it opens for what the window has to ask or to say, and becomes the pill again. The amber bead beside it counts the agents that wait.
_Avoid_: top bar (what it replaced), notch, toast, popup

**Well**:
The sheet of smoked glass in the middle of the window for what is read for long: the terminal, the code, or a page such as the Board. It is darker than the Glass round it, but for the pages in a light theme.
_Avoid_: stage, canvas, main area (its element in the code)

**Glass**:
The ground of the window, through which what lies behind it shows, blurred and in the theme's colour. On Linux booster makes it from the desktop picture and, on X11, the windows behind.
_Avoid_: blur, transparency, backdrop (the picture alone)

**Thread**:
An Agent session in which the Operator talks with a kalfa Agent about one subject. The threads of an Agent stand side by side as tabs and together are what its main session was; kalfa and the code call each one a main session, by its role. The one that has lived longest is the first thread. A thread gives work to an Owner and changes no repository.
_Avoid_: chat, tab (only its form), Conversation (belongs to no Agent), Request thread (say it in full, or request)

**Owner**:
The one session that holds a kalfa Task from its start to its Report: a worker, or an orchestrator when the Task has several parts. A worker that finds a second part leads its Task from then on, as an orchestrator does, and does its own part still. For work that is wholly another kalfa Agent's, that Agent. It alone asks the Operator about the Task, and gets what the Operator says of it.
_Avoid_: Operator (the person), kalfa Agent (which owns a repository), assignee

**Global session**:
The one Agent session of no kalfa Agent in which the Operator gives words for all of them. It answers from the records, gives everything else to its Owner, and has what comes back beside it. It holds no subject and changes no repository.
_Avoid_: main session (that of a kalfa Agent), Conversation (a talk about one thing, on the Desk), orchestrator (holds one piece of work)

**Typed answer**:
What the Operator types under a question in the window, which the Core gives to its Owner unchanged. It alone allows a step that is hard to take back. A carried answer is one that an agent passes on, and it settles a choice only.
_Avoid_: approval, prompt (what an agent sends is one too)

**Payment question**:
A question that names what is bought, from whom, the amount, whether it repeats, and the exact step. The Typed answer to it allows this step once, and no other yes does.
_Avoid_: confirmation, budget

**Report**:
What an Owner gives back at the end of a Task: whether it is done, the proof, what nobody checked, what is left, and the next step as a Card. It lies beside the Thread that started the Task and starts no turn there.
_Avoid_: result (what the agent gets, with the next prompt), notification, Brief (what an autonomous Card brings)

**For you**:
Everything that waits for the Operator, of all kalfa Agents and of the Desk, in one list: questions, stuck Tasks and Reports. On the Board it is the column of the Cards among them.
_Avoid_: inbox (a column of the Board), notifications

**Stuck**:
A Task whose Owner stopped and names nothing that it waits for, or whose program ended; and a Request thread on which no session works. A part that is stuck is its Owner's matter first.
_Avoid_: blocked, waiting (the Owner names what it waits for, or asks)

**Request thread**:
One request from a kalfa Agent to another, with the messages that follow it (a question back, an answer), kept by kalfa; live while it is open, taken, asked back or answered. booster shows each live one in the Agents tree, under the Agent that received it and as a line under the orchestrator that sent it, and nudges an Agent that has not taken its own.
_Avoid_: brief, ticket, message (one entry of a thread is meant)

**Finished session**:
A worker, an orchestrator or a request session whose work is over: its kalfa Task was closed, whether or not the Done when holds, or its request ended. It has no row in the Agents tree while nothing goes on in it, and lives until the Operator has seen its report, so that it can still be asked. After that it is a past session.
_Avoid_: closed session, done session, ended session (its program ended before its work did)

**Ended session**:
An Agent session whose program ended before its work did, by Ctrl+C twice or a crash for example. It keeps its place in the Agents tree and waits for the Operator, who brings it back in its conversation or closes it.
_Avoid_: dead session, crashed session (one reason of several), finished session (its work is over), past session (it has left its place)

**Past session**:
An Agent session that ended and left its place, however it ended, as booster keeps it: with its kalfa Task, what came of that, and the way to its transcript. A finished session becomes one once its report was seen.
_Avoid_: history, old session, closed session

**Waiting result**:
The result of a worker, an orchestrator or a request, for an Agent session that the Operator talks to. It starts no turn there: kalfa keeps it and gives it with the Operator's next prompt in the session that started the work, else in the kalfa Agent's main session. A session that goes on by itself, as an orchestrator and a request session do, gets the result as a prompt instead, and none waits there. booster keeps one line of it, to say that it waits.
_Avoid_: notification (which only tells of it), prompt that waits (a text the agent has not got yet)

**Agent state**:
What an Agent session does now, as the agent reports it: starting, working, waiting for the Operator (it asks something) or idle (its turn ended).
_Avoid_: status (in design text), busy, blocked

**Shown state**:
What the Operator is shown of an Agent session: its Agent state, but waiting while a question in the agent's last text has no answer yet, and working while background tasks run on after its turn. What booster does with the session goes by the Agent state alone.
_Avoid_: agent state (for what is shown)

**Room**:
One of the two views that fill the window for the selected kalfa Agent, one key apart: the agents' room (its main session with the Activity feed) and the code room (the editor and the review of a checkout).
_Avoid_: mode, workspace

**Shell**:
A terminal for the Operator's own commands, one per checkout and one in the home folder, shown in the Shells view and never among the Agent sessions.
_Avoid_: terminal (the widget that draws a session), session

**Temporary shell**:
A shell beside the one of its checkout that closes by itself some time after its last command.
_Avoid_: one-off shell, scratch shell, asleep (a Thread whose program ended until its next prompt)

**Work name**:
What booster calls an Agent session by the work that it does now: the title of its Card, the name of its kalfa Task or what its request thread asks, else a name that a small model makes from the Operator's last prompts. A name that the Operator gave the session stands before it, and the program's title after it.
_Avoid_: title (the program's own), label

**Brief**:
Two sentences that booster says of an Agent session on its card: what its work is for, and where that stands. A small model writes them when a turn ends or the agent asks something, and when the Operator looks at old ones.
_Avoid_: summary, recap (Claude Code's own words on a conversation), status (the agent's state)

**Core**:
The headless booster service that owns Projects, Agent sessions, Actions, agentic config, analytics, the Cards and the Overview; every UI talks to it.
_Avoid_: backend, server, daemon

**Host**:
The program that supplies the classic IDE side and shows booster's UI through an adapter over the Core.
_Avoid_: frontend, shell, editor

**Instance**:
One booster core with its own folders and sessions: the main instance is the daily booster, the dev instance is any other build.
_Avoid_: profile, environment

**Version**:
One build of booster: the window, the Core and the command together. A release has a number and comes from the pipeline; a local version is built on the machine and has none; a dev build is one that a machine makes by itself from the newest good commit of `develop`; a try is a build of a branch before its merge. The window calls these four stable, local, dev and try.
_Avoid_: package, distribution

**Takeover**:
The change of the running Core to another build of booster in the same process, while the programs of all sessions run on. A restart ends the Core and starts the sessions again in their conversations.
_Avoid_: hot reload, live update, restart (the programs would end)

**Trial**:
The first minute of a version that was just installed. One that falls in it gives way to the version before.
_Avoid_: canary, health check

**Session host**:
The part of the Core that owns the PTYs, keeps each screen for reattach and injects input; it implements `SessionBackend`.
_Avoid_: multiplexer, terminal server

**Action**:
A named, repeatable agent request offered as an IDE feature: a prompt template, optional extra instructions from the Operator and the agent that runs it.
_Avoid_: macro, command, shortcut

**Note**:
The Operator's own words in a Card, as they wrote them down in booster for an agent to do, with when that was and what the window showed. A Card can have several, and no agent changes one.
_Avoid_: todo, ticket, deferred item (kalfa's shaped work for later); Card for the words alone; kalfa's Note, which is the whole Card where kalfa keeps it

**Card**:
An idea of the Operator on its way from their words to finished work, the unit of the Board: beside its Notes it has what an agent adds (a title, a goal, a Done when, a Topic, the kalfa Task and the pull request it became) and the column it stands in. Inbox, Ready (the Operator's yes to start it, on which the Core gives it to the Main session of its Project's Agent) and Done are set; In work and For you (a question or a result waits for the Operator) follow from its Task and that Task's session. A closed card goes from Done to the archive, and only the Operator deletes one. Several cards of one Project can be merged into one, and a whole Topic can be one card, whose work is one Plan with the Topic's cards as its steps; until that work begins, both can be undone. A Card that became a part of another one has no place of its own on the Board; whoever looks for it finds the one that holds it.
_Avoid_: issue, ticket, story, item, Task (kalfa's work that a card may become)

**Shared Project, Local Project**:
Whether kalfa takes a Project's memory to the Operator's other machines or keeps it on this one. The Cards of the Project go the same way, so no word of a Local Project stands in the file of a Shared one's Card, and a Card moves from a Local to a Shared one only after the Operator has read what goes.
_Avoid_: public, private (which say who may read a repository), synced

**Topic**:
A group of Cards about one thing, with a name, across Projects: all of them Shared ones, or all Local.
_Avoid_: label, tag, epic, category

**Guided, autonomous**:
The two modes of a Card. A guided one starts with the move to Ready, and its agent asks the Operator on the way; an autonomous one starts by itself on the Operator's mark, its agent decides alone, and it comes back with a Brief.
_Avoid_: supervised (work whose code the Operator writes), automatic, manual

**Brief**:
What an autonomous Card brings back, on one screen: what changed, each decision with its alternative, how to see it, the proof with its gaps, and how to undo it.
_Avoid_: report, summary, result (which each closed Task has)

**Answer**:
The Operator's word to an autonomous Card that came back: a refused decision, what a stopped one asked for, or the undo of its work. The Card goes on with it by itself, before every new one.
_Avoid_: reply (kalfa's name of it in the Note), send back (which a guided Card gets)

**Sort**:
The Core's own run of an agent over the Cards that are new in Inbox: it gives them a Topic, a title, a goal and a Done when, and marks duplicates and what is already built for the Operator to confirm. It starts no work.
_Avoid_: triage, grooming, cleanup

**Board**:
The place of the Cards, in columns from Inbox to Done, and the first that the window shows: here the Operator writes, sorts, approves and follows their Notes.
_Avoid_: Overview (it had this name before), Notes (the place before it), kanban

**Pause**:
The Operator's stop of the work on one machine, over a restart too. A pause of the starts holds the cards of Ready alone; a pause of all work also stops each agent that works, once a command that runs has ended, and Go on lets them take up their work again.
_Avoid_: Freeze, suspend; sleep, which is of one session

**Overview**:
The big picture of the work across every Project, as kalfa holds it: what was done (closed Tasks and finished Plans), what is under way (open Tasks and Plans) and what comes next (next steps, Plans not begun, deferred items). Who works and who waits is in the Agents tree.
_Avoid_: Board (its old name), dashboard

**Walkthrough, Walk**:
The way an agent shows the Operator code that agents wrote; one telling of it is a walk. It plays by itself, a voice tells it as one story, and only the Operator stops it.
_Avoid_: tour, tutorial, presentation, review (which judges the code), explanation

**Stage**:
Where a Walk plays: a drawing whose boxes come and move, with the code beside it. Later perhaps the running app itself.
_Avoid_: Board (the place of the Cards), canvas, diagram

**Beat**:
The words of a Walk during which one thing moves on the Stage or lights up in the code.
_Avoid_: step (of a Plan), slide, line
