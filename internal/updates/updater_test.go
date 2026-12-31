package updates

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/versions"
)

// operator is what the Operator wants and does, and what took over.
type operator struct {
	on, rests bool
	fault     error // why no version takes over
	took      []string
	wentBack  int
	state     string // the state folder of the instance
	item      versions.Item
}

// updater is one of booster 1.2.0, whose first look is due.
func (o *operator) updater(t *testing.T, s Source) *Updater {
	t.Helper()
	dir := t.TempDir()
	o.state, o.item = filepath.Join(dir, "state"), versions.Item(filepath.Join(dir, "bin", "booster"))
	return o.again(s, versions.Build{Number: "1.2.0"})
}

// again is one of the next core.
func (o *operator) again(s Source, own versions.Build) *Updater {
	return New(Options{
		Source: s,
		Own:    own,
		Item:   o.item,
		Built:  cameOut.Add(-time.Hour),
		Store:  versions.In(o.state),
		File:   filepath.Join(o.state, "update-told.json"),
		Every:  time.Hour,
		On:     func() bool { return o.on },
		Rest:   func() bool { return o.rests },
		Install: func(item versions.Item) error {
			said, err := os.ReadFile(item.Program())
			o.took = append(o.took, string(said))
			return errors.Join(err, o.fault)
		},
		Back: func() error { o.wentBack++; return o.fault },
	})
}

// installs puts a program with that text in the place of the installed one.
func (o *operator) installs(t *testing.T, text string) {
	t.Helper()
	from := filepath.Join(t.TempDir(), "booster")
	if err := errors.Join(os.WriteFile(from, []byte(text), 0o700), versions.In(o.state).Install(versions.Item(from), o.item)); err != nil {
		t.Fatal(err)
	}
}

// out is a stand-in for GitHub with that release out.
func out(t *testing.T, number string) Source {
	t.Helper()
	file := pack(t, program("booster", says(number)))
	return atGitHub(t, http.StatusOK, answer("v"+number, file), file)
}

func (o *operator) hasTaken(t *testing.T, numbers ...string) {
	t.Helper()
	if len(o.took) != len(numbers) {
		t.Fatalf("%d versions took over, want %v", len(o.took), numbers)
	}
	for i, n := range numbers {
		if o.took[i] != says(n) {
			t.Errorf("version %d is %q, want %s", i, o.took[i], n)
		}
	}
}

// tells checks what the windows know of a newer release.
func tells(t *testing.T, u *Updater, want *Newer) {
	t.Helper()
	got := u.View().New
	if want == nil || got == nil {
		if got != want {
			t.Errorf("the windows know of %+v, want %+v", got, want)
		}
		return
	}
	want.Page = pageOf("v" + want.Number)
	if *got != *want {
		t.Errorf("the windows know of %+v, want %+v", *got, *want)
	}
}

func soon(t *testing.T, what string, is func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !is(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("it does not come to this: %s", what)
		}
	}
}

func TestAReleaseWaitsForTheHands(t *testing.T) {
	o := operator{on: true}
	u := o.updater(t, out(t, "1.2.1"))
	u.step(t.Context())
	if wait := u.wait(); wait != often {
		t.Errorf("with a release that waits it looks again in %v", wait)
	}
	tells(t, u, &Newer{Number: "1.2.1", ByItself: true})
	o.hasTaken(t)
	o.rests = true
	u.step(t.Context())
	o.hasTaken(t, "1.2.1")
	if v := u.View(); v.Goes != ToNew || v.Refused != nil {
		t.Errorf("while it takes over the windows know %+v", v)
	}
}

func TestTheNewestOfTwoTakesOver(t *testing.T) {
	o := operator{on: true}
	u := o.updater(t, out(t, "1.2.1"))
	u.step(t.Context())
	u.opts.Source, u.due = out(t, "1.2.2"), time.Now()
	u.step(t.Context())
	o.rests = true
	u.step(t.Context())
	o.hasTaken(t, "1.2.2")
}

func TestAReleaseThatDidNotTakeOverIsLeft(t *testing.T) {
	o := operator{on: true, rests: true, fault: errors.New("it cannot read the files")}
	u := o.updater(t, out(t, "1.2.1"))
	for range 3 {
		u.step(t.Context())
		if wait := u.wait(); wait < 50*time.Minute {
			t.Errorf("it looks again in %v", wait)
		}
	}
	o.hasTaken(t, "1.2.1")
	tells(t, u, &Newer{Number: "1.2.1", Left: true})
	if v := u.View(); v.Goes != "" || v.Refused == nil || v.Refused.Way != ToNew || v.Refused.Why != "it cannot read the files" {
		t.Errorf("the windows know %+v, %+v", v, v.Refused)
	}
	u.opts.Source, u.due = out(t, "1.2.2"), time.Now()
	u.step(t.Context())
	o.hasTaken(t, "1.2.1", "1.2.2")
}

