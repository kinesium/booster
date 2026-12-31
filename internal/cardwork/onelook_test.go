package cardwork

import (
	"slices"
	"testing"
	"time"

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
