<p align="center"><img src="packaging/booster.svg" width="116" alt="booster's logo: a jellyfish of clear glass with a light in it"></p>

<h1 align="center">booster</h1>

<p align="center"><b>An IDE for working with many coding agents at once.</b><br>
Every agent runs in a real terminal. One place shows which of them needs you,<br>and the code that they wrote is one key away.</p>

<p align="center"><a href="#try-it">Try it</a> · <a href="docs/window.md">How it works</a> · <a href="#documentation">Documentation</a> · <a href="docs/development.md">Development</a></p>

https://github.com/user-attachments/assets/0fe47904-5a73-479d-9e0a-03f67bdcf4ee

<p align="center"><sub>One piece of work, from the idea to the result. The agents in the film are stand-ins at invented work, as in <code>make demo</code>.</sub></p>

booster hosts [Claude Code](https://code.claude.com/docs), [pi](https://www.npmjs.com/package/@earendil-works/pi-coding-agent) and [castro](https://github.com/kinesium/castro) in full terminals, so an agent is the program you know, with your own login and your own settings. Around the terminals stands what one person needs to work with ten of them: who started whom, who waits for an answer, what is done, and what changed in the code.

## What it does

- **Ideas become work.** A note is written anywhere with Ctrl+Shift+N and becomes a card on [the Board](docs/board.md). A card that you move to Ready goes to an agent, which starts a worker for it in a git worktree of its own.
- **One picture of all agents.** [The tree and the map](docs/window.md#the-agents-tree) show who started whom, what each one does now, and what one agent asked of another.
- **You know who needs you.** The island at the top opens with the question, a notification comes when you are elsewhere, and Ctrl+Shift+J goes from one waiting agent to the next.
- **The code beside the agents.** One key turns to [the code room](docs/window.md#the-code-room): the files of that checkout in an editor with language servers, and a review of each change since the branch left main.
- **What was merged is shown to you.** An agent makes [a walk](docs/window.md#a-walk-through-the-last-merged-work) through the last merged work that plays like a video: a drawing that moves, the code beside it, and on a Mac a voice that tells it, with no network.
- **Agents live on.** The sessions run in a [core](docs/command-line.md#the-core) of their own: the window closes and they work on, and after a restart each comes back in its conversation.
- **Everything can be found.** Shift twice searches Projects, sessions, cards, files, settings, and what the agents said.
- **Two machines, one desk.** Work that a session on the [other machine](docs/machines.md) holds goes on here with one click.
- **Six themes** of glass, each for the window, the terminals and the editor, and your own as a file.

## Try it

On Linux (x86-64; built and used on Ubuntu 22.04), the newest [release](https://github.com/kinesium/booster/releases/latest) is two lines away:

```sh
curl -fL https://github.com/kinesium/booster/releases/latest/download/booster-linux-amd64.tar.gz | tar -xz
./booster install ~/.local/bin/booster
```

It needs `libwebkit2gtk-4.1-0` and `ripgrep`. A Mac (Apple silicon) has [its own lines](docs/install.md#a-release). From then on booster [updates itself](docs/command-line.md#an-update) while you are away, or at a click, and the agents work on. At the first start, [the setup](docs/install.md#the-setup) leads to the first agent.

To look at it first, `make demo` in a clone opens the window with stand-in agents; it needs no agent and no account, but [the tools of the build](docs/install.md#from-the-source).

**With and without kalfa.** Sessions, shells, the code room, the review and the notes work on their own. Agents that start workers, the cards that go to them, the Overview and the work on two machines come from [kalfa](https://github.com/kinesium/kalfa), a toolset for work with agents across many projects.

## Documentation

| Page | What it tells |
|---|---|
| [Install](docs/install.md) | Linux and macOS, updates, the first setup |
| [The window](docs/window.md) | The island, the tree and the map, the two rooms, search, settings and themes |
| [The keys](docs/keys.md) | Every key, on Linux and on macOS |
| [The Board](docs/board.md) | Notes, cards, and how a card gets to an agent and back |
| [Agents and sessions](docs/agents.md) | Main sessions, questions, prompts and results that wait, past sessions |
| [Several machines](docs/machines.md) | The memory sync, and the work of the other machine |
| [The core and the command line](docs/command-line.md) | What `booster` does in a shell, for you and for agents, and what the core keeps |
| [Development](docs/development.md) | The code, the checks, the known gaps, and the pages on the design |

## Where it stands

booster is young. One person builds it, with the agents that run in it, and uses it every day. Things change without notice.

[MIT](LICENSE)