func TestWhatDoesNotComeByItself(t *testing.T) {
	for name, c := range map[string]struct {
		change func(o *operator, u *Updater)
		tells  *Newer
		fault  bool
	}{
		"the setting is off":               {func(o *operator, _ *Updater) { o.on = false }, &Newer{Number: "1.2.1"}, false},
		"a local build":                    {func(_ *operator, u *Updater) { u.opts.Own = versions.Build{Commit: "60022a6d0c5b"} }, &Newer{Number: "1.2.1"}, false},
		"a local build of the same commit": {func(_ *operator, u *Updater) { u.opts.Own = versions.Build{Commit: commitOf("v1.2.1")} }, nil, false},
		"a local build from after it":      {func(_ *operator, u *Updater) { u.opts.Own, u.opts.Built = versions.Build{}, cameOut.Add(time.Hour) }, nil, false},
		"the same release":                 {func(_ *operator, u *Updater) { u.opts.Own.Number = "1.2.1" }, nil, false},
		"an older release":                 {func(_ *operator, u *Updater) { u.opts.Own.Number = "1.3.0" }, nil, false},
		"no release is out":                {func(_ *operator, u *Updater) { u.opts.Source = atGitHub(t, http.StatusNotFound, "{}", nil) }, nil, false},
		"GitHub is away":                   {func(_ *operator, u *Updater) { u.opts.Source = atGitHub(t, http.StatusBadGateway, "", nil) }, nil, true},
		"it was taken back": {func(o *operator, _ *Updater) {
			kept := `{"version": 1, "takenBack": ["` + commitOf("v1.2.1") + `"]}`
			if err := errors.Join(os.MkdirAll(filepath.Join(o.state, "versions"), 0o700), os.WriteFile(filepath.Join(o.state, "versions", "versions.json"), []byte(kept), 0o600)); err != nil {
				t.Fatal(err)
			}
		}, &Newer{Number: "1.2.1", Left: true}, false},
	} {
		t.Run(name, func(t *testing.T) {
			o := operator{on: true, rests: true}
			u := o.updater(t, out(t, "1.2.1"))
			c.change(&o, u)
			u.step(t.Context())
			if wait := u.wait(); wait < 50*time.Minute || len(o.took) != 0 {
				t.Errorf("%d versions took over, and it looks again in %v", len(o.took), wait)
			}
			tells(t, u, c.tells)
			if v := u.View(); (v.Fault != "") != c.fault || v.Looking || v.Looked.IsZero() {
				t.Errorf("the look: %+v", v)
			}
		})
	}
}

func TestAFaultKeepsWhatIsKnown(t *testing.T) {
	o := operator{}
	u := o.updater(t, out(t, "1.2.1"))
	u.step(t.Context())
	u.opts.Source, u.due = atGitHub(t, http.StatusBadGateway, "", nil), time.Now()
	u.step(t.Context())
	tells(t, u, &Newer{Number: "1.2.1"})
}

func TestAClickTakesItWithTheHandsOnTheWindow(t *testing.T) {
	for name, own := range map[string]versions.Build{"a release": {Number: "1.2.0"}, "a local build": {}} {
		t.Run(name, func(t *testing.T) {
			o := operator{}
			u := o.updater(t, out(t, "1.2.1"))
			u.opts.Own = own
			if err := u.Update(); !errors.Is(err, ErrNothingNew) {
				t.Errorf("before a look: %v", err)
			}
			u.step(t.Context())
			o.hasTaken(t)
			if err := errors.Join(u.Update(), u.Update()); err != nil || u.View().Goes != ToNew {
				t.Fatalf("the click: %v, %+v", err, u.View())
			}
			u.step(t.Context())
			o.hasTaken(t, "1.2.1") // once
		})
	}
}

func TestAClickThatIsRefusedSaysWhy(t *testing.T) {
	o := operator{}
	file := pack(t, program("booster", says("9.9.9")))
	u := o.updater(t, atGitHub(t, http.StatusOK, answer("v1.2.1", file), file)) // it says another number
	u.step(t.Context())
	if err := u.Update(); err != nil {
		t.Fatal(err)
	}
	u.step(t.Context())
	o.hasTaken(t)
	tells(t, u, &Newer{Number: "1.2.1"}) // nothing came, so the next try may work
	if v := u.View(); v.Goes != "" || v.Refused == nil {
		t.Fatalf("the windows know %+v", v)
	}
	if err := u.Update(); err != nil || u.View().Refused != nil {
		t.Errorf("the next try: %v, %+v", err, u.View())
	}
}

