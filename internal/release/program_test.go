package main

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/stevetosak/booster/internal/gittest"
)

const (
	asProgram = "BOOSTER_TEST_RELEASE"
	worldFile = "BOOSTER_TEST_RELEASE_GITHUB"
)

// TestMain: the test program is also the release program, a gh with a GitHub of its own,
// and a full suite that wants the lock.
//
// The tests run side by side, so the environment of the tested code is the same for all:
// a git that is cut off, and variables that may not reach the checks.
func TestMain(m *testing.M) {
	for _, name := range []string{"MAKEFLAGS", "TAGS", "GOFLAGS"} {
		os.Setenv(name, "n")
	}
	os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	switch {
	case filepath.Base(os.Args[0]) == "gh":
		os.Exit(ghOf(os.Getenv(worldFile), os.Args[1:]))
	case os.Getenv(asProgram) == "lock":
		if _, err := oneSuiteAtATime(context.Background(), os.Args[1], io.Discard); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	case os.Getenv(asProgram) == "hold":
		if _, err := holdMac(context.Background()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	case os.Getenv(asProgram) != "":
		main()
	}
	os.Exit(m.Run())
}

func testProgram(t *testing.T, env []string, as string, args ...string) *exec.Cmd {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, args...)
	cmd.Env = append(append(os.Environ(), asProgram+"="+as), env...)
	return cmd
}

func lockNow(t *testing.T, file *os.File) bool {
	t.Helper()
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil
}

// world is a GitHub in a file, with what the scripts of the workflow and the program
// ask gh for.
type world struct {
	Answers   map[string]json.RawMessage // of a plain path, without its query
	Tags      map[string]string
	Releases  []outRelease
	RefuseTag bool

	RefuseTarget bool   // a draft with --target, as for the token of a workflow
	DraftAt      string // the target that GitHub writes into a new draft, whatever it is told
	OutAt        string // the same for a release that becomes public

	Fail  string // a call that holds this gets no answer
	Asked []string
}

const defaultBranch = "develop"

type outRelease struct {
	ID     int
	Tag    string
	Draft  bool
	Latest bool
	Target string
	Files  []string
}

func (w *world) newest() (tag string) {
	for _, r := range w.Releases {
		if r.Latest {
			tag = r.Tag
		}
	}
	return tag
}

func ghOf(file string, args []string) int {
	var w world
	text, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(text, &w)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	call := strings.Join(args, " ")
	w.Asked = append(w.Asked, call)
	said, failed := w.answer(call, args)
	if text, err = json.Marshal(w); err == nil {
		err = os.WriteFile(file, text, 0o600)
	}
	if failed == "" && err == nil {
		fmt.Print(said)
		return 0
	}
	fmt.Println("{}")
	fmt.Fprintln(os.Stderr, "gh:", failed, err)
	return 1
}

func (w *world) answer(call string, args []string) (said, failed string) {
	const releases = "repos/" + repository + "/releases"
	after := func(flag string) string {
		if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
			return args[i+1]
		}
		return ""
	}
	field := func(name string) string {
		for _, arg := range args {
			if value, ok := strings.CutPrefix(arg, name+"="); ok {
				return value
			}
		}
		return ""
	}
	at := func(tag string) *outRelease {
		for i := range w.Releases {
			if w.Releases[i].Tag == tag {
				return &w.Releases[i]
			}
		}
		return nil
	}
	switch {
	case w.Fail != "" && strings.Contains(call, w.Fail):
		return "", "no answer (HTTP 502)"
	case strings.HasPrefix(call, "api repos/"+repository+"/git/refs "):
		tag := strings.TrimPrefix(field("ref"), "refs/tags/")
		if w.RefuseTag {
			return "", "Resource not accessible by integration (HTTP 403)"
		}
		if w.Tags[tag] != "" {
			return "", "Reference already exists (HTTP 422)"
		}
		w.Tags[tag] = field("sha")
		return "", ""
	case strings.HasPrefix(call, "api repos/"+repository+"/git/ref/tags/"):
		if commit := w.Tags[args[1][strings.LastIndex(args[1], "/")+1:]]; commit != "" {
			return commit + "\n", ""
		}
	case strings.HasPrefix(call, "api --paginate "+releases+"?"):
		for _, r := range w.Releases {
			if strings.Contains(after("--jq"), fmt.Sprintf(`.tag_name == "%s" and .draft == %v)`, r.Tag, r.Draft)) {
				said += fmt.Sprintln(r.ID)
			}
		}
		return said, ""
	case strings.HasPrefix(call, "api --method DELETE "+releases+"/"):
		id := strings.TrimPrefix(args[3], releases+"/")
		w.Releases = slices.DeleteFunc(w.Releases, func(r outRelease) bool { return fmt.Sprint(r.ID) == id && r.Draft })
		return "", ""
	case strings.HasPrefix(call, "api "+releases+"/latest "):
		return w.newest() + "\n", ""
	case strings.HasPrefix(call, "release create ") && slices.Contains(args, "--verify-tag") && slices.Contains(args, "--draft"):
		if w.Tags[args[2]] == "" {
			return "", "the tag is not there"
		}
		if w.RefuseTarget && after("--target") != "" {
			return "", "HTTP 403: Resource not accessible by integration"
		}
		w.Releases = append(w.Releases, outRelease{
			ID: 100 + len(w.Asked), Tag: args[2], Draft: true, Files: args[3:5],
			Target: cmp.Or(w.DraftAt, after("--target"), defaultBranch),
		})
		return "", ""
	case strings.HasPrefix(call, "release view ") && after("--json") == "targetCommitish" && after("--jq") == ".targetCommitish":
		if r := at(args[2]); r != nil {
			return r.Target + "\n", ""
		}
	case strings.HasPrefix(call, "release edit ") && field("--draft") == "false":
		r := at(args[2])
		if r == nil {
			return "", "no such release"
		}
		if field("--latest") == "true" {
			for i := range w.Releases {
				w.Releases[i].Latest = false
			}
			r.Latest = true
		}
		r.Draft = false
		r.Target = cmp.Or(w.OutAt, r.Target)
		return "", ""
	case len(args) == 2:
		path, _, _ := strings.Cut(args[1], "?")
		if answer, ok := w.Answers[path]; ok {
			return string(answer), ""
		}
	}
	return "", "Not Found (HTTP 404)"
}

