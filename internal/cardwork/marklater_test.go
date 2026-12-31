package cardwork

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
)

const week = 7 * 24 * time.Hour

func (d *autonomousDesk) raw(text string) string {
	d.t.Helper()
	c, err := d.Add(cards.Draft{Project: "harbor", Text: text})
	if err != nil {
		d.t.Fatal(err)
	}
	return c.ID
}

func (d *autonomousDesk) sorts(found cards.Found) {
	d.t.Helper()
	so := d.Read(cards.Kind{}).Sorting()
	so.Cards = []cards.Found{found}
	if refused, err := d.Sort(so); err != nil || len(refused) > 0 {
		d.t.Fatalf("the sort: %v, %v", refused, err)
	}
}

func (d *autonomousDesk) marks(id string) Card {
	d.t.Helper()
	c, err := d.MakeAutonomous(id)
	if err != nil {
		d.t.Fatal(err)
	}
	return c
}

func (d *autonomousDesk) isNew(when, id string, want bool) {
	d.t.Helper()
	n, fresh := d.News(), slices.ContainsFunc(d.Read(cards.Kind{}).Fresh, func(c cards.Card) bool { return c.ID == id })
	if fresh != want || (n.Own == 1) != want {
		d.t.Errorf("%s: new for a sort %v, %+v; want %v", when, fresh, n, want)
	}
}

func whole(id string) cards.Found {
	return cards.Found{Card: id, Title: "Boats by name", Goal: "Find a boat by its name.", DoneWhen: "A test finds it.", Kind: "small"}
}

func TestARawCardOfLastWeekIsMarked(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.raw("find a boat")
	d.sorts(cards.Found{Card: id, Title: "Boats"})
	d.isNew("once a sort read it", id, false)
	d.home.clock = time.Now().Add(week).Round(0)

	if c := d.marks(id); c.Mode == nil || c.Column != cards.Inbox || len(c.Needs) != 3 {
		t.Fatalf("the marked card: %s, %+v, needs %v", c.Column, c.Mode, c.Needs)
	}
	d.isNew("once it is marked", id, true)
	if n := d.News(); !n.Newest.Equal(d.home.clock) {
		t.Errorf("the wait of the sort begins at %s, want the mark at %s", n.Newest, d.home.clock)
	}
	d.core()
	d.isNew("in the next core", id, true)
	d.home.clock = d.home.clock.Add(5 * time.Minute)
	d.sorts(whole(id))
	d.isNew("once it has its words", id, false)
	c := d.get(id)
	if c.Title != "Boats" || c.Column != cards.Ready || c.Start.State != StartTimed || !c.Start.Starts.Equal(d.home.clock.Add(StartAfter)) {
		t.Errorf("with its words: %q in %s, %+v", c.Title, c.Column, c.Start)
	}
	d.later(StartAfter)
	if c := d.get(id); c.Start.State == StartTimed {
		t.Errorf("after its time: %+v", c.Start)
	}
}

func TestAMarkOnACardThatHasAllBringsNoSort(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.raw("find a boat")
	d.sorts(cards.Found{Card: id, Title: "Boats", Goal: "Find a boat by its name.", DoneWhen: "A test finds it."})
	if _, err := d.Shape(id, cards.Shape{Kind: new("small")}); err != nil {
		t.Fatal(err)
	}
	d.home.clock = d.home.clock.Add(week)
	if c := d.marks(id); c.Column != cards.Ready || c.Start.State != StartTimed {
		t.Errorf("the marked card: %s, %+v", c.Column, c.Start)
	}
	d.isNew("a card with all its words", id, false)
	before := d.get(id).Mode.Changed
	d.home.clock = d.home.clock.Add(time.Minute)
	if again := d.marks(id); !again.Mode.Changed.Equal(before) {
		t.Errorf("a second mark began the time again: %s, was %s", again.Mode.Changed, before)
	}
}

func TestTheSortAsksAndTheOperatorAnswers(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.raw("tell us when a boat is late")
	d.sorts(cards.Found{Card: id, Title: "Late boats", Asks: "What counts as late?"})
	if c := d.get(id); c.Asks != "" {
		t.Errorf("a guided card asks %q", c.Asks)
	}
	d.marks(id)
	d.home.clock = d.home.clock.Add(time.Minute)
	d.sorts(cards.Found{Card: id, Goal: "Say when a boat is late.", Asks: "What counts\nas late?"})
	d.core()
	c := d.get(id)
	if c.Asks != "What counts as late?" || c.Column != cards.Inbox || !slices.Equal(c.Needs, []cards.Part{cards.PartDoneWhen, cards.PartKind}) {
		t.Fatalf("the card that asks: %q in %s, needs %v", c.Asks, c.Column, c.Needs)
	}
	d.isNew("while it waits for the answer", id, false)
	if _, err := d.AnswerAsk(id, " \n"); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("an answer with no words: %v", err)
	}

	d.home.clock = d.home.clock.Add(week)
	c, err := d.AnswerAsk(id, " one hour after the arrival time ")
	if err != nil || c.Asks != "" || len(c.Notes) != 2 || c.Notes[0].Text != "one hour after the arrival time" || c.Notes[0].Context != "the question “What counts as late?”" || c.Notes[1].Text != "tell us when a boat is late" {
		t.Fatalf("the answered card: %q, %+v, %v", c.Asks, c.Notes, err)
	}
	d.isNew("once it is answered", id, true)
	if _, err := d.AnswerAsk(id, "two hours"); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("a second answer to one question: %v", err)
	}
	d.sorts(whole(id))
	if c := d.get(id); c.Column != cards.Ready || c.Goal != "Say when a boat is late." {
		t.Errorf("with the answer: %s, %q", c.Column, c.Goal)
	}
}

