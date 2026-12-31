package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/realpath"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/updates"
	"github.com/stevetosak/booster/internal/versions"
)

// The faults of a build are the last bytes of its program, which changes nothing
// for the system.
const (
	fallsAtOnce = "\nfalls at once"
	fallsLater  = "\nfalls later"
	// startsNever can take over when it is asked, and then the system does not start it.
	startsNever = "\nstarts never"
	losesSignal = "\nloses a signal"
	// hangsAtOnce never comes to its first answer, and hangsLater answers for a while.
	hangsAtOnce = "\nhangs at once"
	hangsLater  = "\nhangs later"
)

const fallNowFile = "fall-now"

// loseASignal is set where a lost signal can stop an exec.
var loseASignal func()

// installedAs is an instance as the main one, and not that of a checkout's builds.
const installedAs = "installed"

// releaseMark and a number are the last bytes of a build that is a release.
const releaseMark = "\nrelease "

// asRelease has a build say the number that it was given, and get its updates from
// the test's stand-in for GitHub.
func asRelease() {
	releases = updates.Source{API: os.Getenv("TEST_RELEASES")}
	self, _ := os.Executable()
	program, _ := os.ReadFile(self)
	if i := bytes.LastIndex(program, []byte(releaseMark)); i > len(program)-30 {
		thisBuild.Number = string(program[i+len(releaseMark):])
	}
}

// runFaults gives the core of a build with a fault what makes it fall: at once is
// before it has the sessions, and later is while it runs them.
func runFaults() {
	if len(os.Args) < 2 || os.Args[1] != "core" {
		return
	}
	self, _ := os.Executable()
	program, _ := os.ReadFile(self)
	if slices.Contains(os.Args, "-"+takesFlag) {
		if strings.HasSuffix(string(program), startsNever) && filepath.Dir(self) == filepath.Join(realpath.Or(os.Getenv("HOME")), "bin") {
			_ = os.Chmod(self, 0o600)
		}
		return
	}
	if strings.HasSuffix(string(program), losesSignal) && loseASignal != nil {
		loseASignal()
	}
	// A core reads this file with the socket and the terminals in its hands.
	cards := filepath.Join(os.Getenv("HOME"), ".local", "state", "booster-"+installedAs, "cards-here.json")
	if info, err := os.Stat(cards); err == nil && info.Mode()&os.ModeNamedPipe != 0 {
		_ = os.Remove(cards) // from a build that hung
	}
	themes := filepath.Join(os.Getenv("HOME"), ".config", "booster-"+installedAs, "themes")
	if info, err := os.Stat(themes); err == nil && !info.IsDir() {
		_ = os.Remove(themes) // from a build that fell at once
	}
	switch {
	case strings.HasSuffix(string(program), hangsAtOnce):
		_ = os.Remove(cards)
		_ = syscall.Mkfifo(cards, 0o600)
	case strings.HasSuffix(string(program), hangsLater):
		coreAnswers = func(c *core.Client, ctx context.Context) bool {
			_, err := os.Stat(filepath.Join(os.Getenv("HOME"), fallNowFile))
			return err != nil && c.Answers(ctx)
		}
	case strings.HasSuffix(string(program), fallsAtOnce):
		_ = os.RemoveAll(themes)
		_ = os.WriteFile(themes, nil, 0o600)
	case strings.HasSuffix(string(program), fallsLater):
		go func() {
			for os.Remove(filepath.Join(os.Getenv("HOME"), fallNowFile)) != nil {
				time.Sleep(20 * time.Millisecond)
			}
			os.Exit(3)
		}()
	}
}

// installed is a booster at its place in a scratch home, with its core and a
// session in which a command runs.
type installed struct {
	t       *testing.T
	dir     string
	environ []string
	at      string
	args    []string // those of the core
	paths   core.Paths
	client  *core.Client
	busy    session.Info
}

func install(t *testing.T) *installed {
	t.Helper()
	i := putInPlace(t)
	i.start()
	i.works()
	return i
}

