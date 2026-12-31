package elsewhere

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/memsync"
	"github.com/stevetosak/booster/internal/ownstart"
)

// machine is a stand-in for kalfa, in a bubble of synctest. The test holds mu, but for the
// time that it lets go on.
type machine struct {
	mu   sync.Mutex
	list kalfa.Elsewhere
	err  error // of the list
	came kalfa.Continued
	no   error // why a click is refused

	reads  int
	clicks []string
	going  bool
	synced kalfa.SyncAnswer
	ended  []string
	starts *ownstart.Starts
}

func (m *machine) OtherMachines(context.Context) ([]string, error) { return []string{"macbook"}, nil }

func (m *machine) Elsewhere(context.Context) (kalfa.Elsewhere, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reads++
	list, err := m.list, m.err
	m.mu.Unlock()
	time.Sleep(100 * time.Millisecond)
	m.mu.Lock()
	return list, err
}

func (m *machine) ContinueHere(_ context.Context, project, id, key string) (kalfa.Continued, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.going {
		panic("two clicks at a time")
	}
	m.going = true
	m.clicks = append(m.clicks, project+" "+id)
	if cause, ok := m.starts.Cause(key); !ok || cause.Act != ownstart.Continued {
		panic("kalfa runs without the key of a click")
	}
	m.mu.Unlock()
	time.Sleep(5 * time.Second)
	m.mu.Lock()
	m.going = false
	return m.came, m.no
}

func (m *machine) SyncState(context.Context) (kalfa.SyncAnswer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.synced, nil
}

func (m *machine) RunSync(context.Context, kalfa.SyncAsk) (kalfa.SyncAnswer, error) {
	return m.SyncState(nil)
}

const harbor = "github.com/pier/harbor"

func work(id string) kalfa.WorkElsewhere {
	return kalfa.WorkElsewhere{ID: id, Project: harbor, Role: kalfa.RoleWorker, Goal: "The goal of " + id, From: kalfa.MachineOfWork{Machine: "macbook"}}
}

// inBubble runs test with a core whose kalfa has two works to list.
func inBubble(t *testing.T, test func(t *testing.T, m *machine, e *Elsewhere)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		m := &machine{
			starts: ownstart.New(),
			list:   kalfa.Elsewhere{Syncs: true, Machine: "desk", Works: []kalfa.WorkElsewhere{work("feat-tides"), work("feat-lamp")}},
			came:   kalfa.Continued{From: "macbook", How: kalfa.HowStarted, Session: kalfa.HostSession{Host: kalfa.HostBooster, ID: "s1"}},
			synced: kalfa.SyncAnswer{Syncs: true, Sync: kalfa.Sync{State: kalfa.SyncInStep}},
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		test(t, m, New(Options{Kalfa: m, Starts: m.starts, Ended: func(project string) {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.ended = append(m.ended, project)
		}}))
		m.after(time.Minute)
	})
}

func (m *machine) after(d time.Duration) {
	m.mu.Unlock()
	time.Sleep(d)
	synctest.Wait()
	m.mu.Lock()
}

func ids(v View) (out []string) {
	for _, w := range v.Works {
		out = append(out, w.ID)
	}
	return out
}

func TestTheListIsAsNewAsTheLastSync(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		syncs := memsync.New(memsync.Options{Kalfa: m})
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		go syncs.Run(ctx)
		go e.Follow(ctx, syncs)
		if v := e.View(); v.Stand != memsync.Asking || v.Works == nil || v.Code == nil || v.Clicks == nil {
			t.Errorf("before the first sync: %+v", v)
		}
		m.after(10 * time.Second)
		if v := e.View(); v.Stand != memsync.On || v.Machine != "desk" || !slices.Equal(ids(v), []string{"feat-tides", "feat-lamp"}) {
			t.Fatalf("after it: %+v", v)
		}
		m.list.Works = m.list.Works[:1]
		at := time.Now()
		m.synced.Tried = &at
		syncs.Say(memsync.Wake)
		m.after(10 * time.Second)
		if v := e.View(); !slices.Equal(ids(v), []string{"feat-tides"}) {
			t.Errorf("after the next one: %v", ids(v))
		}
	})
}

func TestAMachineThatDoesNotSyncHasNoList(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		m.synced = kalfa.SyncAnswer{}
		syncs := memsync.New(memsync.Options{Kalfa: m})
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		go syncs.Run(ctx)
		go e.Follow(ctx, syncs)
		m.after(10 * time.Second)
		if v := e.View(); v.Stand != memsync.Off || len(v.Works) != 0 || m.reads != 0 {
			t.Errorf("%+v, and kalfa was asked %d times", v, m.reads)
		}
	})
}

