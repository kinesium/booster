package memsync

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

// machine is a Runner with a stand-in for kalfa, in a bubble of synctest whose clock
// goes on by itself. The test holds mu, but for the time that it lets go on.
type machine struct {
	*Runner
	t     *testing.T
	began time.Time
	mu    sync.Mutex
	// answer is what kalfa says from now on, and takes how long a run of it is.
	answer kalfa.SyncAnswer
	err    error
	takes  time.Duration
	window bool
	slept  time.Duration // how much further the time of day is than the timers
	way    string
	others []string // the other machines, and why kalfa does not say them
	unsaid error
	file   string // what the Operator was told
	names  string // the file of the other machines
	first  func(context.Context)

	states []time.Duration // when kalfa was asked with no network, since the start
	named  []time.Duration // when it was asked for the other machines
	runs   []time.Duration // when each run began
	asks   []kalfa.SyncAsk
	going  bool
	took   [][]string
}

func (m *machine) SyncState(context.Context) (kalfa.SyncAnswer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states = append(m.states, time.Since(m.began))
	answer := m.answer
	answer.Changed = nil
	return answer, m.err
}

func (m *machine) RunSync(_ context.Context, ask kalfa.SyncAsk) (kalfa.SyncAnswer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.going {
		m.t.Error("two runs at a time")
	}
	m.going = true
	m.runs, m.asks = append(m.runs, time.Since(m.began)), append(m.asks, ask)
	takes := m.takes
	m.mu.Unlock()
	time.Sleep(takes)
	m.mu.Lock()
	m.going = false
	return m.answer, m.err
}

func (m *machine) OtherMachines(context.Context) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.named = append(m.named, time.Since(m.began))
	return m.others, m.unsaid
}

// stands is an answer with a state.
func stands(state string) kalfa.SyncAnswer {
	a := kalfa.SyncAnswer{Syncs: true, Sync: kalfa.Sync{State: state, OldKalfaOn: []string{}}}
	if state == kalfa.SyncBlocked {
		a.Block = &kalfa.SyncBlock{Kind: "old-kalfa", Reason: "the home has the form 9", Files: []string{}}
	}
	return a
}

// inBubble runs a core whose kalfa is as set makes it, and then test.
func inBubble(t *testing.T, set func(*machine), test func(*machine)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		m := &machine{t: t, began: time.Now(), answer: stands(kalfa.SyncInStep), takes: time.Second, way: "10.0.0.2"}
		if set != nil {
			set(m)
		}
		held := func(f func()) { m.mu.Lock(); defer m.mu.Unlock(); f() }
		m.Runner = New(Options{
			Kalfa:  m,
			Window: func() (open bool) { held(func() { open = m.window }); return open },
			Took:   func(paths []string) { held(func() { m.took = append(m.took, paths) }) },
			File:   m.file,
			Names:  m.names,
			First:  m.first, FirstAtMost: firstAtMost,
		})
		m.clock.wall = func() (now time.Time) { held(func() { now = time.Now().Add(m.slept) }); return now }
		m.clock.way = func() (way string) { held(func() { way = m.way }); return way }
		ctx, stop := context.WithCancel(t.Context())
		go m.Run(ctx)
		m.mu.Lock()
		test(m)
		stop()
		m.pass(m.takes) // the run that goes on ends by itself
	})
}

// pass lets the time go on, until all that comes with it is done.
func (m *machine) pass(d time.Duration) {
	m.mu.Unlock()
	defer m.mu.Lock()
	time.Sleep(d)
	synctest.Wait()
}

func (m *machine) now(ask kalfa.SyncAsk) View {
	m.mu.Unlock()
	defer m.mu.Lock()
	return m.Now(m.t.Context(), ask)
}

// after lets the time go on, and gives the runs that began in it.
func (m *machine) after(d time.Duration) []time.Duration {
	m.t.Helper()
	had := len(m.runs)
	from := time.Since(m.began)
	m.pass(d)
	var out []time.Duration
	for _, at := range m.runs[had:] {
		out = append(out, at-from)
	}
	return out
}

