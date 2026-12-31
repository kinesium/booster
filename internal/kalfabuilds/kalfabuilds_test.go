package kalfabuilds

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

type standIn struct {
	mu      sync.Mutex
	answers []answer
	states  []answer
	backs   map[string]answer
	asked   []string
	program string
	window  bool
	events  []string
}

type answer struct {
	builds kalfa.Builds
	err    error
	takes  time.Duration
}

func (s *standIn) next(what string, from *[]answer) answer {
	s.mu.Lock()
	s.asked = append(s.asked, what)
	a := (*from)[0]
	if len(*from) > 1 {
		*from = (*from)[1:]
	}
	s.mu.Unlock()
	return a
}

func (a answer) given(ctx context.Context) (kalfa.Builds, error) {
	select {
	case <-time.After(a.takes):
		return a.builds, a.err
	case <-ctx.Done():
		return kalfa.Builds{}, ctx.Err()
	}
}

func (s *standIn) UpdateBuild(ctx context.Context, again bool) (kalfa.Builds, error) {
	what := "update"
	if again {
		what = "again"
	}
	return s.next(what, &s.answers).given(ctx)
}

func (s *standIn) BuildState(ctx context.Context) (kalfa.Builds, error) {
	return s.next("state", &s.states).given(ctx)
}

func (s *standIn) BackToBuild(ctx context.Context, by string) (kalfa.Builds, error) {
	one := []answer{s.backs[by]}
	return s.next("back by "+by, &one).given(ctx)
}

func (s *standIn) Build() string   { return s.program }
func (s *standIn) Program() string { return s.program }

func (s *standIn) said(what string) (times int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, asked := range s.asked {
		if asked == what {
			times++
		}
	}
	return times
}

func (s *standIn) did() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.events)
}

var night = time.Date(2026, 12, 30, 21, 0, 0, 0, time.UTC)

func dev(state, commit string, hour int) kalfa.Builds {
	return kalfa.Builds{
		Follows: kalfa.FollowsDev, State: state,
		Live:   &kalfa.LiveBuild{Build: kalfa.Build{Kind: "dev", Version: "0.4.0", Commit: commit, Since: night.Add(time.Duration(hour) * time.Hour), Program: "/k/" + commit}},
		Before: &kalfa.Build{Kind: "release", Version: "0.4.0", Since: night, Program: "/k/0.4.0"},
	}
}

var releases = kalfa.Builds{Follows: kalfa.FollowsRelease}

func with(b kalfa.Builds, change func(*kalfa.Builds)) kalfa.Builds { change(&b); return b }

func newRunner(s *standIn, file string) *Runner {
	return New(Options{
		Kalfa: s, ByItself: true, File: file,
		Window: func() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.window },
		Switched: func(context.Context) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.events = append(s.events, "read again")
		},
	})
}

func TestTheFirstWaitsForTheUpdateAndForWhatFollowsIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &standIn{answers: []answer{{builds: dev(kalfa.BuildNewest, "b", 1), takes: 2 * time.Minute}}}
		r := newRunner(s, "")
		r.First(t.Context())
		if !slices.Equal(s.did(), []string{"read again"}) || r.View().Builds.Live.Commit != "b" {
			t.Errorf("after the update: %q, %+v", s.did(), r.View())
		}
		r.First(t.Context())
		if len(s.did()) != 1 {
			t.Errorf("the same build is no switch: %q", s.did())
		}
	})
}

func TestTheFirstWaitsNoLongerThanItIsTold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &standIn{answers: []answer{{builds: dev(kalfa.BuildNewest, "b", 1), takes: 9 * time.Minute}}}
		r, began := newRunner(s, ""), time.Now()
		ctx, stop := context.WithTimeout(t.Context(), 5*time.Minute)
		defer stop()
		r.First(ctx)
		if took := time.Since(began); took != 5*time.Minute || len(s.did()) != 0 {
			t.Fatalf("it waited %v, %q", took, s.did())
		}
		time.Sleep(4*time.Minute + time.Second)
		if len(s.did()) != 1 || r.View().Runs {
			t.Errorf("the update did not go on to its own end: %q, %+v", s.did(), r.View())
		}
	})
}

func TestOneRunIsForAllThatWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &standIn{answers: []answer{{builds: dev(kalfa.BuildNewest, "b", 1), takes: time.Minute}}}
		r := newRunner(s, "")
		var both sync.WaitGroup
		both.Go(func() { r.First(t.Context()) })
		both.Go(func() { r.First(t.Context()) })
		both.Wait()
		if s.said("update") != 1 {
			t.Errorf("asked %q", s.asked)
		}
	})
}

