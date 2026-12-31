package reports

import (
	"reflect"
	"testing"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

func onBoard() map[string]cardwork.Card {
	start := &cardwork.Start{State: cardwork.StartStarting, Owner: true}
	return map[string]cardwork.Card{
		"inbox":  {Card: cards.Card{ID: "inbox", Title: "Paint the gate", Project: "harbor"}},
		"ready":  {Card: cards.Card{ID: "ready", Title: "Move the gate", Project: "ledger"}, Start: start},
		"begun":  {Card: cards.Card{ID: "begun", Title: "Name the gate", Task: &cards.Task{ID: "x"}}},
		"closed": {Card: cards.Card{ID: "closed", Title: "Oil the gate", Closed: &cards.Closed{How: cards.ByHand}}},
	}
}

func TestTheNextCardsOfAReport(t *testing.T) {
	find := func(id string) (cardwork.Card, bool) { c, ok := onBoard()[id]; return c, ok }
	for id, want := range map[string]NextCard{
		"inbox":  {ID: "inbox", Name: "Paint the gate", Project: "harbor", State: NextOpen},
		"ready":  {ID: "ready", Name: "Move the gate", Project: "ledger", State: NextReady, Start: onBoard()["ready"].Start},
		"begun":  {ID: "begun", Name: "Name the gate", State: NextBegun},
		"closed": {ID: "closed", Name: "Oil the gate", State: NextBegun},
		"gone":   {ID: "gone", Name: "gone", State: NextGone},
	} {
		if got := nextCardOf(id, find); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, want %+v", id, got, want)
		}
	}
}

func TestAReportGoesOnceAllItsNextCardsStarted(t *testing.T) {
	task, how := closed("feat-gate", kalfa.PartDoneWhen, "holds — seen", kalfa.PartNext, "Paint it.", kalfa.PartNotChecked, "The run on Linux.")
	for _, c := range []struct {
		what string
		next []string
		from map[string]cards.StartedFrom
		goes bool
	}{
		{"one of two started", []string{"begun", "inbox"}, map[string]cards.StartedFrom{"begun": {Report: "r1"}}, false},
		{"the second is on its way", []string{"begun", "ready"}, map[string]cards.StartedFrom{"begun": {Report: "r1"}, "ready": {Report: "r1"}}, false},
		{"all started, one from here", []string{"begun", "closed", "gone"}, map[string]cards.StartedFrom{"begun": {Report: "r1"}}, true},
		{"all started, none from here", []string{"begun", "closed"}, map[string]cards.StartedFrom{"begun": {Report: "r2"}}, false},
		{"nothing started from a report", []string{"begun"}, nil, false},
	} {
		task.NextCards = c.next
		w := world{kalfa: oneKalfa{tasks: []kalfa.Task{task}, closes: map[string]kalfa.Close{"feat-gate": how}}, lines: [][2]string{{"shop", "Task feat-gate closed, Done when holds: the gate"}}}
		s := w.sources(t)
		s.Cards = func([]session.Info, []project.Detail) func(string) (cardwork.Card, bool) {
			return func(id string) (cardwork.Card, bool) { c, ok := onBoard()[id]; return c, ok }
		}
		was := s.Results
		s.Results = func(live []session.Info) []results.Report {
			out := was(live)
			out[0].ID = "r1"
			return out
		}
		list := s.Reports(nil, projects)
		if len(list) != 1 || list[0].NotChecked != "The run on Linux." || len(list[0].NextCards) != len(c.next) {
			t.Fatalf("%s: %+v", c.what, list)
		}
		if got := len(s.Started(nil, projects, c.from)) == 1; got != c.goes {
			t.Errorf("%s: goes %v, want %v", c.what, got, c.goes)
		}
	}
}

func TestManyReportsLookAtTheCardsOnce(t *testing.T) {
	w := world{kalfa: oneKalfa{closes: map[string]kalfa.Close{}}}
	for _, id := range []string{"feat-gate", "fix-gate", "docs-gate"} {
		task, how := closed(id, kalfa.PartDoneWhen, "holds — seen")
		task.NextCards = []string{"inbox"}
		w.kalfa.tasks, w.kalfa.closes[id] = append(w.kalfa.tasks, task), how
		w.lines = append(w.lines, [2]string{"shop", "Task " + id + " closed"})
	}
	s := w.sources(t)
	looks := 0
	s.Cards = func([]session.Info, []project.Detail) func(string) (cardwork.Card, bool) {
		looks++
		return func(id string) (cardwork.Card, bool) { c, ok := onBoard()[id]; return c, ok }
	}
	got := s.Reports(nil, projects)
	if len(got) != 3 || looks != 1 {
		t.Fatalf("%d reports with %d looks at the cards, want 3 with 1", len(got), looks)
	}
	for _, r := range got {
		if len(r.NextCards) != 1 || r.NextCards[0].Name != "Paint the gate" {
			t.Errorf("%s: %+v", r.Name, r.NextCards)
		}
	}
}