func (m *machine) want(what string, got []time.Duration, want ...time.Duration) {
	m.t.Helper()
	if !slices.Equal(got, want) {
		m.t.Errorf("%s: runs after %v, want %v", what, got, want)
	}
}

func TestEachEventStartsARun(t *testing.T) {
	for event, happens := range map[Event]func(*machine){
		Wake:    func(m *machine) { m.slept += time.Hour },
		Network: func(m *machine) { m.way = "10.0.0.7" },
		Focus:   func(m *machine) { m.Say(Focus) },
		Opened:  func(m *machine) { m.Say(Opened) },
		Card:    func(m *machine) { m.Say(Card) },
	} {
		t.Run(string(event), func(t *testing.T) {
			inBubble(t, nil, func(m *machine) {
				m.want("the core's start", m.after(time.Minute+time.Second), gather)
				m.want("with no event and no window", m.after(time.Hour))
				happens(m)
				if got := m.after(time.Minute); len(got) != 1 || got[0] > lookEvery+gather {
					t.Errorf("runs after %v, want one within %v", got, lookEvery+gather)
				}
				m.want("after that", m.after(time.Hour))
			})
		})
	}
}

func TestARunComesByItselfWhileAWindowIsOpen(t *testing.T) {
	inBubble(t, func(m *machine) { m.window = true }, func(m *machine) {
		m.after(gather + m.takes)
		m.want("six minutes", m.after(6*every/2+10*time.Second), every, 2*every+m.takes, 3*every+2*m.takes)
		m.window = false
		m.want("with the window closed", m.after(time.Hour))
		m.window = true
		if got := m.after(every); len(got) != 1 {
			t.Errorf("a window that opened again: runs after %v, want one", got)
		}
	})
}

// TestNoNetworkIsNoEvent: only a way to the internet that is there again is one.
func TestNoNetworkIsNoEvent(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		m.after(time.Minute)
		m.way = ""
		m.want("with no network", m.after(time.Minute))
		m.way = "10.0.0.2"
		if got := m.after(time.Minute); len(got) != 1 {
			t.Errorf("the same network again: runs after %v, want one", got)
		}
	})
}

// TestAMachineThatIsLateDidNotSleep: a look can come late under a load.
func TestAMachineThatIsLateDidNotSleep(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		m.after(time.Minute)
		m.slept += asleep
		m.want("ten seconds late", m.after(time.Minute))
	})
}

func TestEventsShareARun(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		m.after(time.Minute)
		for range 5 {
			m.Say(Card)
			m.Say(Wake)
			m.Say(Focus)
			m.pass(gather / 10)
		}
		m.want("events that come together", m.after(time.Minute), gather/2)

		m.takes = 10 * time.Second
		m.Say(Card)
		m.pass(2 * gather)
		for range 5 {
			m.Say(Card) // the run that goes on may be past it
			m.pass(gather / 10)
		}
		m.want("events while a run goes on", m.after(time.Minute), gather+m.takes-2*gather-gather/2)
	})
}

// TestALookThatCameTooEarlyGetsItsRun once the machine was in step for a while: the other
// one may have sent something right after the last run here. No window is open, so nothing
// but the looks can start it.
func TestALookThatCameTooEarlyGetsItsRun(t *testing.T) {
	for _, look := range []Event{Focus, Opened} {
		t.Run(string(look), func(t *testing.T) {
			inBubble(t, nil, func(m *machine) {
				m.after(gather + m.takes)
				m.Say(look)
				m.want("one look", m.after(time.Hour), fresh)

				m.Say(look)
				m.want("a look at a machine that ran long ago", m.after(gather+m.takes), gather)
				for range 5 {
					m.Say(look)
					m.Say(Focus)
					m.want("many in a row", m.after(3*time.Second))
				}
				m.want("one run for them all", m.after(time.Hour), fresh-15*time.Second)
			})
		})
	}
}

