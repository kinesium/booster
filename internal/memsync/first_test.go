package memsync

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

const firstAtMost = 5 * time.Minute

type before struct {
	takes time.Duration
	calls []time.Duration
	ended []time.Duration
}

func (b *before) of(m *machine) {
	m.first = func(ctx context.Context) {
		m.mu.Lock()
		b.calls = append(b.calls, time.Since(m.began))
		takes := b.takes
		m.mu.Unlock()
		select {
		case <-time.After(takes):
		case <-ctx.Done():
		}
		m.mu.Lock()
		b.ended = append(b.ended, time.Since(m.began))
		m.mu.Unlock()
	}
}

func afterFirst(t *testing.T, takes time.Duration, test func(*machine, *before)) {
	t.Helper()
	b := &before{takes: takes}
	inBubble(t, func(m *machine) { b.of(m) }, func(m *machine) {
		test(m, b)
		m.pass(firstAtMost)
	})
}

func TestTheRunOfTheStartWaitsForWhatComesFirst(t *testing.T) {
	afterFirst(t, 2*time.Minute, func(m *machine, b *before) {
		m.want("while it goes on", m.after(119*time.Second))
		m.want("after it", m.after(4*time.Second), 2*time.Second)
	})
}

func TestARunWaitsNoLongerThanTheLimit(t *testing.T) {
	afterFirst(t, 9*time.Minute, func(m *machine, b *before) {
		m.want("before the limit", m.after(firstAtMost))
		m.want("after the limit", m.after(3*time.Second), gather)
	})
}

func TestAWakeAndTheNetworkWaitForWhatComesFirst(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.after(10 * time.Second)
		for what, do := range map[string]func(){
			"a sleep":     func() { m.slept += time.Hour },
			"the network": func() { m.way += "1" },
		} {
			b.takes, b.calls, b.ended = time.Minute, nil, nil
			do()
			m.want(what+": while it goes on", m.after(time.Minute))
			had := time.Since(m.began)
			runs := m.after(10 * time.Second)
			if len(b.calls) != 1 || len(b.ended) != 1 || len(runs) != 1 || had+runs[0] != b.ended[0]+gather {
				t.Errorf("%s: it was asked at %v and ended at %v, and the run came %v after %v", what, b.calls, b.ended, runs, had)
			}
		}
	})
}

func TestTwoEventsShareTheRunAfterBoth(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.after(10 * time.Second)
		b.takes = 20 * time.Second
		m.Say(Wake)
		m.after(10 * time.Second)
		b.takes = time.Minute
		m.Say(Network)
		m.want("while the second one goes on", m.after(59*time.Second))
		m.want("after both", m.after(5*time.Second), 2*time.Second)
	})
}

func TestAClickAndASleepWaitForNothing(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.after(time.Minute)
		b.takes = 4 * time.Minute
		m.Say(Wake)
		m.after(5 * time.Second)
		for _, e := range []Event{Opened, Update, Join} {
			m.Say(e)
			m.want(string(e), m.after(10*time.Second), gather)
			m.after(fresh)
		}
		m.wantASleepAtOnce()
	})
}

func (m *machine) wantASleepAtOnce() {
	m.t.Helper()
	had, at := len(m.runs), time.Since(m.began)
	m.now(kalfa.SyncAsk{Limit: limit})
	if len(m.runs) != had+1 || m.runs[had] != at {
		m.t.Errorf("before a sleep at %v: runs at %v, want one at once", at, m.runs[had:])
	}
}

func TestAFocusAndACardShareTheRunAfterTheWake(t *testing.T) {
	for _, e := range []Event{Focus, Card} {
		t.Run(string(e), func(t *testing.T) {
			afterFirst(t, 0, func(m *machine, b *before) {
				m.window = true
				m.after(time.Minute)
				b.takes = time.Minute
				m.Say(Wake)
				m.after(10 * time.Second)
				m.Say(e)
				m.want("while it goes on", m.after(50*time.Second-time.Millisecond))
				m.want("after it", m.after(30*time.Second), time.Millisecond+gather)
			})
		})
	}
}

func TestWhatIsDueAsTheClockSeesTheWakeWaitsToo(t *testing.T) {
	for _, e := range []Event{Focus, Card} {
		t.Run(string(e), func(t *testing.T) {
			afterFirst(t, 0, func(m *machine, b *before) {
				m.window = true
				m.after(time.Minute + time.Second)
				b.takes, b.calls, b.ended = 40*time.Second, nil, nil
				m.slept = time.Hour
				m.Say(e)
				m.want("while it goes on", m.after(40*time.Second))
				had := time.Since(m.began)
				runs := m.after(30 * time.Second)
				if len(b.calls) != 1 || len(b.ended) != 1 || len(runs) != 1 || had+runs[0] != b.ended[0]+gather {
					t.Errorf("asked at %v and ended at %v, and the run came %v after %v", b.calls, b.ended, runs, had)
				}
			})
		})
	}
}

