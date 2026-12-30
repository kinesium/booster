package ptyhost

import (
	"errors"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

var merged = session.Over{Task: "feat-cart", Text: "merged"}

func (r *talker) rests(info session.Info) {
	r.t.Helper()
	eventually(r.t, "it falls asleep", func() bool { return r.h.Rest(info.ID) == nil })
	if got := infoOf(r.t, r.h, info.ID); !got.IsAsleep() || got.Status.State != agentstate.Idle {
		r.t.Fatalf("asleep it is %+v, %+v", got.Stopped, got.Status)
	}
}

func (d desk) holdsItsEnd(want session.WaitReason) {
	d.t.Helper()
	time.Sleep(4 * fastTiming.quiet)
	if holds, err := d.h.End(d.id, merged); err != nil || holds != want || !runsOn(d.t, d.h, d.id) {
		d.t.Fatalf("held by %q, %v; want %q", holds, err, want)
	}
}

func TestWhatTheOperatorLeftHoldsTheEnd(t *testing.T) {
	d := newDesk(t, kindBoxed)
	d.keys("half")
	d.shows("❯ half")
	d.holdsItsEnd(session.WaitDraft)
	d.shows("❯ half")
	d.keys(ctrlS)
	d.shows("❯ Try")
	d.holdsItsEnd(session.WaitDraft)
	d.keys("go on\r")
	d.report(agentstate.Prompted)
	d.shows("❯ half")
	d.holdsItsEnd(session.WaitTurn)
	d.report(agentstate.Finished)
	d.waits("next", session.WaitDraft, "half")
	d.holdsItsEnd(session.WaitQueue)
}

func TestABackgroundTaskHoldsTheEnd(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	info := r.talksAs(kalfa.RoleWorker)
	report(t, r.h, info.ID, agentstate.Report{Event: agentstate.Prompted})
	report(t, r.h, info.ID, agentstate.Report{Event: agentstate.Finished, Background: 1})
	time.Sleep(4 * fastTiming.quiet)
	if holds, err := r.h.End(info.ID, merged); err != nil || holds != session.WaitBackground {
		t.Errorf("held by %q, %v", holds, err)
	}
	r.says(info, agentstate.Prompted, agentstate.Finished)
	eventually(t, "it ends", func() bool {
		holds, err := r.h.End(info.ID, merged)
		return err == nil && holds == ""
	})
	if got := r.leaves(info.ID); got.Over == nil || got.Over.Task != merged.Task {
		t.Errorf("it left as %+v", got)
	}
}

func TestOnlyAnAgentHasWorkThatEnds(t *testing.T) {
	h, _, _ := deliveryHost(t, fastTiming)
	shell := create(t, h, kindShell, t.TempDir()).ID
	if _, err := h.End(shell, merged); !errors.Is(err, session.ErrBadOver) {
		t.Errorf("a shell: %v", err)
	}
	if _, err := h.End("gone", merged); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("an unknown one: %v", err)
	}
	if len(h.List()) != 2 {
		t.Errorf("the sessions that live: %+v", h.List())
	}
}

func TestASessionWhoseWorkIsOverSleepsAndWakes(t *testing.T) {
	t.Parallel()
	for name, next := range map[string]func(*talker){
		"in the same core":  func(*talker) {},
		"in the next core":  (*talker).nextCore,
		"in the next build": (*talker).nextBuild,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newTalker(t)
			info := r.talksAs(kalfa.RoleWorker)
			r.rests(info)
			next(r)
			r.shows(info.ID, "this session sleeps")
			got := infoOf(t, r.h, info.ID)
			if !got.IsAsleep() || got.KalfaAgent != "harbour" || got.KalfaRole != kalfa.RoleWorker || got.StartedBy != "starter" || got.Agent != info.Agent {
				t.Fatalf("it sleeps as %+v", got)
			}
			r.wakes(info, "what came of it")
			r.getsOnce(info, "what came of it")
			r.rests(info)
			if holds, err := r.h.End(info.ID, merged); err != nil || holds != "" {
				t.Fatalf("held by %q, %v", holds, err)
			}
			if got := r.leaves(info.ID); got.Over == nil {
				t.Errorf("it left as %+v", got)
			}
		})
	}
}

func TestACloseOfAnOlderBoosterEndsNoWork(t *testing.T) {
	var d delivery
	d.goOn([]heldPrompt{
		{savedPrompt: savedPrompt{Text: "first"}},
		{Close: true, Finished: []byte(`{"task":"cart","text":"merged"}`)},
		{Close: true},
	}, "", nil)
	if len(d.waiting) != 2 || d.waiting[0].text != "first" || !d.waiting[1].close {
		t.Errorf("what waits: %+v", d.waiting)
	}
}

// TestAnEndedSessionKeepsItsNames: an agent takes its title away when it ends.
// What is kept of the session has the last title that said something, and the
// agent's own id, which names its transcript.
func TestAnEndedSessionKeepsItsNames(t *testing.T) {
	ended := make(chan session.Info, 1)
	o := restoreOptions(t)
	o.Programs["titled"] = Program{Argv: []string{"bash", "-c", `printf '\033]0;✳ The cart\007'; read -r; printf '\033]0;✳ \007\033]0;\007'`, "titled"}, Start: []string{idArg}, Source: agentstate.Titles}
	o.OnEnd = func(info session.Info, _ bool) { ended <- info }
	h := New(o)
	t.Cleanup(h.Shutdown)
	s := create(t, h, "titled", t.TempDir())
	if s.Agent == "" {
		t.Fatal("the agent has no id of its own")
	}
	if err := h.Write(s.ID, []byte("\r")); err != nil {
		t.Fatal(err)
	}
	select {
	case info := <-ended:
		if info.Title != "The cart" || info.Agent != s.Agent {
			t.Errorf("title %q, agent %q; want %q and %q", info.Title, info.Agent, "The cart", s.Agent)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the session did not end")
	}
}
