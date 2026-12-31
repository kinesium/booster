package devbuild

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/jsonfile"
)

// world is a repository with a develop, and a stand-in for GitHub that has its runs.
type world struct {
	t      *testing.T
	repo   string
	source *Source
	runs   []run
	asked  int
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, repo: gittest.Repo(t, filepath.Join(gittest.Dir(t), "github"))}
	w.git("switch", "-q", "-c", "develop")
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.asked++
		if r.URL.Path != "/actions/workflows/ci.yml/runs" {
			t.Errorf("GitHub is asked for %s", r.URL)
		}
		_ = json.NewEncoder(rw).Encode(map[string]any{"workflow_runs": w.runs})
	}))
	t.Cleanup(server.Close)
	w.source = New(filepath.Join(t.TempDir(), "devbuild"), os.Environ(), time.Minute)
	w.source.Remote, w.source.ci.api = w.repo, server.URL
	return w
}

func (w *world) git(args ...string) string {
	w.t.Helper()
	return strings.TrimSpace(gittest.Run(w.t, w.repo, args...))
}

// commits a change of the files on the branch that is out, and gives the commit.
func (w *world) commits(files ...string) string {
	w.t.Helper()
	for _, f := range files {
		path := filepath.Join(w.repo, f)
		old, _ := os.ReadFile(path)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, append(old, "a line\n"...), 0o644)); err != nil {
			w.t.Fatal(err)
		}
	}
	w.git("add", ".")
	w.git("commit", "-q", "-m", "a change of "+strings.Join(files, " and "))
	return w.git("rev-parse", "HEAD")
}

// merges a branch as GitHub does.
func (w *world) merges(branch string) string {
	w.t.Helper()
	w.git("switch", "-q", "develop")
	w.git("merge", "-q", "--no-ff", "-m", "Merge pull request #7 from kinesium/"+branch, "-m", "What "+branch+" does", branch)
	return w.git("rev-parse", "HEAD")
}

func (w *world) ran(event, commit, status, conclusion string) {
	w.t.Helper()
	r := run{Event: event, Number: len(w.runs) + 1, Status: status, Conclusion: conclusion, Commit: commit}
	r.Head.Tree = w.git("rev-parse", commit+"^{tree}")
	w.runs = append(w.runs, r)
}

func (w *world) good(commit string) { w.ran("push", commit, "completed", "success") }
func (w *world) red(commit string)  { w.ran("push", commit, "completed", "failure") }

// finds checks a look; "" is for no commit.
func (w *world) finds(own Own, isNew, waits string, is State) {
	w.t.Helper()
	found, err := w.source.Newest(w.t.Context(), own)
	if err != nil {
		w.t.Fatal(err)
	}
	hash := func(c *Commit) string {
		if c == nil {
			return ""
		}
		return c.Hash
	}
	if hash(found.New) != isNew || hash(found.Waits) != waits || found.Is != is {
		w.t.Errorf("it finds the new %q, and %q waits as %q; want %q, %q, %q", hash(found.New), hash(found.Waits), found.Is, isNew, waits, is)
	}
}

func runs(commit string) Own { return Own{Commit: commit} }

func TestOnlyAGoodCommitIsNew(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	w.finds(runs(own), "", "", "")
	if w.asked != 0 {
		t.Errorf("GitHub was asked %d times, and nothing is new", w.asked)
	}
	next := w.commits("main.go")
	w.finds(runs(own), "", next, Runs) // its run has not begun
	w.ran("push", next, "in_progress", "")
	w.source.ci.asked = time.Time{}
	w.finds(runs(own), "", next, Runs)
	w.runs = nil
	w.red(next)
	w.source.ci.asked = time.Time{}
	w.finds(runs(own), "", next, Red)
	w.good(next) // by a run that somebody started again
	w.source.ci.asked = time.Time{}
	w.finds(runs(own), next, "", "")
	w.finds(runs(next), "", "", "")
}

func TestAGoodOneBelowIsTaken(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	first, second, third := w.commits("main.go"), w.commits("main.go"), w.commits("main.go")
	w.good(first)
	w.good(second)
	w.red(third)
	w.finds(runs(own), second, third, Red)
}

func TestThePagesAloneMakeNoBuild(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	w.commits("docs/plan.md", "README.md")
	w.commits("internal/cli/cli_test.go", ".github/workflows/ci.yml")
	w.finds(runs(own), "", "", "")
	if w.asked != 0 {
		t.Errorf("GitHub was asked %d times for pages", w.asked)
	}
	code := w.commits("main.go", "docs/plan.md")
	w.good(code)
	w.commits("docs/plan.md")
	w.finds(runs(own), code, "", "")
	w.finds(runs(code), "", "", "")
}

// TestATextOfTheProgramStartsNoRun: ci.yml leaves each Markdown file out, and some are a
// part of the program.
func TestATextOfTheProgramStartsNoRun(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	text := w.commits("internal/sorter/system.md")
	w.good(own)
	w.finds(runs(own), text, "", "")
	w = newWorld(t)
	own = w.commits("main.go")
	w.red(w.commits("main.go"))
	w.finds(runs(own), "", w.commits("internal/sorter/system.md"), Red)
}