// TestALookDuringARun: that one may be past what the other machine sends.
func TestALookDuringARun(t *testing.T) {
	inBubble(t, func(m *machine) { m.takes = 10 * time.Second }, func(m *machine) {
		m.pass(gather + 4*time.Second)
		m.Say(Focus)
		m.Say(Opened)
		m.want("in step", m.after(time.Hour), 6*time.Second+fresh)

		m.answer = stands(kalfa.SyncBlocked)
		m.Say(Focus)
		m.pass(gather + 4*time.Second)
		m.Say(Opened)
		m.want("blocked", m.after(time.Hour), 6*time.Second+gather)
	})
}

// TestARunThatCameMeanwhileIsForTheLookToo, whatever started it.
func TestARunThatCameMeanwhileIsForTheLookToo(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		m.after(gather + m.takes)
		m.Say(Focus)
		m.pass(3 * time.Second)
		m.Say(Card)
		m.want("a card after it", m.after(time.Hour), gather)

		m.Say(Card)
		m.pass(gather + m.takes)
		m.Say(Focus)
		m.now(kalfa.SyncAsk{})
		m.want("a run now after it", m.after(time.Hour))
	})
}

// TestAFailedRunComesAgain: after a wait that doubles, and that an event which changes
// what there was begins anew.
func TestAFailedRunComesAgain(t *testing.T) {
	fault := errors.New("kalfa sync run did not answer within 25s")
	busy := stands(kalfa.SyncInStep)
	busy.Busy = true
	for name, set := range map[string]func(*machine){
		"offline":                      func(m *machine) { m.answer = stands(kalfa.SyncOffline) },
		"something still waits":        func(m *machine) { m.answer = stands(kalfa.SyncWaiting) },
		"another process is at a sync": func(m *machine) { m.answer = busy },
		"no answer":                    func(m *machine) { m.answer, m.err = kalfa.SyncAnswer{}, fault },
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(m *machine) { m.takes = 0 }, func(m *machine) {
				m.after(gather / 2)
				m.after(gather)
				set(m)
				m.Say(Card)
				at := gather
				want := []time.Duration{at}
				for _, wait := range []time.Duration{5, 10, 20, 40, 80, 160, 300, 300} {
					at += wait * time.Second
					want = append(want, at)
				}
				m.want("in a row", m.after(at+time.Second), want...)
				m.slept += time.Hour
				if got := m.after(30 * time.Second); len(got) < 3 || got[1]-got[0] != again || got[2]-got[1] != 2*again {
					t.Errorf("after a wake: %v, want the short waits again", got)
				}
				m.answer, m.err = stands(kalfa.SyncInStep), nil
				m.after(time.Minute)
				m.want("once it is in step", m.after(time.Hour))
			})
		})
	}
}

// TestWithAWindowOpenAFailedRunComesAgainSoon, however long it fails.
func TestWithAWindowOpenAFailedRunComesAgainSoon(t *testing.T) {
	inBubble(t, func(m *machine) { m.takes, m.window, m.answer = 0, true, stands(kalfa.SyncOffline) }, func(m *machine) {
		got := m.after(time.Hour)
		m.want("the first ones", got[:6], 1*time.Second, 6*time.Second, 16*time.Second, 36*time.Second, 66*time.Second, 96*time.Second)
		for i := 1; i < len(got); i++ {
			if wait := got[i] - got[i-1]; wait > againInWindow {
				t.Fatalf("a wait of %v, want %v at most", wait, againInWindow)
			}
		}
		m.window = false
		got = m.after(time.Hour)
		if last := got[len(got)-1] - got[len(got)-2]; last != againAtMost {
			t.Errorf("with the window closed: a wait of %v, want %v", last, againAtMost)
		}
	})
}

// TestAWindowThatOpensInALongWait says nothing when it gets the focus before it is connected.
func TestAWindowThatOpensInALongWait(t *testing.T) {
	inBubble(t, func(m *machine) { m.takes, m.answer = 0, stands(kalfa.SyncOffline) }, func(m *machine) {
		m.after(time.Hour)
		for had := len(m.runs); len(m.runs) == had; {
			m.pass(time.Second)
		}
		m.want("in the long wait", m.after(time.Minute))
		m.window = true
		if got := m.after(againInWindow); len(got) == 0 {
			t.Errorf("no run in the first %v of the window", againInWindow)
		}
	})
}

