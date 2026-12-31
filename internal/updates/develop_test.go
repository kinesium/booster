package updates

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stevetosak/booster/internal/devbuild"
	"github.com/stevetosak/booster/internal/versions"
)

// develop is a stand-in for the source: what a look finds, and what was built.
type develop struct {
	found   devbuild.Found
	fault   error // of a look
	broken  error // of a build
	built   []string
	asked   []devbuild.Own
	program string // what a build is, instead of one that says its commit
}

func (d *develop) Newest(_ context.Context, own devbuild.Own) (devbuild.Found, error) {
	d.asked = append(d.asked, own)
	return d.found, d.fault
}

func (d *develop) Build(_ context.Context, commit, dir string) (versions.Item, error) {
	d.built = append(d.built, commit)
	if d.broken != nil {
		return "", d.broken
	}
	item := versions.Item(filepath.Join(dir, "booster"))
	program := d.program
	if program == "" {
		program = says("local build of commit " + commit)
	}
	return item, os.WriteFile(item.Program(), []byte(program), 0o700)
}

func (d *develop) has(hash string) {
	d.found = devbuild.Found{New: &devbuild.Commit{Hash: hash, Title: "What " + hash + " does"}}
}

// onDev is the updater of a machine that follows develop and runs the commit "own".
func (o *operator) onDev(t *testing.T, d *develop) *Updater {
	t.Helper()
	o.updater(t, Source{API: "http://nobody.invalid"})
	return o.nextOnDev(d, "own")
}

func (o *operator) nextOnDev(d *develop, commit string) *Updater {
	base := o.again(Source{API: "http://nobody.invalid"}, versions.Build{Commit: commit}).opts
	base.Develop, base.Follows, base.Window = d, func() Follows { return Dev }, func() bool { return true }
	return New(base)
}

func (u *Updater) looks(t *testing.T) {
	t.Helper()
	u.due = time.Now()
	u.step(t.Context())
}

func TestACommitOfDevelopTakesOverOnceTheyRest(t *testing.T) {
	d, o := &develop{}, operator{on: true}
	u := o.onDev(t, d)
	d.has("next")
	u.looks(t)
	if n := u.View().New; n == nil || n.Commit != "next" || n.Title != "What next does" || !n.ByItself || n.Left || n.Number != "" {
		t.Errorf("the windows know of %+v", n)
	}
	if wait := u.wait(); wait != often {
		t.Errorf("with a build that waits it looks again in %v", wait)
	}
	o.hasTaken(t)
	o.rests = true
	u.step(t.Context())
	o.hasTaken(t, "local build of commit next")
	if len(d.built) != 1 {
		t.Errorf("it was built %d times", len(d.built))
	}
	if from := versions.In(o.state).OriginOf("next"); from.Is != versions.Dev {
		t.Errorf("the build is one of %+v", from)
	}
}

func TestAClickTakesTheCommitOfDevelop(t *testing.T) {
	d, o := &develop{}, operator{}
	u := o.onDev(t, d)
	if err := u.Update(); !errors.Is(err, ErrNothingNew) {
		t.Errorf("before a look: %v", err)
	}
	d.has("next")
	u.looks(t)
	if n := u.View().New; n == nil || n.ByItself {
		t.Fatalf("with the setting off the windows know of %+v", n)
	}
	if err := u.Update(); err != nil {
		t.Fatal(err)
	}
	u.step(t.Context())
	o.hasTaken(t, "local build of commit next")
}

// TestTheWindowsKnowWhatIsNew: GitHub has both commits when this machine built the one that
// runs, and may not know that of a build by hand.
func TestTheWindowsKnowWhatIsNew(t *testing.T) {
	for is, want := range map[versions.Kind]string{versions.Dev: comparePage + "own...next", versions.Local: commitPage + "next"} {
		d, o := &develop{}, operator{}
		o.updater(t, Source{})
		if err := versions.In(o.state).Comes(versions.Origin{Is: is, Commit: "own"}); err != nil {
			t.Fatal(err)
		}
		u := o.nextOnDev(d, "own")
		d.has("next")
		u.looks(t)
		if n := u.View().New; n == nil || n.Page != want {
			t.Errorf("a %s build: the windows know of %+v, want the page %s", is, n, want)
		}
	}
}

func TestABuildWithChangesIsALocalOne(t *testing.T) {
	d, o := &develop{}, operator{}
	o.updater(t, Source{})
	if err := versions.In(o.state).Comes(versions.Origin{Is: versions.Try, Commit: "own", Branch: "feat/x"}); err != nil {
		t.Fatal(err)
	}
	opts := o.nextOnDev(d, "own").opts
	opts.Own.Changed = true
	if v := New(opts).View(); v.Is != versions.Local || v.Branch != "" || !v.Changed {
		t.Errorf("the windows know of %+v", v)
	}
}