func TestWhatIsTakenOutAgainMakesNoBuild(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	w.commits("main.go")
	w.git("revert", "--no-edit", "HEAD")
	w.finds(runs(own), "", "", "")
}

func TestTheSameTreeIsGoodAtOnce(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	w.git("switch", "-q", "-c", "feat/x")
	head := w.commits("main.go")
	merge := w.merges("feat/x")
	w.ran("pull_request", head, "completed", "success")
	w.ran("push", merge, "in_progress", "")
	w.finds(runs(own), merge, "", "")
	found, err := w.source.Newest(t.Context(), runs(own))
	if err != nil || found.New == nil || found.New.Title != "What feat/x does" {
		t.Errorf("the title is that of %+v, %v", found.New, err)
	}
	w.runs[1].Status, w.runs[1].Conclusion = "completed", "failure"
	w.source.ci.asked, w.source.seen.since = time.Time{}, time.Now()
	w.source.ci.runs = w.runs
	w.finds(runs(own), "", merge, Red) // its own run counts first
}

func TestAnotherTreeWaitsForItsOwnRun(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	w.git("switch", "-q", "-c", "feat/x")
	head := w.commits("x.go")
	w.git("switch", "-q", "develop")
	meanwhile := w.commits("main.go")
	w.good(meanwhile)
	merge := w.merges("feat/x")
	w.ran("pull_request", head, "completed", "success")
	w.finds(runs(own), meanwhile, merge, Runs)
}

func TestAVersionThatDevelopDoesNotKnow(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	next := w.commits("main.go")
	w.good(next)
	w.finds(Own{Built: time.Now().Add(-time.Hour)}, next, "", "")
	w.finds(Own{Built: time.Now().Add(time.Hour)}, "", "", "")
	w.finds(Own{Commit: strings.Repeat("a", 40), Built: time.Now().Add(-time.Hour)}, next, "", "")
}

// TestAReleaseIsNoPartOfDevelop: main has a commit of its own for it.
func TestAReleaseIsNoPartOfDevelop(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	before, released := w.commits("main.go"), w.commits("main.go")
	w.git("switch", "-q", "-c", "release", before)
	w.git("merge", "-q", "--no-ff", "-m", "Release", released)
	release := w.git("rev-parse", "HEAD")
	w.git("switch", "-q", "develop")
	w.good(released)
	own := Own{Commit: release, Built: time.Now().Add(time.Hour)} // it was put in place just now
	w.finds(own, "", "", "")
	next := w.commits("main.go")
	w.good(next)
	w.finds(own, next, "", "")
}

func TestABranchThatIsAheadStays(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.good(w.commits("main.go"))
	w.git("switch", "-q", "-c", "feat/x")
	ahead := w.commits("x.go")
	if err := w.source.fetch(t.Context(), "feat/x"); err != nil {
		t.Fatal(err)
	}
	w.finds(runs(ahead), "", "", "")
	w.git("switch", "-q", "develop")
	next := w.commits("main.go")
	w.good(next)
	w.finds(runs(ahead), next, "", "") // a local build gives way
}

func TestATryStaysUntilDevelopHasIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.commits("main.go")
	w.git("switch", "-q", "-c", "feat/x")
	head := w.commits("x.go")
	if err := w.source.fetch(t.Context(), "feat/x"); err != nil {
		t.Fatal(err)
	}
	try := Own{Commit: head, Try: true}
	w.git("switch", "-q", "develop")
	other := w.commits("main.go")
	w.good(other)
	w.finds(try, "", "", "")
	merge := w.merges("feat/x")
	w.finds(try, "", merge, Runs) // and not the good one below, which does not have the branch
	if found, err := w.source.Newest(t.Context(), try); err != nil || !found.InDevelop {
		t.Errorf("develop has the branch: %+v, %v", found, err)
	}
	w.good(merge)
	w.source.ci.asked = time.Time{}
	w.finds(try, merge, "", "")
}

func TestTheBranchOfATry(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.commits("main.go")
	w.git("switch", "-q", "-c", "feat/x")
	head := w.commits("x.go")
	is := func(wantIn bool) {
		t.Helper()
		c, in, err := w.source.Branch(t.Context(), "feat/x")
		if err != nil || c.Hash != head || c.Title != "a change of x.go" || in != wantIn {
			t.Errorf("the branch is at %+v, in develop %v, %v; want %s, %v", c, in, err, head, wantIn)
		}
	}
	is(false)
	head = w.commits("x.go")
	is(false)
	w.merges("feat/x")
	is(true)
	for _, name := range []string{"feat/none", "feat/*", "--upload-pack=x", "a:b", "", "a b"} {
		if c, _, err := w.source.Branch(t.Context(), name); err == nil {
			t.Errorf("the branch %q is at %+v", name, c)
		}
	}
}