// TestAnInternetThatReturnsBehindTheSameAddress is no event. At the worst it returns when a
// run has just begun that still fails.
func TestAnInternetThatReturnsBehindTheSameAddress(t *testing.T) {
	for name, takes := range map[string]time.Duration{
		"tries that fail at once":          300 * time.Millisecond,
		"tries that take their whole time": limit,
	} {
		t.Run(name, func(t *testing.T) {
			inBubble(t, func(m *machine) { m.window = true }, func(m *machine) {
				m.after(time.Minute)
				m.takes, m.answer = takes, stands(kalfa.SyncOffline)
				m.after(time.Hour)
				for had := len(m.runs); len(m.runs) == had; {
					m.pass(100 * time.Millisecond)
				}
				back := time.Now()
				m.pass(takes)
				m.takes, m.answer = 5*time.Second, stands(kalfa.SyncInStep)
				for v := m.View(); v.Sync.State != kalfa.SyncInStep || v.Sync.Busy; v = m.View() {
					m.pass(time.Second)
				}
				if took := time.Since(back); took >= time.Minute {
					t.Errorf("in step after %v, want less than a minute", took)
				} else {
					t.Logf("in step after %v", took)
				}
			})
		})
	}
}

// traced gives the lines of runs that the log got since it was asked last.
func traced(t *testing.T) (lines func() []string) {
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return func() (runs []string) {
		for line := range strings.Lines(out.String()) {
			if _, run, ok := strings.Cut(strings.TrimSpace(line), "memory sync: a run started by "); ok {
				runs = append(runs, run)
			}
		}
		out.Reset()
		return runs
	}
}

