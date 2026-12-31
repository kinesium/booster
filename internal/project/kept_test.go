package project

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/gittest"
)

func TestGitRunsAgainOnlyWhenTheRepositoryChanged(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	app := gittest.Repo(t, filepath.Join(root, "app"))
	gate := gittest.Worktree(t, app, filepath.Join(root, "gate"), "gate")
	late := filepath.Join(root, "late")
	r := newRegistry(t)
	if _, err := r.Add(app, ""); err != nil {
		t.Fatal(err)
	}
	runs := gittest.CountRuns(t)
	read := func(after string) []Worktree {
		t.Helper()
		o, err := r.Overview()
		if err != nil || len(o.Projects) != 1 || o.Projects[0].Error != "" {
			t.Fatalf("after %s: %+v, %v", after, o, err)
		}
		return o.Projects[0].Worktrees
	}
	git := func(dir string, args ...string) func() error {
		return func() error { gittest.Run(t, dir, args...); return nil }
	}
	read("the start")
	for _, c := range []struct {
		name string
		do   func() error
	}{
		{"a new worktree", git(app, "worktree", "add", "-q", "-b", "late", late)},
		{"another branch in a worktree", git(gate, "switch", "-q", "-c", "other")},
		{"a branch with a name as long", git(gate, "switch", "-q", "-c", "ahead")},
		{"a commit in a worktree", git(gate, "commit", "-q", "--allow-empty", "-m", "second")},
		{"no branch in the main checkout", git(app, "checkout", "-q", "--detach")},
		{"an origin", git(app, "remote", "add", "origin", "git@github.com:someone/app.git")},
		{"a lock", git(app, "worktree", "lock", gate)},
		{"packed branches", git(app, "pack-refs", "--all")},
		{"a worktree whose folder is gone", func() error { return os.RemoveAll(late) }},
		{"a worktree that is removed", git(app, "worktree", "prune")},
	} {
		if err := c.do(); err != nil {
			t.Fatal(err)
		}
		runs()
		got := read(c.name)
		if ran := runs(); len(ran) != 2 {
			t.Errorf("after %s: %d runs of git, want 2: %q", c.name, len(ran), ran)
		}
		want, err := Worktrees(app)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("after %s: %+v, want %+v, %v", c.name, got, want, err)
		}
		runs()
		got[0].Branch = "changed by a caller"
		if again := read(c.name); !reflect.DeepEqual(again, want) {
			t.Errorf("after %s, read again: %+v, want %+v", c.name, again, want)
		}
		if ran := runs(); len(ran) != 0 {
			t.Errorf("after %s, with no more change: git ran: %q", c.name, ran)
		}
	}
	start := r.now()
	r.now = func() time.Time { return start.Add(longestKept) }
	if read("a while"); len(runs()) != 2 {
		t.Error("what is kept does not end")
	}
}

func TestARepositoryWhoseFilesSayTooLittleIsReadEachTime(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	apart := filepath.Join(root, "apart")
	gittest.Run(t, root, "init", "-q", "-b", "main", "--separate-git-dir", filepath.Join(root, "elsewhere"), apart)
	r := newRegistry(t)
	if _, err := r.Add(apart, ""); err != nil {
		t.Fatal(err)
	}
	runs := gittest.CountRuns(t)
	for range 2 {
		if _, err := r.Overview(); err != nil {
			t.Fatal(err)
		}
		if ran := runs(); len(ran) == 0 {
			t.Error("git did not run")
		}
	}
}

func TestAFileOfTheRepositoryIsOpenedAgainOnlyWhenItChanged(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	app := gittest.Repo(t, filepath.Join(root, "app"))
	gittest.Worktree(t, app, filepath.Join(root, "gate"), "gate")
	own := filepath.Join(app, ".git", "worktrees", "gate")
	head := filepath.Join(own, "HEAD")
	was, files, isKnown := repositoryState(app, nil)
	if !isKnown {
		t.Fatal("the state is not known")
	}
	for _, file := range []string{filepath.Join(app, ".git", "HEAD"), head, filepath.Join(own, "gitdir")} {
		if err := os.Chmod(file, 0); err != nil {
			t.Fatal(err)
		}
	}
	is, files, _ := repositoryState(app, files)
	if is != was {
		t.Errorf("with files that did not change and cannot be opened:\n%s\nwant\n%s", is, was)
	}
	next := filepath.Join(own, "HEAD.lock")
	if err := os.WriteFile(next, []byte("ref: refs/heads/tide\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(head)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(next, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(next, head); err != nil {
		t.Fatal(err)
	}
	if is, _, _ := repositoryState(app, files); !strings.Contains(is, "refs/heads/tide") {
		t.Errorf("another file of the same size and time is not read:\n%s", is)
	}
}