// TestAListThatDoesNotCome: an old kalfa leaves booster as it was, and one that fails for a
// moment takes nothing away.
func TestAListThatDoesNotCome(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		look := func() View { e.Look(); m.after(time.Second); return e.View() }
		look()
		m.err = errors.New("the disk is full")
		if v := look(); v.Stand != memsync.On || len(v.Works) != 2 || v.Fault != "the disk is full" {
			t.Errorf("a fault: %+v", v)
		}
		m.err = nil
		if v := look(); v.Fault != "" {
			t.Errorf("after it: %+v", v)
		}
		for err, want := range map[error]memsync.Stand{kalfa.ErrOld: memsync.Old, kalfa.ErrNotInstalled: memsync.Missing} {
			m.err = err
			if v := look(); v.Stand != want || len(v.Works) != 0 || v.Fault != "" {
				t.Errorf("%v: %+v", err, v)
			}
		}
		m.err, m.list = nil, kalfa.Elsewhere{}
		if v := look(); v.Stand != memsync.Off || len(v.Works) != 0 {
			t.Errorf("it syncs no more: %+v", v)
		}
	})
}

// TestCodeBesideTheWorks comes and goes with the list; an older kalfa does not tell of it.
func TestCodeBesideTheWorks(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		look := func() View { e.Look(); m.after(time.Second); return e.View() }
		if v := look(); v.Code == nil || len(v.Code) != 0 {
			t.Errorf("an older kalfa: %+v", v.Code)
		}
		m.list.Code = []kalfa.OtherCode{{Project: harbor, Branch: "main", From: kalfa.MachineOfWork{Machine: "macbook"}, Command: "kalfa sync pickup main"}}
		if v := look(); !reflect.DeepEqual(v.Code, m.list.Code) || len(v.Works) != 2 {
			t.Errorf("code came: %+v", v)
		}
		m.err = errors.New("the disk is full")
		if v := look(); len(v.Code) != 1 {
			t.Errorf("a fault: %+v", v)
		}
		m.err, m.list = nil, kalfa.Elsewhere{}
		if v := look(); v.Code == nil || len(v.Code) != 0 {
			t.Errorf("it syncs no more: %+v", v)
		}
	})
}

func TestLooksThatComeTogetherShareOneRead(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		for range 5 {
			e.Look()
		}
		m.after(time.Second)
		if m.reads != 2 { // the one that ran, and one that sees all that came before the last look
			t.Errorf("kalfa was asked %d times, want 2", m.reads)
		}
	})
}

func TestAClickGoesOnWithNobodyWaiting(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		e.Look()
		m.after(time.Second)
		if err := e.Continue(harbor, "feat-tides"); err != nil {
			t.Fatal(err)
		}
		m.after(time.Second)
		if v := e.View(); len(v.Clicks) != 1 || !v.Clicks[0].goesOn() || !reflect.DeepEqual(v.Clicks[0].Work, work("feat-tides")) || len(v.Works) != 2 {
			t.Fatalf("while it goes on: %+v", v)
		}
		// The same click again does nothing more.
		if err := e.Continue(harbor, "feat-tides"); err != nil {
			t.Fatal(err)
		}
		m.list.Works = m.list.Works[1:]
		m.after(20 * time.Second)
		v := e.View()
		if len(m.clicks) != 1 || len(v.Clicks) != 1 || v.Clicks[0].Came == nil || v.Clicks[0].Came.Session.ID != "s1" || v.Clicks[0].Refused != nil {
			t.Errorf("after it: kalfa ran %q, and the view is %+v", m.clicks, v)
		}
		if !slices.Equal(ids(v), []string{"feat-lamp"}) || !slices.Equal(m.ended, []string{harbor}) {
			t.Errorf("after it the list is %v, and what a click changes was read again for %q", ids(v), m.ended)
		}
	})
}

func TestARefusedClickLeavesTheWorkInTheList(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		e.Look()
		m.after(time.Second)
		click := func() Click {
			t.Helper()
			if err := e.Continue(harbor, "feat-tides"); err != nil {
				t.Fatal(err)
			}
			m.after(20 * time.Second)
			v := e.View()
			if len(v.Clicks) != 1 {
				t.Fatalf("the clicks: %+v", v.Clicks)
			}
			return v.Clicks[0]
		}
		m.no = &kalfa.Refusal{Reason: "changes-here", Message: "the branch has changes here"}
		if c := click(); !reflect.DeepEqual(c.Refused, m.no) || c.Came != nil {
			t.Errorf("a refusal: %+v", c)
		}
		if got := ids(e.View()); len(got) != 2 {
			t.Errorf("the list is %v", got)
		}
		m.no = errors.New("kalfa did not answer within 2m0s")
		if c := click(); c.Refused == nil || c.Refused.Reason != kalfa.RefusedOther || c.Refused.Message != m.no.Error() {
			t.Errorf("a fault: %+v", c)
		}
		// The same click finishes it.
		m.no = nil
		if c := click(); c.Came == nil || c.Refused != nil {
			t.Errorf("the click after it: %+v", c)
		}
	})
}

