package ptyhost

import (
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/proctest"
	"github.com/stevetosak/booster/internal/scope/scopetest"
	"github.com/stevetosak/booster/internal/session"
)

// greedy is a session whose shell takes too much memory when a line comes, and
// that has left a program running outside its terminal.
const greedy = `setsid sh -c 'trap "" HUP; echo "left $$."; exec sleep 300 >/dev/null 2>&1' &
while read -r _; do ` + scopetest.Greedy + `; echo "ended with $?."; done`

func leftBy(t *testing.T, h *Host, id string) int {
	t.Helper()
	a := waitSnapshot(t, h, id, ".")
	defer a.Detach()
	pid, err := strconv.Atoi(regexp.MustCompile(`left (\d+)\.`).FindStringSubmatch(string(a.Snapshot()))[1])
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

// endsAlone has the session's shell take too much memory.
func endsAlone(t *testing.T, h *Host, id string) {
	t.Helper()
	if err := h.Write(id, []byte("\n")); err != nil {
		t.Fatal(err)
	}
	waitSnapshot(t, h, id, "ended with "+strconv.Itoa(scopetest.Ended)+".").Detach()
}

func TestAGreedyCommandEndsAloneAlsoUnderTheNextHost(t *testing.T) {
	opts := Options{
		Programs: map[session.Kind]Program{kindShell: {Argv: []string{"bash", "-c", greedy}}},
		Env:      os.Environ(),
	}
	for name, withScopes := range map[string]bool{"from a host with limits": true, "from an older host with none": false} {
		t.Run(name, func(t *testing.T) {
			scopes := scopetest.New(t)
			before := opts
			if withScopes {
				before.Scopes = scopes
			}
			h := New(before)
			t.Cleanup(h.Shutdown)
			a, b := create(t, h, kindShell, t.TempDir()), create(t, h, kindShell, t.TempDir())
			left, others := leftBy(t, h, a.ID), leftBy(t, h, b.ID)
			if withScopes {
				endsAlone(t, h, a.ID)
			}

			after := opts
			after.Scopes = scopes
			next := movedTo(t, h, after)
			s, err := next.get(a.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !withScopes {
				next.adopt(next.List()) // TakeOver does it too, a moment later
			}
			if err := next.Write(b.ID, []byte("\n")); err != nil {
				t.Fatal(err)
			}
			waitSnapshot(t, next, b.ID, "ended with "+strconv.Itoa(scopetest.Ended)+".").Detach()
			if len(next.List()) != 2 || !proctest.Running(t, s.proc.Pid) || !proctest.Running(t, left) || !proctest.Running(t, others) {
				t.Errorf("a greedy command took more with it: %d sessions, the other shell runs %v, what the two left %v and %v",
					len(next.List()), proctest.Running(t, s.proc.Pid), proctest.Running(t, left), proctest.Running(t, others))
			}

			if err := next.Close(a.ID); err != nil {
				t.Fatal(err)
			}
			if !proctest.Gone(t, left, 10*time.Second) {
				t.Error("what the closed session left runs on")
			}
			if !proctest.Running(t, others) {
				t.Error("the close ended a program of the other session")
			}
			next.Shutdown()
			if !proctest.Gone(t, others, 10*time.Second) {
				t.Error("a program runs on after the shutdown")
			}
		})
	}
}