func TestAQuestionGoesWithItsReason(t *testing.T) {
	d := newAutonomousDesk(t)
	for what, change := range map[string]func(id string) error{
		"made guided": func(id string) error { return second(d.Guide(id)) },
		"the Operator writes": func(id string) error {
			return second(d.Edit(id, cards.Edit{DoneWhen: new("A boat is late after an hour.")}))
		},
		"an agent has all of it": func(id string) error {
			return second(d.Shape(id, cards.Shape{Goal: new("G"), DoneWhen: new("D"), Kind: new("small")}))
		},
		"a sort has all of it": func(id string) error {
			so := cards.Sorting{Kind: cards.Kind{ByHand: true}, At: d.home.clock, Cards: []cards.Found{{Card: id, Goal: "G", DoneWhen: "D", Kind: "small", Asks: "What else?"}}}
			_, err := d.Sort(so)
			return err
		},
	} {
		id := d.marked(what)
		d.sorts(cards.Found{Card: id, Asks: "What counts as late?"})
		if d.get(id).Asks == "" {
			t.Fatalf("%s: the card asks nothing", what)
		}
		if err := change(id); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		if c := d.get(id); c.Asks != "" {
			t.Errorf("%s: it still asks %q", what, c.Asks)
		}
	}
}

func TestACardOfReadyIsMarked(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.raw("find a boat")
	if _, err := d.Place(id, cards.Place{Column: new(cards.Ready)}); err != nil {
		t.Fatal(err)
	}
	c := d.marks(id)
	if stored := d.home.notes[id]; c.Column != cards.Inbox || c.Start != nil || stored["state"] != "inbox" || stored["mode"] == nil {
		t.Errorf("a raw card of Ready with a mark: %s, %+v, kalfa has %v", c.Column, c.Start, stored)
	}
	d.sorts(whole(id))
	if c := d.get(id); c.Column != cards.Ready || c.Start.State != StartTimed {
		t.Errorf("with its words: %s, %+v", c.Column, c.Start)
	}
	if c, err := d.Guide(id); err != nil || c.Column != cards.Inbox || c.Mode != nil || c.Start != nil || d.home.notes[id]["mode"] != nil {
		t.Errorf("guided again: %s, %+v, %v", c.Column, c.Start, err)
	}
}

func TestWhatTakesNoMark(t *testing.T) {
	d := newAutonomousDesk(t)
	other := d.raw("the sums")
	for what, change := range map[string]func(id string) error{
		"deferred": func(id string) error { return second(d.Place(id, cards.Place{Later: new(true)})) },
		"marked by an agent": func(id string) error {
			return second(d.Shape(id, cards.Shape{Mark: &cards.Mark{Kind: cards.Duplicate, Of: other, Reason: "the same"}}))
		},
		"closed":      func(id string) error { return second(d.Close(id, cards.Closing{})) },
		"tied to one": func(id string) error { return second(d.Link(id, cards.Links{Task: &cards.Task{ID: "gone"}})) },
	} {
		id := d.raw(what)
		if err := change(id); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		writes := d.home.writes
		if _, err := d.MakeAutonomous(id); err == nil || d.home.writes != writes || d.home.notes[id]["mode"] != nil {
			t.Errorf("%s: it got the mark: %v", what, err)
		}
	}
	c, err := d.Add(cards.Draft{Project: "ledger", Text: "the year"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.MakeAutonomous(c.ID); !errors.Is(err, kalfa.ErrRefused) || d.get(c.ID).Mode != nil {
		t.Errorf("a card of a closed Project: %v", err)
	}
	if _, err := d.MakeAutonomous("none"); !errors.Is(err, cards.ErrNotFound) {
		t.Errorf("no card: %v", err)
	}
}

func TestACardOfAnotherMachineMarkedHereIsSortedHere(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.raw("find a boat")
	d.home.edit(id, func(n map[string]any) {
		n["title"], n["made"] = "Boats", map[string]any{"at": d.home.clock, "machine": "laptop"}
	})
	d.core()
	d.isNew("written on the laptop", id, false)
	d.marks(id)
	d.isNew("marked here", id, true)
	d.sorts(whole(id))
	if c := d.get(id); c.Column != cards.Ready || c.Title != "Boats" {
		t.Errorf("sorted here: %q in %s", c.Title, c.Column)
	}
	d.isNew("once sorted here", id, false)
}

func TestAMarkMakesTheCardOfAnAgentTheOperators(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.raw("find a boat")
	d.home.edit(id, func(n map[string]any) { n["title"], n["words"], n["yours"] = "Boats", nil, nil })
	d.core()
	if !d.get(id).Agents {
		t.Fatal("the card of an agent does not say so")
	}
	if c := d.marks(id); c.Agents {
		t.Error("a marked card stands among those of the agents")
	}
	if c, err := d.Guide(id); err != nil || !c.Agents {
		t.Errorf("guided again it is no agent's: %v", err)
	}
}
