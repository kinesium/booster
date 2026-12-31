package ptyhost

import (
	"errors"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/session"
)

type asking struct {
	t     *testing.T
	h     *Host
	id    string
	a     session.Attachment
	stale chan string
}

func newAsking(t *testing.T) asking {
	t.Helper()
	o := restoreOptions(t)
	o.timing = fastTiming
	stale := make(chan string, 4)
	o.OnStaleAnswer = func(_ session.Info, answer string) { stale <- answer }
	h := New(o)
	t.Cleanup(h.Shutdown)
	id := create(t, h, kindAgent, t.TempDir()).ID
	a := waitSnapshot(t, h, id, "args:")
	t.Cleanup(a.Detach)
	return asking{t, h, id, a, stale}
}

func (s asking) does(e agentstate.Event, text string) {
	s.t.Helper()
	report(s.t, s.h, s.id, agentstate.Report{Event: e, Text: text})
}

func (s asking) question() agentstate.Question {
	s.t.Helper()
	shown := infoOf(s.t, s.h, s.id).Shown
	return agentstate.Question{Text: shown.Question, Asked: shown.Since}
}

func (s asking) answers(text string, q agentstate.Question) (session.Delivery, error) {
	return s.h.Prompt(s.id, session.Prompt{Text: text, Submit: true, WhenIdle: true, Operator: true, Answers: q})
}

func TestAnAnswerReachesTheAgentAndEndsItsQuestion(t *testing.T) {
	s := newAsking(t)
	s.does(agentstate.Finished, "Merge it?")
	time.Sleep(2 * fastTiming.quiet)
	if _, err := s.answers("yes", s.question()); err != nil {
		t.Fatal(err)
	}
	readUntil(t, s.a, "yes")
	s.does(agentstate.Prompted, "")
	s.does(agentstate.Finished, "Merged.")
	if q := s.question(); q.Text != "" {
		t.Errorf("after the answer it still asks %q", q.Text)
	}
}

func TestAnAnswerEndsTheQuestionAlsoAfterAPromptThatBeganNoTurn(t *testing.T) {
	s := newAsking(t)
	s.does(agentstate.Finished, "Merge it?")
	time.Sleep(2 * fastTiming.quiet)
	if _, err := s.h.Prompt(s.id, session.Prompt{Text: "news", Submit: true}); err != nil {
		t.Fatal(err)
	}
	readUntil(t, s.a, "news")
	if err := s.h.on(s.id, func(p *ptySession) error {
		return p.typePrompt(waitingPrompt{text: "yes", submit: true, answers: s.question()})
	}); err != nil {
		t.Fatal(err)
	}
	s.does(agentstate.Prompted, "")
	if q := s.question(); q.Text != "" {
		t.Errorf("the answer counts as a prompt of the core's: it still asks %q", q.Text)
	}
}

func TestAnAnswerToAnotherQuestionIsNotGiven(t *testing.T) {
	s := newAsking(t)
	s.does(agentstate.Finished, "Merge it?")
	merge := s.question()
	s.does(agentstate.Prompted, "")
	s.does(agentstate.Finished, "Delete the branch?")
	time.Sleep(2 * fastTiming.quiet)
	if _, err := s.answers("yes", merge); !errors.Is(err, session.ErrOtherQuestion) {
		t.Errorf("an answer to the question before: %v", err)
	}
	again := s.question()
	again.Asked = again.Asked.Add(-time.Second)
	if _, err := s.answers("yes", again); !errors.Is(err, session.ErrOtherQuestion) {
		t.Errorf("an answer to the same words from before: %v", err)
	}
	notTyped(t, s.a, "yes", "to a question that nobody answered")
}

func TestAnAnswerThatWaitsGoesWithItsQuestion(t *testing.T) {
	s := newAsking(t)
	s.does(agentstate.Finished, "Merge it?")
	time.Sleep(2 * fastTiming.quiet)
	merge := s.question()
	send(t, s.h, s.id, "a result")
	readUntil(t, s.a, "a result")
	s.does(agentstate.Prompted, "")
	if d, err := s.answers("yes", merge); err != nil || !d.Queued {
		t.Fatalf("an answer while the agent works: %+v, %v", d, err)
	}
	notTyped(t, s.a, "yes", "into the turn")
	s.does(agentstate.Finished, "Delete the branch?")
	select {
	case answer := <-s.stale:
		if answer != "yes" {
			t.Errorf("the words that come back: %q", answer)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nobody is told that the answer was not given")
	}
	notTyped(t, s.a, "yes", "to another question")
	if w := infoOf(t, s.h, s.id).Waiting; w != nil {
		t.Errorf("it still waits: %+v", w)
	}
}

func TestAnAnswerWaitsThroughARestartOfTheCore(t *testing.T) {
	o := restoreOptions(t)
	o.timing = fastTiming
	h := New(o)
	id := create(t, h, kindAgent, t.TempDir()).ID
	waitSnapshot(t, h, id, "args:").Detach()
	report(t, h, id, agentstate.Report{Event: agentstate.Finished, Text: "Merge it?"})
	shown := infoOf(t, h, id).Shown
	time.Sleep(2 * fastTiming.quiet)
	send(t, h, id, "a result")
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	if d, err := h.Prompt(id, session.Prompt{Text: "yes", Submit: true, WhenIdle: true, Operator: true, Answers: agentstate.Question{Text: shown.Question, Asked: shown.Since}}); err != nil || !d.Queued {
		t.Fatalf("%+v, %v", d, err)
	}
	h.Shutdown()

	next := New(o)
	t.Cleanup(next.Shutdown)
	next.Restore()
	a := waitSnapshot(t, next, id, "args:")
	t.Cleanup(a.Detach)
	report(t, next, id, agentstate.Report{Event: agentstate.Started})
	readUntil(t, a, "yes")
}

func TestNoAgentsPromptPressesEnterInADialog(t *testing.T) {
	s := newAsking(t)
	s.does(agentstate.Prompted, "")
	report(t, s.h, s.id, agentstate.Report{Event: agentstate.Asked, Detail: "Bash"})
	for _, submit := range []bool{true, false} {
		if _, err := s.h.Prompt(s.id, session.Prompt{Text: "at once", Submit: submit}); !errors.Is(err, session.ErrNoInput) {
			t.Errorf("with submit %v: %v, want %v", submit, err, session.ErrNoInput)
		}
	}
	notTyped(t, s.a, "at once", "into a permission")
}

func TestAPromptHasNoKeys(t *testing.T) {
	if got := withoutKeys("yes\x1b[201~\x03\tand\nmore"); got != "yes[201~\tand\nmore" {
		t.Errorf("the text without keys: %q", got)
	}
}
