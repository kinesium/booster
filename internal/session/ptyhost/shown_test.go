package ptyhost

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/session"
)

// What the Operator is shown of an idle agent, that it asks in its last text or
// that a background task still runs, must change nothing for the prompts and
// the closes: they go by what its program does.

const mergeIt = "Shall I merge it?"

func shownOf(t *testing.T, h *Host, id string) agentstate.Shown {
	t.Helper()
	s := infoOf(t, h, id)
	if s.Shown == nil {
		t.Fatalf("nothing is shown of session %s: %+v", id, s)
	}
	return *s.Shown
}

// shows checks what the Operator is shown of the agent beside what its program
// does.
func shows(t *testing.T, h *Host, id string, shown, does agentstate.State, question string) {
	t.Helper()
	if got := shownOf(t, h, id); got.State != shown || got.Question != question || stateOf(t, h, id) != does {
		t.Fatalf("shown %+v of an agent that is %s, want %s (%q) of one that is %s", got, stateOf(t, h, id), shown, question, does)
	}
}

// restsWith ends a turn with a question, or with a background task that runs.
var restsWith = map[string]agentstate.Report{
	"a question":        {Event: agentstate.Finished, Text: "It is done.\n\n" + mergeIt},
	"a background task": {Event: agentstate.Finished, Background: 1, Programs: 1},
}

// TestAPromptReachesAnAgentThatOnlyShowsMore: a prompt of kalfa's, one that is
// typed now or never, and a card, which goes as a prompt with a key.
func TestAPromptReachesAnAgentThatOnlyShowsMore(t *testing.T) {
	for what, end := range restsWith {
		t.Run(what, func(t *testing.T) {
			d := newDesk(t, kindBoxed)
			for _, prompt := range []session.Prompt{
				{Text: "kalfa worker result", Submit: true, WhenIdle: true},
				{Text: "now or never", Submit: true, IfReady: true},
				{Text: "kalfa card", Submit: true, WhenIdle: true, Key: "card"},
			} {
				d.report(agentstate.Prompted)
				report(t, d.h, d.id, end)
				if got := shownOf(t, d.h, d.id).State; got == agentstate.Idle {
					t.Fatalf("an agent with %s is shown %s", what, got)
				}
				time.Sleep(2 * fastTiming.quiet)
				got, err := d.h.Prompt(d.id, prompt)
				if err != nil || got.NotReady != "" || got.Queued && prompt.Key == "" {
					t.Fatalf("%q: %+v, %v; want it typed at once", prompt.Text, got, err)
				}
				d.shows("sent: " + prompt.Text + "\n")
			}
		})
	}
}

func TestACloseGoesByTheProgram(t *testing.T) {
	h, id, _ := deliveryHost(t, fastTiming)
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	report(t, h, id, restsWith["a question"])
	shows(t, h, id, agentstate.Waiting, agentstate.Idle, mergeIt)
	time.Sleep(2 * fastTiming.quiet)
	if closeWhenIdle(t, h, id).Queued || !ends(t, h, id) {
		t.Fatal("a question in the last text holds the close")
	}

	h, id, _ = deliveryHost(t, fastTiming)
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	report(t, h, id, restsWith["a background task"])
	time.Sleep(2 * fastTiming.quiet)
	if !closeWhenIdle(t, h, id).Queued || !runsOn(t, h, id) {
		t.Fatal("a background task does not hold the close")
	}
}

// TestOnlyTheOperatorAnswers: a question stays through the turn of a prompt
// that the core typed, and goes with the Operator's.
func TestOnlyTheOperatorAnswers(t *testing.T) {
	d := newDesk(t, kindBoxed)
	d.report(agentstate.Prompted)
	report(t, d.h, d.id, restsWith["a question"])
	shows(t, d.h, d.id, agentstate.Waiting, agentstate.Idle, mergeIt)
	time.Sleep(2 * fastTiming.quiet)

	send(t, d.h, d.id, "a result")
	d.shows("sent: a result\n")
	d.report(agentstate.Prompted)
	shows(t, d.h, d.id, agentstate.Waiting, agentstate.Working, mergeIt)
	report(t, d.h, d.id, agentstate.Report{Event: agentstate.Finished, Text: "Noted."})
	shows(t, d.h, d.id, agentstate.Waiting, agentstate.Idle, mergeIt)

	d.keys("yes")
	d.shows("❯ yes")
	shows(t, d.h, d.id, agentstate.Waiting, agentstate.Idle, mergeIt)
	d.keys("\r")
	d.shows("sent: yes\n")
	d.report(agentstate.Prompted)
	shows(t, d.h, d.id, agentstate.Working, agentstate.Working, "")
}

