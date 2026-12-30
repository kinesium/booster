package ptyhost

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stevetosak/booster/internal/session"
)

// TestExpiry plays a shell's messages against a clock that jumps, and checks
// that the shell ends only after it was quiet for the whole time.
func TestExpiry(t *testing.T) {
	const after = 10 * time.Minute
	type step struct {
		mark  string        // what the shell says, "" for nothing
		wait  time.Duration // how long it is quiet then
		ended bool          // whether it has ended after that
	}
	cases := []struct {
		name  string
		steps []step
	}{
		{"a shell that says nothing stays", []step{{"", 5 * after, false}}},
		{"no command after the first prompt", []step{{"D", after - time.Second, false}, {"", time.Second, true}}},
		{"a long command keeps it", []step{{"C", 5 * after, false}, {"D;0", after - time.Second, false}, {"", time.Second, true}}},
		{"a failed command counts too", []step{{"C", after, false}, {"D;1", after, true}}},
		{"each command starts the time again", []step{{"D", after - time.Second, false}, {"C", 0, false}, {"D;0", after - time.Second, false}, {"", time.Second, true}}},
		{"a prompt with no command before it", []step{{"D", after - time.Second, false}, {"D", after - time.Second, false}, {"", time.Second, true}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var ended atomic.Bool // the timer calls from a goroutine of its own
				e := newExpiry(after, func() { ended.Store(true) })
				defer e.timer.Stop()
				for i, s := range c.steps {
					if s.mark != "" {
						e.heard(s.mark)
					}
					time.Sleep(s.wait)
					synctest.Wait()
					if got := ended.Load(); got != s.ended {
						t.Fatalf("step %d (%q, then %v quiet): ended %v, want %v", i, s.mark, s.wait, got, s.ended)
					}
				}
			})
		})
	}
}