func sameLines(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

// TestTheLogOfAWake has a line for each run up to the first good one, also where the state
// stays the same, and none for a usual run.
func TestTheLogOfAWake(t *testing.T) {
	for _, event := range []Event{Wake, Network} {
		t.Run(string(event), func(t *testing.T) {
			lines := traced(t)
			usual := func(m *machine) {
				m.Say(Card)
				m.pass(time.Minute)
				m.Say(Focus)
				m.pass(3 * every)
			}
			inBubble(t, func(m *machine) { m.takes, m.window = 300*time.Millisecond, true }, func(m *machine) {
				usual(m)
				m.answer = stands(kalfa.SyncOffline)
				usual(m)
				sameLines(t, "usual runs, good and failed", lines())

				had := len(m.runs)
				m.Say(event)
				m.pass(8 * time.Second)
				m.Say(Card)
				m.pass(2 * time.Second)
				m.answer = stands(kalfa.SyncInStep)
				m.pass(time.Minute)
				got := lines()
				sameLines(t, "from the event to the first good one", got,
					string(event)+" took 300ms: offline; the next one comes in 5s",
					"the wait after a failed run took 300ms: offline; the next one comes in 10s",
					"a card took 300ms: offline; the next one comes in 20s",
					"the wait after a failed run took 300ms: in-step; the next one comes in 2m0s",
				)
				if runs := len(m.runs) - had; runs != len(got) {
					t.Errorf("%d lines for %d runs", len(got), runs)
				}
				usual(m)
				sameLines(t, "usual runs after it", lines())
			})
		})
	}
}

// TestTheLogOfARunThatDidNotGetThrough: no answer, a block, whose reason can name what the
// Operator wrote, and the run before a sleep.
func TestTheLogOfARunThatDidNotGetThrough(t *testing.T) {
	lines := traced(t)
	inBubble(t, nil, func(m *machine) {
		m.after(time.Minute)
		m.takes = 10 * time.Second
		m.Say(Card)
		m.pass(3 * time.Second)
		m.Say(Wake)
		m.pass(9 * time.Second)
		sameLines(t, "the run from before the wake", lines())
		m.err = errors.New("kalfa sync run did not answer within 25s")
		m.pass(9 * time.Second)
		sameLines(t, "the run for the wake", lines(), "a wake from sleep took 10s: no answer: kalfa sync run did not answer within 25s; the next one comes in 5s")

		m.answer, m.err = stands(kalfa.SyncInStep), nil
		m.answer.Busy = true
		m.pass(15 * time.Second)
		sameLines(t, "a sync of another process", lines(), "the wait after a failed run took 10s: in-step, while another process syncs; the next one comes in 10s")

		m.answer = stands(kalfa.SyncBlocked)
		m.now(kalfa.SyncAsk{})
		sameLines(t, "a block before a sleep", lines(), "a sleep took 10s: blocked (old-kalfa); the next one comes with an event")

		m.Say(Card)
		m.pass(time.Minute)
		sameLines(t, "a card while it is blocked", lines())

		m.answer = kalfa.SyncAnswer{}
		m.Say(Wake)
		m.pass(time.Minute)
		m.Say(Wake)
		m.pass(time.Minute)
		sameLines(t, "a machine that does not sync any more", lines())
	})
}

// TestABlockWaitsForAPerson: no run comes again by itself, and the usual events start
// one all the same, the focus at once: the Operator comes back from the repair.
func TestABlockWaitsForAPerson(t *testing.T) {
	inBubble(t, func(m *machine) { m.answer = stands(kalfa.SyncBlocked) }, func(m *machine) {
		m.after(gather + m.takes)
		if v := m.View(); v.Stand != On || v.Sync.Block == nil || v.Sync.Block.Kind != "old-kalfa" {
			t.Fatalf("the view: %+v", v)
		}
		m.want("with no event", m.after(time.Hour))
		for _, e := range []Event{Card, Focus, Opened, Network, Wake} {
			m.Say(e)
			m.want(string(e), m.after(gather+m.takes), gather)
		}
		m.answer = stands(kalfa.SyncInStep)
		m.Say(Focus)
		m.after(gather + m.takes)
		if v := m.View(); v.Sync.State != kalfa.SyncInStep || v.Sync.Block != nil {
			t.Errorf("after the repair: %+v", v.Sync)
		}
	})
}

// TestNoSyncToTellOf: such a core starts no run, and asks now and then whether that is
// still so.
func TestNoSyncToTellOf(t *testing.T) {
	for stand, set := range map[Stand]func(*machine){
		Off:     func(m *machine) { m.answer = kalfa.SyncAnswer{} },
		Old:     func(m *machine) { m.err = kalfa.ErrOld },
		Missing: func(m *machine) { m.err = kalfa.ErrNotInstalled },
	} {
		t.Run(string(stand), func(t *testing.T) {
			inBubble(t, func(m *machine) { set(m); m.window = true }, func(m *machine) {
				m.want("the start", m.after(time.Hour))
				if want := (View{Stand: stand, Machines: []string{}}); !reflect.DeepEqual(m.View(), want) {
					t.Errorf("the view: %+v, want %+v", m.View(), want)
				}
				m.Say(Card)
				m.way = "10.0.0.7"
				m.want("a card and the network", m.after(time.Minute))
				if len(m.states) != 1 {
					t.Errorf("kalfa was asked %d times before a focus, want once", len(m.states))
				}
				for range 30 {
					m.Say(Focus)
					m.after(3 * time.Second)
				}
				if n := len(m.states); n != 3 { // at once, and after a minute
					t.Errorf("kalfa was asked %d times, want 3", n)
				}
				m.err = errors.New("no disk")
				m.after(offFor)
				m.Say(Focus)
				m.want("a kalfa that fails", m.after(time.Hour))
				if want := (View{Stand: stand, Machines: []string{}}); !reflect.DeepEqual(m.View(), want) {
					t.Errorf("a kalfa that fails: %+v, want no word of it", m.View())
				}
				m.answer, m.err = stands(kalfa.SyncInStep), nil
				m.Say(Focus)
				m.want("once it syncs", m.after(gather+m.takes), gather)
				if m.View().Stand != On {
					t.Errorf("the view: %+v", m.View())
				}
			})
		})
	}
}

func TestACoreThatStartsNoSync(t *testing.T) {
	r := New(Options{})
	r.Say(Start)
	r.Run(t.Context()) // it ends at once
	if v := r.Now(t.Context(), kalfa.SyncAsk{}); v.Stand != Off || v.Sync != nil || v.Block != nil {
		t.Errorf("the view: %+v", v)
	}
}

// TestAWakeIsForOthersToo: what else has to look after a wake knows of it also where
// nothing syncs.
func TestAWakeIsForOthersToo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var slept time.Duration
		way, woke := "10.0.0.2", 0
		held := func(f func()) { mu.Lock(); defer mu.Unlock(); f() }
		r := New(Options{Woke: func() { held(func() { woke++ }) }})
		r.clock.wall = func() (now time.Time) { held(func() { now = time.Now().Add(slept) }); return now }
		r.clock.way = func() (at string) { held(func() { at = way }); return at }
		ctx, stop := context.WithCancel(t.Context())
		go r.Run(ctx)
		for _, c := range []struct {
			what string
			do   func()
			want int
		}{
			{"nothing", func() {}, 0},
			{"a sleep", func() { slept = time.Hour }, 1},
			{"no network", func() { way = "" }, 1},
			{"the network", func() { way = "10.0.0.3" }, 2},
		} {
			held(c.do)
			time.Sleep(2 * lookEvery)
			held(func() {
				if woke != c.want {
					t.Errorf("after %s: %d words, want %d", c.what, woke, c.want)
				}
			})
		}
		stop()
		synctest.Wait()
	})
}

