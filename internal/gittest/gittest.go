// Package gittest makes git repositories for tests, with git cut off from the
// user's and the system's configuration.
package gittest

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// cutOff is the environment of a git that knows no global and no system
// configuration and has an author of its own.
var cutOff = map[string]string{
	"GIT_CONFIG_GLOBAL":   os.DevNull,
	"GIT_CONFIG_NOSYSTEM": "1",
	"GIT_AUTHOR_NAME":     "booster test",
	"GIT_AUTHOR_EMAIL":    "test@booster.invalid",
	"GIT_COMMITTER_NAME":  "booster test",
	"GIT_COMMITTER_EMAIL": "test@booster.invalid",
}

// Isolate cuts off the git that the tested code runs too, for the rest of the
// test. A test that calls it cannot run in parallel.
func Isolate(t testing.TB) {
	t.Helper()
	for name, value := range cutOff {
		t.Setenv(name, value)
	}
}

// Dir is a new empty folder by its real path, as git names it.
func Dir(t testing.TB) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// Repo makes a repository at dir with one empty commit on main.
func Repo(t testing.TB, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	Run(t, dir, "init", "-q", "-b", "main")
	Run(t, dir, "commit", "-q", "--allow-empty", "-m", "first")
	return dir
}

// Worktree adds a linked worktree of repo at dir, on a new branch.
func Worktree(t testing.TB, repo, dir, branch string) string {
	t.Helper()
	Run(t, repo, "worktree", "add", "-q", "-b", branch, dir)
	return dir
}

// CountRuns has the tested code run git through a script that notes each run; runs
// gives the arguments of those since the last call. A test that calls it cannot run
// in parallel.
func CountRuns(t testing.TB) (runs func() []string) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := Dir(t)
	log := filepath.Join(dir, "runs")
	script := fmt.Sprintf("#!/bin/sh\necho \"$*\" >> '%s'\nexec '%s' \"$@\"\n", log, git)
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		t.Helper()
		out, err := os.ReadFile(log)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err := errors.Join(err, os.Remove(log)); err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(out)), "\n")
	}
}

// Run runs git in dir and returns its stdout; a failure ends the test. This git
// is cut off without Isolate too, so that a parallel test gets the same on each
// machine. What the test has set itself stays.
func Run(t testing.TB, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = cmd.Environ()
	for name, value := range cutOff {
		if _, set := os.LookupEnv(name); !set {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}