// TestTemporaryShell plays a shell with a command that runs longer than the
// quiet time: a temporary one stays until the command finished and ends after
// that, and a normal one stays.
func TestTemporaryShell(t *testing.T) {
	const quiet = 400 * time.Millisecond

	const command = 1200 * time.Millisecond
	script := `printf '\033]133;C\007'; sleep 1.2; printf '\033]133;D;0\007'; read -r x`
	h := New(Options{
		Programs:       map[session.Kind]Program{session.KindShell: {Argv: []string{"sh", "-c", script}, Marks: true}},
		Env:            os.Environ(),
		TemporaryAfter: quiet,
	})
	t.Cleanup(h.Shutdown)
	start := time.Now()
	create := func(temporary bool) string {
		info, err := h.Create(session.Spec{Kind: session.KindShell, Dir: t.TempDir(), Temporary: temporary})
		if err != nil {
			t.Fatal(err)
		}
		return info.ID
	}
	normal, temporary := create(false), create(true)
	lives := func(id string) bool {
		return slices.ContainsFunc(h.List(), func(i session.Info) bool { return i.ID == id })
	}
	for lives(temporary) {
		if time.Since(start) > 8*time.Second {
			t.Fatal("the temporary shell did not end")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if took := time.Since(start); took < command+quiet {
		t.Errorf("the temporary shell ended after %v, before its command finished and was quiet for %v", took, quiet)
	}
	if !lives(normal) {
		t.Error("the normal shell ended too")
	}
}

// TestTemporaryAfterRestart: the next core starts a temporary shell again as a
// temporary one, which ends after its quiet time, and a normal one as before.
func TestTemporaryAfterRestart(t *testing.T) {
	o := Options{
		Programs:  map[session.Kind]Program{session.KindShell: {Argv: []string{"sh", "-c", `printf '\033]133;D;0\007'; read -r x`}, Marks: true}},
		Env:       os.Environ(),
		StateFile: filepath.Join(t.TempDir(), "sessions.json"),
	}
	h := New(o)
	made := map[string]bool{} // by its id, whether a shell is temporary
	for _, temporary := range []bool{false, true} {
		info, err := h.Create(session.Spec{Kind: session.KindShell, Dir: t.TempDir(), Temporary: temporary})
		if err != nil {
			t.Fatal(err)
		}
		made[info.ID] = temporary
	}
	h.Shutdown()

	o.TemporaryAfter = 300 * time.Millisecond
	next := New(o)
	t.Cleanup(next.Shutdown)
	started, errs := next.Restore()
	if len(errs) > 0 || len(started) != len(made) {
		t.Fatalf("restored %+v, %v", started, errs)
	}
	for _, info := range started {
		if info.Temporary != made[info.ID] {
			t.Errorf("after a restart a shell has temporary %v, want %v", info.Temporary, made[info.ID])
		}
	}
	eventually(t, "only the normal shell is left", func() bool {
		left := next.List()
		return len(left) == 1 && !made[left[0].ID]
	})
}

// TestTemporaryUnderTheNextHost: the quiet time of a shell goes on where it was
// when another build takes over, and does not begin with a command that runs.
func TestTemporaryUnderTheNextHost(t *testing.T) {
	const quiet = 1500 * time.Millisecond
	for name, c := range map[string]struct {
		script string
		ends   bool
	}{
		"quiet":        {`printf '\033]133;D;0\007ready'; read -r x`, true},
		"in a command": {`printf '\033]133;D;0\007\033]133;C\007ready'; read -r x`, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := New(Options{
				Programs:       map[session.Kind]Program{session.KindShell: {Argv: []string{"sh", "-c", c.script}, Marks: true}},
				Env:            os.Environ(),
				TemporaryAfter: quiet,
			})
			t.Cleanup(h.Shutdown)
			info, err := h.Create(session.Spec{Kind: session.KindShell, Dir: t.TempDir(), Temporary: true})
			if err != nil {
				t.Fatal(err)
			}
			waitSnapshot(t, h, info.ID, "ready").Detach()
			next := movedTo(t, h, h.opts)
			if c.ends {
				eventually(t, "the shell ends under the next host", func() bool { return len(next.List()) == 0 })
				return
			}
			time.Sleep(quiet + 500*time.Millisecond)
			if left := next.List(); len(left) != 1 || !left[0].Temporary {
				t.Errorf("the shell whose command runs: %+v, want it there and temporary", left)
			}
		})
	}
}

func TestWhichSessionsAreTemporary(t *testing.T) {
	o := restoreOptions(t)
	h := New(o)
	t.Cleanup(h.Shutdown)
	for kind, why := range map[session.Kind]string{kindAgent: "is an agent", kindShell: "needs zsh"} {
		if _, err := h.Create(session.Spec{Kind: kind, Dir: t.TempDir(), Temporary: true}); !errors.Is(err, session.ErrNotTemporary) || !strings.Contains(err.Error(), why) {
			t.Errorf("a temporary %s: %v, want %v that says %q", kind, err, session.ErrNotTemporary, why)
		}
	}
	if left := h.List(); len(left) != 0 {
		t.Errorf("the refused ones run: %+v", left)
	}
}

// TestAJobKeepsATemporaryShell: a command in the background has no mark, and
// the shell's end would end it.
func TestAJobKeepsATemporaryShell(t *testing.T) {
	const job, quiet = 1200 * time.Millisecond, 300 * time.Millisecond
	h := New(Options{
		Programs:       map[session.Kind]Program{session.KindShell: {Argv: []string{"bash", "-c", `set -m; sleep 1.2 & printf '\033]133;D;0\007'; read -r x`}, Marks: true}},
		Env:            os.Environ(),
		TemporaryAfter: quiet,
	})
	t.Cleanup(h.Shutdown)
	start := time.Now()
	if _, err := h.Create(session.Spec{Kind: session.KindShell, Dir: t.TempDir(), Temporary: true}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the shell ends after its job", func() bool { return len(h.List()) == 0 })
	if took := time.Since(start); took < job {
		t.Errorf("the shell ended after %v, while its job ran for %v", took, job)
	}
}