func TestWhatComesAfterASyncWaitsForIt(t *testing.T) {
	inBubble(t, func(m *machine) { m.takes = 10 * time.Second }, func(m *machine) {
		m.after(gather + m.takes + time.Second)
		m.Say(Wake)
		began := time.Now()
		m.mu.Unlock()
		m.Settled(m.t.Context())
		m.mu.Lock()
		if waited := time.Since(began); waited < gather+m.takes || waited > 2*gather+m.takes {
			t.Errorf("it waited %v for a run of %v", waited, m.takes)
		}
		m.Say(Wake)
		began = time.Now()
		m.mu.Unlock()
		ctx, stop := context.WithTimeout(m.t.Context(), 3*time.Second)
		m.Settled(ctx)
		stop()
		m.mu.Lock()
		if waited := time.Since(began); waited != 3*time.Second {
			t.Errorf("it waited %v, and had to go on after 3 s", waited)
		}
		m.after(m.takes)
	})
}

// TestAKalfaThatGivesNoAnswer keeps what it said before, with the reason.
func TestAKalfaThatGivesNoAnswer(t *testing.T) {
	inBubble(t, func(m *machine) { m.err = errors.New("no disk") }, func(m *machine) {
		m.after(gather)
		if want := (View{Stand: Asking, Machines: []string{}, Fault: "no disk"}); !reflect.DeepEqual(m.View(), want) {
			t.Errorf("before the first answer: %+v, want %+v", m.View(), want)
		}
		m.err = nil
		m.want("after it", m.after(time.Minute), again)
		m.err = errors.New("no disk")
		m.Say(Card)
		m.after(gather + m.takes)
		if v := m.View(); v.Stand != On || v.Fault != "no disk" || v.Sync == nil || v.Sync.State != kalfa.SyncInStep || v.Sync.Busy {
			t.Errorf("after an answer: %+v, %+v", v, v.Sync)
		}
	})
}

func TestTheViewsOfARun(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		views, stop := m.Subscribe()
		defer stop()
		next := func(want View) {
			t.Helper()
			m.pass(0)
			if got := <-views; !reflect.DeepEqual(got, want) {
				t.Errorf("the view: %+v %+v, want %+v %+v", got, got.Sync, want, want.Sync)
			}
		}
		inStep := func(busy bool, old ...string) View {
			return View{Stand: On, Machines: []string{}, Sync: &kalfa.Sync{State: kalfa.SyncInStep, Busy: busy, OldKalfaOn: append([]string{}, old...)}}
		}
		next(View{Stand: Asking, Machines: []string{}})
		m.pass(gather)
		next(inStep(true))
		m.pass(m.takes)
		next(inStep(false))
		m.answer.OldKalfaOn = []string{"desk"}
		m.Say(Card)
		m.pass(gather)
		next(inStep(true))
		m.pass(m.takes)
		next(inStep(false, "desk"))
	})
}

