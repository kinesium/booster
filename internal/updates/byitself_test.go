package updates

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/versions"
)

// operator is what the Operator wants and does, and what took over.
type operator struct {
	on, rests bool
	fault     error // why no version takes over
	took      []string
}

// updater is one of booster 1.2.0, and state is the state folder of its instance.
func (o *operator) updater(t *testing.T, s Source) (u *Updater, state string) {
	state = t.TempDir()
	return New(Options{
		Source: s,
		Own:    versions.Build{Number: "1.2.0"},
		Store:  versions.In(state),
		Every:  time.Hour,
		On:     func() bool { return o.on },
		Rest:   func() bool { return o.rests },
		Install: func(item versions.Item) error {
			said, err := os.ReadFile(item.Program())
			if err != nil {
				t.Error(err)
			}
			o.took = append(o.took, string(said))
			return o.fault
		},
	}), state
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

func TestAReleaseWaitsForTheHands(t *testing.T) {
	o := operator{on: true}
	u, _ := o.updater(t, out(t, "1.2.1"))
	if wait := u.step(t.Context()); wait != often {
		t.Errorf("with a release that waits it looks again in %v", wait)
	}
	o.hasTaken(t)
	o.rests = true
	u.step(t.Context())
	o.hasTaken(t, "1.2.1")
}

func TestTheNewestOfTwoTakesOver(t *testing.T) {
	o := operator{on: true}
	u, _ := o.updater(t, out(t, "1.2.1"))
	u.step(t.Context())
	u.opts.Source = out(t, "1.2.2")
	u.looked = u.looked.Add(-time.Hour)
	u.step(t.Context())
	o.rests = true
	u.step(t.Context())
	o.hasTaken(t, "1.2.2")
}

func TestAReleaseThatDidNotTakeOverIsLeft(t *testing.T) {
	o := operator{on: true, rests: true, fault: errors.New("it cannot read the files")}
	u, _ := o.updater(t, out(t, "1.2.1"))
	for range 3 {
		if wait := u.step(t.Context()); wait != time.Hour {
			t.Errorf("it looks again in %v", wait)
		}
	}
	o.hasTaken(t, "1.2.1")
	u.opts.Source = out(t, "1.2.2")
	u.step(t.Context())
	o.hasTaken(t, "1.2.1", "1.2.2")
}

func TestWhatDoesNotComeByItself(t *testing.T) {
	for name, change := range map[string]func(o *operator, u *Updater, state string){
		"the setting is off": func(o *operator, u *Updater, _ string) {
			o.on = false
			u.opts.Source = Source{API: "http://nobody.invalid"} // it does not even ask
		},
		"the same release":  func(_ *operator, u *Updater, _ string) { u.opts.Own.Number = "1.2.1" },
		"an older release":  func(_ *operator, u *Updater, _ string) { u.opts.Own.Number = "1.3.0" },
		"no release is out": func(_ *operator, u *Updater, _ string) { u.opts.Source = atGitHub(t, http.StatusNotFound, "{}", nil) },
		"GitHub is away":    func(_ *operator, u *Updater, _ string) { u.opts.Source = atGitHub(t, http.StatusBadGateway, "", nil) },
		"it was taken back": func(_ *operator, _ *Updater, state string) {
			kept := `{"version": 1, "takenBack": ["` + commitOf("v1.2.1") + `"]}`
			if err := errors.Join(os.MkdirAll(filepath.Join(state, "versions"), 0o700), os.WriteFile(filepath.Join(state, "versions", "versions.json"), []byte(kept), 0o600)); err != nil {
				t.Fatal(err)
			}
		},
	} {
		o := operator{on: true, rests: true}
		u, state := o.updater(t, out(t, "1.2.1"))
		change(&o, u, state)
		if wait := u.step(t.Context()); wait != time.Hour || len(o.took) != 0 {
			t.Errorf("%s: %d versions took over, and it looks again in %v", name, len(o.took), wait)
		}
	}
}

func TestALocalBuildIsNeverReplacedByItself(t *testing.T) {
	o := operator{on: true, rests: true}
	u, _ := o.updater(t, out(t, "1.2.1"))
	u.opts.Own, u.opts.Every = versions.Build{Commit: "60022a6d0c5b"}, time.Millisecond
	u.Run(t.Context()) // ends at once
	o.hasTaken(t)
}
