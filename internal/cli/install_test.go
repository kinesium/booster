package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/versions"
)

// The faults of a build are the last bytes of its program, which changes nothing
// for the system.
const (
	fallsAtOnce = "\nfalls at once"
	fallsLater  = "\nfalls later"
)

// runFaults gives the core of a build with a fault what makes it fall: at once is
// before it has the sessions, and later is while it runs them.
func runFaults() {
	if len(os.Args) < 2 || os.Args[1] != "core" || slices.Contains(os.Args, "-"+takesFlag) {
		return
	}
	self, _ := os.Executable()
	program, _ := os.ReadFile(self)
	themes := filepath.Join(os.Getenv("HOME"), ".config", "booster-dev", "themes")
	if info, err := os.Stat(themes); err == nil && !info.IsDir() {
		_ = os.Remove(themes) // from a build that fell at once
	}
	switch {
	case strings.HasSuffix(string(program), fallsAtOnce):
		_ = os.RemoveAll(themes)
		_ = os.WriteFile(themes, nil, 0o600)
	case strings.HasSuffix(string(program), fallsLater):
		// Once: the next start puts the version before in its place, and that takes
		// longer on a busy machine.
		if os.Mkdir(filepath.Join(os.Getenv("HOME"), "fell"), 0o700) == nil {
			time.AfterFunc(700*time.Millisecond, func() { os.Exit(3) })
		}
	}
}

// installed is a booster at its place in a scratch home, with its core and a
// session in which a command runs.
type installed struct {
	t       *testing.T
	dir     string
	environ []string
	at      string
	paths   core.Paths
	client  *core.Client
	busy    session.Info
}

func install(t *testing.T) *installed {
	t.Helper()
	dir, environ := scratchHome(t)
	at := filepath.Join(dir, "bin", "booster")
	if err := os.Mkdir(filepath.Dir(at), 0o700); err != nil {
		t.Fatal(err)
	}
	i := &installed{t: t, dir: dir, environ: environ, at: copyOf(t, at)}
	i.start()
	var err error
	if i.busy, err = i.client.Create(session.Spec{Kind: session.KindShell, Dir: dir}); err != nil {
		t.Fatal(err)
	}
	if _, err := i.client.Prompt(i.busy.ID, session.Prompt{Text: "sleep 303", Submit: true}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the shell runs its command", i.runsOn)
	return i
}

func (i *installed) start() {
	i.t.Helper()
	i.paths, i.client = runningCoreOf(i.t, i.at, i.dir, instance.Dev, i.environ, "-trial", "1s")
}

func (i *installed) runsOn() bool { return runs(i.t, i.paths, i.busy.ID, "sleep 303") }

func (i *installed) pid() int {
	info, err := core.ReadInfo(i.paths)
	if err != nil {
		i.t.Fatal(err)
	}
	return info.PID
}

// build is another version, told apart by its last bytes.
func (i *installed) build(mark string) string {
	i.t.Helper()
	path := copyOf(i.t, filepath.Join(i.t.TempDir(), "booster"))
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		i.t.Fatal(err)
	}
	_, err = f.WriteString(mark)
	if closed := f.Close(); err != nil || closed != nil {
		i.t.Fatal(err, closed)
	}
	return path
}

func (i *installed) run(program string, args ...string) (string, error) {
	cmd := exec.Command(program, args...)
	cmd.Env = i.environ
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// is says whether the installed program, and the one that the core runs, end with
// the mark.
func (i *installed) is(mark string) {
	i.t.Helper()
	b, err := os.ReadFile(i.at)
	if err != nil || !strings.HasSuffix(string(b), mark) {
		i.t.Errorf("the installed booster does not end with %q (%v)", mark, err)
	}
}

func (i *installed) state() versions.Store {
	return versions.In(filepath.Join(i.dir, ".local", "state", "booster-dev"))
}

func TestAnInstallTakesOverAndGoesBack(t *testing.T) {
	i := install(t)
	pid := i.pid()
	const two = "\nthe second"
	if out, err := i.run(i.build(two), "install", i.at); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	i.is(two)
	if i.pid() != pid || !i.runsOn() {
		t.Error("the command in the session does not run on in the same core")
	}
	eventually(t, "the version stays", func() bool {
		trial, fell, err := i.state().Begin(versions.Item(i.at))
		return err == nil && trial == nil && !fell
	})
	if out, err := i.run(i.at, "update", "-back"); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), two) {
		t.Errorf("the version before is not back (%v)", err)
	}
	if i.pid() != pid || !i.runsOn() {
		t.Error("the command in the session does not run on after the way back")
	}
}

func TestAVersionThatFallsAtOnceEndsNothing(t *testing.T) {
	i := install(t)
	pid := i.pid()
	out, err := i.run(i.build(fallsAtOnce), "install", i.at)
	if err == nil || !strings.Contains(out, "the version before runs again") {
		t.Errorf("the install says %q, %v", out, err)
	}
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), fallsAtOnce) {
		t.Errorf("the version that fell is still there (%v)", err)
	}
	if i.pid() != pid || !i.runsOn() {
		t.Error("the command in the session does not run on in the version before")
	}
}

func TestAVersionThatFallsLaterGivesWayAtTheNextStart(t *testing.T) {
	i := install(t)
	if out, err := i.run(i.build(fallsLater), "install", i.at); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	eventually(t, "the new version falls", func() bool { return i.client.Ping() != nil })
	i.start()
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), fallsLater) {
		t.Errorf("the version that fell is still there (%v)", err)
	}
	if list, err := i.client.List(); err != nil || len(list) != 1 || list[0].ID != i.busy.ID {
		t.Errorf("the sessions are %+v, %v, want the one from before", list, err)
	}
}

func TestAVersionThatCannotReadTheFilesChangesNothing(t *testing.T) {
	i := install(t)
	pid := i.pid()
	offers := filepath.Join(i.dir, ".local", "state", "booster-dev", offersFile)
	if err := os.WriteFile(offers, []byte(`{"version": 99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	const two = "\nthe second"
	out, err := i.run(i.build(two), "install", i.at)
	if err == nil || !strings.Contains(out, "nothing is changed") || !strings.Contains(out, "version 99") {
		t.Errorf("the install says %q, %v", out, err)
	}
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), two) {
		t.Errorf("the refused version is installed (%v)", err)
	}
	if i.pid() != pid || !i.runsOn() {
		t.Error("the core is another one")
	}
}