// TestTheViewsOfAnUpdate: they say it until the first run with the new kalfa has ended. One
// that began before the update was done says nothing of what this repaired.
func TestTheViewsOfAnUpdate(t *testing.T) {
	inBubble(t, func(m *machine) { m.answer = stands(kalfa.SyncBlocked) }, func(m *machine) {
		m.pass(gather + m.takes)
		is := func(what string, updating, blocked bool) {
			t.Helper()
			if v := m.View(); v.Updating != updating || (v.Block != nil) != blocked {
				t.Errorf("%s: updating %t, blocked by %+v", what, v.Updating, v.Block)
			}
		}
		is("before", false, true)
		done := m.Updating()
		is("it goes on", true, true)
		m.Say(Card)
		m.pass(gather + m.takes/2)
		done(true)
		m.pass(m.takes / 2)
		is("a run of the old kalfa ended", true, true)
		m.answer = stands(kalfa.SyncInStep)
		m.want("an update starts a run", m.after(gather), gather-m.takes/2)
		is("the run goes on", true, true)
		m.pass(m.takes / 2)
		is("the new kalfa synced", false, false)

		m.answer = stands(kalfa.SyncBlocked)
		m.now(kalfa.SyncAsk{})
		done = m.Updating()
		done(false)
		is("a refused one", false, true)
		m.want("a refused update starts none", m.after(every-gather))
	})
}

// TestWhatASyncBrought: the paths of the run, and none where another process took it.
func TestWhatASyncBrought(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		m.after(time.Minute)
		if len(m.took) != 0 {
			t.Fatalf("at the start: %v", m.took)
		}
		m.answer.Changed = []string{"projects/a/tasks/x.md"}
		m.Say(Card)
		m.after(time.Minute)
		m.answer.Changed = nil
		at := time.Now()
		m.answer.Taken = &at
		m.Say(Card)
		m.after(time.Minute)
		m.Say(Card)
		m.after(time.Minute)
		if want := [][]string{{"projects/a/tasks/x.md"}, nil}; !reflect.DeepEqual(m.took, want) {
			t.Errorf("told %q, want %q", m.took, want)
		}
	})
}

// TestARunBeforeSleep: it waits for the one that goes on, inside its own limit.
func TestARunBeforeSleep(t *testing.T) {
	before := kalfa.SyncAsk{Code: true, Limit: 4 * time.Second}
	inBubble(t, func(m *machine) { m.takes = 3 * time.Second }, func(m *machine) {
		m.after(time.Minute)
		m.Say(Card)
		m.pass(gather + time.Second)
		began := time.Now()
		if v := m.now(before); v.Sync.Busy || v.Sync.State != kalfa.SyncInStep {
			t.Errorf("the view: %+v", v.Sync)
		}
		if ask := m.asks[len(m.asks)-1]; ask != (kalfa.SyncAsk{Code: true, Limit: 2 * time.Second}) {
			t.Errorf("it asked for %+v after %v, want the code and the rest of the limit", ask, time.Since(began))
		}
		m.want("after it", m.after(time.Hour))

		m.takes = 10 * time.Second
		m.Say(Card)
		m.pass(gather + time.Second)
		had := len(m.runs)
		began = time.Now()
		if v := m.now(before); !v.Sync.Busy || len(m.runs) != had || time.Since(began) != before.Limit {
			t.Errorf("behind a long run: %+v after %v", v.Sync, time.Since(began))
		}
	})
}

// TestASyncOfAnotherProcess is none of this core, though the View says until the next answer
// that one goes on.
func TestASyncOfAnotherProcess(t *testing.T) {
	inBubble(t, func(m *machine) { m.answer.Busy = true }, func(m *machine) {
		m.pass(gather + m.takes/2)
		if !m.Syncs() {
			t.Error("the run of this core goes on, and it does not say so")
		}
		m.pass(m.takes)
		for waited := time.Duration(0); waited < again/2; waited += again / 10 {
			if !m.View().Sync.Busy || m.Syncs() {
				t.Fatalf("%v after the run: busy %v, a sync of this core %v", waited, m.View().Sync.Busy, m.Syncs())
			}
			m.pass(again / 10)
		}
	})
}