func TestANetworkThatReturnsDuringARunWithoutOneAsksAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		offline := with(dev(kalfa.BuildOffline, "a", 0), func(b *kalfa.Builds) { b.Reason = "GitHub did not answer" })
		s := &standIn{answers: []answer{{builds: offline, takes: 10 * time.Second}, {builds: dev(kalfa.BuildNewest, "b", 1), takes: time.Minute}}}
		r := newRunner(s, "")
		go r.First(t.Context())
		time.Sleep(5 * time.Second)
		r.First(t.Context())
		if s.said("update") != 2 || r.View().Builds.Live.Commit != "b" {
			t.Errorf("asked %q, %+v", s.asked, r.View())
		}
	})
}

func TestARunOfAnotherProcessIsWaitedFor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		busy := with(dev(kalfa.BuildWaiting, "a", 0), func(b *kalfa.Builds) { b.Busy = true })
		s := &standIn{answers: []answer{{builds: busy}}, states: []answer{{builds: busy}, {builds: busy}, {builds: dev(kalfa.BuildNewest, "b", 1)}}}
		r, began := newRunner(s, ""), time.Now()
		r.First(t.Context())
		if took := time.Since(began); took != 3*askBusyEvery || s.said("update") != 1 || s.said("state") != 3 || r.View().Builds.Live.Commit != "b" {
			t.Errorf("after %v: asked %q, %+v", took, s.asked, r.View())
		}
	})
}

func logged(t *testing.T) (said func() string) {
	t.Helper()
	var text strings.Builder
	was := log.Writer()
	log.SetOutput(&text)
	t.Cleanup(func() { log.SetOutput(was) })
	return text.String
}

func TestTheLookOfEachMinute(t *testing.T) {
	said := logged(t)
	synctest.Test(t, func(t *testing.T) {
		s := &standIn{answers: []answer{{builds: dev(kalfa.BuildNewest, "a", 0)}}}
		r := newRunner(s, "")
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		go r.Run(ctx)
		r.First(ctx)
		time.Sleep(9*time.Minute + time.Second)
		if s.said("update") != 1 {
			t.Errorf("with no window for 9 minutes: %q", s.asked)
		}
		time.Sleep(12 * time.Minute)
		if s.said("update") != 3 {
			t.Errorf("with no window for 21 minutes: %q", s.asked)
		}
		s.mu.Lock()
		s.window = true
		s.mu.Unlock()
		time.Sleep(3 * time.Minute)
		if s.said("update") != 6 {
			t.Errorf("with a window: %q", s.asked)
		}
	})
	alone, watched := "only every 10m0s, since no window is open", "every 1m0s, since a window is open"
	if text := said(); strings.Count(text, alone) != 1 || strings.Count(text, watched) != 1 {
		t.Errorf("the log says %q", text)
	}
}

func TestAKalfaOfReleasesIsAskedSeldomAndNothingIsSeen(t *testing.T) {
	for name, a := range map[string]answer{"it follows the releases": {builds: releases}, "it has no such command": {err: kalfa.ErrOld}} {
		synctest.Test(t, func(t *testing.T) {
			s := &standIn{answers: []answer{a}, states: []answer{a}, window: true, program: "/k/one"}
			r := newRunner(s, "")
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			r.First(ctx)
			go r.Run(ctx)
			time.Sleep(9*time.Minute + 30*time.Second)
			if s.said("update") != 1 || !reflect.DeepEqual(r.View(), View{News: []News{}}) || len(s.did()) != 0 {
				t.Errorf("%s: asked %q, %+v, %q", name, s.asked, r.View(), s.did())
			}
			s.mu.Lock()
			s.program = "/k/two"
			s.mu.Unlock()
			time.Sleep(time.Minute)
			if s.said("update") != 2 {
				t.Errorf("%s: another program was not asked: %q", name, s.asked)
			}
			if r.Follows(ctx) {
				t.Errorf("%s: the click is for a kalfa of develop", name)
			}
		})
	}
}