func TestAQuestionThatNeedsNoAnswer(t *testing.T) {
	h, id, _ := deliveryHost(t, fastTiming)
	if err := h.DropQuestion(id); !errors.Is(err, session.ErrNoQuestion) {
		t.Errorf("an agent that asks nothing: %v, want %v", err, session.ErrNoQuestion)
	}
	report(t, h, id, restsWith["a question"])
	if err := h.DropQuestion(id); err != nil {
		t.Fatal(err)
	}
	shows(t, h, id, agentstate.Idle, agentstate.Idle, "")
	if err := h.DropQuestion("none"); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("no session: %v, want %v", err, session.ErrNoSession)
	}
	shell := create(t, h, kindShell, t.TempDir())
	if err := h.DropQuestion(shell.ID); !errors.Is(err, session.ErrNoQuestion) || shell.Shown != nil {
		t.Errorf("a shell: %v, shown %+v", err, shell.Shown)
	}
}

func TestAQuestionThatWasAnsweredElsewhere(t *testing.T) {
	h, id, _ := deliveryHost(t, fastTiming)
	report(t, h, id, restsWith["a question"])
	if err := h.Settle(id, time.Now()); err != nil {
		t.Fatal(err)
	}
	shows(t, h, id, agentstate.Idle, agentstate.Idle, "")
	if err := h.Settle("none", time.Now()); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("no session: %v, want %v", err, session.ErrNoSession)
	}
	if err := h.Settle(create(t, h, kindShell, t.TempDir()).ID, time.Now()); !errors.Is(err, session.ErrNoQuestion) {
		t.Errorf("a shell: %v, want %v", err, session.ErrNoQuestion)
	}
}

func TestAQuestionComesBack(t *testing.T) {
	h, id, _ := deliveryHost(t, fastTiming)
	report(t, h, id, restsWith["a question"])
	list := h.List()
	i := slices.IndexFunc(list, func(s session.Info) bool { return s.ID == id })
	asked := agentstate.Question{Text: list[i].Shown.Question, Asked: list[i].Shown.Since}
	if err := h.DropQuestion(id); err != nil {
		t.Fatal(err)
	}
	if err := h.AskAgain(id, asked); err != nil {
		t.Fatal(err)
	}
	shows(t, h, id, agentstate.Waiting, agentstate.Idle, asked.Text)
	if again := h.List()[i].Shown.Since; !again.Equal(asked.Asked) {
		t.Errorf("asked at %v, want %v", again, asked.Asked)
	}
	if err := h.AskAgain("none", asked); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("no session: %v, want %v", err, session.ErrNoSession)
	}
	shell := create(t, h, kindShell, t.TempDir())
	if err := h.AskAgain(shell.ID, asked); !errors.Is(err, session.ErrNoQuestion) {
		t.Errorf("a shell: %v, want %v", err, session.ErrNoQuestion)
	}
}

// TestNoQuestionWhileACloseWaits: a worker that closed its Task ends with its
// turn, so nobody can answer it; a prompt that keeps it open makes the question
// count again.
func TestNoQuestionWhileACloseWaits(t *testing.T) {
	h, id, _ := deliveryHost(t, fastTiming)
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	closeWhenIdle(t, h, id)
	report(t, h, id, agentstate.Report{Event: agentstate.Finished, Text: mergeIt, Background: 1})
	shows(t, h, id, agentstate.Working, agentstate.Idle, "")
	if _, err := h.Prompt(id, session.Prompt{Text: "stay", KeepOpen: true}); err != nil {
		t.Fatal(err)
	}
	shows(t, h, id, agentstate.Waiting, agentstate.Idle, mergeIt)
}

func TestAQuestionOutlivesTheCore(t *testing.T) {
	o := restoreOptions(t)
	first := New(o)
	id := create(t, first, kindAgent, t.TempDir()).ID
	answered := create(t, first, kindAgent, t.TempDir()).ID
	for _, id := range []string{id, answered} {
		report(t, first, id, agentstate.Report{Event: agentstate.Started})
		report(t, first, id, restsWith["a question"])
	}
	report(t, first, answered, agentstate.Report{Event: agentstate.Prompted})
	asked := shownOf(t, first, id).Since
	first.Shutdown()

	next := New(o)
	t.Cleanup(next.Shutdown)
	if _, errs := next.Restore(); len(errs) != 0 {
		t.Fatal(errs)
	}
	shows(t, next, id, agentstate.Waiting, agentstate.Starting, mergeIt)
	if got := shownOf(t, next, id).Since; !got.Equal(asked) {
		t.Errorf("the question is shown since %s, want %s", got, asked)
	}
	report(t, next, id, agentstate.Report{Event: agentstate.Started})
	shows(t, next, id, agentstate.Waiting, agentstate.Idle, mergeIt)
	shows(t, next, answered, agentstate.Starting, agentstate.Starting, "")
}

