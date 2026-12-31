# Several machines

kalfa's memory, and the cards with it, can travel between machines. booster starts
that sync, says how the machines stand, and goes on with the work of the other one.

## The memory sync

On machines that share kalfa's memory (`kalfa sync init`), booster starts the sync by
itself: when its core starts, when the machine wakes, when the network comes back, when
you come to the window or open the sync, after you change a card, every two minutes while
a window is open, and before the machine sleeps. Within 20 seconds after a run your look
waits for the end of that time. Each run also takes unfinished code. A run that
fails comes again after a short wait that grows. It needs a kalfa that has
`kalfa sync run`; without that, or without `kalfa sync init`, booster starts no sync.

The sign at the left of the island says how the machines stand. A click on it says more, or
opens [the work of the other machine](#continue-here) while there is some, whose list has a
line on the sync that leads to the rest:

| The sign | What it means |
|---|---|
| Two lights on a whole thread | In step. A light goes along the thread while a sync runs. |
| A thread of dots, and one light out | Something waits for the next sync, the remote does not answer, or kalfa has not answered yet. It goes on by itself. |
| The light at the right in blue | Work of the other machine can go on here. A click on the sign lists it. |
| An amber knot on the thread | The sync stands still, and needs you. |
| An open ring at the right | The kalfa of the other machine is too old. booster there has the click that updates it. |
| A number at the left | That many checkouts have code that stays here. The list has the reason of each. |

When the sync needs you, the island opens once and says what stops it. Where no window has
the focus, a desktop notification does. Two of these have a click. **Update kalfa** brings
kalfa's checkout to its newest main and builds it. It says why when it cannot, as with
changes in that checkout or another branch than main. **Join them** starts an agent that
shows you both texts where two machines changed the same one, and asks which words stay. For
the rest the island has kalfa's reason and what to do.

The sleep waits until the run before it ends, 20 seconds at the most. On Linux booster
holds the lid for that: after you close it, the machine sleeps once the run has ended. A
sleep from the menu gets less time (5 seconds, unless `InhibitDelayMaxSec` in
`logind.conf` says more), and with NetworkManager the Wi-Fi is off before that run can
use it, so there the other runs do the work.

[design.md](design.md#the-memory-sync) has the rules, and what `GET /api/sync`
says.

Another instance than the main one starts no sync and brings no kalfa up to date.
`booster core -syncs` and `-kalfa-first 5m` turn them on for a trial, with an
`XDG_DATA_HOME` of its own. A copy of a Shared home still has its remote: take that off the
copy first, or the trial sends to your real one. No sleep waits for a trial, unless
`DBUS_SYSTEM_BUS_ADDRESS` names a system bus of its own.

### kalfa comes first

A machine whose kalfa follows its own `develop` (`kalfa setup update`) has the newest kalfa
before its memory is synced. When booster starts, when the machine wakes and when the network
comes back, booster has kalfa bring itself up to date, then syncs, and then looks for a new
version of itself. The sync waits five minutes at most. It comes with the kalfa that is live
when the new one does not hold, when GitHub does not answer, or when the build takes longer.
Until then the window shows the memory as it was before, also when you go to the window or
change a card. A click on the sign of the sync waits for nothing, and neither does the run
before a sleep.

While a window is open booster asks kalfa each minute too, and every ten minutes with none.
No sync waits for that.
**Update kalfa** has such a kalfa look at once, since there is no checkout to bring to main.
On a machine whose kalfa follows its releases, or is too old for this, nothing changes.

The island says three things of it, once each: what keeps kalfa from its update, with the way
out; a new kalfa that did not hold, with the reason; and what a new kalfa changed in the
settings of your coding agents. **Settings, Updates** has the kalfa that runs, a look at once,
and **Go back to …**, which works also when the kalfa that runs gives no answer. The commit
that you left does not come again by itself. For a try of a branch of kalfa the button is
**End the try**.

## Continue here

Work that a session on your other machine holds goes on here with one click. The list
shows each piece of it, as new as the last sync, with what you have to know before the
click: when that machine was last heard of, whether a session was in work on it then,
which commits and changed files come, and how many files stay there. "Continue here"
brings the code into a worktree, moves the Task to this machine and starts a session on
it, or goes on in the one that had it before. An orchestrator comes first, and its agent
then brings its parts. Where both machines committed on the branch, the button is "Show
how to join them": one click gives the git command that joins the two, and once you ran
it the next click goes on. A click can take two minutes, also with the list closed; when
it is refused, the reason stands beside the work and the same click tries again. The list
opens from the sign at the left of the island, and from Search Everywhere as "Continue
here with the work of another machine". While this machine can take nothing in, one line
above it says why, with the way out, such as "Update kalfa".

Files that you edited by hand there, with no Task, stand below that work, each branch in a
row of its own: how much is there and not here, how old it is, and the command that brings
it into a checkout here, with a button that copies it. It needs a kalfa whose `kalfa agents
continue --json` tells of such code.

A session whose work the other machine has now keeps its row in the Agents tree with
that machine's name, and a strip under its terminal says that what you type there is no
part of the work any more. It needs a kalfa that has `kalfa agents continue`.
[design.md](design.md#continue-here) has the rules.

`node frontend/scripts/continue-here-run.mjs <empty folder> <kalfa.mjs>` shows all of
this in headless Chrome after `make build`, with two machines in that folder: a core and
the real kalfa on each, and stand-ins for Claude Code and for the way to GitHub. The
folder needs a short path, as for the setup's run. It takes a minute and a half, since it
waits out the 20 seconds after a run; with `timer` at the end nobody comes to a window,
and it takes some minutes. With `both` it is another run of half a minute: both machines
commit on the branch, and the command that the window gives joins the two. With `code` it
is one of ten seconds: a file is edited by hand on the one machine, and the command from the
other one's window brings it there.

## Repositories that are not here

kalfa's Agent registry travels with its memory to the Operator's other machines,
and the Project list does not. So on a second machine the Agents are there and
their repositories are not, and a request to such an Agent waits. booster
compares the registry as the core read it last with the kalfa keys of the
Projects. While a repository of an Agent has no Project, the Agents tree and the
Projects view end with a line, "Clone or add 2 missing repositories". It opens their marks,
as does the Agent whose repository is missing, Switch Project for a name that only
an offer has, the empty room while there are no Projects, and "Clone or add
repositories of your Agents that are not here" in Search Everywhere. Without kalfa, with an older one that names no Agents or with an
empty registry there is nothing to see.

The arrows pick a repository, and a line says what Enter does before anything
changes. A checkout of it that lies beside the other Projects is added, whatever
its folder is called. Otherwise `git clone` brings it: the line names the address
and the folder, the field above it (Tab goes there) changes the folder, and SSH or HTTPS is at first the
way that the other Projects of that host are reached. The folder must be a new
one. The clone runs in the core without a terminal, so git and ssh cannot ask for
anything: a host that is not known yet, or a key with a passphrase that no agent
holds, ends it, and the window shows git's reason. Stop ends it too. Either way
nothing of it is left. A repository that was brought is a Project like any other,
so kalfa finds it at its next nudge and a request that waited goes on.

Several come in one yes: tick them with Alt+T or at the corner of the mark, or Tick all.
Three clones run at one time and the others wait. A mark fills as its clone goes on, and
one that failed has a cross and says why when it is chosen; it stops no other.

Put away takes an offer out of the line on this machine, and Take back returns
it; the ones put away are in `offers.json` in the state folder. Only the window
can take an offer, stop a clone or put one away: on the core's Unix socket, where
the agents are, these requests get a 403, while `GET /api/offers/plan?key=` only
tells what a yes would do. A key in the registry that is not a plain
host/owner/name is never offered.
