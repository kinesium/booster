# Install

booster runs on Linux and on macOS; what differs on a Mac is in [macOS](#macos). It is
installed from a release or built from its source. The core runs ripgrep (`rg`) for the
files of Search Everywhere and for find in files; without it, those two say so and the
rest works.

## A release

A [release](https://github.com/kinesium/booster/releases/latest) has booster for Linux
on x86-64 and for macOS on Apple silicon.

On Linux it needs glibc 2.35 or newer, as in Ubuntu 22.04, and GTK3 and WebKitGTK 4.1
(on Ubuntu `sudo apt install libwebkit2gtk-4.1-0 ripgrep`):

```sh
curl -fL https://github.com/kinesium/booster/releases/latest/download/booster-linux-amd64.tar.gz | tar -xz
./booster install ~/.local/bin/booster && rm booster
```

The install also writes the desktop entry and its icons, so booster is among the apps of
the desktop. `~/.local/bin` has to be on the `PATH` for the command `booster`; Ubuntu
adds the folder at the next login once it is there.

On a Mac the app goes into `~/Applications`, and the command is a script that starts the
program inside it:

```sh
curl -fL https://github.com/kinesium/booster/releases/latest/download/booster-darwin-arm64.tar.gz | tar -xz
./booster.app/Contents/MacOS/booster install ~/Applications/booster.app && rm -r booster.app
mkdir -p ~/.local/bin
printf '#!/bin/sh\nexec "%s" "$@"\n' ~/Applications/booster.app/Contents/MacOS/booster > ~/.local/bin/booster
chmod 755 ~/.local/bin/booster
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile   # once: macOS does not have this folder on the PATH
```

The download has to be the one of `curl`. A browser marks what it gets, and macOS then
refuses the app, which has no signature of an Apple Developer account.

An update comes by itself while nobody is at the window, or at once by a click there or
by `booster update`: the agents and the commands in the sessions run on, and
`booster update -back` goes back to the version before
([An update](command-line.md#an-update)).

## From the source

The build needs Go 1.26, Node 24 and, on Ubuntu 22.04, the GTK3 and WebKitGTK 4.1 headers
(`libgtk-3-dev libwebkit2gtk-4.1-dev`): Wails' default GTK4 backend needs GTK 4.10 or
later. What a Mac needs is in [macOS](#macos).

```sh
make            # bin/booster, the dev instance: the page built and embedded, the GTK3 window
make install    # ~/.local/bin/booster, the main instance: the daily booster, with its desktop entry (on macOS also an app)
make check      # gofmt, go vet, the race tests and the page's tests (Vitest)
make demo       # the window with stand-in agents at invented work, beside the daily booster; they ask, start a worker and finish by themselves, or on a typed word, the memory sync comes to each of its states, and it all ends when the window closes
```

After a build, `node frontend/scripts/demo.mjs --name "harbour fix"` opens the same window
with that name in its title bar in place of `booster`, so that several can be told apart. A
name has at most 24 characters, and a short one leaves the switch beside it in view while the
island is open. An agent that opens one for the Operator gives it the name or the short id of
its work.

`git pull` and `make install` are an update too, and nothing in the sessions ends.
`booster update` puts the newest release in the place of such a build. With
`booster follow dev` the machine does the same as these two by itself, for each good commit
of `develop` ([The builds of develop](command-line.md#the-builds-of-develop)).

## macOS

The build needs Xcode's command line tools (clang, git, make and codesign), Go
1.26 or later, Node 24 or later, and ripgrep:

```sh
xcode-select --install
brew install go node ripgrep
```

Then, from a clone of this repository:

```sh
make install    # ~/Applications/booster.app, and the command ~/.local/bin/booster
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile   # once: macOS does not have this folder on the PATH
```

booster opens from Spotlight, from Finder or with `booster` in a new terminal.
An update is the same here: the install of a release, `booster update`, the way back and
a version that fell in its trial were seen on a Mac with shells at work. A release that
came by itself was seen there with a window open: the window was connected to the new
version within three seconds, and the programs of all sessions ran on. A booster from
before the takeover needs `booster stop` once after the install, and `booster update -back`
goes back to it only while no core runs.

The app is signed ad hoc, which needs no Apple Developer account: macOS stops such an app
when a browser downloaded it. The
signature names the exact build, so after an update macOS may ask again whether
booster may read a folder such as Documents. `make install` replaces the whole
app, and the command is a small script, since a program started through a link
does not know that it is in an app. CI has no Mac:
`make check build` runs on one once per release ([Development](development.md)), on Apple
silicon; other Macs are not tested. The check of the installed app
(`packaging/macos/check-app.sh`) is run by hand, on a Mac where booster and Claude
Code were never used: it presses real keys, clicks a notification and quits with
Cmd+Q.

What differs from Linux:

- The core is a process of its own session, not a service. It and its sessions
  live on when the window closes, when the app quits and when the terminal that
  started it closes; a restart of the Mac ends them, and the next window starts
  the sessions again.
- The folders are the same as on Linux, `~/.config/booster` and
  `~/.local/state/booster`, not `~/Library`. An app does not see a variable that
  only a shell's start-up file sets, so with `XDG_CONFIG_HOME` or
  `XDG_STATE_HOME` in `~/.zshrc` the app and the command would use different
  folders.
- The `PATH` of the sessions is the login shell's, as for any core that no
  terminal started, so `claude`, `pi`, `castro`, `kalfa` and `node` must be on it.
- Cmd stands where Linux has Ctrl, and a Ctrl key goes to the program; the tables
  of the keys have a column for each system. F4 and F7 need Fn on a keyboard whose top row sets
  the brightness and the sound. Option and the mouse select text in a program
  that takes the mouse itself, as Claude Code does, and Cmd and a click open a
  link.
- macOS asks once whether booster may show notifications, at the first start of
  the core. Until the answer, and after a no, a crossed-out bell stands
  at the foot of the left side, and a click on it opens the settings that change it. They come
  from the installed app only, not from a `make build`. The permission stays
  after an update.
- Cmd+Q, Quit in the Dock and a logout save the files with edits, as closing the
  window does.
- The watch of a folder opens each file in it, so a very large folder in the
  code room is shown but not watched, and `core.log` says so.

## The setup

The setup leads a new user to a first agent session: the tools, the Projects, the
repositories of kalfa's Agents that are not here, when there are some, an Agent for a
Project, kalfa's Modules, and a session. The two steps of kalfa show once kalfa is
found. It opens by itself while the instance has no Projects and the setup was
neither finished nor put away, and "Set up booster" in Search Everywhere opens it
at any time. Esc leaves it as it is.

The core reads each step's state from the machine whenever the page asks: when it
opens, when a Project, an offer or a session comes, and when the window gets the
focus back. While a tool is missing the page looks every four seconds, and asks the
login shell for its `PATH` too: at each look for a tool in `~/.local/bin` that is
outside the `PATH`, else at each fifth. A tick is stored nowhere, so a step whose Project is removed is open again. Only what the user
said is kept, in `setup.json` in the state folder: the steps that they skipped, and
that the setup is finished or put away.

The tools are git, Claude Code, kalfa, ripgrep, gh, pi and castro, looked up on the `PATH` that
the sessions get. git and one of the three agents are needed. booster installs none: for
a missing one the page has a command for this system to copy, and for one that lies in
`~/.local/bin` outside the `PATH` the command that adds the folder, for later shells
and for the one that runs it. The first session of a Project that has an Agent is the
main session of that Agent.

`GET /api/setup` gives the steps and the tools, with `?renew=1` after a look at the
login shell's `PATH`, and `GET /api/setup/first` says whether the window begins with
the setup. `POST /api/setup/skip` and `/api/setup/end` are only for the window.

A new step needs an entry in `steps` (`internal/setup/setup.go`) that says when it
applies and when it is done, its words in `stepWords` (`frontend/src/setup.ts`) and
its controls in `stepBodies` (`frontend/src/SetupPage.tsx`). A page that does not know
a step leaves it out.