func TestAClickJustBeforeTheClockSeesTheWakeWaitsForNothing(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.after(time.Minute + time.Second)
		b.takes = time.Minute
		m.slept = time.Hour
		m.Say(Focus)
		m.Say(Card)
		m.Say(Opened)
		m.want("the click", m.after(30*time.Second), gather)
		if runs := m.after(time.Minute); len(runs) != 1 {
			t.Errorf("for the wake, the focus and the card: runs after %v, want one", runs)
		}
	})
}

func TestTheRunOfTheWakeWaitsWithANetworkThatComesJustAfterIt(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.after(time.Minute + time.Second)
		m.Say(Wake)
		m.after(gather / 2)
		b.takes = time.Minute
		m.way += "1"
		m.want("while it goes on", m.after(time.Minute))
		m.want("after it", m.after(30*time.Second), gather+gather/2)
	})
}

func TestTheRunBeforeASleepLosesNothingThatWaits(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.after(time.Minute)
		b.takes = time.Minute
		m.Say(Wake)
		m.after(10 * time.Second)
		m.Say(Focus)
		m.Say(Card)
		m.wantASleepAtOnce()
		m.want("while it goes on", m.after(50*time.Second-m.takes))
		m.want("after it", m.after(30*time.Second), gather)
	})
}

func TestAFocusWaitsNoLongerThanTheLimit(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.window = true
		m.after(time.Minute)
		b.takes = 9 * time.Minute
		m.Say(Wake)
		m.after(10 * time.Second)
		m.Say(Focus)
		m.want("before the limit", m.after(firstAtMost-10*time.Second))
		m.want("after the limit", m.after(30*time.Second), gather)
	})
}

func TestTheWindowThatOpensWithTheCoreWaitsWithTheStart(t *testing.T) {
	afterFirst(t, time.Minute, func(m *machine, b *before) {
		m.window = true
		m.after(2 * time.Second)
		m.Say(Focus)
		m.want("the focus", m.after(57*time.Second))
		m.want("the start", m.after(5*time.Second), 2*time.Second)
	})
}

func TestNoRunByItsTimeAloneComesBeforeIt(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.window = true
		m.after(10 * time.Second)
		b.takes = 4 * time.Minute
		m.Say(Wake)
		m.want("the timer", m.after(4*time.Minute-time.Second))
		m.want("the wake", m.after(5*time.Second), 2*time.Second)

		m.answer = stands(kalfa.SyncOffline)
		m.after(3 * time.Minute)
		m.Say(Network)
		m.want("the wait after a failed run", m.after(3*time.Minute))
	})
}

func TestARunByItsTimeAloneLooksForAWakeFirst(t *testing.T) {
	afterFirst(t, 0, func(m *machine, b *before) {
		m.window = true
		m.after(gather + m.takes + every - time.Second)
		b.calls, b.takes = nil, time.Minute
		m.slept = time.Hour
		m.want("the timer just after the wake", m.after(time.Minute-time.Second))
		if len(b.calls) != 1 {
			t.Errorf("asked first %d times", len(b.calls))
		}
	})
}

func TestWhatComesAfterASyncWaitsForWhatComesFirst(t *testing.T) {
	for when, takes := range map[string]time.Duration{"at the start": time.Minute, "before the clock sees the wake": 0} {
		t.Run(when, func(t *testing.T) {
			afterFirst(t, takes, func(m *machine, b *before) {
				m.pass(time.Second)
				if takes == 0 {
					m.pass(time.Minute)
					b.takes, m.slept = time.Minute, time.Hour
				}
				began := time.Now()
				m.mu.Unlock()
				m.Settled(m.t.Context())
				m.mu.Lock()
				if waited := time.Since(began); waited < time.Minute+m.takes || waited > time.Minute+m.takes+2*gather {
					t.Errorf("it waited %v", waited)
				}
			})
		})
	}
}

func TestWhatComesFirstComesAlsoWithNoSync(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := make(chan time.Time, 9)
		r := New(Options{First: func(context.Context) { calls <- time.Now() }, FirstAtMost: firstAtMost})
		ctx, stop := context.WithCancel(t.Context())
		go r.Run(ctx)
		time.Sleep(time.Second)
		if len(calls) != 1 || r.View().Stand != Off {
			t.Errorf("at the start %d calls, %+v", len(calls), r.View())
		}
		r.Settled(ctx)
		stop()
		synctest.Wait()
	})
}