func TestTheWindowsKnowWhetherDevelopHasALocalBuild(t *testing.T) {
	for is, want := range map[versions.Kind][]string{versions.Local: {"unknown", "false", "true", "unknown"}, versions.Dev: {"unknown", "unknown", "unknown", "unknown"}} {
		d, o := &develop{}, operator{}
		o.updater(t, Source{API: "http://nobody.invalid"})
		if err := versions.In(o.state).Comes(versions.Origin{Is: is, Commit: "own"}); err != nil {
			t.Fatal(err)
		}
		u := o.nextOnDev(d, "own")
		knows := func() string {
			if in := u.View().InDevelop; in != nil {
				return strconv.FormatBool(*in)
			}
			return "unknown"
		}
		got := []string{knows()}
		for _, in := range []bool{false, true} {
			d.found.InDevelop = in
			u.looks(t)
			got = append(got, knows())
		}
		u.opts.Follows = func() Follows { return Releases }
		u.looks(t)
		if got = append(got, knows()); !slices.Equal(got, want) {
			t.Errorf("a %s build: before a look, without it, with it and with the releases the windows know %v, want %v", is, got, want)
		}
	}
}

func TestTheNewerOfTwoCommitsIsBuiltAlone(t *testing.T) {
	d, o := &develop{}, operator{on: true}
	u := o.onDev(t, d)
	d.has("one")
	u.looks(t)
	d.has("two")
	u.looks(t)
	o.rests = true
	u.step(t.Context())
	o.hasTaken(t, "local build of commit two")
}

func TestACommitThatWaitsIsToldOf(t *testing.T) {
	d, o := &develop{}, operator{on: true, rests: true}
	u := o.onDev(t, d)
	d.found = devbuild.Found{Waits: &devbuild.Commit{Hash: "next", Title: "a change"}, Is: devbuild.Runs}
	u.looks(t)
	if v := u.View(); v.New != nil || v.Waits == nil || *v.Waits != (Waiting{Commit: "next", Title: "a change", Page: commitPage + "next", Is: "runs"}) {
		t.Errorf("the windows know of %+v, and %+v waits", v.New, v.Waits)
	}
	o.hasTaken(t)
	d.found = devbuild.Found{}
	u.looks(t)
	if v := u.View(); v.Waits != nil {
		t.Errorf("%+v waits still", v.Waits)
	}
}

func TestABuildThatFailsComesNotEachMinute(t *testing.T) {
	d, o := &develop{broken: errors.New("no Go here")}, operator{on: true, rests: true}
	u := o.onDev(t, d)
	d.has("next")
	for range 3 {
		u.looks(t)
	}
	if v := u.View(); len(d.built) != 1 || v.New != nil || v.Waits == nil || v.Waits.Is != unbuilt || v.Waits.Why != "no Go here" {
		t.Errorf("built %d times, the windows know of %+v, and %+v waits", len(d.built), v.New, v.Waits)
	}
	d.broken = nil
	if err := u.Look(); err != nil { // the Operator repaired it
		t.Fatal(err)
	}
	u.step(t.Context())
	o.hasTaken(t, "local build of commit next")
}

func TestABuildThatDoesNotRunTakesNoPlace(t *testing.T) {
	d, o := &develop{program: "#!/bin/sh\necho no library; exit 1\n"}, operator{on: true, rests: true}
	u := o.onDev(t, d)
	d.has("next")
	u.looks(t)
	o.hasTaken(t)
	if v := u.View(); v.Waits == nil || !strings.Contains(v.Waits.Why, "no library") {
		t.Errorf("%+v waits", v.Waits)
	}
}

