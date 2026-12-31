package versions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// each runs a test for a program and for an app of macOS, on every system.
func each(t *testing.T, f func(t *testing.T, s Store, at Item, build func(text string) Item)) {
	for _, name := range []string{"booster", "booster.app"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			build := func(text string) Item {
				item := Item(filepath.Join(dir, "built", text, name))
				if err := os.MkdirAll(filepath.Dir(item.Program()), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(item.Program(), []byte(text), 0o755); err != nil {
					t.Fatal(err)
				}
				return item
			}
			f(t, In(filepath.Join(dir, "state")), Item(filepath.Join(dir, "bin", name)), build)
		})
	}
}

func is(t *testing.T, item Item, want string) {
	t.Helper()
	b, err := os.ReadFile(item.Program())
	if err != nil || string(b) != want {
		t.Errorf("%s is %q (%v), want %q", item, b, err, want)
	}
	if info, err := os.Stat(item.Program()); err == nil && info.Mode().Perm()&0o100 == 0 {
		t.Errorf("%s is no program: %v", item, info.Mode())
	}
}

func begins(t *testing.T, s Store, at Item, onTrial, fell bool) *Trial {
	t.Helper()
	trial, gotFell, err := s.Begin(at)
	if err != nil || (trial != nil) != onTrial || gotFell != fell {
		t.Errorf("a core begins: on trial %v, fell %v, %v; want %v, %v", trial != nil, gotFell, err, onTrial, fell)
	}
	return trial
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheFirstVersionHasNoTrial(t *testing.T) {
	each(t, func(t *testing.T, s Store, at Item, build func(string) Item) {
		must(t, s.Install(build("one"), at))
		is(t, at, "one")
		begins(t, s, at, false, false)
		if err := s.Back(at); !errors.Is(err, ErrNoneBefore) {
			t.Errorf("back to nothing: %v", err)
		}
		is(t, at, "one")
	})
}

func TestAVersionThatHoldsStays(t *testing.T) {
	each(t, func(t *testing.T, s Store, at Item, build func(string) Item) {
		must(t, s.Install(build("one"), at))
		must(t, s.Install(build("two"), at))
		must(t, begins(t, s, at, true, false).Pass())
		begins(t, s, at, false, false)
		is(t, at, "two")
	})
}

func TestAVersionThatFellIsKnown(t *testing.T) {
	each(t, func(t *testing.T, s Store, at Item, build func(string) Item) {
		must(t, s.Install(build("one"), at))
		must(t, s.Install(build("two"), at))
		begins(t, s, build("three"), false, false)     // another build is not on trial
		must(t, begins(t, s, at, true, false).Pause()) // a stop is no fall
		begins(t, s, at, true, false)
		begins(t, s, at, false, true)
		must(t, s.Fall(at, "1.2.3", errors.New("no files")))
		is(t, at, "one")
		begins(t, s, at, false, false)
		if n, err := s.News(); err != nil || n.Is != Fell || n.Number != "1.2.3" || n.Why != "no files" {
			t.Errorf("after the fall the news are %+v, %v", n, err)
		}
	})
}

func TestBackAndForthAgain(t *testing.T) {
	each(t, func(t *testing.T, s Store, at Item, build func(string) Item) {
		one := build("one")
		must(t, os.Chtimes(one.Program(), time.Time{}, time.Unix(1700000000, 0)))
		must(t, s.Install(one, at))
		must(t, s.Install(build("two"), at))
		for _, want := range []string{"one", "two", "one"} {
			must(t, s.Back(at))
			is(t, at, want)
		}
		if info, err := os.Stat(at.Program()); err != nil || info.ModTime().Unix() != 1700000000 {
			t.Errorf("the first version has another time than its build: %v, %v", info, err)
		}
		left, err := os.ReadDir(filepath.Dir(string(at)))
		if err != nil || len(left) != 1 {
			t.Errorf("beside the item: %v (%v)", left, err)
		}
	})
}

func TestTheNewsAreOfTheLastChange(t *testing.T) {
	each(t, func(t *testing.T, s Store, at Item, build func(string) Item) {
		must(t, s.Install(build("one"), at))
		if n, err := s.News(); err != nil || n != nil {
			t.Errorf("the first version is news: %+v, %v", n, err)
		}
		var last time.Time
		is := func(want Change) {
			t.Helper()
			n, err := s.News()
			if err != nil || n.Is != want || !n.At.After(last) || n.Number != "" {
				t.Fatalf("the news are %+v, %v, want %s", n, err, want)
			}
			last = n.At
		}
		must(t, s.Install(build("two"), at))
		is(Came)
		must(t, s.Back(at))
		is(WentBack)
	})
}

func TestAVersionOnTrialIsNothingToGoBackTo(t *testing.T) {
	each(t, func(t *testing.T, s Store, at Item, build func(string) Item) {
		must(t, s.Install(build("one"), at))
		must(t, s.Install(build("two"), at))
		two := begins(t, s, at, true, false)
		must(t, s.Install(build("three"), at))
		must(t, two.Pass()) // its minute ends when another version is there already
		begins(t, s, at, true, false)
		must(t, s.Back(at))
		is(t, at, "one")
	})
}

func TestACommitThatWasTakenBack(t *testing.T) {
	s := In(t.TempDir())
	must(t, s.change(func(k *kept) { k.TakenBack = []string{"abc"} }))
	for commit, want := range map[string]bool{"abc": true, "abd": false, "": false} {
		if got, err := s.TakenBack(commit); err != nil || got != want {
			t.Errorf("%q was taken back: %v, %v", commit, got, err)
		}
	}
}

// TestTwoProcessesChangeTheFileAtOneTime: each Store opens the lock for itself, as two
// processes do.
func TestTwoProcessesChangeTheFileAtOneTime(t *testing.T) {
	dir := t.TempDir()
	const times = 40
	var all sync.WaitGroup
	for writer := range 4 {
		all.Go(func() {
			for n := range times {
				if err := In(dir).change(func(k *kept) { k.TakenBack = append(k.TakenBack, fmt.Sprint(writer, "-", n)) }); err != nil {
					t.Error(err)
				}
			}
		})
	}
	all.Wait()
	if k, err := In(dir).read(); err != nil || len(k.TakenBack) != 4*times {
		t.Errorf("%d of %d changes are kept, %v", len(k.TakenBack), 4*times, err)
	}
}

func TestTheEndOfATrialKeepsTheWayBack(t *testing.T) {
	made := builds(t, "one", "two")
	s, at := In(t.TempDir()), Item(filepath.Join(t.TempDir(), "booster"))
	must(t, s.Install(made["one"], at))
	must(t, s.Install(made["two"], at))
	trial := begins(t, s, at, true, false)
	var back error
	wentBack := make(chan struct{})
	must(t, trial.change(func(k *kept) {
		go func() {
			back = s.Back(at)
			close(wentBack)
		}()
		select {
		case <-wentBack:
		case <-time.After(time.Second):
		}
		k.Trial = nil
	}))
	<-wentBack
	must(t, back)
	if n, err := s.News(); err != nil || n == nil || n.Is != WentBack {
		t.Errorf("the news are %+v, %v", n, err)
	}
	if left, err := s.TakenBack(Commit(made["two"].Program())); err != nil || !left {
		t.Errorf("the version that was left can come again by itself, %v", err)
	}
	if got, want := Commit(at.Program()), Commit(made["one"].Program()); got != want {
		t.Errorf("commit %q is installed, want %q", got, want)
	}
}

func TestALockThatHangsHoldsNoChange(t *testing.T) {
	t.Parallel()
	s := In(t.TempDir())
	free, err := s.lock()
	must(t, err)
	defer free()
	must(t, s.change(func(k *kept) { k.TakenBack = []string{"abc"} }))
	if back, err := s.TakenBack("abc"); err != nil || !back {
		t.Errorf("the change is lost: %v", err)
	}
}

func TestTheFolderForTheNextVersionIsEmpty(t *testing.T) {
	s := In(t.TempDir())
	for range 2 {
		dir, err := s.Next()
		must(t, err)
		if there, err := os.ReadDir(dir); err != nil || len(there) != 0 {
			t.Errorf("it holds %v, %v", there, err)
		}
		must(t, os.WriteFile(filepath.Join(dir, "booster"), nil, 0o700))
	}
}

func TestItemOf(t *testing.T) {
	for program, item := range map[string]Item{
		"/home/op/.local/bin/booster":                               "/home/op/.local/bin/booster",
		"/Users/op/Applications/booster.app/Contents/MacOS/booster": "/Users/op/Applications/booster.app",
	} {
		if got := ItemOf(program); got != item || got.Program() != program {
			t.Errorf("%s belongs to %s with the program %s", program, got, got.Program())
		}
	}
}