func TestTheQuestionsOfAnHour(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	w.commits("main.go")
	for range 3 {
		w.finds(runs(own), "", w.git("rev-parse", "HEAD"), Runs)
	}
	if w.asked != 1 {
		t.Errorf("three looks in one moment ask %d times", w.asked)
	}
	since := w.source.seen.since
	for _, c := range []struct {
		came, asked time.Duration
		want        bool
	}{{time.Hour, time.Minute, false}, {time.Minute, 50 * time.Second, false}, {5 * time.Minute, 2 * time.Minute, true}, {time.Hour, 10 * time.Minute, false}, {time.Hour, 15 * time.Minute, true}} {
		w.source.ci.asked = time.Now().Add(-c.asked)
		if got := w.source.ci.mayAsk(time.Now().Add(-c.came), time.Minute); got != c.want {
			t.Errorf("a commit of %v ago, asked %v ago: %v", c.came, c.asked, got)
		}
	}
	old := time.Now().Add(-2 * time.Hour)
	asked := []time.Time{old}
	for range anHour {
		asked = append(asked, time.Now())
	}
	if err := jsonfile.Write(w.source.ci.file, askedFile{asked}); err != nil {
		t.Fatal(err)
	}
	next := New(w.source.dir, os.Environ(), time.Minute) // the core of the next version
	next.Remote, next.ci.api = w.source.Remote, w.source.ci.api
	if _, err := next.Newest(t.Context(), runs(own)); !errors.Is(err, errAsked) || w.asked != 1 {
		t.Errorf("after %d questions: %v, and GitHub was asked %d times (%v)", anHour, err, w.asked, since)
	}
	if err := jsonfile.Write(w.source.ci.file, askedFile{asked[:anHour]}); err != nil {
		t.Fatal(err)
	}
	if _, err := next.Newest(t.Context(), runs(own)); err != nil || w.asked != 2 {
		t.Errorf("with one that is older than an hour: %v, asked %d times", err, w.asked)
	}
}

func TestNoAnswerIsAFault(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("main.go")
	w.source.Remote = filepath.Join(t.TempDir(), "none")
	if _, err := w.source.Newest(t.Context(), runs(own)); err == nil {
		t.Error("a repository that is not there is no fault")
	}
}

// makes puts a program with its Makefile into the repository.
func (w *world) makes(rule string) string {
	w.t.Helper()
	name, item := target()
	program := item
	if runtime.GOOS == "darwin" {
		program = item + "/Contents/MacOS/booster"
	}
	for file, text := range map[string]string{
		"go.mod":     "module booster\n\ngo 1.24\n",
		"main.go":    "package main\n\nfunc main() { println(\"booster\") }\n",
		".gitignore": "bin\n",
		"Makefile":   name + ":\n\tmkdir -p $(dir " + program + ")\n\t" + rule + " " + program + "\n",
	} {
		if err := os.WriteFile(filepath.Join(w.repo, file), []byte(text), 0o644); err != nil {
			w.t.Fatal(err)
		}
	}
	w.git("add", ".")
	w.git("commit", "-q", "-m", "a program")
	return w.git("rev-parse", "HEAD")
}

func TestABuildIsOfItsCommit(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("other.txt")
	hash := w.makes("go build -trimpath -o")
	w.good(hash)
	w.finds(runs(own), hash, "", "")
	// What lies there from another build goes.
	left := filepath.Join(w.source.copy(), "left.go")
	if err := os.WriteFile(left, []byte("no Go"), 0o644); err != nil {
		t.Fatal(err)
	}
	w.source.Env = append(w.source.Env, "MAKEFLAGS=n") // of a make that started the core
	item, err := w.source.Build(t.Context(), hash, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(item.Program()); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("the build is no program: %v", err)
	}
	if _, err := os.Stat(left); err == nil {
		t.Error("the copy of the source has a file that is in no commit")
	}
}

// TestAGitThatWasEndedStopsNoLaterOne: its lock files stay.
func TestAGitThatWasEndedStopsNoLaterOne(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("other.txt")
	w.finds(runs(own), "", "", "")
	hash := w.makes("go build -trimpath -o")
	w.good(hash)
	for _, name := range []string{"index.lock", "HEAD.lock", "refs/remotes/origin/develop.lock"} {
		if err := os.WriteFile(filepath.Join(w.source.copy(), ".git", name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	w.finds(runs(own), hash, "", "")
	if _, err := w.source.Build(t.Context(), hash, t.TempDir()); err != nil {
		t.Error(err)
	}
}

func TestABuildThatFailsSaysWhy(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.commits("other.txt")
	hash := w.makes("echo the reason >&2; exit 3;")
	w.good(hash)
	w.finds(runs(own), hash, "", "")
	if _, err := w.source.Build(t.Context(), hash, t.TempDir()); err == nil || !strings.Contains(err.Error(), "does not build on this machine") || !strings.Contains(err.Error(), "the reason") {
		t.Errorf("the build says %v", err)
	}
}
