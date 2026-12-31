package ptyhost

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/session"
)

func (r *rig) fallsAfter(trial func()) {
	r.t.Helper()
	given, beside := r.h.HandOver()
	kept := Beside{PTYs: map[string]*os.File{}, Above: beside.Above}
	for id, pty := range beside.PTYs {
		twin, err := syscall.Dup(numberOf(pty))
		if err != nil {
			r.t.Fatal(err)
		}
		kept.PTYs[id] = os.NewFile(uintptr(twin), id)
	}
	state, err := json.Marshal(given)
	if err != nil {
		r.t.Fatal(err)
	}
	r.takesOver(state, beside)
	trial()
	if state, err = r.h.WithAgentsNow(state, 500*time.Millisecond); err != nil {
		r.t.Log(err)
	}
	r.h.HandOver()
	if state, err = UpToDate(state, r.opts.StateFile); err != nil {
		r.t.Fatal(err)
	}
	r.takesOver(state, kept)
}

func (r *rig) takesOver(state json.RawMessage, beside Beside) {
	r.t.Helper()
	var taken Handover
	if err := json.Unmarshal(state, &taken); err != nil {
		r.t.Fatal(err)
	}
	r.h = New(r.opts)
	r.t.Cleanup(r.h.Shutdown)
	if _, errs := r.h.TakeOver(taken, beside); len(errs) > 0 {
		r.t.Fatal(errs)
	}
}

func (r *rig) waiting(id string) []string {
	r.t.Helper()
	s, err := r.h.get(id)
	if err != nil {
		r.t.Fatal(err)
	}
	var texts []string
	for _, p := range s.delivery.line() {
		if p.close {
			p.text = "close"
		}
		texts = append(texts, p.text)
	}
	return texts
}

func TestAFallTellsWhatTheTrialDid(t *testing.T) {
	r := newRig(t)
	typed, asked, closed := r.talked(kindAgent), r.talked(kindOther), r.talked(kindThird)
	r.says(typed, agentstate.Prompted)
	r.says(asked, agentstate.Prompted)
	send(t, r.h, typed.ID, "the next step")
	closeWhenIdle(t, r.h, typed.ID)

	r.fallsAfter(func() {
		r.says(typed, agentstate.Finished)
		r.shows(typed.ID, "got:the next step")
		r.says(typed, agentstate.Prompted)
		send(t, r.h, asked.ID, "from the trial")
		if err := r.h.Rename(asked.ID, "named in the trial"); err != nil {
			t.Fatal(err)
		}
		if err := r.h.Close(closed.ID); err != nil {
			t.Fatal(err)
		}
		r.leaves(closed.ID)
	})

	if list := r.h.List(); len(list) != 2 || slices.ContainsFunc(list, func(i session.Info) bool { return i.ID == closed.ID }) {
		t.Errorf("the sessions are %+v, want none that was closed", list)
	}
	if got := r.waiting(typed.ID); !slices.Equal(got, []string{"close"}) {
		t.Errorf("in the session whose prompt was typed waits %q", got)
	}
	if got := r.waiting(asked.ID); !slices.Equal(got, []string{"from the trial"}) {
		t.Errorf("in the session that got a prompt waits %q", got)
	}
	if got := infoOf(t, r.h, asked.ID).Name; got != "named in the trial" {
		t.Errorf("the name is %q", got)
	}
	r.says(typed, agentstate.Finished)
	if !ends(t, r.h, typed.ID) {
		t.Error("the close that waited is lost")
	}
}