// TestAnOpenDialogOutlivesTheCore: the dialog ends with its program, and the
// next core shows its question until the Operator answers. One that they
// answered, or ended with Esc, does not come back. The list is saved at once,
// since a laptop that loses its power does not shut its core down.
func TestAnOpenDialogOutlivesTheCore(t *testing.T) {
	const boat = "Which colour for the boat?"
	for name, end := range map[string]func(first *Host, saved func() string){
		"a shutdown": func(first *Host, _ func() string) { first.Shutdown() },
		"a crash": func(_ *Host, saved func() string) {
			eventually(t, "the list has the one open question", func() bool { return strings.Count(saved(), boat) == 1 })
		},
	} {
		t.Run(name, func(t *testing.T) {
			o := titledOptions(t)
			first := New(o)
			t.Cleanup(first.Shutdown)
			ids := map[string]string{"": "", "w": "", "\x1b": ""} // by the key that ends the dialog, "" for the open one
			for key := range ids {
				id := create(t, first, kindTitled, t.TempDir()).ID
				ids[key] = id
				eventually(t, "the program runs", func() bool { return stateOf(t, first, id) == agentstate.Idle })
				report(t, first, id, agentstate.Report{Event: agentstate.Asked, Detail: "AskUserQuestion", Text: boat})
				shows(t, first, id, agentstate.Waiting, agentstate.Waiting, "")
				if key != "" {
					if err := first.Write(id, []byte(key)); err != nil {
						t.Fatal(err)
					}
					eventually(t, "the dialog ended", func() bool { return stateOf(t, first, id) != agentstate.Waiting })
				}
			}
			asked := shownOf(t, first, ids[""]).Since
			end(first, func() string { return readFile(t, o.StateFile) })

			again := o // the first core may still write its own
			again.StateFile = filepath.Join(t.TempDir(), "sessions.json")
			if err := os.WriteFile(again.StateFile, []byte(readFile(t, o.StateFile)), 0o600); err != nil {
				t.Fatal(err)
			}
			next := New(again)
			t.Cleanup(next.Shutdown)
			if _, errs := next.Restore(); len(errs) != 0 {
				t.Fatal(errs)
			}
			for key, id := range ids {
				report(t, next, id, agentstate.Report{Event: agentstate.Started})
				eventually(t, "the program is back", func() bool { return stateOf(t, next, id) == agentstate.Idle })
				if key != "" {
					shows(t, next, id, agentstate.Idle, agentstate.Idle, "")
				}
			}
			id := ids[""]
			shows(t, next, id, agentstate.Waiting, agentstate.Idle, boat)
			if got := shownOf(t, next, id).Since; got.Sub(asked).Abs() > time.Second { // the title and the hook are two moments
				t.Errorf("the question is shown since %s, want %s", got, asked)
			}
			report(t, next, id, agentstate.Report{Event: agentstate.Prompted})
			if got := shownOf(t, next, id); got.Question != "" || got.State == agentstate.Waiting {
				t.Errorf("after the Operator's prompt it is shown %+v", got)
			}
		})
	}
}

// TestARestartOfTheProgramKeepsItsQuestion: the same core ends the program with
// the dialog open and starts it again.
func TestARestartOfTheProgramKeepsItsQuestion(t *testing.T) {
	h := New(titledOptions(t))
	defer h.Shutdown()
	id := create(t, h, kindTitled, t.TempDir()).ID
	eventually(t, "the program runs", func() bool { return stateOf(t, h, id) == agentstate.Idle })
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	report(t, h, id, agentstate.Report{Event: agentstate.Asked, Detail: "AskUserQuestion", Text: mergeIt})
	h.RestartAgents(true)
	eventually(t, "the program is back, and its question stands", func() bool {
		return stateOf(t, h, id) == agentstate.Idle && shownOf(t, h, id).Question == mergeIt
	})
}

// TestASavedListHasNoOtherTextOfTheAgent: its last text may be long and is
// nobody's business; the question alone is kept.
func TestASavedListHasNoOtherTextOfTheAgent(t *testing.T) {
	h, id, _ := deliveryHost(t, fastTiming)
	report(t, h, id, agentstate.Report{Event: agentstate.Finished, Text: "The key is under the mat.\n\n" + mergeIt})
	saved := readFile(t, h.opts.StateFile)
	if !strings.Contains(saved, mergeIt) || strings.Contains(saved, "under the mat") {
		t.Errorf("the saved list:\n%s", saved)
	}
}
