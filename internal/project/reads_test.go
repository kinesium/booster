package project

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stevetosak/booster/internal/gittest"
)

func countGit(t *testing.T) (runs func() []string) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := gittest.Dir(t)
	log := filepath.Join(dir, "runs")
	script := fmt.Sprintf("#!/bin/sh\necho \"$*\" >> '%s'\nexec '%s' \"$@\"\n", log, git)
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		t.Helper()
		out, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(out)), "\n")
	}
}

func keysOf(t *testing.T, dir string) string {
	t.Helper()
	list, err := Worktrees(dir)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, w := range list {
		keys = append(keys, w.Key)
	}
	return strings.Join(keys, " ")
}

func TestARepositoryIsAskedOnceForItsOrigin(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	const github = "git@github.com:someone/project.git"
	withWorktrees := func(repo string) string {
		for _, name := range []string{"one", "two", "three"} {
			gittest.Worktree(t, repo, repo+"-"+name, name)
		}
		return repo
	}
	noOrigin := withWorktrees(gittest.Repo(t, filepath.Join(root, "plain")))
	app := withWorktrees(gittest.Repo(t, filepath.Join(root, "app")))
	gittest.Run(t, app, "remote", "add", "origin", github)
	bare := filepath.Join(root, "bare")
	gittest.Run(t, root, "clone", "-q", "--bare", app, bare)
	gittest.Run(t, bare, "remote", "set-url", "origin", github)
	gittest.Worktree(t, bare, bare+"-four", "four")
	gittest.Worktree(t, bare, bare+"-five", "five")

	runs := countGit(t)
	const key = "github.com/someone/project"
	for _, c := range []struct{ dir, want string }{
		{app, strings.Join([]string{key, key, key, key}, " ")},
		{app + "-two", strings.Join([]string{key, key, key, key}, " ")},
		{noOrigin, "local/plain local/plain-one local/plain-three local/plain-two"},
		{bare + "-four", " " + key + " " + key},
	} {
		got := strings.Fields(keysOf(t, c.dir))
		for _, want := range strings.Fields(c.want) {
			if !strings.Contains(" "+strings.Join(got, " ")+" ", " "+want+" ") {
				t.Errorf("%s: no worktree has the key %s: %v", c.dir, want, got)
			}
		}
		if len(got) != len(strings.Fields(c.want)) {
			t.Errorf("%s: the keys %v, want %s", c.dir, got, c.want)
		}
		if ran := runs(); len(ran) != 2 {
			t.Errorf("%s: %d runs of git, want 2: %q", c.dir, len(ran), ran)
		}
	}
}

func TestWorktreesWithAConfigOfTheirOwn(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	repo := gittest.Repo(t, filepath.Join(root, "app"))
	fork := gittest.Worktree(t, repo, filepath.Join(root, "fork"), "fork")
	gittest.Run(t, repo, "config", "extensions.worktreeConfig", "true")
	gittest.Run(t, repo, "config", "--worktree", "remote.origin.url", "git@github.com:someone/app.git")
	gittest.Run(t, fork, "config", "--worktree", "remote.origin.url", "git@github.com:other/app.git")

	runs := countGit(t)
	if got, want := keysOf(t, repo), "github.com/someone/app github.com/other/app"; got != want {
		t.Errorf("the keys %s, want %s", got, want)
	}
	if ran := runs(); len(ran) != 3 {
		t.Errorf("%d runs of git, want the list and one for each worktree: %q", len(ran), ran)
	}
}

func TestCallersShareTheNextRead(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	r := newRegistry(t)
	if _, err := r.Add(gittest.Repo(t, filepath.Join(root, "app")), ""); err != nil {
		t.Fatal(err)
	}
	late := gittest.Repo(t, filepath.Join(root, "late"))

	var reads, running atomic.Int32
	began, goOn := make(chan struct{}, 8), make(chan struct{})
	r.reads.read = func() (Overview, error) {
		reads.Add(1)
		if running.Add(1) > 1 {
			t.Error("two reads run at once")
		}
		defer running.Add(-1)
		o, err := r.readAll()
		began <- struct{}{}
		<-goOn
		return o, err
	}
	type answer struct {
		Overview
		err error
	}
	ask := func(next func() (Overview, error), answers chan<- answer) {
		o, err := next()
		answers <- answer{o, err}
	}

	first := make(chan answer, 1)
	go ask(r.reads.next(), first)
	<-began
	if _, err := r.Add(late, ""); err != nil {
		t.Fatal(err)
	}
	const callers = 50
	answers := make(chan answer, callers)
	for range callers {
		go ask(r.reads.next(), answers)
	}
	close(goOn)

	if a := <-first; a.err != nil || len(a.Projects) != 1 {
		t.Errorf("the read that ran: %+v, %v", a.Overview, a.err)
	}
	for range callers {
		a := <-answers
		if a.err != nil || len(a.Projects) != 2 {
			t.Fatalf("a caller got a read that began before its call: %+v, %v", a.Overview, a.err)
		}
		if a.Projects[0].Name != "app" || a.Projects[1].Worktrees[0].Branch != "main" {
			t.Fatalf("a caller got what another one changed: %+v", a.Projects)
		}
		a.Projects[0].Name, a.Projects[1].Worktrees[0].Branch = "changed", "changed"
	}
	if n := reads.Load(); n != 2 {
		t.Errorf("%d reads for %d callers beside one that ran, want 2", n, callers)
	}
	if _, err := r.Overview(); err != nil || reads.Load() != 3 {
		t.Errorf("a call after them: %d reads, %v, want one of its own", reads.Load(), err)
	}
}
