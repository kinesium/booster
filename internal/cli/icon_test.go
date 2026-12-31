package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/icon"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
)

func TestWhichIconIsDrawnByItself(t *testing.T) {
	const key = "local/"
	projects := func(names ...string) project.Overview {
		var o project.Overview
		for _, n := range names {
			o.Projects = append(o.Projects, project.Detail{Project: project.Project{Name: n}, Mark: &project.Mark{Letters: n[:2]}, Worktrees: []project.Worktree{{Key: key + n}}})
		}
		return o
	}
	all := projects("drawn", "letters", "unowned", "sprout", "harbor", "ledger")
	all.Projects[0].Icon = &icon.Icon{}
	var agents []kalfa.Agent
	for _, n := range []string{"drawn", "letters", "sprout", "harbor", "ledger"} {
		agents = append(agents, kalfa.Agent{Name: n, Store: key + n, Repositories: []string{key + n}})
	}
	on := true
	var asked []string
	h := iconHand{
		on: func() bool { return on }, limits: func() *agentwork.Limits { return nil },
		projects: func() (project.Overview, error) { return all, nil }, agents: func() []kalfa.Agent { return agents },
		icons: icon.NewMaker(icon.Options{Folder: t.TempDir()}),
		kept: func(name string) (project.KeptIcon, []icon.Icon, error) {
			return project.KeptIcon{Letters: name == "letters"}, nil, nil
		},
		draw: func(name, words string) error {
			asked = append(asked, name)
			if name == "sprout" {
				return errors.New("it is new")
			}
			return nil
		},
	}
	h.next()
	if want := []string{"sprout", "harbor"}; !slices.Equal(asked, want) {
		t.Errorf("asked for %q, want %q", asked, want)
	}
	asked, on = nil, false
	h.next()
	if len(asked) > 0 {
		t.Errorf("with the setting off: %q", asked)
	}
}

func TestIconCheckSaysWhatIsWrong(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	good := write("good.svg", `<svg viewBox="0 0 16 16"><title>a box</title><rect fill="ink" x="4" y="3" width="8" height="12"/></svg>`)
	picture := filepath.Join(dir, "good.png")
	if err := runIcon(env{}, []string{"check", "-picture", picture, good}); err != nil {
		t.Error(err)
	}
	if b, err := os.ReadFile(picture); err != nil || !strings.HasPrefix(string(b), "\x89PNG") {
		t.Errorf("no picture: %v", err)
	}
	bad := write("bad.svg", `<svg viewBox="0 0 16 16"><title>a box</title><image href="x"/></svg>`)
	if err := runIcon(env{}, []string{"check", bad}); err == nil || !strings.Contains(err.Error(), "<image> is not taken") {
		t.Errorf("a bad one: %v", err)
	}
}