func TestEachThingIsToldOnce(t *testing.T) {
	full := with(dev(kalfa.BuildBlocked, "b", 1), func(b *kalfa.Builds) {
		b.Block = &kalfa.BuildBlock{Kind: "program", Reason: "no npm", Since: night}
		b.Fell = &kalfa.BuildFall{Commit: "c", At: night, Step: "memory", Reason: "r"}
		b.Live.Installed = []kalfa.InstalledChange{{Name: "claude", Changes: []string{"skills: link recall"}}}
	})
	file := filepath.Join(t.TempDir(), "kalfa-builds.json")
	start := func(b kalfa.Builds) *Runner {
		r := newRunner(&standIn{answers: []answer{{builds: b}}}, file)
		if len(r.View().News) != 0 {
			t.Errorf("told before kalfa answered: %+v", r.View().News)
		}
		r.First(t.Context())
		return r
	}
	first := start(full)
	if got := first.View().News; len(got) != 3 {
		t.Fatalf("the news: %+v", got)
	}
	for _, n := range first.View().News {
		first.Shown(n.Is, n.Key)
	}
	if got := first.View().News; len(got) != 0 {
		t.Errorf("told again: %+v", got)
	}
	if got := start(full).View().News; len(got) != 0 {
		t.Errorf("told again after a restart: %+v", got)
	}
	later := with(full, func(b *kalfa.Builds) {
		b.Fell = &kalfa.BuildFall{Commit: "d", At: night.Add(time.Hour), Step: "build", Reason: "r"}
	})
	if got := start(later).View().News; len(got) != 1 || got[0].Is != Fell {
		t.Errorf("another fall: %+v", got)
	}
	taken := with(full, func(b *kalfa.Builds) {
		b.Fell = &kalfa.BuildFall{Commit: "d", At: night.Add(2 * time.Hour), Step: kalfa.TakenBack, Reason: "r"}
	})
	if got := start(taken).View().News; len(got) != 0 {
		t.Errorf("what a person took back: %+v", got)
	}
}

func TestTheWayBack(t *testing.T) {
	back := with(dev(kalfa.BuildHeld, "a", 5), func(b *kalfa.Builds) { b.Before = nil })
	silent := answer{err: errors.New("no document")}
	for name, c := range map[string]struct {
		answers []answer
		backs   map[string]answer
		looks   int
		want    []string
	}{
		"by the live one":                       {[]answer{{builds: dev(kalfa.BuildNewest, "b", 1)}}, map[string]answer{"": {builds: back}}, 1, []string{"back by "}},
		"by the one before":                     {[]answer{{builds: dev(kalfa.BuildNewest, "b", 1)}, silent}, map[string]answer{"/k/0.4.0": {builds: back}}, 2, []string{"back by /k/0.4.0"}},
		"a live one that fell silent just now":  {[]answer{{builds: dev(kalfa.BuildNewest, "b", 1)}}, map[string]answer{"": silent, "/k/0.4.0": {builds: back}}, 1, []string{"back by ", "back by /k/0.4.0"}},
		"one before that knows no way back yet": {[]answer{{builds: dev(kalfa.BuildNewest, "b", 1)}, silent}, map[string]answer{"": {builds: back}, "/k/0.4.0": {err: kalfa.ErrOld}}, 2, []string{"back by /k/0.4.0", "back by "}},
	} {
		t.Run(name, func(t *testing.T) {
			s := &standIn{answers: c.answers, backs: c.backs}
			r := newRunner(s, "")
			for range c.looks {
				r.First(t.Context())
			}
			s.asked, s.events = nil, nil
			if err := r.Back(t.Context()); err != nil || !slices.Equal(s.asked, c.want) {
				t.Fatalf("%v, asked %q", err, s.asked)
			}
			if v := r.View(); v.Builds.Live.Commit != "a" || v.Fault != "" || len(s.did()) != 1 {
				t.Errorf("after it: %+v, %q", v, s.did())
			}
			if err := r.Back(t.Context()); !errors.Is(err, ErrNoneBefore) {
				t.Errorf("with none before: %v", err)
			}
		})
	}
}

func TestAWayBackThatIsRefused(t *testing.T) {
	refused := with(dev(kalfa.BuildNewest, "b", 1), func(b *kalfa.Builds) { b.Refused = &kalfa.Refusal{Reason: "busy", Message: "not now"} })
	s := &standIn{answers: []answer{{builds: dev(kalfa.BuildNewest, "b", 1)}}, backs: map[string]answer{"": {builds: refused}}}
	r := newRunner(s, "")
	r.First(t.Context())
	if err := r.Back(t.Context()); err == nil || err.Error() != "not now" || r.View().Builds.Refused != nil {
		t.Errorf("%v, %+v", err, r.View())
	}
}

