package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"

	"github.com/stevetosak/booster/internal/gittest"
)

const passes = "fetch check build:\n\t@echo $@ $(TAGS) $(GOFLAGS) $(TESTFLAGS)\n"

// proposed is a repository with release/0.2.1 on its newest commit, which has this
// Makefile, and GitHub with a green CI on it.
func proposed(t *testing.T, makefile string) (from, commit string, hub *standIn) {
	t.Helper()
	from = gittest.Repo(t, gittest.Dir(t))
	gittest.Run(t, from, "tag", "v0.2.0")
	for name, text := range map[string]string{"Makefile": makefile, "CHANGELOG.md": entries} {
		if err := os.WriteFile(filepath.Join(from, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gittest.Run(t, from, "add", ".")
	gittest.Run(t, from, "commit", "-q", "-m", "second")
	gittest.Run(t, from, "branch", "release/0.2.1")
	commit = strings.TrimSpace(gittest.Run(t, from, "rev-parse", "HEAD"))
	return from, commit, &standIn{
		changelog: map[string]string{commit: entries},
		runs:      []ciRun{endedRun(onPush, commit, 1, "success")},
	}
}

func endedRun(event, commit string, number int, conclusion string) ciRun {
	if conclusion == "" {
		return ciRun{event, commit, number, "in_progress", ""}
	}
	return ciRun{event, commit, number, "completed", conclusion}
}

func around(t *testing.T, hub github, from string) (surroundings, *bytes.Buffer) {
	out := &bytes.Buffer{}
	return surroundings{
		hub: hub, source: from, out: out, lock: filepath.Join(t.TempDir(), "lock"),
		holdMac: asleepFor(0), looks: 2,
	}, out
}

func asleepFor(slept time.Duration) func(context.Context) (func() (time.Duration, error), error) {
	return func(context.Context) (func() (time.Duration, error), error) {
		return func() (time.Duration, error) { return slept, nil }, nil
	}
}

const (
	everyCheck = "Every check of 0.2.1 passed on macOS and in the CI on Linux"
	macFailed  = "make check build failed on macOS"
	ciFailed   = "The CI on Linux failed"
)

func TestTheResultOfTheChecks(t *testing.T) {
	t.Parallel()
	const fails = "fetch build:\ncheck:\n\t@false\n"
	for name, c := range map[string]struct {
		makefile string
		ci       []string // event and conclusion of each run, the oldest first
		slept    time.Duration
		state    string
		sentence string
	}{
		"all passed":                        {passes, []string{"push success"}, 0, good, everyCheck},
		"all passed, and the Mac slept":     {passes, []string{"push success"}, time.Hour, good, everyCheck},
		"a repeat of a red CI":              {passes, []string{"push failure", "push success"}, 0, good, everyCheck},
		"a CI by hand":                      {passes, []string{"workflow_dispatch success"}, 0, good, everyCheck},
		"a check on the Mac failed":         {fails, []string{"push success"}, 0, bad, macFailed},
		"the clocks are read one by one":    {fails, []string{"push success"}, time.Millisecond, bad, macFailed},
		"the CI failed":                     {passes, []string{"push failure"}, 0, bad, ciFailed},
		"the CI failed and the Mac slept":   {passes, []string{"push failure"}, time.Hour, bad, ciFailed},
		"the CI of the pull request failed": {passes, []string{"push success", "pull_request failure"}, 0, bad, ciFailed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			from, commit, hub := proposed(t, c.makefile)
			hub.runs = runsOn(commit, c.ci)
			s, out := around(t, hub, from)
			s.holdMac = asleepFor(c.slept)
			passed, err := checks(t.Context(), []string{commit}, s)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if got := hub.results[commit]; len(hub.results) != 1 || len(got) != 1 || got[0] != (status{c.state, checksResult, c.sentence}) || passed != (c.state == good) {
				t.Errorf("written: %+v, passed: %v", hub.results, passed)
			}
			if len(hub.started) > 0 {
				t.Errorf("a CI was started on %q", hub.started)
			}
		})
	}
}

func runsOn(commit string, ci []string) (runs []ciRun) {
	for i, one := range ci {
		event, conclusion, _ := strings.Cut(one, " ")
		runs = append(runs, endedRun(event, commit, i+1, conclusion))
	}
	return runs
}

func TestChecksThatJudgedNothingWriteNoResult(t *testing.T) {
	t.Parallel()
	const fails = "fetch build:\ncheck:\n\t@false\n"
	for name, c := range map[string]struct {
		makefile string
		ci       []string
		slept    time.Duration
		change   func(t *testing.T, from string, hub *standIn)
		want     string
	}{
		"a check failed and the Mac slept": {fails, []string{"push success"}, 26 * time.Minute, nil, "the Mac slept for 26m0s in the run, so that proves nothing"},
		"no network before the checks":     {"check build:\nfetch:\n\t@false\n", []string{"push success"}, 0, nil, "the checks could not begin"},
		"the checks were killed":           {"build fetch:\ncheck:\n\t@kill -9 $$PPID\n", []string{"push success"}, 0, nil, "did not run to their end"},
		"the checks changed their files":   {"build fetch:\ncheck:\n\t@echo more >> CHANGELOG.md\n", []string{"push success"}, 0, nil, "the checks changed the files that they judge"},
		"a CI that does not end":           {passes, []string{"push "}, 0, nil, "the CI on Linux has no answer: it still runs"},
		"a CI that was cancelled":          {passes, []string{"push cancelled"}, 0, nil, "the CI on Linux has no answer: it was stopped before its end"},
		"a CI that does not start":         {passes, nil, 0, nil, "the CI on Linux has no answer: it has not run"},
		"a branch with another number": {passes, []string{"push success"}, 0, func(t *testing.T, from string, _ *standIn) {
			gittest.Run(t, from, "branch", "-m", "release/0.2.1", "release/0.3.0")
		}, "the next number is 0.2.1, and the branch release/0.2.1 does not stand on"},
		"a number that is out by now": {passes, []string{"push success"}, 0, func(t *testing.T, from string, _ *standIn) {
			gittest.Run(t, from, "tag", "v0.2.1")
		}, "the next number is 0.2.2, and the branch release/0.2.2 does not stand on"},
		"a commit that GitHub does not know": {passes, []string{"push success"}, 0, func(_ *testing.T, _ string, hub *standIn) {
			hub.changelog = nil
		}, "GitHub has no CHANGELOG.md on"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			from, commit, hub := proposed(t, c.makefile)
			hub.runs = runsOn(commit, c.ci)
			if c.change != nil {
				c.change(t, from, hub)
			}
			s, _ := around(t, hub, from)
			s.holdMac = asleepFor(c.slept)
			passed, err := checks(t.Context(), []string{commit}, s)
			if err == nil || passed {
				t.Fatalf("passed: %v, %v", passed, err)
			}
			wantText(t, "the reason", err.Error(), c.want)
			if len(hub.results) > 0 {
				t.Errorf("written: %+v", hub.results)
			}
		})
	}
}

// TestACommitWithoutACIOfItsOwnGetsOne: the last merge before a release can be one of
// pages alone, which starts no CI, and the run of the release pull request tests its
// merge with main.
func TestACommitWithoutACIOfItsOwnGetsOne(t *testing.T) {
	t.Parallel()
	for name, before := range map[string][]string{"no run": nil, "the run of the pull request": {"pull_request success"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			from, commit, hub := proposed(t, passes)
			hub.runs = runsOn(commit, before)
			hub.onStart = func(string) { hub.runs = append(hub.runs, endedRun(byHand, commit, 9, "success")) }
			s, _ := around(t, hub, from)
			if passed, err := checks(t.Context(), []string{commit}, s); err != nil || !passed {
				t.Fatalf("passed: %v, %v", passed, err)
			}
			if strings.Join(hub.started, " ") != "release/0.2.1" || hub.results[commit][0].State != good {
				t.Errorf("started on %q, written: %+v", hub.started, hub.results)
			}
		})
	}
}