func TestTheWayBack(t *testing.T) {
	o := operator{}
	u := o.updater(t, out(t, "1.2.0"))
	if err := u.Back(); !errors.Is(err, versions.ErrNoneBefore) {
		t.Errorf("with none before: %v", err)
	}
	for text, number := range map[string]string{says("1.1.0 of commit 60022a6d0c5b"): "1.1.0", says("local build"): "", "#!/bin/sh\necho 'usage: booster'; exit 2\n": ""} {
		u := o.updater(t, Source{})
		o.installs(t, text)
		o.installs(t, says("1.2.0"))
		if b := beforeOf(t.Context(), u.opts); b == nil || b.Number != number {
			t.Errorf("the version before of %q is %+v, want %q", text, b, number)
		}
	}
	u.change(func(v *View) { v.Before = &Before{} })
	if err := u.Back(); err != nil || u.View().Goes != ToBefore {
		t.Fatalf("the click: %v, %+v", err, u.View())
	}
	u.step(t.Context())
	if o.wentBack != 1 {
		t.Errorf("it went back %d times", o.wentBack)
	}
}

func TestTheNewsAreToldOnce(t *testing.T) {
	o := operator{}
	o.updater(t, Source{})
	number := versions.Build{Number: "1.2.1"}
	news := func(own versions.Build) *versions.News { return o.again(Source{}, own).View().News }
	o.installs(t, says("1.2.0"))
	if n := news(number); n != nil {
		t.Errorf("the first install is news: %+v", n)
	}
	o.installs(t, says("1.2.1"))
	if n := news(versions.Build{}); n != nil {
		t.Errorf("a local build that came is news: %+v", n)
	}
	n := news(number)
	if n == nil || n.Is != versions.Came {
		t.Fatalf("the news are %+v", n)
	}
	u := o.again(Source{}, number)
	u.Shown(n.At.Add(-time.Second)) // of another change
	if u.View().News == nil {
		t.Error("the news went with the word of another change")
	}
	u.Shown(n.At)
	if n := u.View().News; n != nil || news(number) != nil {
		t.Errorf("the news are told again: %+v", n)
	}
	if err := versions.In(o.state).Fall(o.item, "1.2.1", errors.New("no files")); err != nil {
		t.Fatal(err)
	}
	if n := news(versions.Build{}); n == nil || n.Is != versions.Fell || n.Number != "1.2.1" || n.Why != "no files" {
		t.Errorf("after a fall the news are %+v", n)
	}
}

func logged(t *testing.T) (said func() string) {
	t.Helper()
	var text strings.Builder
	was := log.Writer()
	log.SetOutput(&text)
	t.Cleanup(func() { log.SetOutput(was) })
	return text.String
}

func TestABuildOfACheckoutDoesNotLook(t *testing.T) {
	o := operator{on: true, rests: true}
	u := o.updater(t, Source{API: "http://nobody.invalid"})
	u.opts.Every = 0
	said := logged(t)
	u.Run(t.Context()) // ends at once
	if text := said(); !strings.Contains(text, neverLooks) {
		t.Errorf("the log says %q", text)
	}
	if v := New(u.opts).View(); v.Looks || v.Idle != neverLooks {
		t.Errorf("the windows know of %+v", v)
	}
	for what, ask := range map[string]func() error{"look": u.Look, "update": u.Update, "back": u.Back} {
		if err := ask(); !errors.Is(err, ErrNever) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func TestAWindowIsToldOfEachChange(t *testing.T) {
	o := operator{}
	u := o.updater(t, out(t, "1.2.1"))
	var on atomic.Bool
	u.opts.On = on.Load
	views, stop := u.Subscribe()
	defer stop()
	if v := <-views; v.Number != "1.2.0" || !v.Looks || v.New != nil {
		t.Errorf("at first a window has %+v", v)
	}
	go u.Run(t.Context())
	if err := u.Look(); err != nil || !u.View().Looking {
		t.Errorf("the click on a look: %v, %+v", err, u.View())
	}
	var v View
	soon(t, "the window has the release", func() bool {
		select {
		case v = <-views:
		default:
		}
		return v.New != nil && !v.Looking
	})
	on.Store(true)
	u.Changed()
	soon(t, "it comes by itself since the setting is on", func() bool { return u.View().New.ByItself })
}
