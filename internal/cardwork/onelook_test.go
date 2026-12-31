package cardwork

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
)

func TestALookReadsTheProjectsOnce(t *testing.T) {
	d := newOwnerDesk(t)
	d.begins("", "work", kalfa.ModeAutonomous)
	d.home.clock = d.home.clock.Add(time.Minute)
	d.writes("find", "work", d.startsOf().Machine)
	reads, read := 0, d.Deck.src.Projects
	d.Deck.src.Projects = func() (project.Overview, error) {
		reads++
		return read()
	}
	d.g.src.OnLooked = func(projects ProjectsRead) { _, _ = projects() }
	knownOwner, seen := d.g.src.KnownOwner, []string{}
	d.g.src.KnownOwner = func(projects []project.Detail, name string) (string, bool) {
		if len(projects) != len(d.projects) {
			t.Errorf("the owner of %s is asked for with %d Projects, want %d", name, len(projects), len(d.projects))
		}
		seen = append(seen, name)
		return knownOwner(projects, name)
	}

	marked := d.several(5, "marked")
	d.waitFor(marked[3], marked[0])
	d.waitFor(marked[4], marked[1])
	guided := []string{d.ready("harbor", "one"), d.ready("harbor", "two"), d.ready("ledger", "with no owner")}
	d.waitFor(guided[1], marked[0])
	d.home.clock = d.home.clock.Add(StartAfter)

	for look := range 4 {
		reads = 0
		d.look()
		if reads != 1 {
			t.Errorf("look %d: %d reads of the Projects, want 1", look+1, reads)
		}
		d.untilItEnds()
	}
	if len(d.g.untied) != 1 {
		t.Errorf("%d finds are untied, want 1", len(d.g.untied))
	}
	if !slices.Contains(seen, "harbor") || !slices.Contains(seen, "ledger") || len(d.calls) < 2 {
		t.Errorf("the looks had nothing to do: owners of %v, %d starts", seen, len(d.calls))
	}
}

func TestTheStateOfASessionAloneHasNoLookRunGit(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	harbor := gittest.Repo(t, filepath.Join(root, "harbor"))
	registry := project.NewRegistry(filepath.Join(root, "projects.json"))
	if _, err := registry.Add(harbor, "harbor"); err != nil {
		t.Fatal(err)
	}
	d := newDesk(t)
	d.Deck.src.Projects = registry.Overview
	var seen []project.Worktree
	d.g.src.OnLooked = func(projects ProjectsRead) {
		all, err := projects()
		if err != nil || len(all.Projects) != 1 {
			t.Fatalf("the look has the Projects %+v, %v", all.Projects, err)
		}
		seen = all.Projects[0].Worktrees
	}
	d.start("s1", "pilot")
	d.ready("harbor", "one")
	d.look()

	runs := gittest.CountRuns(t)
	for _, state := range []agentstate.State{agentstate.Working, agentstate.Idle, agentstate.Working, agentstate.Idle} {
		d.sessions[0].Status = &agentstate.Status{State: state}
		seen = nil
		d.look()
		if len(seen) != 1 {
			t.Errorf("%s: the look has the worktrees %+v, want the main checkout", state, seen)
		}
	}
	if ran := runs(); len(ran) != 0 {
		t.Errorf("git ran for the state of a session: %q", ran)
	}

	gittest.Worktree(t, harbor, filepath.Join(root, "gate"), "gate")
	d.look()
	if len(seen) != 2 || seen[1].Branch != "gate" {
		t.Errorf("the look after a new worktree has %+v", seen)
	}
}
