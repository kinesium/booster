package versions

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/gittest"
)

// builds are programs that say the commit they were built from.
func builds(t *testing.T, names ...string) map[string]Item {
	t.Helper()
	repo := gittest.Repo(t, filepath.Join(gittest.Dir(t), "repo"))
	for file, text := range map[string]string{"go.mod": "module booster\n\ngo 1.24\n", "main.go": "package main\n\nfunc main() {}\n"} {
		must(t, os.WriteFile(filepath.Join(repo, file), []byte(text), 0o600))
	}
	gittest.Run(t, repo, "add", ".")
	made := map[string]Item{}
	for _, name := range names {
		gittest.Run(t, repo, "commit", "-q", "--allow-empty", "-m", name)
		made[name] = Item(filepath.Join(t.TempDir(), "booster"))
		cmd := exec.Command("go", "build", "-buildvcs=true", "-o", made[name].Program())
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if got, want := Commit(made[name].Program()), strings.TrimSpace(gittest.Run(t, repo, "rev-parse", "HEAD")); got != want {
			t.Fatalf("the build says commit %q, want %q", got, want)
		}
	}
	return made
}

func TestTheWayBackToWhatWasLeft(t *testing.T) {
	made := builds(t, "one", "two")
	s, at := In(t.TempDir()), Item(filepath.Join(t.TempDir(), "booster"))
	one, two := Commit(made["one"].Program()), Commit(made["two"].Program())
	runs := func(commit string, wasLeft ...string) {
		t.Helper()
		if got := Commit(at.Program()); got != commit {
			t.Errorf("commit %q is installed, want %q", got, commit)
		}
		for _, c := range []string{one, two} {
			want := len(wasLeft) == 1 && wasLeft[0] == c
			if got, err := s.TakenBack(c); err != nil || got != want {
				t.Errorf("that %q was left: %v, %v", c, got, err)
			}
		}
	}
	must(t, s.Install(made["one"], at))
	must(t, s.Install(made["two"], at))
	begins(t, s, at, true, false)
	must(t, s.Fall(at, "", errors.New("no answer")))
	runs(one, two)
	begins(t, s, at, false, false)
	must(t, s.Back(at)) // the Operator takes it again
	runs(two, one)
	begins(t, s, at, true, false)
	must(t, s.Fall(at, "", errors.New("no answer")))
	runs(one, two)
	begins(t, s, at, false, false)
}

func TestATryIsNothingToGoBackTo(t *testing.T) {
	made := builds(t, "one", "try", "two", "three")
	s, at := In(t.TempDir()), Item(filepath.Join(t.TempDir(), "booster"))
	for _, name := range []string{"one", "try", "two"} {
		is := map[string]Kind{"one": Dev, "try": Try, "two": Dev}[name]
		must(t, s.Comes(Origin{Is: is, Commit: Commit(made[name].Program()), Branch: "feat/x"}))
		must(t, s.Install(made[name], at))
		if trial, _, err := s.Begin(at); err != nil {
			t.Fatal(err)
		} else {
			must(t, trial.Pass())
		}
	}
	before, err := s.Before(at)
	if err != nil || Commit(before.Program()) != Commit(made["one"].Program()) {
		t.Errorf("after a try the version before is not the one from before it (%v)", err)
	}
	must(t, s.Install(made["three"], at))
	if before, err = s.Before(at); err != nil || Commit(before.Program()) != Commit(made["two"].Program()) {
		t.Errorf("the version before is not the last one (%v)", err)
	}
}

func TestOneInstallAtATime(t *testing.T) {
	s := In(t.TempDir())
	free, err := s.Alone()
	must(t, err)
	if _, err := s.Alone(); !errors.Is(err, ErrInstalls) {
		t.Errorf("a second install at the same time: %v", err)
	}
	must(t, s.Comes(Origin{Is: Dev, Commit: "abc"})) // the rest of the store goes on
	free()
	free, err = s.Alone()
	must(t, err)
	free()
}

func TestWhereABuildCameFrom(t *testing.T) {
	s := In(t.TempDir())
	if o := s.OriginOf("abc"); o.Is != Local {
		t.Errorf("an unknown build came from %+v", o)
	}
	must(t, s.Comes(Origin{Is: Try, Commit: "abc", Branch: "feat/x"}))
	must(t, s.Comes(Origin{Is: Dev, Commit: "abc"})) // the branch came into develop
	if o := s.OriginOf("abc"); o != (Origin{Is: Dev, Commit: "abc"}) {
		t.Errorf("the build came from %+v", o)
	}
	for i := range mostOrigins {
		must(t, s.Comes(Origin{Is: Dev, Commit: strings.Repeat("d", i+1)}))
	}
	if k, err := s.read(); err != nil || len(k.Origins) != mostOrigins || s.OriginOf("abc").Is != Local {
		t.Errorf("%d origins are kept, %v", len(k.Origins), err)
	}
	if o := s.OriginOf(""); o.Is != Local {
		t.Errorf("a build that says no commit came from %+v", o)
	}
}
