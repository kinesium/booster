---
title: "booster: the walkthrough"
description: "How an agent shows the Operator the code that agents wrote: a walk that plays by itself like a video, told by a voice, with a drawing and the code beside it, which only a question stops; the reasons, what the trial measured, how to tell that it is used, and what was rejected."
type: design
status: active
topics: [ide, agents, learning]
---

Agents write the code, and the Operator has to know it well enough to say how it
could be better. A diff does not give that: it shows what changed, file by file, and
neither where to begin nor what the agent had in mind. A person who wrote the code
would sit down beside them and show it. The walkthrough is that person.

This is a design with the Operator's yes (2026-12-29). Its statements stand on top of
[its part of the Plan](plan.md#16-the-walkthrough), and its first step is built: a walk
[through the last merged work](window.md#a-walk-through-the-last-merged-work), which plays
in the code room. The questions, the ideas and the voice on every machine are not. It is
drawn in [`design/mockup/walkthrough.html`](../design/mockup/walkthrough.html), a
walk through booster's own core that plays in a browser, there with written sentences
in place of the voice and without answers.

## Why it is told and not written

The design comes from a trial of six days on two real pieces of code, with nothing
built in booster for it. Each round moved further away from text. Explanations in four
levels of detail were still pages to read, and the Operator did not know where to look.
A pointer that moves over a drawing, with one line at a time, was closer. It became
right when it played by itself, since a click after each line asks for a decision that
the Operator has no reason to take. So a walk is a video with one difference: it can be
interrupted at any moment, and the one who tells it knows the code.

A voice then took the text off the screen, and with that the eyes were free for the
drawing and the code. It works only when the walk is written for the ear. The first
voice read out what had been written to be read, and all three complaints about it had
that one cause: gaps between the lines, statements that did not hang together, and too
much on the screen. The voice leads now, and the picture follows it.

## What makes a walk good to hear

One question opens it that the listener would want answered, and the last sentence
closes it. Each sentence grows out of the one before it; when two could change places,
the story is broken there. What one would expect comes before what really happens, and
why before what. It speaks as a calm colleague thinks aloud: short sentences beside long
ones, a question that it answers itself, no names of functions, since the light in the
code shows them.

The words decide how alive it sounds, more than the settings of the voice. The same
voice with spoken in place of written sentences changed its speed and the ends of its
sentences far more than with a higher temperature. Pauses follow the meaning: short
where a thought runs on, longer after a question or a very short sentence, and never
all the same.

A run of an agent writes such a walk in about three minutes. It hears its own text once
as a stranger and corrects it, and a program checks what can be checked: that the lines
and the words in them exist, that what moves fits into the time of its words, and that no
arrow runs behind a box. The trial also compared the words that the recogniser heard with
the text, since a voice made "does it come back" into "doesn't come back"; booster does
not do that yet.

## How a walk is made

The last merged work is the newest commit on the main line of the repository that
changes code; one that changes only docs or drawings is passed over. A click has a
headless run of Claude Code write its walk, Opus at medium effort. The run does not work
in the checkout. It gets a folder of its own with the code before the merge and after it,
the diff, and the record of the work where kalfa has one, and it has only Read, Grep and
Glob there. So a walk is about the code as it was merged, whatever the checkout holds by
then, and nobody's work is in the way.

What it writes is a line of JSON for each beat, so the window can count them as they
come. The walk is kept as one file per merge, with the code that it shows in it, in the
folder `walks` of the state folder. It is written once and plays again at once, also
when the branch is long gone. The Earlier walks of a repository are those of the folder whose
merge its git knows, so nothing else is written down about them.

## The voice

It runs on the Operator's machine with no network, so no word about the code goes to a
speech service. It is Pocket TTS of Kyutai, a model of 100 million parameters that makes
the sound of a walk of four minutes in about half a minute on an M4. With its voices it
takes 250 MB, too much for booster's own download, so it is fetched only when the Operator
wants it. The program is under MIT, the model and most of its voices under CC BY 4.0,
which asks for the names of their makers in the window.

The picture can follow the voice only when the time of each word is known. On macOS 26
the system's own recogniser gives it, offline. Without one the light is up to three and a
half seconds away from its words, so Linux needs one too, and which is not known yet.
Without a voice, or with it off, the same walk shows its sentences.

For now the voice is a folder that is put there by hand, on a Mac:
`~/.local/share/booster/voice`, or `booster/voice` in `XDG_DATA_HOME`. It holds the program
`pocket-tts`, the model as `model.safetensors`, `english.yaml`, `tokenizer.json`, a file
for each voice in `voices/`, and `hear`, the recogniser, built from
[its source](../internal/voice/hear/hear.swift) with `swiftc`. The core offers a voice only
when all of the model is there, and runs both programs through `sandbox-exec`, which denies
them the network. It gives the program the model and the tokenizer of that folder, whatever
paths `english.yaml` names, so the folder can be moved. The sound of each part is made once
and kept beside the walks. When a voice fails, the walk goes on without it and says why
under its title.

A part is one sound, so that it is told in one breath, and nothing of it plays before all
of it is made: five seconds for a sentence and up to a minute for a long first part on a
Mac where many agents work. So the sound is made before it is asked for. The voice that
was chosen last says a walk as soon as it is written, and the walk is ready once its first
part is. Another voice that is chosen while it plays takes over when it can say that part,
and one that is left is no longer made.

## How to tell that it is used

It is used when the Operator, within two weeks after ideas can become cards, watched
three walks to the end on their own choice, and one idea from a walk became a card.
Otherwise nothing more is built, and the question is why. An earlier tool with the same
aim was built to the end and then not used on real work.

## Rejected

- **Text in levels of detail**, a tree of intents and a guided tour with a button for
  each step: they are read, and the wish was to be shown.
- **The session that wrote the code tells the walk.** It is often gone or at work, and
  its context is full of the way there. A new read-only run gets the change, the record
  of the work and the code as it is.
- **An agent that asks what to show next.** One who does not know the code cannot say.
  At a pause it offers one question that is worth asking, and one key asks it.
- **A walk made after each merge.** It costs a run on the subscription, and most would
  never be watched. A click makes it.
- **A speech service on the network**, which would hear what is said about private code
  and is paid by use, and **the voices of macOS**, which sound like a machine.