// works has a command run in a session.
func (i *installed) works() {
	t := i.t
	t.Helper()
	var err error
	if i.busy, err = i.client.Create(session.Spec{Kind: session.KindShell, Dir: i.dir}); err != nil {
		t.Fatal(err)
	}
	if _, err := i.client.Prompt(i.busy.ID, session.Prompt{Text: "sleep 303", Submit: true}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the shell runs its command", i.runsOn)
}

// putInPlace puts the program there, and starts nothing.
func putInPlace(t *testing.T) *installed {
	t.Helper()
	dir, environ := scratchHome(t)
	at := filepath.Join(dir, "bin", "booster")
	if err := os.Mkdir(filepath.Dir(at), 0o700); err != nil {
		t.Fatal(err)
	}
	return &installed{t: t, dir: dir, environ: append(environ, instance.EnvName+"="+installedAs), at: copyOf(t, at), args: []string{"-trial", "1s"}}
}

func (i *installed) start() {
	i.t.Helper()
	i.paths, i.client = runningCoreOf(i.t, i.at, i.dir, installedAs, i.environ, i.args...)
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
	return i.mark(copyOf(i.t, filepath.Join(i.t.TempDir(), "booster")), mark)
}

func (i *installed) mark(program, mark string) string {
	i.t.Helper()
	f, err := os.OpenFile(program, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		i.t.Fatal(err)
	}
	_, err = f.WriteString(mark)
	if closed := f.Close(); err != nil || closed != nil {
		i.t.Fatal(err, closed)
	}
	return program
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

func (i *installed) goesSilent() {
	i.t.Helper()
	silent, err := core.ReadInfo(i.paths)
	if err != nil {
		i.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(i.dir, fallNowFile), nil, 0o600); err != nil {
		i.t.Fatal(err)
	}
	eventually(i.t, "the version before runs again", func() bool {
		news, err := i.state().News()
		now, unread := core.ReadInfo(i.paths)
		return err == nil && news != nil && news.Is == versions.Fell && unread == nil && now.Token != silent.Token && i.client.Ping() == nil
	})
}

func (i *installed) state() versions.Store {
	return versions.In(filepath.Join(i.dir, ".local", "state", "booster-"+installedAs))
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

func TestTheCommandForWhatAMachineFollows(t *testing.T) {
	i := install(t)
	for _, c := range []struct {
		args []string
		says string
		ok   bool
	}{
		{nil, "release\n", true},
		{[]string{"dev"}, "each good commit is built here", true},
		{nil, "dev\n", true},
		{[]string{"main"}, "a machine follows dev or release", false},
		{nil, "dev\n", true},
		{[]string{"release"}, "a build of develop stays", true},
		{nil, "release\n", true},
	} {
		if out, err := i.run(i.at, append([]string{"follow"}, c.args...)...); (err == nil) != c.ok || !strings.Contains(out, c.says) {
			t.Errorf("booster follow %q says %q, %v; want %q", c.args, out, err, c.says)
		}
	}
}

func TestATryIsForAMachineThatFollowsDevelop(t *testing.T) {
	i := putInPlace(t)
	for _, c := range []struct {
		args []string
		says string
	}{
		{[]string{"feat/x"}, "booster follow dev"},
		{nil, "usage: booster try <branch>"},
		{[]string{"-x"}, "usage: booster try <branch>"},
		{[]string{"feat/x", "feat/y"}, "usage: booster try <branch>"},
	} {
		if out, err := i.run(i.at, append([]string{"try"}, c.args...)...); err == nil || !strings.Contains(out, c.says) {
			t.Errorf("booster try %q says %q, %v; want %q", c.args, out, err, c.says)
		}
	}
	if _, err := os.Stat(sourceIn(filepath.Join(i.dir, ".local", "state", "booster-"+installedAs))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("there is a copy of the source: %v", err)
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

func TestAVersionThatDoesNotStartLeavesTheOneBefore(t *testing.T) {
	i := install(t)
	pid := i.pid()
	out, err := i.run(i.build(startsNever), "install", i.at)
	if err == nil || !strings.Contains(out, "the version before runs on") || !strings.Contains(out, "permission denied") {
		t.Errorf("the install says %q, %v", out, err)
	}
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), startsNever) {
		t.Errorf("the version that does not start is still there (%v)", err)
	}
	if i.pid() != pid || !i.runsOn() || i.client.Ping() != nil {
		t.Error("the command in the session does not run on in a core that answers")
	}
	if news, err := i.state().News(); err != nil || news == nil || news.Is != versions.Fell || !strings.Contains(news.Why, "permission denied") {
		t.Errorf("the Operator is told %+v, %v", news, err)
	}
	if out, err := i.run(i.build("\nthe next"), "install", i.at); err != nil {
		t.Errorf("the next version does not take over: %v: %s", err, out)
	}
	if i.pid() != pid || !i.runsOn() {
		t.Error("the command in the session does not run on in the next version")
	}
}

func TestAVersionThatFallsLaterGivesWayAtTheNextStart(t *testing.T) {
	i := putInPlace(t)
	i.args = []string{"-trial", "10m"}
	i.start()
	i.works()
	if out, err := i.run(i.build(fallsLater), "install", i.at); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(i.dir, fallNowFile), nil, 0o600); err != nil {
		t.Fatal(err)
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

func TestAVersionThatNeverAnswersEndsNothing(t *testing.T) {
	i := putInPlace(t)
	i.args = append(i.args, "-silent", "2s")
	i.start()
	i.works()
	pid := i.pid()
	out, err := i.run(i.build(hangsAtOnce), "install", i.at)
	if err == nil || !strings.Contains(out, "the version before runs again") {
		t.Errorf("the install says %q, %v", out, err)
	}
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), hangsAtOnce) {
		t.Errorf("the version that hung is still there (%v)", err)
	}
	if i.pid() != pid || !i.runsOn() || i.client.Ping() != nil {
		t.Error("the command in the session does not run on in a core that answers")
	}
	if news, err := i.state().News(); err != nil || news == nil || news.Is != versions.Fell || !strings.Contains(news.Why, "no answer for 2s") {
		t.Errorf("the Operator is told %+v, %v", news, err)
	}
	if out, err := i.run(i.build("\nthe next"), "install", i.at); err != nil || i.pid() != pid || !i.runsOn() {
		t.Errorf("the next version does not take over: %v: %s", err, out)
	}
}

func TestAVersionThatGoesSilentGivesTheSessionsBack(t *testing.T) {
	i := putInPlace(t)
	i.args = []string{"-trial", "10m", "-silent", "2s"}
	i.start()
	i.works()
	pid := i.pid()
	if out, err := i.run(i.build(hangsLater), "install", i.at); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	made, err := i.client.Create(session.Spec{Kind: session.KindShell, Dir: i.dir})
	if err != nil {
		t.Fatal(err)
	}
	i.goesSilent()
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), hangsLater) {
		t.Errorf("the version that went silent is still there (%v)", err)
	}
	if i.pid() != pid || !i.runsOn() {
		t.Error("the command in the session does not run on in the version before")
	}
	list, err := i.client.List()
	if err != nil || len(list) != 2 || !slices.ContainsFunc(list, func(s session.Info) bool { return s.ID == made.ID }) {
		t.Errorf("the sessions are %+v, %v, want also the one that the fallen version made", list, err)
	}
}

