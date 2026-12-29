package ptyhost

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/session"
)

// movedTo gives the sessions of h to a new Host as a core does that another
// build takes the place of, but in the same image: what is not in the JSON is
// lost here too.
func movedTo(t *testing.T, h *Host, opts Options) *Host {
	t.Helper()
	given, beside := h.HandOver()
	b, err := json.Marshal(given)
	if err != nil {
		t.Fatal(err)
	}
	var taken Handover
	if err := json.Unmarshal(b, &taken); err != nil {
		t.Fatal(err)
	}
	next := New(opts)
	t.Cleanup(next.Shutdown)
	if _, errs := next.TakeOver(taken, beside); len(errs) > 0 {
		t.Fatal(errs)
	}
	return next
}

func TestAProgramGoesOnUnderTheNextHost(t *testing.T) {
	h, info := newTestHost(t, `printf 'ready\n'; while read -r l; do printf 'got %s\n' "$l"; done`)
	if err := h.Write(info.ID, []byte("one\n")); err != nil {
		t.Fatal(err)
	}
	waitSnapshot(t, h, info.ID, "got one").Detach()
	client, err := h.Attach(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := h.get(info.ID)

	next := movedTo(t, h, h.opts)
	after, err := next.get(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.proc.Pid != before.proc.Pid {
		t.Errorf("the program is %d, want %d", after.proc.Pid, before.proc.Pid)
	}
	waitSnapshot(t, next, info.ID, "got one").Detach()
	if err := next.Resize(info.ID, session.Size{Cols: 50, Rows: 12}); err != nil {
		t.Error(err)
	}
	if err := next.Write(info.ID, []byte("two\n")); err != nil {
		t.Fatal(err)
	}
	waitSnapshot(t, next, info.ID, "got two").Detach()
	select {
	case chunk := <-client.Output():
		t.Errorf("a client of the host before got %q", chunk)
	default:
	}
	if _, err := h.Create(session.Spec{Kind: "test", Dir: t.TempDir()}); !errors.Is(err, session.ErrStopping) {
		t.Errorf("the host before starts a program: %v", err)
	}
	if err := next.Close(info.ID); err != nil {
		t.Fatal(err)
	}
	if len(next.List()) != 0 {
		t.Error("the session that was closed is still there")
	}
}

// TestNoOutputIsLostOnTheWay moves a program that writes all the time from host
// to host.
func TestNoOutputIsLostOnTheWay(t *testing.T) {
	const count = 9000
	h, info := newTestHost(t, fmt.Sprintf(`for i in $(seq 1 %d); do printf '\033[3%%dmline %%d ✳\033[0m\n' $((i%%7)) $i; done; printf 'the end'; read -r l`, count))
	for range 6 {
		time.Sleep(10 * time.Millisecond)
		h = movedTo(t, h, h.opts)
	}
	waitSnapshot(t, h, info.ID, "the end").Detach()
	s, _ := h.get(info.ID)
	s.mu.Lock()
	defer s.mu.Unlock()
	var all []string
	for l := range strings.Lines(ansi.Strip(string(s.scr.drawnAbove()))) {
		all = append(all, strings.TrimSuffix(l, "\n"))
	}
	for y := range s.scr.emu.Height() {
		all = append(all, lineOf(s.scr.emu, y).String())
	}
	for i := range count {
		if want := fmt.Sprintf("line %d ✳", i+1); i >= len(all) || all[i] != want {
			t.Fatalf("line %d of %d is %q, want %q", i+1, len(all), all[min(i, len(all)-1)], want)
		}
	}
}

func TestAProgramThatEndsOnTheWay(t *testing.T) {
	ended := make(chan session.Info, 1)
	h, info := newTestHost(t, `printf 'ready\n'; read -r l; printf 'last words'; exit 3`)
	waitSnapshot(t, h, info.ID, "ready").Detach()
	opts := h.opts
	opts.OnEnd = func(info session.Info, closed bool) {
		if closed {
			t.Error("nobody closed it")
		}
		ended <- info
	}
	given, beside := h.HandOver()
	if _, err := beside.PTYs[info.ID].WriteString("\n"); err != nil {
		t.Fatal(err)
	}
	// It is a child that nobody waited for.
	eventually(t, "the program ends", func() bool { return isOver(given.Sessions[0].PID) })
	next := New(opts)
	t.Cleanup(next.Shutdown)
	if _, errs := next.TakeOver(given, beside); len(errs) > 0 {
		t.Fatal(errs)
	}
	select {
	case got := <-ended:
		if got.ID != info.ID {
			t.Errorf("session %s ended, want %s", got.ID, info.ID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the next host does not see that it ended")
	}
}

func TestAProgramThatReadsNoAnswerGoesOnToo(t *testing.T) {
	h, info := newTestHost(t, `stty raw -echo; for i in $(seq 20000); do printf '\033[6n'; done & sleep 100`)
	s, err := h.get(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	for held, end := 0, time.Now().Add(15*time.Second); held < 50; held++ {
		if s.mu.TryLock() {
			s.mu.Unlock()
			held = 0
		}
		if time.Now().After(end) {
			t.Skip("this system takes every answer")
		}
		time.Sleep(10 * time.Millisecond)
	}
	given := make(chan Handover, 1)
	go func() {
		g, _ := h.HandOver()
		given <- g
	}()
	select {
	case g := <-given:
		if len(g.Sessions) != 1 || g.Sessions[0].PID != s.proc.Pid || !s.held.Load() {
			t.Errorf("the next core gets %+v", g.Sessions)
		}
	case <-time.After(20 * time.Second):
		t.Error("the program holds the takeover")
	}
	_ = syscall.Kill(-s.proc.Pid, syscall.SIGKILL)
}

func TestAnAgentGoesOnInItsTurn(t *testing.T) {
	r := newRig(t)
	works, asks, idle := r.talked(kindAgent), r.talked(kindAgent), r.talked(kindOther)
	r.says(works, agentstate.Prompted)
	if err := r.h.ReportWork(works.ID, agentwork.Report{Tool: &agentwork.ToolReport{Event: agentwork.Started, ID: "t", Name: "Bash", Detail: "make check"}}); err != nil {
		t.Fatal(err)
	}
	if d := send(t, r.h, works.ID, "the next step"); !d.Queued {
		t.Fatalf("the prompt did not wait: %+v", d)
	}
	closeWhenIdle(t, r.h, works.ID)
	r.says(asks, agentstate.Prompted)
	report(t, r.h, asks.ID, agentstate.Report{Event: agentstate.Asked, Detail: "Bash", Text: "May I?"})
	if err := r.h.Rename(idle.ID, "at rest"); err != nil {
		t.Fatal(err)
	}
	before := r.h.List()

	r.h = movedTo(t, r.h, r.opts)
	after := r.h.List()
	a, _ := json.Marshal(before)
	b, _ := json.Marshal(after)
	if string(a) != string(b) {
		t.Errorf("the sessions are\n%s\nand were\n%s", b, a)
	}

	report(t, r.h, asks.ID, agentstate.Report{Event: agentstate.Answered})
	if got := stateOf(t, r.h, asks.ID); got != agentstate.Working {
		t.Errorf("after the answer the agent is %s", got)
	}
	r.says(works, agentstate.Finished)
	r.shows(works.ID, "got:the next step")
	r.says(works, agentstate.Prompted, agentstate.Finished)
	if !ends(t, r.h, works.ID) {
		t.Error("the close that waited is lost")
	}
}

func TestARestartGoesOnUnderTheNextHost(t *testing.T) {
	r := newRig(t)
	works := r.talked(kindAgent)
	r.says(works, agentstate.Prompted)
	r.h.RestartAgents(false)
	r.h = movedTo(t, r.h, r.opts)
	r.install("2.0")
	r.staysOn(works, "1.0")
	r.says(works, agentstate.Finished)
	r.resumedOn(works, "2.0")
}

func TestASessionThatIsDownGoesOnToo(t *testing.T) {
	r := newRig(t)
	info := r.talked(kindAgent)
	if err := r.h.Write(info.ID, []byte("crash\r")); err != nil {
		t.Fatal(err)
	}
	stopped := func() bool {
		i := slices.IndexFunc(r.h.List(), func(i session.Info) bool { return i.ID == info.ID })
		return i >= 0 && r.h.List()[i].Stopped != nil
	}
	eventually(t, "the program is down", stopped)
	r.h = movedTo(t, r.h, r.opts)
	if !stopped() {
		t.Fatal("the next host does not say that it is down")
	}
	r.shows(info.ID, "got:crash")
	if err := r.h.Write(info.ID, []byte("\r")); err != nil {
		t.Fatal(err)
	}
	r.resumedOn(info, "1.0")
}

func TestBackgroundTasksAreFollowedOn(t *testing.T) {
	h, id, pids := taskAgent(t, 2)
	report(t, h, id, agentstate.Report{Event: agentstate.Prompted})
	report(t, h, id, agentstate.Report{Event: agentstate.Finished, Background: 2, Programs: 2})
	eventually(t, "the tasks are found", func() bool {
		s, _ := h.get(id)
		s.tasks.mu.Lock()
		defer s.tasks.mu.Unlock()
		return len(s.tasks.leaders) == 2
	})
	h = movedTo(t, h, h.opts)
	runs(t, h, id, 2)
	for i, pid := range pids {
		if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		runs(t, h, id, 1-i)
	}
}

// TestAStoppedReadTakesNothing stops both kinds of a read while the program
// writes: what it did not give is still there.
func TestAStoppedReadTakesNothing(t *testing.T) {
	for name, open := range map[string]func(*os.File) (*output, error){"as on this system": newOutput, "as on macOS": newWaitingOutput} {
		t.Run(name, func(t *testing.T) {
			master, terminal, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer master.Close()
			defer terminal.Close()
			raw := exec.Command("stty", "raw")
			raw.Stdin = terminal
			if out, err := raw.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			const count = 20000
			go func() {
				for i := range count {
					_, _ = fmt.Fprintf(terminal, "%d\n", i)
				}
			}()
			var got strings.Builder
			for stopped := 0; stopped < 20 || !strings.HasSuffix(got.String(), fmt.Sprintf("\n%d\n", count-1)); stopped++ {
				out, err := open(master)
				if err != nil {
					t.Fatal(err)
				}
				read := make(chan error, 1)
				go func() {
					buf := make([]byte, 1000)
					for {
						n, err := out.read(buf)
						got.Write(buf[:n])
						if err != nil {
							read <- err
							return
						}
					}
				}()
				time.Sleep(time.Millisecond)
				out.stop()
				select {
				case err := <-read:
					if !errors.Is(err, errStopped) {
						t.Fatalf("after %d bytes: %v", got.Len(), err)
					}
				case <-time.After(5 * time.Second):
					t.Fatal("the read does not end")
				}
				out.close()
			}
			lines := strings.Split(got.String(), "\n")
			for i := range count {
				if lines[i] != fmt.Sprint(i) {
					t.Fatalf("line %d is %q", i, lines[i])
				}
			}
		})
	}
}
