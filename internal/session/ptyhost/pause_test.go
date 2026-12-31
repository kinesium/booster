package ptyhost

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/session"
)

func pausedHost(t *testing.T) (h *Host, paused *atomic.Bool, passed *atomic.Int32) {
	t.Helper()
	paused, passed = &atomic.Bool{}, &atomic.Int32{}
	o := restoreOptions(t)
	o.timing = fastTiming
	agent := o.Programs[kindAgent]
	agent.Prompt = []string{promptArg}
	o.Programs[kindAgent] = agent
	o.Paused, o.Passes = paused.Load, func(string) { passed.Add(1) }
	h = New(o)
	t.Cleanup(h.Shutdown)
	return h, paused, passed
}

func reasonOf(t *testing.T, h *Host, id string) session.WaitReason {
	t.Helper()
	if w := infoOf(t, h, id).Waiting; w != nil {
		return w.Reason
	}
	return ""
}

func TestInAPauseTheOperatorsPromptPassesAndTheOthersWait(t *testing.T) {
	h, paused, passed := pausedHost(t)
	id := create(t, h, kindAgent, t.TempDir()).ID
	a := waitSnapshot(t, h, id, "args:")
	defer a.Detach()
	report(t, h, id, agentstate.Report{Event: agentstate.Started})
	passed.Store(0)
	paused.Store(true)
	time.Sleep(2 * fastTiming.quiet)
	for _, p := range []session.Prompt{{Text: "result", Submit: true, WhenIdle: true}, {Text: "at once", Submit: true}, {Text: "card", Submit: true, Key: "card:1"}} {
		if d, err := h.Prompt(id, p); err != nil || !d.Queued {
			t.Errorf("%q in the pause: %+v, %v", p.Text, d, err)
		}
	}
	if d, err := h.Prompt(id, session.Prompt{Text: "if ready", Submit: true, WhenIdle: true, IfReady: true}); err != nil || d.NotReady == "" {
		t.Errorf("a prompt that is only for a ready agent: %+v, %v", d, err)
	}
	notTyped(t, a, "result", "in the pause")
	if got := reasonOf(t, h, id); got != session.WaitPause {
		t.Errorf("the prompts wait for %q", got)
	}
	if _, err := h.Prompt(id, session.Prompt{Text: "my word", Submit: true, WhenIdle: true, Operator: true}); err != nil {
		t.Fatal(err)
	}
	readUntil(t, a, "my word")
	if got := passed.Load(); got != 1 {
		t.Errorf("%d turns passed the pause, want that of the Operator alone", got)
	}
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	report(t, h, id, agentstate.Report{Event: agentstate.Finished})
	notTyped(t, a, "result", "after the Operator's turn")
	paused.Store(false)
	readUntil(t, a, "result")
}

func TestInAPauseAWorkerThatAnAgentStartsWaitsWithItsFirstPrompt(t *testing.T) {
	h, paused, passed := pausedHost(t)
	paused.Store(true)
	for starter, waits := range map[string]bool{"": false, "main": true} {
		passed.Store(0)
		info, err := h.Create(session.Spec{Kind: kindAgent, Dir: t.TempDir(), Size: testSize, Prompt: "build the pier", StartedBy: starter})
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Waiting != nil; got != waits {
			t.Errorf("started by %q, the first prompt waits: %v", starter, got)
		}
		if got := passed.Load() == 1; got == waits {
			t.Errorf("started by %q, its turn passes the pause: %v", starter, got)
		}
		if !waits {
			continue
		}
		a := waitSnapshot(t, h, info.ID, "args:")
		defer a.Detach()
		report(t, h, info.ID, agentstate.Report{Event: agentstate.Started})
		notTyped(t, a, "build the pier", "in the pause")
		paused.Store(false)
		readUntil(t, a, "build the pier")
		paused.Store(true)
	}
}

func TestAPromptOfTheOperatorsStaysTheirsForTheNextCore(t *testing.T) {
	d := delivery{paused: func() bool { return true }}
	d.joins(waitingPrompt{text: "result"})
	d.joins(waitingPrompt{text: "first word", operator: true})
	d.joins(waitingPrompt{text: "second word", operator: true})
	next := delivery{}
	next.restore(d.prompts())
	want := []waitingPrompt{{text: "first word", operator: true}, {text: "second word", operator: true}, {text: "result"}}
	if len(next.waiting) != len(want) {
		t.Fatalf("the next core has %+v", next.waiting)
	}
	for i, p := range next.waiting {
		if p != want[i] {
			t.Errorf("place %d: %+v, want %+v", i, p, want[i])
		}
	}
}