func TestAWayBackDuringARun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		back := answer{builds: dev(kalfa.BuildHeld, "a", 5)}
		s := &standIn{
			answers: []answer{{builds: dev(kalfa.BuildNewest, "b", 1)}, {builds: dev(kalfa.BuildNewest, "b", 1), takes: time.Minute}},
			states:  []answer{back}, backs: map[string]answer{"": back},
		}
		r := newRunner(s, "")
		r.First(t.Context())
		go r.First(t.Context())
		time.Sleep(time.Second)
		if err := r.Back(t.Context()); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if got := r.View().Builds.Live.Commit; got != "a" || len(s.did()) != 2 {
			t.Errorf("the run that began before it says %s, %q", got, s.did())
		}
	})
}

func TestTheClick(t *testing.T) {
	held := with(dev(kalfa.BuildHeld, "a", 0), func(b *kalfa.Builds) { b.Fell = &kalfa.BuildFall{Commit: "b", At: night, Reason: "it wrote"} })
	blocked := with(dev(kalfa.BuildBlocked, "a", 0), func(b *kalfa.Builds) { b.Block = &kalfa.BuildBlock{Reason: "no npm", WayOut: "install it"} })
	offline := with(dev(kalfa.BuildOffline, "a", 0), func(b *kalfa.Builds) { b.Reason = "GitHub did not answer" })
	for name, c := range map[string]struct {
		then answer
		says string
	}{
		"newest":    {answer{builds: dev(kalfa.BuildNewest, "b", 1)}, ""},
		"held":      {answer{builds: held}, "it wrote"},
		"blocked":   {answer{builds: blocked}, "no npm; install it"},
		"offline":   {answer{builds: offline}, "GitHub did not answer"},
		"held by ?": {answer{builds: dev(kalfa.BuildHeld, "a", 0)}, "held"},
		"no answer": {answer{err: errors.New("no document")}, "no document"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &standIn{answers: []answer{c.then}, states: []answer{{builds: dev(kalfa.BuildHeld, "a", 0)}}}
			r := newRunner(s, "")
			follows, err := r.Follows(t.Context()), r.Update(t.Context())
			if !follows || (err == nil) != (c.says == "") || err != nil && !strings.Contains(err.Error(), c.says) || s.said("again") != 1 {
				t.Errorf("%v, %v, asked %q", follows, err, s.asked)
			}
		})
	}
}

func TestAClickDuringALookAsksForItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &standIn{answers: []answer{{builds: dev(kalfa.BuildHeld, "a", 0), takes: time.Minute}, {builds: dev(kalfa.BuildNewest, "b", 1)}}, states: []answer{{builds: dev(kalfa.BuildHeld, "a", 0)}}}
		r := newRunner(s, "")
		go r.First(t.Context())
		time.Sleep(time.Second)
		if err := r.Update(t.Context()); err != nil || s.said("again") != 1 {
			t.Errorf("%v, asked %q", err, s.asked)
		}
	})
}

func TestAKalfaThatHasNoCommandAnyMore(t *testing.T) {
	program := filepath.Join(t.TempDir(), "kalfa")
	if err := os.WriteFile(program, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	program, err := filepath.EvalSymlinks(program)
	if err != nil {
		t.Fatal(err)
	}
	live := with(dev(kalfa.BuildNewest, "b", 1), func(b *kalfa.Builds) { b.Live.Program = program })
	for name, c := range map[string]struct {
		runs    string
		isKnown bool
	}{"the live build, which broke": {program, true}, "another kalfa": {"/k/another", false}} {
		s := &standIn{answers: []answer{{builds: live}, {err: kalfa.ErrOld}}, program: c.runs}
		r := newRunner(s, "")
		r.First(t.Context())
		r.First(t.Context())
		if v := r.View(); (v.Builds != nil) != c.isKnown || (v.Fault != "") != c.isKnown {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

func TestTheStopEndsTheRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &standIn{answers: []answer{{builds: dev(kalfa.BuildNewest, "b", 1), takes: time.Minute}}}
		r, began := newRunner(s, ""), time.Now()
		go r.First(t.Context())
		time.Sleep(time.Second)
		r.End()
		if time.Since(began) != time.Second || len(s.did()) != 0 {
			t.Errorf("after %v: %q", time.Since(began), s.did())
		}
	})
}

func TestAnInstanceThatBringsNothing(t *testing.T) {
	said := logged(t)
	s := &standIn{}
	r := New(Options{Kalfa: s})
	r.First(t.Context())
	r.Run(t.Context())
	if text := said(); !strings.Contains(text, neverAsks) || r.View().Idle != neverAsks {
		t.Errorf("the log says %q, and the windows know of %+v", text, r.View())
	}
	if len(s.asked) != 0 {
		t.Errorf("asked %q", s.asked)
	}
}