// gitHub puts a gh with this GitHub on the PATH, and says how GitHub is after it.
func (w world) gitHub(t *testing.T) (env []string, now func() world) {
	t.Helper()
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(self, filepath.Join(dir, "gh")); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "github.json")
	text, err := json.Marshal(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, text, 0o600); err != nil {
		t.Fatal(err)
	}
	return []string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), worldFile + "=" + file, "GITHUB_REPOSITORY=" + repository}, func() world {
		t.Helper()
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var after world
		if err := json.Unmarshal(text, &after); err != nil {
			t.Fatal(err)
		}
		return after
	}
}

// merged is a checkout of main after the merge of release/0.2.0, and what GitHub says of
// it.
func merged(t *testing.T) (checkout string, commit string, w world) {
	t.Helper()
	origin := gittest.Repo(t, gittest.Dir(t))
	gittest.Run(t, origin, "tag", "v0.1.4")
	if err := os.WriteFile(filepath.Join(origin, "CHANGELOG.md"), []byte(entries), 0o644); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, origin, "add", ".")
	gittest.Run(t, origin, "commit", "-q", "-m", "second")
	checkout = filepath.Join(gittest.Dir(t), "checkout")
	gittest.Run(t, origin, "clone", "-q", "--no-tags", origin, checkout)
	commit = strings.TrimSpace(gittest.Run(t, origin, "rev-parse", "HEAD"))
	hub := aRelease()
	hub.pulls[0].MergeCommitSHA, hub.pulls[0].Head.Ref = commit, "release/0.2.0"
	hub.files[commit] = hub.files[releaseCommit]
	w = world{Tags: map[string]string{}, Answers: map[string]json.RawMessage{}}
	for _, path := range []string{"pulls", "git/commits/" + commit, "git/commits/" + releaseCommit, "commits/" + releaseCommit + "/status"} {
		var answer json.RawMessage
		if _, err := hub.get(t.Context(), "repos/"+repository+"/"+path, &answer); err != nil {
			t.Fatal(err)
		}
		w.Answers["repos/"+repository+"/"+path] = answer
	}
	return checkout, commit, w
}

func TestTheGateAsAProgram(t *testing.T) {
	t.Parallel()
	checkout, commit, w := merged(t)
	run := func(w world) (out, said string, err error) {
		env, _ := w.gitHub(t)
		env = append(env, "GITHUB_EVENT_NAME=push", "GITHUB_REF=refs/heads/main", "GITHUB_SHA="+commit)
		cmd := testProgram(t, env, "release", "gate", "notes.md")
		cmd.Dir = checkout
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err = cmd.Run()
		return stdout.String(), stderr.String(), err
	}
	out, said, err := run(w)
	if err != nil || out != "number=0.2.0\nbefore=v0.1.4\n" {
		t.Fatalf("%q, %v\n%s", out, err, said)
	}
	if notes, err := os.ReadFile(filepath.Join(checkout, "notes.md")); err != nil || string(notes) != "- Agents fly.\n" {
		t.Errorf("notes %q, %v", notes, err)
	}
	delete(w.Answers, "repos/"+repository+"/commits/"+releaseCommit+"/status")
	out, said, err = run(w)
	if err == nil || out != "" {
		t.Errorf("without results: %q, %v", out, err)
	}
	wantText(t, "without results", said, "::error::release/checks has no result on the release commit "+releaseCommit+"\n", "::error::release/review has no result")
}

func TestTheNextNumberAsAProgram(t *testing.T) {
	t.Parallel()
	checkout, _, _ := merged(t)
	cmd := testProgram(t, nil, "release", "next")
	cmd.Dir = checkout
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "0.2.0\n" {
		t.Errorf("%q, %v", out, err)
	}
}

// TestUrgentWithoutATerminalDoesNotReachGitHub: an agent has no terminal, and what it
// pipes in is no answer.
func TestUrgentWithoutATerminalDoesNotReachGitHub(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"checks", "review"} {
		env, now := world{}.gitHub(t)
		cmd := testProgram(t, env, "release", command, releaseCommit, "--urgent", "It is")
		cmd.Stdin = strings.NewReader("0.2.1\n")
		out, err := cmd.CombinedOutput()
		if err == nil || cmd.ProcessState.ExitCode() != nothing {
			t.Errorf("%s ends with %v", command, err)
		}
		wantText(t, command, string(out), "no result is written: there is no terminal to ask at")
		if asked := now().Asked; len(asked) > 0 {
			t.Errorf("%s asked GitHub: %q", command, asked)
		}
	}
}
