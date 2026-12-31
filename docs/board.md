# The Board

A note is an idea of the Operator, written down while using what is being built,
for an agent to do. Ctrl+Shift+N opens the island for one anywhere in the window:
the words, a title that may stay empty, and the Project, at first the one on the
screen. booster adds what the window showed. Ctrl+Enter saves it; Esc closes it
and keeps the draft.

Each note is a card on the Board, which has five columns:

| Column | What stands there |
|---|---|
| Inbox | What was written down, in groups that open in place, one at a time: New, [From agents](#cards-from-agents), a row per topic, To close, Deferred, and the cards that belong to none |
| Ready | What the Operator said yes to and an agent starts now, in the order in which the agents get it |
| In work | What an agent works on now, one line each, with what its session does |
| For you | A question of an agent, or a result to accept |
| Done | What was closed in the last 14 days, and the archive at the foot |

A card that moves to Ready gets a session of its own at once, which does the work to the
end ([how](#the-cards-for-agents)). It says that its owner starts or what it waits for, and
in red why it did not start; Give again, in its menu and on the open card, tries it once
more. A start can also fail when the card has its Task already: the card then stands in In
work, says why when it is open, and has Give again too, before Start a session. Start on a
[report](window.md#reports) is the same move. In In work a card whose owner
waits for other work names that card, and open it says why.

The two bars beside the name of Ready pause every start on this machine, and Go on in their
place lets the cards start again. In the pause each card of Ready says that it is held, while
work that runs goes on to its end. The pause stays over a restart of booster. Start now, on
an open card and in its menu, starts that one card all the same.
[Pausing all work](window.md#pausing-all-work) stops the running work too.

In work and For you follow from the card's kalfa Task and its session, and nobody
sets them ([docs/design.md](design.md#in-work-and-for-you)). A card there
leads to its session (Ctrl+Enter), or starts one where none lives; a result is
accepted, or sent back with words that its session gets as its next prompt.

The pointer on a card shows it whole; a click or Enter keeps it open, with the ways
out of it, and Esc closes it. A card moves by drag, by its menu (a right click) and
by keys, and Undo at the foot takes the last change back:

## Autonomous cards

The note box has a switch, Guided or Autonomous, and each new note begins as Guided. A card
that is there already has the same switch under its name when it is open, in Inbox and in
Ready, until it is on its way to an agent. A guided card goes the way above. An
autonomous one needs no move to Ready: the sort gives it a goal, a Done when and a kind
of work, and once it has all three it stands in Ready with a small arrow and the time of
its start, fifteen minutes after its last change. Until then Back to Inbox takes it back,
and the mark goes with it. In Inbox the card names what it still needs. A payment that
the work needs keeps nothing back here: its agent stops before that step and asks.

Where the words do not say what is wanted, the sort asks one question, and the card says
"Needs from you" with it. The open card has a field for the answer, which joins your words
on the card, and the next sort reads both.

A Project is closed to autonomous cards until you open it. For a closed one the switch
stays at Guided, and Open beside it opens the Project in kalfa after one question, for all
your machines. A Project that no Agent owns cannot be opened, and a deferred card, one that
an agent marked to close and a whole topic have no switch.

Its agent asks nothing on the way. The card comes to For you with its end in a word: done,
design ready, or stopped with the reason, and only a stopped one is amber. The open card
then holds the brief: what changed, what was decided and what else was possible, how to
see it, the proof, and how to undo it. When kalfa refuses the start, the card says why.

A card whose time has come can still be held, and then it says by what, one thing at a time:

| The card says | It starts |
|---|---|
| Held: starts are paused | after Go on |
| Waits for “another card” | once that one is done or closed; a stopped one and a design hold it on |
| Held: the limit of the plan is nearly used, until 18:20 | after that time, when the limit of the Claude plan begins anew |
| Held: five results wait | once fewer than five results of autonomous cards stand in For you |
| Starts in 11 min | at that time |
| Held: two are in work in harbor | once one of the two has its result |

Start now passes each of these for that card. The sort writes down which card another one
depends on, where the words of the note or the work itself need it, and an agent does so with
`booster card wait`. An answered card waits only for the pause, the limit of the plan and a
place among the two in work, and the next free place is its own before that of any new
autonomous card. A guided card goes behind it only while nothing holds the answer. A new card
that one in work waits for starts in the place of the one that waits, so In work can show
more than two while two work; until a place is free again, that wait is not taken back. An
autonomous card also keeps its Task until you have answered its result, so `booster card link`
can neither free its place while its owner works nor take the result out of For you. A card
that is made guided once its work has begun, with `booster card shape` or with kalfa, keeps all
of this: its place, its Task, and its result among the five. Only what you do with the card
takes it out of them. When kalfa's own command takes the Task off a card in work, or closes the
card, the place stays taken until that Task has a result, and an owner that waits for another
card is still woken.

An autonomous card in work has Make it guided when it is open, and in its menu. Its agent goes
on with the same Task and can ask you from then on, and the place is free for the next card. The
mark does not come back while the work runs. A card that is guided already and still takes a
place has Free its place there instead.

The answer is given there too. Change beside a decision takes the other way, with a field
for more, and one Send gives every change; Accept takes the card as it is, and Undo the
work has an agent take back what was merged. A stopped card has its question first, with
Answer, Make it guided and Put it back. An answered card goes on by itself, before every
new autonomous one, and comes back with a new brief; an undone one is in Inbox again,
guided. What each answer does with the report and the session of the last Task is in
[Finished sessions](agents.md#finished-sessions). With a kalfa from before these answers, and
after a design, the card has Accept and Send back.
Work that needs a payment, a change of infrastructure, an install or a secret starts all
the same: its agent does what it can without that yes, and the card comes back as stopped
with the question.

With a kalfa that knows no such cards there is no switch, and of all this only the pause is
there. What is there and what is still to come is in
[docs/design.md](design.md#what-is-there-of-the-autonomous-cards). `node
frontend/scripts/autonomous-run.mjs <empty folder> <kalfa.mjs>` shows the way from the
mark to the brief in headless Chrome after a `make build`, `autonomous-later-run.mjs`
beside it the way of a card that was there, `autonomous-answers-run.mjs` the three answers, `finds-run.mjs` where the finds of a worker stand, and
`holds-run.mjs` what holds a card and how its place comes free, in four parts side by side. Each has a home of its own in that folder, with the real kalfa and a stand-in for
Claude Code. The folder needs a short path, since a socket lies in it.

## The keys on a card

| Linux | macOS | On a card or a row |
|---|---|---|
| The arrows | The arrows | Go to the next card or row |
| Enter | Enter | Keep the card open; open or close the row |
| Alt+Shift+Right, Alt+Shift+Left | Option+Shift+Right, Option+Shift+Left | Move to Ready, on the row of a topic all of it as one Plan, or accept a result; back to Inbox |
| Alt+Shift+Up, Alt+Shift+Down | Option+Shift+Up, Option+Shift+Down | Move a card of Ready up, down |
| M | M | Take a card that an agent wrote: it is yours |
| T, L | T, L | Move to a topic, by its name or a new one; to Deferred and back |
| F2 | F2 | Edit the card, rename the topic |
| Space, Ctrl and a click | Space, Cmd and a click | Pick several cards, to move or send them together, or to make them one |
| Ctrl+Enter | Cmd+Enter | Go to the card's session, also to the one that a card of Ready was given to |
| Ctrl+Z | Cmd+Z | Undo the last change |

An edit starts in the title. After that the keys stay in the field that you went to, also
when the card changes or a list over it closes. The form keeps its fields when an agent
shapes the card meanwhile, and Save changes only what you wrote in it. `node frontend/scripts/note-edit-run.mjs
<empty folder>` shows this in headless Chrome after a `make build`.

## Cards from agents

A card that an agent wrote by itself, such as a fault that it found, stands in the row From
agents under New and not among your own. The number of Inbox does not count it, and its topic
does not show it. The open row has the cards by Project, the newest first, each with its name
and one sentence, and at its foot what agents put off. A dot marks the cards that came since
you last closed the row. What a worker finds on its way stands here too, also when it names its
own Task on the find: For you has only the card that the Task works on.

Nothing starts such a card but you. Under the pointer, on the open card and in its menu stand
three ways: Start moves it to Ready, Take makes it yours, so that it stands in its topic, on
its own or in Deferred, and Close ends it as not to be done. Pick all, at the name of a
Project, picks its cards, and the bar at the foot then does one of the three with all of them.
Undo brings each back.

A card is yours once you wrote a word on it, gave it its title, its topic or a later time, or
took it. A mark that waits for your yes stands in To close, whoever wrote the card ([the
reasons](design.md#cards-from-agents)). `node frontend/scripts/from-agents-run.mjs <empty
folder>` shows all of this in headless Chrome after a `make build`.

## Cards together, closed and sent

Picked cards of one Project become one with Merge into one card, or with Make one
Plan where the work has steps; every note stays, and Split, in the menu and on the
open card, makes them single cards again until the work begins. A whole topic goes
to Ready as one Plan, by its row's menu, by a drag of the row or by the key above:
one card that shows the steps and, once an agent works on them, how many are done.
What stands in the topic deferred or with a mark, or was written by an agent, stays in Inbox, and back in Inbox
the Plan is the topic again ([docs/design.md](design.md#cards-that-become-one)).

Done by hand closes a card without an agent, and Keep it refuses what an agent
marked as a duplicate or as built already. Put it back opens a closed card again,
from Done or from the archive, where the cards stand by Project and topic. Delete
for good is in the menu of a closed card, and asks first. The field at the top
(Ctrl+Shift+F) and the chips of the Projects narrow the Board.

Send to a session, in the menu of a card and in the bar of the picked ones, types
the cards into an agent session of their Projects as one prompt and submits it;
New session with it starts Claude Code, pi or castro with them as the first prompt, which
a resume does not send again. The agent gets each card in a frame that says where
it comes from ("The Operator's note, written in booster while the window showed
…"), with the card's title, goal and Done when under it. Text that stands unsent
in the session stays there (see [Prompts that wait](agents.md#prompts-that-wait)). The cards are closed
as sent only once the prompt has arrived, all of them or none, and a shell never
gets one, since it would run it as commands.

The Cards view (Ctrl+Shift+5) lists the cards of the Project on the screen beside a
room, and a click opens one there.

## The cards for agents

Agents work on the cards with `booster card`:

```sh
booster card list -column inbox      # one line per card (or ready, work, you, done, archive); -project, -topic, -json
booster card topics                  # the topics that exist, and what each is about
booster card show 1a2b3c4d           # one card whole, with the Operator's words and where its work stands
booster card shape -title 'The gate stands in the mail' -goal '…' -done-when '…' -topic 'The mail' 1a2b3c4d
booster card shape -duplicate-of 5e6f7a8b -reason 'Both ask for the gate' 1a2b3c4d
booster card link -task feat-gate -pr https://github.com/harbor/app/pull/4 1a2b3c4d
booster card wait -for 5e6f7a8b -reason 'Both change the gate' 1a2b3c4d
booster card shape -kind small 1a2b3c4d           # the kind of its work, which an autonomous card needs
booster card shape -owner orchestrator 1a2b3c4d   # who does the work, where it has several parts; else a worker
booster card shape -mode guided 1a2b3c4d          # takes the mark of an autonomous card away; one with a Task is still counted
booster card refused -reason 'harbor is closed' 1a2b3c4d   # why kalfa did not start an autonomous card
```

For a card that the Operator moves to Ready the core starts its owner at once, unless the
starts are paused, and with no limit on the cards in work: a worker, or an orchestrator where the card says so or
is a Plan. The owner has a Task that the card is tied to and a branch named after the
title, or after the card's id where no agent wrote the title. Where the card has no title
at all, the owner gives it one before it changes a file, and the tree, Activity and the
report call the work by that; the branch keeps the id. No session is asked
first. `booster card list -column ready`, like the card on the Board, says of each one
that its owner starts, after how many others, for which other card it waits, what holds it, or
why it did not start, for example because no Agent of kalfa's registry owns the Project
([docs/design.md](design.md#from-ready-to-a-session)). With `-json` the `start` of a held
card has the one hold, `pause`, `card`, `limit`, `ends`, `time` or `work`, with its reason
and, for the limit, the time when it ends.

An owner whose work changes the same files as other work, or needs its result, says so
with `booster card wait`, leaves its Task open and ends its turn. booster wakes it with a
prompt when the other card has its result or is closed.

This needs a kalfa whose `kalfa agents list --json` has `starts`. With an older one, and
for a card that is no Note of kalfa's, the card goes as a prompt to the [first thread](agents.md#several-threads) of
the Agent that owns its Project, which starts when none lives and then starts a worker.

The owner gets a merged card as one card with every note, and a topic that went to Ready
as one Plan with its cards as the steps. It writes the Plan as a part of the repository's
Plan page under the card's title, and the card counts the steps that are done there.

`node frontend/scripts/owners-run.mjs <empty folder> <kalfa.mjs>`, after `make build`, runs
all of it with a real core, the real kalfa and a stand-in for Claude Code: a card started
from a report, one moved to Ready, one that waits, one with an orchestrator and a core that
stops in the middle of a start. With an older kalfa it shows the way over the main session.
`owner-limit-run.mjs` beside it takes over two minutes: a start that hangs is ended at its
limit and goes on, with one Task and one session. `before` or `after` behind the kalfa says
whether it hangs before booster made the session, and `orchestrator` behind that has one
instead of a worker. `give-again-run.mjs` shows a start that fails once the card has its Task,
and Give again in the window.

Only the Operator's hand, in the window, writes a card, moves it to Ready, makes it
autonomous, merges it, closes it, accepts its result, answers it or sends it back, puts it
back or deletes it, and the same hand alone pauses the starts and starts a held card now.
The core refuses an agent each of these, and also a change of what the Operator
gave a card or a topic themselves (a title, a goal, a place, a topic's name). It
tells the two apart by the way in: the window has the core's token, and what comes
over the Unix socket is an agent's. A card whose work has begun takes no move and no
edit by hand, and no mark from anybody: its result is accepted, sent back or, on an
autonomous one, answered. An agent may still write a title, a goal and a Done when that
the Operator did not give, but not on an answered card before its next Task has started,
since that Task gets the goal that the Operator answered. A closed card only gets a topic,
with `booster card shape -topic`, when it has none.

Five minutes after the last new note the core has Claude Code sort what is new
in Inbox: each card gets a topic, a title, a goal and a Done when, and a mark
when it repeats another card or is built already, which the Operator confirms.
The run only reads, starts no work and changes nothing that a card already has.
It uses the Claude subscription that `claude` is logged in with, never an API
key. Settings, Inbox switches it off and sets its model and effort. Another
instance sorts by itself only with `booster core -sort-after 5m`. When a sort
fails, the core's log says why, with no text of a card.

`BOOSTER_TEST_SORT=3 go test -run ARealSort -v ./internal/sorter` has the real Claude Code
sort each of some invented autonomous notes that often, for a change of the words in
`internal/sorter/autonomous.md`. It takes some of the plan.

## The files of the cards

Each card is a file of its own, `<id>.json`, and each topic one too,
`topic-<id>.json`. They lie in the folder that kalfa names for the card's Project,
so they travel with kalfa's memory:

```sh
kalfa notes ~/Projects/harbor        # the folder of one Project; --json for a program
kalfa notes --all                    # each folder that holds cards now
```

A kalfa that keeps the cards as Notes has no such files: booster lists and changes them
there with `kalfa planner note`, beside the deferred items and what else is written with
kalfa. The Board is the same one, also while only one of kalfa's two homes has Notes.

kalfa commits these files and, once its sync runs, brings those of the Shared
Projects to the Operator's other machines. A card there shows on the Board like any
other. One that an agent could start, or that a sort could shape, is left to the
machine that it names, and "Start it here" and Sort now take it over. Cards of a
Project that this machine does not have show under its kalfa key.

A file in a Project's folder has no word of another Project, unless both are Shared.
What a card cannot say there, such as what the window showed of another Project,
stays on the machine. A card that would go from a Local Project to a Shared one is
shown whole first, with what stays here, and goes only after the Operator's
Ctrl+Enter ([docs/design.md](design.md#the-cards-on-more-than-one-machine)).

A topic of several Local Projects goes to the other machines when the last of its
cards does, unless its name or what it is about names a Project that stays. Until
then the cards keep it here, and the button at the right end of the line above the
columns names those that the other machines show without it.

What belongs to the machine is in `$XDG_STATE_HOME/booster`, for the user alone:

| File | What it holds |
|---|---|
| `cards/` | Cards and topics in the same form, while kalfa names no folder for them; all of them in an instance that is not main |
| `cards-here.json` | The name of this machine, when Inbox was sorted last, which cards the sorts have read, what came in from an older booster, what the cards' files leave out, and the folders that kalfa named last |
| `cards-waiting.json` | Your changes that kalfa, where it keeps the cards as Notes, has not answered yet; they go to it when it does |
| `cards-starts.json` | Which owner was started for which card of Ready or which session got it, which card waits for another, and from which report one was started; no word of a card but the reason of a wait or of a refused start |
| `cards-holds.json` | Since when the starts are paused, which held card the Operator had start now, and which cards and Tasks keep a place of the two in work; there once something of it was so |
| `card-results.json` | How the Tasks of the cards were closed, so that a card in For you keeps its result after kalfa has archived the Task |
| `cards.json`, `cards-archive.json`, `cards-joined.json` | The cards of a booster that kept them together (such as 7fd4904), which the core reads and never writes |
| `notes.json` | The notes of a booster from before the cards (such as 5a748fe), read and never written too |
| `….before-files`, `notes.json.before-cards` | Each of these, byte for byte, as it was when its cards first came in |

Without kalfa, with one that names no folder for the cards or while it fails, the cards
lie in `cards/` and everything works as ever; they move when kalfa answers. A button at
the right end of the line above the columns says so, and names a file that cannot be
read, which stays as it is.

The first start after the update makes these files from the cards or the notes that
are there. An older booster can be installed again at any time: it finds its files as
it left them and goes on with those, without what was written since. The next start
of the newer one brings in the cards and the notes that are new there. What the older
one changed on a card that had come in before stays in the older one's file.

A booster up to 0.5.0 does not know the pause of the starts, so cards of Ready start while
it runs. The pause is there again with the newer one.

Another instance can have a trial with kalfa's folders by
`booster core -kalfa-places`, which needs an `XDG_DATA_HOME` of its own, so that it
cannot reach the Operator's.
