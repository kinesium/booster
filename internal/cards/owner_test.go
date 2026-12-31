package cards

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/kalfa"
)

func TestWhoDoesTheWork(t *testing.T) {
	plan := &Joined{Plan: true, How: ByTopic}
	for _, c := range []struct {
		card Card
		want string
	}{
		{Card{}, kalfa.RoleWorker},
		{Card{Owner: kalfa.RoleOrchestrator}, kalfa.RoleOrchestrator},
		{Card{Joined: plan}, kalfa.RoleOrchestrator},
		{Card{Joined: plan, Owner: kalfa.RoleWorker}, kalfa.RoleWorker},
		{Card{Joined: &Joined{How: ByMerge}}, kalfa.RoleWorker},
		{Card{Owner: "one-of-a-newer-booster"}, kalfa.RoleWorker},
	} {
		if got := c.card.OwnerRole(); got != c.want {
			t.Errorf("%+v: %s, want %s", c.card, got, c.want)
		}
	}
}

func TestTheOwnerOfACardIsKept(t *testing.T) {
	s, _ := newStore(t)
	c := add(t, s, "open the gate")
	must(t)(s.Shape(c.ID, Shape{Owner: new(kalfa.RoleOrchestrator)}))
	if got, err := again(t, s).Get(c.ID); err != nil || got.Owner != kalfa.RoleOrchestrator {
		t.Errorf("after a load: %q, %v", got.Owner, err)
	}
	if _, err := s.Shape(c.ID, Shape{Owner: new("fleet")}); !errors.Is(err, ErrInvalid) {
		t.Errorf("an unknown one: %v", err)
	}
	must(t)(s.Shape(c.ID, Shape{Owner: new("")}))
	if got, _ := s.Get(c.ID); got.Owner != "" {
		t.Errorf("taken away: %q", got.Owner)
	}
}

func TestWhereACardWasStarted(t *testing.T) {
	s, _ := newStore(t)
	c := add(t, s, "open the gate")
	from := StartedFrom{Report: "r1", Session: "s1"}
	must(t)(s.Place(c.ID, Place{Column: new(Ready), From: &from}))
	of := func(s *Store) StartedFrom {
		_, starts := s.Board()
		return starts.From[c.ID]
	}
	if got := of(again(t, s)); !reflect.DeepEqual(got, from) {
		t.Errorf("after a load: %+v", got)
	}
	must(t)(s.Place(c.ID, Place{Column: new(Inbox)}))
	if got := of(s); got != (StartedFrom{}) {
		t.Errorf("back in Inbox: %+v", got)
	}
	must(t)(s.Place(c.ID, Place{Column: new(Ready)}))
	if got := of(s); got != (StartedFrom{}) {
		t.Errorf("moved there on the Board: %+v", got)
	}
}

func TestTheCallOfAStartIsKept(t *testing.T) {
	s, _ := newStore(t)
	c := ready(t, s, "open the gate")
	call := Call{Owner: kalfa.RoleWorker, Branch: "feat/gate", Starter: "s1"}
	g, err := s.GiveToOwner(c.ID, *c.Approved, call)
	if err != nil || !g.IsCallToMake() {
		t.Fatalf("%+v, %v", g, err)
	}
	s = again(t, s)
	got, ok := given(s, c.ID)
	if !ok || !got.IsCallToMake() || got.Call == nil || *got.Call != call {
		t.Fatalf("after a load: %+v, %v", got, ok)
	}
	must(t)(s.Link(c.ID, Links{Task: &Task{ID: "feat-gate"}}))
	if got, _ := given(s, c.ID); !got.IsCallToMake() {
		t.Errorf("the tie alone ends the call: %+v", got)
	}
	if err := s.OwnerStarted(c.ID, got, Session{ID: "w1"}, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := given(s, c.ID); got.IsCallToMake() || !got.Begun || got.Session.ID != "w1" {
		t.Errorf("once it started: %+v", got)
	}
	if b := string(contents(t, s.disk.path(startsName))); strings.Contains(b, "open the") {
		t.Errorf("%s has the words of the card: %s", startsName, b)
	}
}

func TestACardInWorkWaits(t *testing.T) {
	s, _ := newStore(t)
	a, b := ready(t, s, "one"), ready(t, s, "two")
	must(t)(s.Link(a.ID, Links{Task: &Task{ID: "feat-one"}}))
	must(t)(s.Wait(a.ID, b.ID, "the same files"))
	s = again(t, s)
	_, starts := s.Board()
	if w := starts.Waits[a.ID]; w.For != b.ID || w.Task != "feat-one" {
		t.Fatalf("after a load: %+v", w)
	}
	if _, err := s.Wait(b.ID, a.ID, "the other way round"); !errors.Is(err, ErrInvalid) {
		t.Errorf("a ring: %v", err)
	}
	must(t)(s.Link(a.ID, Links{Task: &Task{ID: "feat-other"}}))
	if _, starts := s.Board(); len(starts.Waits) != 0 {
		t.Errorf("the wait of an old Task: %+v", starts.Waits)
	}
}

func TestATaskWaitsForACard(t *testing.T) {
	s, _ := newStore(t)
	a, b := ready(t, s, "one"), ready(t, s, "two")
	must(t)(s.Link(a.ID, Links{Task: &Task{ID: "feat-one", Project: "Harbor"}}))
	if s.WaitsForCard("harbor", "feat-one") {
		t.Error("a Task whose card waits for none")
	}
	must(t)(s.Wait(a.ID, b.ID, "the same files"))
	for of, want := range map[[2]string]bool{{"harbor", "feat-one"}: true, {"ledger", "feat-one"}: false, {"harbor", "feat-two"}: false} {
		if got := s.WaitsForCard(of[0], of[1]); got != want {
			t.Errorf("%v waits: %v, want %v", of, got, want)
		}
	}
	must(t)(s.Unwait(a.ID))
	if s.WaitsForCard("harbor", "feat-one") {
		t.Error("after the wait was taken back")
	}
}

func TestWhoDecidedOnACard(t *testing.T) {
	word, answer := Note{Text: "open the gate"}, Note{Text: "take the left one", First: "open-the-gate"}
	for name, c := range map[string]struct {
		card   Card
		agents bool
	}{
		"nobody but an agent":              {Card{Title: "The gate", Body: "The Operator: “open it”"}, true},
		"a word of the Operator":           {Card{Notes: []Note{word}}, false},
		"only an answer to its Task":       {Card{Notes: []Note{answer}}, true},
		"a title of theirs":                {Card{Yours: []Part{PartTitle}}, false},
		"one that they took or put off":    {Card{Yours: []Part{PartPlace}}, false},
		"a mark that they refused, a kind": {Card{Yours: []Part{PartMark, PartKind}}, true},
	} {
		if got := c.card.byAgent(); got != c.agents {
			t.Errorf("%s: %v", name, got)
		}
	}
}