// TestTheBranchesAreJoined: the reason of the click stays until the list, which has it too,
// has it no more, and the list can be a read behind the click. Once the list has the reason,
// that of the click is the same one: what the other machine sends since makes git's command
// an old one, and kalfa's own stands in its place again.
func TestTheBranchesAreJoined(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		looks := func(what string, clicks int) {
			t.Helper()
			e.Look()
			m.after(time.Second)
			if v := e.View(); len(v.Clicks) != clicks {
				t.Errorf("%s: the clicks are %+v, want %d", what, v.Clicks, clicks)
			}
		}
		both := &kalfa.Refusal{Reason: kalfa.RefusedBothWentOn, Message: "both machines committed on feat/tides:\ngit merge refs/x"}
		says := func(want *kalfa.Refusal) {
			t.Helper()
			if v := e.View(); len(v.Clicks) != 1 || !reflect.DeepEqual(v.Clicks[0].Refused, want) {
				t.Errorf("the click says %+v, want %+v", v.Clicks, want)
			}
		}
		looks("at first", 0)
		m.no = both
		if err := e.Continue(harbor, "feat-tides"); err != nil {
			t.Fatal(err)
		}
		m.after(20 * time.Second)
		looks("the list does not know it yet", 1)
		says(both)
		m.list.Works = []kalfa.WorkElsewhere{work("feat-tides"), work("feat-lamp")}
		m.list.Works[0].Refused = both
		looks("the list knows it", 1)
		says(both)
		more := &kalfa.Refusal{Reason: kalfa.RefusedBothWentOn, Message: "both machines went on with feat/tides:\nkalfa agents continue feat-tides"}
		m.list.Works = []kalfa.WorkElsewhere{work("feat-tides"), work("feat-lamp")}
		m.list.Works[0].Refused = more
		looks("the other machine sent more", 1)
		says(more)
		m.list.Works = []kalfa.WorkElsewhere{work("feat-tides"), work("feat-lamp")}
		looks("they are joined", 0)
	})
}

// TestClicksOnTwoWorks run one after the other, and each is shown from its click on.
func TestClicksOnTwoWorks(t *testing.T) {
	inBubble(t, func(t *testing.T, m *machine, e *Elsewhere) {
		for _, id := range []string{"feat-tides", "feat-lamp", "feat-unlisted"} {
			if err := e.Continue(harbor, id); err != nil {
				t.Fatal(err)
			}
		}
		m.after(time.Second)
		if v := e.View(); len(v.Clicks) != 3 || !v.Clicks[2].goesOn() {
			t.Errorf("at once: %+v", v.Clicks)
		}
		m.after(time.Minute)
		if len(m.clicks) != 3 {
			t.Errorf("kalfa ran %q", m.clicks)
		}
	})
}

func TestOldClicksLeave(t *testing.T) {
	ended := func(id string) Click { return Click{Work: work(id), Refused: &kalfa.Refusal{}} }
	clicks := []Click{{Work: work("goes-on")}}
	for i := range kept + 3 {
		clicks = withClick(clicks, ended(string(rune('a'+i))))
	}
	if len(clicks) != kept || clicks[0].Work.ID != "goes-on" || clicks[1].Work.ID != "e" {
		t.Errorf("%d clicks, the first ones of %s and %s", len(clicks), clicks[0].Work.ID, clicks[1].Work.ID)
	}
	if clicks = withClick(clicks, ended("e")); len(clicks) != kept || clicks[kept-1].Work.ID != "e" || clicks[1].Work.ID != "f" {
		t.Errorf("the same work again: %+v", clicks)
	}
}

func TestACoreThatTakesNoWork(t *testing.T) {
	e := New(Options{})
	e.Look()
	if err := e.Continue(harbor, "feat-tides"); !errors.Is(err, ErrOff) {
		t.Errorf("a click: %v", err)
	}
	if v := e.View(); v.Stand != memsync.Off || len(v.Clicks) != 0 {
		t.Errorf("%+v", v)
	}
}