// TestACoreThatLeavesBeginsNoSync, whatever asks for one; the one that goes on ends.
func TestACoreThatLeavesBeginsNoSync(t *testing.T) {
	inBubble(t, func(m *machine) { m.window = true }, func(m *machine) {
		m.pass(gather + m.takes/2)
		m.Leave()
		m.Say(Card)
		if !m.Syncs() {
			t.Error("the run that goes on was cut off")
		}
		m.pass(m.takes)
		if m.Syncs() || m.View().Sync.Busy {
			t.Error("the run did not end")
		}
		m.want("after it", m.after(time.Hour))
		had := len(m.runs)
		if m.now(kalfa.SyncAsk{}); len(m.runs) != had {
			t.Error("a run before the sleep began")
		}
	})
}

// TestAWakeAfterTheRunBeforeSleep is one wake, with one run.
func TestAWakeAfterTheRunBeforeSleep(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		m.after(time.Minute)
		m.now(kalfa.SyncAsk{Code: true, Limit: 4 * time.Second})
		m.slept += 8 * time.Hour
		if got := m.after(time.Minute); len(got) != 1 || got[0] > lookEvery+gather {
			t.Errorf("runs after %v, want one within %v", got, lookEvery+gather)
		}
		m.want("after that", m.after(time.Hour))
	})
}

// TestEachRunTakesTheCode that the Operator edited with no agent.
func TestEachRunTakesTheCode(t *testing.T) {
	inBubble(t, func(m *machine) { m.window = true }, func(m *machine) {
		m.after(gather)
		m.Say(Card)
		m.after(2 * every)
		if len(m.asks) < 3 {
			t.Fatalf("%d runs, want one of the start, one of the card and one with no event", len(m.asks))
		}
		for _, ask := range m.asks {
			if ask != (kalfa.SyncAsk{Code: true, Limit: limit}) {
				t.Errorf("it asked for %+v", ask)
			}
		}
	})
}

// TestARunNowTakesTheEvents that waited, and turns a sync on that was not there.
func TestARunNowTakesTheEvents(t *testing.T) {
	inBubble(t, func(m *machine) { m.err = kalfa.ErrOld }, func(m *machine) {
		m.after(gather)
		m.err = nil // kalfa has its update
		if v := m.now(kalfa.SyncAsk{}); v.Stand != On || len(m.runs) != 1 || m.asks[0].Limit != limit {
			t.Fatalf("the view: %+v after the runs %v, %+v", v, m.runs, m.asks)
		}
		m.Say(Card)
		m.now(kalfa.SyncAsk{})
		m.want("the card", m.after(time.Minute))
	})
}

// TestFromAWakeToTheReason: at the worst a run from before the sleep has to end first, and
// the network is not there yet.
func TestFromAWakeToTheReason(t *testing.T) {
	inBubble(t, nil, func(m *machine) {
		m.after(time.Minute)
		m.takes = limit
		m.Say(Card)
		m.pass(gather)
		m.answer = stands(kalfa.SyncBlocked)
		m.answer.Block = nil
		m.answer.State = kalfa.SyncOffline
		m.slept, m.way = 8*time.Hour, ""
		woke := time.Now()
		m.pass(limit)
		m.answer = stands(kalfa.SyncBlocked)
		m.way = "10.0.0.2"
		for m.View().Sync.Block == nil {
			m.pass(time.Second)
		}
		if took := time.Since(woke); took > time.Minute {
			t.Errorf("%v from the wake to the reason, want a minute at most", took)
		} else {
			t.Logf("%v from the wake to the reason", took)
		}
	})
}

func TestOutwardIsAnAddressOrNone(t *testing.T) {
	if a, b := outward(), outward(); a != b {
		t.Errorf("two looks at one network: %q and %q", a, b)
	}
}