func TestACommitThatFellComesNotAgain(t *testing.T) {
	d, o := &develop{}, operator{on: true, rests: true, fault: errors.New("it fell")}
	u := o.onDev(t, d)
	d.has("next")
	u.looks(t)
	u.looks(t)
	o.hasTaken(t, "local build of commit next")
	kept := `{"version": 1, "takenBack": ["next"], "news": {"is": "fell", "commit": "next", "why": "no answer", "at": "2026-12-30T12:00:00Z"}}`
	if err := os.MkdirAll(filepath.Join(o.state, "versions"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(o.state, "versions", "versions.json"), []byte(kept), 0o600); err != nil {
		t.Fatal(err)
	}
	u = o.nextOnDev(d, "own") // a restart of the core
	if n := u.View().News; n == nil || n.Is != versions.Fell || n.Commit != "next" {
		t.Errorf("the news are %+v", n)
	}
	d.built = nil
	u.looks(t)
	if n := u.View().New; len(o.took) != 1 || len(d.built) != 0 || n == nil || !n.Left {
		t.Errorf("%d took over, built %q, the windows know of %+v", len(o.took), d.built, n)
	}
	d.has("repaired")
	u.looks(t)
	o.hasTaken(t, "local build of commit next", "local build of commit repaired")
}

// slow is a develop whose looks or builds go on until they are told to end.
type slow struct {
	develop
	inBuild bool
	began   chan struct{}
}

func (s *slow) Newest(ctx context.Context, own devbuild.Own) (devbuild.Found, error) {
	if !s.inBuild {
		s.began <- struct{}{}
		<-ctx.Done()
		return devbuild.Found{}, ctx.Err()
	}
	return s.develop.Newest(ctx, own)
}

func (s *slow) Build(ctx context.Context, _, _ string) (versions.Item, error) {
	s.began <- struct{}{}
	<-ctx.Done()
	return "", ctx.Err()
}

// TestTheWayBackWaitsForNoBuild: one takes minutes on a busy machine.
func TestTheWayBackWaitsForNoBuild(t *testing.T) {
	for _, inBuild := range []bool{true, false} {
		d, o := &slow{inBuild: inBuild, began: make(chan struct{}, 1)}, operator{on: true, rests: true}
		d.has("next")
		u := o.onDev(t, &d.develop)
		u.opts.Develop = d
		u.change(func(v *View) { v.Before = &Before{} })
		done := make(chan struct{})
		go func() {
			u.looks(t)
			close(done)
		}()
		<-d.began
		if err := u.Back(); err != nil {
			t.Fatal(err)
		}
		<-done
		if v := u.View(); v.Looking || v.Fault != "" || v.Waits != nil || v.Goes != ToBefore {
			t.Errorf("in a build %v: the windows know of %+v", inBuild, v)
		}
		u.step(t.Context())
		if o.wentBack != 1 {
			t.Errorf("in a build %v: it went back %d times", inBuild, o.wentBack)
		}
	}
}

func TestATryEndsWithDevelop(t *testing.T) {
	d, o := &develop{}, operator{on: true, rests: true}
	o.updater(t, Source{})
	if err := versions.In(o.state).Comes(versions.Origin{Is: versions.Try, Commit: "head", Branch: "feat/x"}); err != nil {
		t.Fatal(err)
	}
	u := o.nextOnDev(d, "head")
	if v := u.View(); v.Is != versions.Try || v.Branch != "feat/x" {
		t.Errorf("the windows know of %+v", v)
	}
	u.looks(t)
	if !d.asked[0].Try {
		t.Error("the look does not know that a try runs")
	}
	d.found = devbuild.Found{InDevelop: true, Waits: &devbuild.Commit{Hash: "merge"}, Is: devbuild.Runs}
	u.looks(t)
	if v := u.View(); v.Is != versions.Dev || v.Branch != "" {
		t.Errorf("develop has the branch, and the windows know of %+v", v)
	}
	if from := versions.In(o.state).OriginOf("head"); from.Is != versions.Dev {
		t.Errorf("the next core takes it for %+v", from)
	}
}

type countedLooks struct {
	develop
	looks atomic.Int32
}

func (c *countedLooks) Newest(ctx context.Context, own devbuild.Own) (devbuild.Found, error) {
	c.looks.Add(1)
	return c.develop.Newest(ctx, own)
}

func TestDevelopIsLookedAtWithNoWindow(t *testing.T) {
	said := logged(t)
	d, o := &countedLooks{}, operator{}
	u := o.onDev(t, &d.develop)
	u.opts.Develop = d
	synctest.Test(t, func(t *testing.T) {
		window := atomic.Bool{}
		u.opts.Window = window.Load
		ctx, stop := context.WithCancel(t.Context())
		u.wake = make(chan struct{}, 1)
		go u.Run(ctx)
		has := func(when string, looks int32) {
			t.Helper()
			synctest.Wait()
			if got := d.looks.Load(); got != looks {
				t.Errorf("%s it looked %d times, want %d", when, got, looks)
			}
		}
		time.Sleep(9 * time.Minute)
		has("9 minutes after the start", 1)
		time.Sleep(3 * time.Minute)
		has("12 minutes after the start", 2)
		time.Sleep(11 * time.Minute)
		has("23 minutes after the start", 3)
		window.Store(true)
		time.Sleep(3 * time.Minute)
		has("with a window for 3 minutes", 6)
		stop()
		synctest.Wait()
	})
	alone, watched := "only every 10m0s, since no window is open", "every 1m0s, since a window is open"
	if text := said(); strings.Count(text, alone) != 1 || strings.Count(text, watched) != 1 || strings.Index(text, alone) > strings.Index(text, watched) {
		t.Errorf("the log says %q", text)
	}
}

func TestDevelopIsLookedAtWithAWindow(t *testing.T) {
	d, o := &develop{}, operator{}
	u := o.onDev(t, d)
	window := false
	u.opts.Window = func() bool { return window }
	before := 0
	u.opts.Before = func(context.Context) { before++ }
	u.looks(t)
	if len(d.asked) != 1 || before != 1 {
		t.Errorf("at the start it looks %d times, after %d syncs", len(d.asked), before)
	}
	u.looks(t)
	if wait := u.wait(); len(d.asked) != 1 || wait > everyDev || wait < everyDev/2 {
		t.Errorf("with no window it looks %d times, and again in %v", len(d.asked), wait)
	}
	u.Soon()
	u.step(t.Context())
	window = true
	u.looks(t)
	if len(d.asked) != 3 || before != 3 {
		t.Errorf("after a wake and with a window it looked %d times, after %d syncs", len(d.asked), before)
	}
}

func TestALookThatIsClickedWaitsForNothing(t *testing.T) {
	d, o := &develop{}, operator{}
	u := o.onDev(t, d)
	waits := make(chan struct{})
	u.opts.Before = func(ctx context.Context) { close(waits); <-ctx.Done() }
	u.due = time.Now()
	ended := make(chan struct{})
	go func() { defer close(ended); u.step(t.Context()) }()
	<-waits
	if err := u.Look(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the click waits for what comes before a look")
	}
	if len(d.asked) != 1 {
		t.Errorf("it looked %d times", len(d.asked))
	}
}

func TestAClickOnTheNewVersionEndsTheWaitBeforeALook(t *testing.T) {
	d, o := &develop{}, operator{}
	u := o.onDev(t, d)
	d.has("next")
	u.looks(t)
	waits := make(chan struct{})
	u.opts.Before = func(ctx context.Context) { close(waits); <-ctx.Done() }
	u.due = time.Now()
	ended := make(chan struct{})
	go func() { defer close(ended); u.step(t.Context()) }()
	<-waits
	if err := u.Update(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the click waits for what comes before a look")
	}
	u.step(t.Context())
	o.hasTaken(t, "local build of commit next")
}

func TestTheMachineFollowsAnother(t *testing.T) {
	d, o := &develop{}, operator{on: true, rests: true}
	u := o.updater(t, out(t, "1.2.0"))
	if follows := u.View().Follows; follows != Releases {
		t.Errorf("at first it follows %s", follows)
	}
	o.follows(t, Dev)
	u.opts.Develop, u.opts.Follows = d, func() Follows { return ReadFollows(o.state) }
	u.opts.Window = func() bool { return false }
	u.due = time.Now().Add(time.Hour)
	d.has("next")
	u.step(t.Context()) // what the command asks for
	o.hasTaken(t, "local build of commit next")
	if v := u.View(); v.Follows != Dev {
		t.Errorf("the windows know that it follows %s", v.Follows)
	}
}

func (o *operator) follows(t *testing.T, f Follows) {
	t.Helper()
	if err := SetFollows(o.state, f); err != nil {
		t.Fatal(err)
	}
}

// TestTheWayBackToTheReleases: a build of develop is newer than the newest release, and
// gives way to it only at a click.
func TestTheWayBackToTheReleases(t *testing.T) {
	for is, want := range map[versions.Kind]*Newer{versions.Dev: {Number: "1.2.1"}, versions.Try: {Number: "1.2.1"}, versions.Local: nil} {
		o := operator{on: true, rests: true}
		s := out(t, "1.2.1")
		o.updater(t, s)
		if err := versions.In(o.state).Comes(versions.Origin{Is: is, Commit: "own"}); err != nil {
			t.Fatal(err)
		}
		u := o.again(s, versions.Build{Commit: "own"})
		u.opts.Built = cameOut.Add(time.Hour)
		u.step(t.Context())
		tells(t, u, want)
		o.hasTaken(t)
	}
}

func TestWhatAMachineFollows(t *testing.T) {
	state := t.TempDir()
	if f := ReadFollows(state); f != Releases {
		t.Errorf("with no word it follows %s", f)
	}
	for _, f := range []Follows{Dev, Releases, Dev} {
		if err := SetFollows(state, f); err != nil || ReadFollows(state) != f {
			t.Errorf("it follows %s, want %s (%v)", ReadFollows(state), f, err)
		}
	}
	if err := os.WriteFile(followsIn(state), []byte(`{"follows": "main"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if f := ReadFollows(state); f != Releases {
		t.Errorf("with a word that means nothing it follows %s", f)
	}
}