func TestAFallTellsWhatTheAgentsDoNow(t *testing.T) {
	r := newRig(t)
	rests, works, unasked := r.talked(kindAgent), r.talked(kindOther), r.talked(kindThird)
	r.says(rests, agentstate.Prompted)
	r.says(unasked, agentstate.Prompted)

	var free func()
	r.fallsAfter(func() {
		r.says(rests, agentstate.Finished)
		r.says(works, agentstate.Prompted)
		r.says(unasked, agentstate.Finished)
		s, err := r.h.get(unasked.ID)
		if err != nil {
			t.Fatal(err)
		}
		s.tasks.mu.Lock()
		free = sync.OnceFunc(s.tasks.mu.Unlock)
		time.AfterFunc(time.Second, free)
	})
	free()

	for id, want := range map[string]agentstate.State{rests.ID: agentstate.Idle, works.ID: agentstate.Working, unasked.ID: agentstate.Working} {
		if got := infoOf(t, r.h, id).Status.State; got != want {
			t.Errorf("after the fall %s is %s, want %s", id, got, want)
		}
	}
	send(t, r.h, rests.ID, "after the fall")
	r.shows(rests.ID, "got:after the fall")
}

func TestAFallKeepsTheStateOfAnotherProgram(t *testing.T) {
	r := newRig(t)
	info := r.talked(kindAgent)
	given, _ := r.h.HandOver()
	t.Cleanup(func() { _ = syscall.Kill(-given.Sessions[0].PID, syscall.SIGKILL) })
	given.Sessions[0].PID++
	given.Sessions[0].State.Detail = "of the program before"
	state, err := json.Marshal(given)
	if err != nil {
		t.Fatal(err)
	}
	if state, err = r.h.WithAgentsNow(state, time.Second); err != nil {
		t.Fatal(err)
	}
	var after Handover
	if err := json.Unmarshal(state, &after); err != nil {
		t.Fatal(err)
	}
	if got := after.Sessions[0]; got.ID != info.ID || got.State.Detail != "of the program before" {
		t.Errorf("the session is given as %+v", got)
	}
}

func TestAFallFollowsTheTasksThatTheTrialLeftRunning(t *testing.T) {
	h, id, pids := taskAgent(t, 1)
	r := &rig{t: t, h: h, opts: h.opts}
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	r.fallsAfter(func() {
		report(t, r.h, id, agentstate.Report{Event: agentstate.Finished, Background: 1, Programs: 1})
		eventually(t, "the trial finds the task", func() bool {
			s, _ := r.h.get(id)
			s.tasks.mu.Lock()
			defer s.tasks.mu.Unlock()
			return len(s.tasks.leaders) == 1
		})
	})
	runs(t, r.h, id, 1)
	if err := syscall.Kill(pids[0], syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	runs(t, r.h, id, 0)
}

func TestAFallKeepsWhatTheListDoesNotSettle(t *testing.T) {
	r := newRig(t)
	info := r.talked(kindAgent)
	given, _ := r.h.HandOver()
	state, err := json.Marshal(given)
	if err != nil {
		t.Fatal(err)
	}
	var older map[string]any
	if err := json.Unmarshal(state, &older); err != nil {
		t.Fatal(err)
	}
	older["sessions"].([]any)[0].(map[string]any)["ofAnOlderOne"] = "stays"
	if state, err = json.Marshal(older); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(-given.Sessions[0].PID, syscall.SIGKILL) })

	for name, list := range map[string]string{
		"of a program that runs": `{"version": 1, "sessions": []}`,
		"with no list":           "",
		"with a newer list":      `{"version": 99, "sessions": []}`,
		"with a broken list":     `{"version": 1, "sess`,
	} {
		path := filepath.Join(t.TempDir(), "sessions.json")
		if list != "" {
			if err := os.WriteFile(path, []byte(list), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		got, _ := UpToDate(state, path)
		var after struct{ Sessions []map[string]any }
		if err := json.Unmarshal(got, &after); err != nil {
			t.Fatal(err)
		}
		if len(after.Sessions) != 1 || after.Sessions[0]["id"] != info.ID || after.Sessions[0]["ofAnOlderOne"] != "stays" {
			t.Errorf("the session %s is given as %v", name, after.Sessions)
		}
	}
}