func TestAFallTellsTheVersionBeforeWhatTheAgentDid(t *testing.T) {
	i := putInPlace(t)
	i.args = []string{"-trial", "10m", "-silent", "2s"}
	bin, turnEnds, log := filepath.Dir(i.at), filepath.Join(i.dir, "turn-ends"), filepath.Join(i.dir, "log")
	for name, text := range map[string]string{
		filepath.Join(bin, "claude"): standInClaude,
		filepath.Join(i.dir, "acts"): "acts() { while [ ! -e " + turnEnds + " ]; do sleep 0.05; done; }",
	} {
		if err := os.WriteFile(name, []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	i.environ = append(slices.DeleteFunc(i.environ, func(kv string) bool { return strings.HasPrefix(kv, "PATH=") }), "PATH="+bin+":"+os.Getenv("PATH"), "BOOSTER="+i.at)
	got := func(prompt string) int {
		b, _ := os.ReadFile(log)
		return strings.Count(string(b), "got "+prompt+"\n")
	}
	i.start()
	agent, err := i.client.Create(session.Spec{Kind: session.KindClaude, Dir: i.dir, Prompt: "first"})
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "the agent is in its turn", func() bool { return got("first") == 1 })
	if d, err := i.client.Prompt(agent.ID, session.Prompt{Text: "second", Submit: true, WhenIdle: true}); err != nil || !d.Queued {
		t.Fatalf("the second prompt does not wait: %+v, %v", d, err)
	}
	if out, err := i.run(i.build(hangsLater), "install", i.at); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := os.WriteFile(turnEnds, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the new version types the prompt that waited", func() bool { return got("second") == 1 })
	i.goesSilent()
	list, err := i.client.List()
	if err != nil || len(list) != 1 || list[0].Status == nil || list[0].Status.State != agentstate.Idle {
		t.Errorf("after the fall the sessions are %+v, %v, want an agent that is idle", list, err)
	}
	if _, err := i.client.Prompt(agent.ID, session.Prompt{Text: "third", Submit: true, WhenIdle: true}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the agent gets the prompt that comes after", func() bool { return got("third") == 1 })
	if n := got("second"); n != 1 {
		t.Errorf("the agent got the prompt that waited %d times", n)
	}
}

func TestAVersionThatCannotReadTheFilesChangesNothing(t *testing.T) {
	i := install(t)
	pid := i.pid()
	offers := filepath.Join(i.dir, ".local", "state", "booster-"+installedAs, offersFile)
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

// release has a stand-in for GitHub give the program as the newest release.
func (i *installed) release(number, program string) {
	i.t.Helper()
	b, err := os.ReadFile(program)
	if err != nil {
		i.t.Fatal(err)
	}
	var packed bytes.Buffer
	zipped, _ := gzip.NewWriterLevel(&packed, gzip.BestSpeed)
	files := tar.NewWriter(zipped)
	err = files.WriteHeader(&tar.Header{Name: "booster", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(b))})
	_, wrote := files.Write(b)
	if err := errors.Join(err, wrote, files.Close(), zipped.Close()); err != nil {
		i.t.Fatal(err)
	}
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	i.t.Cleanup(server.Close)
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"tag_name": "v%s", "assets": [{"name": "booster-%s-%s.tar.gz", "size": %d, "digest": "sha256:%x", "browser_download_url": "%s/file"}]}`,
			number, runtime.GOOS, runtime.GOARCH, packed.Len(), sha256.Sum256(packed.Bytes()), server.URL)
	})
	mux.HandleFunc("/file", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(packed.Bytes()) })
	i.environ = append(i.environ, "TEST_RELEASES="+server.URL)
}

func TestAnUpdateGetsTheReleaseAndGoesBack(t *testing.T) {
	i := install(t)
	pid := i.pid()
	const mark = releaseMark + "9.8.7"
	i.release("9.8.7", i.build(mark))
	if out, err := i.run(i.at, "update"); err != nil || !strings.Contains(out, "newest release: 9.8.7") || !strings.Contains(out, "run on") {
		t.Fatalf("%v: %s", err, out)
	}
	i.is(mark)
	if i.pid() != pid || !i.runsOn() {
		t.Error("the command in the session does not run on in the same core")
	}
	left, err := filepath.Glob(filepath.Join(i.dir, ".local", "state", "booster-"+installedAs, "versions", "new-*"))
	if err != nil || len(left) != 0 {
		t.Errorf("the update left %v (%v)", left, err)
	}
	if out, err := i.run(i.at, "update", "-back"); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), mark) {
		t.Errorf("the version before is not back (%v)", err)
	}
	if i.pid() != pid || !i.runsOn() {
		t.Error("the command in the session does not run on after the way back")
	}
}

func TestAReleaseTakesOverByItself(t *testing.T) {
	i := putInPlace(t)
	i.mark(i.at, releaseMark+"9.8.6")
	const newer = releaseMark + "9.8.7"
	i.release("9.8.7", i.build(newer))
	i.args = append(i.args, "-updates-every", "500ms")
	i.start()
	before, err := core.ReadInfo(i.paths)
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "another build runs in the same core", func() bool {
		now, err := core.ReadInfo(i.paths)
		return err == nil && now.PID == before.PID && now.Build != before.Build && i.client.Ping() == nil
	})
	i.is(newer)
}

// click is one in the window; it says whether the core takes it.
func (i *installed) click(path string) bool {
	i.t.Helper()
	info, err := core.ReadInfo(i.paths)
	if err != nil {
		return false
	}
	req, err := http.NewRequest(http.MethodPost, "http://"+info.Addr+path, nil)
	if err != nil {
		i.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+info.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false // another core took its place just now
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// changes clicks until the core takes it, and waits until another build is the core.
func (i *installed) changes(path string, news versions.Change) {
	i.t.Helper()
	before, err := core.ReadInfo(i.paths)
	if err != nil {
		i.t.Fatal(err)
	}
	eventually(i.t, "the click on "+path+" is taken", func() bool { return i.click(path) })
	eventually(i.t, "another build runs in the same core", func() bool {
		now, err := core.ReadInfo(i.paths)
		return err == nil && now.PID == before.PID && now.Build != before.Build && i.client.Ping() == nil
	})
	if n, err := i.state().News(); err != nil || n == nil || n.Is != news {
		i.t.Errorf("after %s the news are %+v, %v, want %s", path, n, err, news)
	}
	if !i.runsOn() {
		i.t.Errorf("after %s the command in the session does not run on", path)
	}
}

func TestAClickInTheWindowChangesTheVersion(t *testing.T) {
	i := putInPlace(t)
	i.mark(i.at, releaseMark+"9.8.6")
	const newer = releaseMark + "9.8.7"
	i.release("9.8.7", i.build(newer))
	settings := filepath.Join(i.dir, ".config", "booster-"+installedAs, "settings.json")
	if err := errors.Join(os.MkdirAll(filepath.Dir(settings), 0o700), os.WriteFile(settings, []byte(`{"updates.auto": false}`), 0o600)); err != nil {
		t.Fatal(err)
	}
	i.args = append(i.args, "-updates-every", "1h")
	i.start()
	i.works()
	if i.click("/api/update") {
		t.Error("there is an update before the first look")
	}
	if !i.click("/api/update/look") {
		t.Fatal("it does not look")
	}
	i.changes("/api/update", versions.Came)
	i.is(newer)
	i.changes("/api/update/back", versions.WentBack)
	i.is(releaseMark + "9.8.6")
}

func TestAnUpdateThatIsNotTheReleaseChangesNothing(t *testing.T) {
	i := install(t)
	const two = "\nthe second"
	i.release("9.8.7", i.build(two)) // it says no number
	out, err := i.run(i.at, "update")
	if err == nil || !strings.Contains(out, "nothing is changed") {
		t.Errorf("the update says %q, %v", out, err)
	}
	if b, err := os.ReadFile(i.at); err != nil || strings.HasSuffix(string(b), two) || !i.runsOn() {
		t.Errorf("another booster is installed, or runs (%v)", err)
	}
}

func TestABuildOfACheckoutIsNoPlaceForARelease(t *testing.T) {
	dir, environ := scratchHome(t)
	cmd := exec.Command(copyOf(t, filepath.Join(dir, "booster")), "update")
	cmd.Env = environ
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "a build of a checkout") {
		t.Errorf("the update says %q, %v", out, err)
	}
}