// TestTheChecksAreThoseOfTheCommit: neither a later commit nor a change beside it has a
// part in the result, and every test runs anew.
func TestTheChecksAreThoseOfTheCommit(t *testing.T) {
	t.Parallel()
	from, commit, hub := proposed(t, passes)
	if err := os.WriteFile(filepath.Join(from, "Makefile"), []byte("fetch check build:\n\t@false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, from, "commit", "-q", "-am", "third")
	s, out := around(t, hub, from)
	if passed, err := checks(t.Context(), []string{commit}, s); err != nil || !passed {
		t.Fatalf("passed: %v, %v\n%s", passed, err, out)
	}
	wantText(t, "what make was asked", out.String(), "fetch\n", "check -count=1\n", "build -count=1\n")
}

func TestOneFullSuiteAtATime(t *testing.T) {
	t.Parallel()
	lock := filepath.Join(t.TempDir(), "lock")
	var out bytes.Buffer
	free, err := oneSuiteAtATime(t.Context(), lock, &out)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	other := testProgram(t, nil, "lock", lock)
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- other.Wait() }()
	select {
	case err := <-ended:
		t.Fatalf("a second suite did not wait: %v", err)
	case <-ctx.Done():
	}
	free()
	if err := <-ended; err != nil {
		t.Errorf("the second suite after the first one: %v", err)
	}
}

// TestALockThatIsHeldForTheProgram: started under the lock, the checks do not wait for
// themselves.
func TestALockThatIsHeldForTheProgram(t *testing.T) {
	t.Parallel()
	lock := filepath.Join(t.TempDir(), "lock")
	file, err := os.OpenFile(lock, os.O_RDWR|os.O_CREATE, 0o666)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if !lockNow(t, file) {
		t.Fatal("the lock is not free")
	}
	under := testProgram(t, nil, "lock", lock)
	under.ExtraFiles = []*os.File{file}
	if out, err := under.CombinedOutput(); err != nil {
		t.Errorf("under the lock: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if again, err := os.OpenFile(lock, os.O_RDWR, 0); err != nil || lockNow(t, again) {
		t.Errorf("the lock went with the program under it, %v", err)
	}
	<-ctx.Done()
}

func TestAReviewWritesItsVerdict(t *testing.T) {
	t.Parallel()
	hub := &standIn{}
	s, _ := around(t, hub, "/nowhere")
	for _, args := range [][]string{
		{releaseCommit, "good", "All changes since v0.2.0 are read: no fault"},
		{otherCommit, "bad", "A takeover can lose a session, see #12"},
	} {
		if err := review(t.Context(), args, s); err != nil {
			t.Fatal(err)
		}
	}
	if got := hub.results[releaseCommit]; len(got) != 1 || got[0] != (status{good, reviewResult, "All changes since v0.2.0 are read: no fault"}) {
		t.Errorf("good: %+v", got)
	}
	if got := hub.results[otherCommit]; len(got) != 1 || got[0] != (status{bad, reviewResult, "A takeover can lose a session, see #12"}) {
		t.Errorf("bad: %+v", got)
	}
}

// urgently runs both commands with "urgent" at a terminal where a person types answer.
func urgently(t *testing.T, s surroundings, commit, answer string) (shown string, errs [2]error) {
	t.Helper()
	keys, screen, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer keys.Close()
	defer screen.Close()
	s.person = terminalOf(screen, screen)
	if !s.person.is {
		t.Fatal("the terminal of the test is none")
	}
	var said bytes.Buffer
	s.person.out = &said
	if _, err := keys.WriteString(answer + "\n" + answer + "\n"); err != nil {
		t.Fatal(err)
	}
	_, errs[0] = checks(t.Context(), []string{commit, "--urgent", "no Mac is there and v0.2.0 loses cards"}, s)
	s.person.in = strings.NewReader(answer + "\n")
	errs[1] = review(t.Context(), []string{commit, "--urgent", "v0.2.0 loses cards"}, s)
	return said.String(), errs
}

func TestAPersonWritesAnUrgentResult(t *testing.T) {
	t.Parallel()
	from, commit, hub := proposed(t, passes)
	hub.runs = runsOn(commit, []string{"push failure"})
	hub.results = map[string][]status{commit: {{bad, reviewResult, "a card\x1b[2K is lost"}}}
	s, _ := around(t, hub, from)
	shown, errs := urgently(t, s, commit, "0.2.1")
	if err := errors.Join(errs[:]...); err != nil {
		t.Fatal(err)
	}
	wantText(t, "shown", shown, "booster 0.2.1, commit "+commit, "release/checks: no result", "release/review: bad a card[2K is lost\n", "the CI on Linux: red", `This writes release/checks as good, with "urgent: no Mac is there and v0.2.0 loses cards"`)
	want := []status{{good, reviewResult, "urgent: v0.2.0 loses cards"}, {good, checksResult, "urgent: no Mac is there and v0.2.0 loses cards"}}
	if got := hub.results[commit]; len(got) != 3 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("written: %+v", got)
	}
}

func TestAnUrgentResultNeedsTheNumberFromAPerson(t *testing.T) {
	t.Parallel()
	from, commit, hub := proposed(t, passes)
	s, _ := around(t, hub, from)
	for _, answer := range []string{"", "yes", "0.2.0", "v0.2.1", "no\n0.2.1"} {
		_, errs := urgently(t, s, commit, answer)
		for _, err := range errs {
			if err == nil {
				t.Fatalf("%q is taken for the number", answer)
			}
			wantText(t, answer, err.Error(), "the answer is not 0.2.1", "a maintainer, who runs this command in their own terminal")
		}
	}
	s.person = terminal{in: strings.NewReader("0.2.1\n0.2.1\n"), out: &bytes.Buffer{}}
	_, checksErr := checks(t.Context(), []string{commit, "--urgent", "it is"}, s)
	for _, err := range []error{checksErr, review(t.Context(), []string{commit, "--urgent", "it is"}, s)} {
		if err == nil {
			t.Fatal("written with no terminal")
		}
		wantText(t, "no terminal", err.Error(), "there is no terminal to ask at")
	}
	if len(hub.results) > 0 {
		t.Errorf("written: %+v", hub.results)
	}
}

func TestAnUrgentResultNeedsAReleaseBranch(t *testing.T) {
	t.Parallel()
	from, commit, hub := proposed(t, passes)
	gittest.Run(t, from, "branch", "-D", "release/0.2.1")
	s, _ := around(t, hub, from)
	for _, err := range func() [2]error { _, errs := urgently(t, s, commit, "0.2.1"); return errs }() {
		if err == nil {
			t.Fatal("written for a commit that is no release")
		}
		wantText(t, "no release", err.Error(), "the branch release/0.2.1 does not stand on")
	}
}

func TestWhatIsNoCommitNoVerdictOrNoSentenceWritesNothing(t *testing.T) {
	t.Parallel()
	hub := &standIn{}
	s, _ := around(t, hub, "/nowhere")
	s.person = terminal{in: strings.NewReader("0.2.1\n"), out: &bytes.Buffer{}, is: true}
	refused := func(what string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%q is taken", what)
		}
	}
	for _, commit := range []string{"", "main", "aaaaaaaaaaaa", strings.ToUpper(releaseCommit), releaseCommit + "\n", releaseCommit + "/../" + otherCommit} {
		refused(commit, review(t.Context(), []string{commit, "good", "Fine"}, s))
		_, err := checks(t.Context(), []string{commit}, s)
		refused(commit, err)
		_, err = checks(t.Context(), []string{commit, "--urgent", "it is"}, s)
		refused(commit, err)
	}
	for _, sentence := range []string{"", " ", "...", "one\ntwo", "\x1b[31mred", "\xff", strings.Repeat("x", 141), "urgent: it is", " Urgent"} {
		refused(sentence, review(t.Context(), []string{releaseCommit, "good", sentence}, s))
	}
	for _, reason := range []string{"", " ", "one\ntwo", strings.Repeat("x", 135)} {
		refused(reason, review(t.Context(), []string{releaseCommit, "--urgent", reason}, s))
	}
	for _, args := range [][]string{nil, {releaseCommit}, {releaseCommit, "fine", "Fine"}, {releaseCommit, "good", "Fine", "more"}} {
		refused(strings.Join(args, " "), review(t.Context(), args, s))
	}
	_, err := checks(t.Context(), []string{releaseCommit, "--good"}, s)
	refused("--good", err)
	if len(hub.results) > 0 {
		t.Errorf("written: %+v", hub.results)
	}
}
