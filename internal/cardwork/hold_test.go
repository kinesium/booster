package cardwork

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
)

const (
	heldByWork  = "held: two are in work in harbor"
	heldByEnds  = "held: five results wait"
	heldByPause = "held: starts are paused"
)

func (d *ownerDesk) atWork() (ids []string) {
	d.t.Helper()
	list, err := d.List()
	if err != nil {
		d.t.Fatal(err)
	}
	for _, c := range list {
		if c.Column == InWork && c.Reply == nil {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

func (d *ownerDesk) finish(id string, end *kalfa.End) {
	d.t.Helper()
	task := d.get(id).Task.ID
	i := slices.IndexFunc(d.kalfa.tasks, func(t kalfa.Task) bool { return t.ID == task })
	at := d.home.clock
	d.kalfa.tasks[i].Status, d.kalfa.tasks[i].ClosedAt, d.kalfa.tasks[i].Mode, d.kalfa.tasks[i].End = kalfa.StatusClosed, &at, kalfa.ModeAutonomous, end
	d.kalfa.close[task] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — PR #4"}}
	d.overviewAnew()
	d.reread()
}

func (d *ownerDesk) accept(id string) {
	d.t.Helper()
	if _, err := d.Close(id, cards.Closing{How: cards.Accepted}); err != nil {
		d.t.Fatal(err)
	}
}

func (d *autonomousDesk) several(n int, what string) (ids []string) {
	d.t.Helper()
	for i := range n {
		d.home.clock = d.home.clock.Add(time.Second)
		ids = append(ids, d.shaped(fmt.Sprintf("%s %d", what, i+1)))
	}
	return ids
}

func (d *ownerDesk) due() {
	d.t.Helper()
	d.home.clock = d.home.clock.Add(StartAfter)
	d.looks()
}

func (d *autonomousDesk) held(when, id string, by Hold, want string) {
	d.t.Helper()
	if s := d.says(when, id, want); s.Hold != by {
		d.t.Errorf("%s: held by %q, want %q", when, s.Hold, by)
	}
}

func (d *autonomousDesk) waitFor(id, other string) {
	d.t.Helper()
	if _, err := d.Wait(id, other, "both change the gate"); err != nil {
		d.t.Fatal(err)
	}
}

func (d *autonomousDesk) startNow(id string) {
	d.t.Helper()
	if _, err := d.StartNow(id); err != nil {
		d.t.Fatal(err)
	}
}

func TestSixMarkedCardsGoThroughTwoAtATime(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(6, "a berth")
	d.due()
	for i := 0; i < len(ids); i++ {
		if got, want := len(d.atWork()), min(2, len(ids)-i); got != want {
			t.Fatalf("after %d ends %d are in work, want %d", i, got, want)
		}
		for _, id := range ids[min(i+2, len(ids)):] {
			d.held(fmt.Sprintf("after %d ends", i), id, HoldWork, heldByWork)
		}
		d.finish(ids[i], nil)
		d.accept(ids[i])
		d.looks()
	}
	for i, call := range d.calls {
		if call.Note != ids[i] {
			t.Errorf("start %d is of %s, want %s", i+1, call.Note, ids[i])
		}
	}
	d.called("at the end", 6)
}

func TestTwoInWorkHoldOnlyMarkedCardsOfTheirProject(t *testing.T) {
	d := newOwnerDesk(t)
	d.owners["ledger"], d.home.open["local/ledger"] = "pilot", true
	d.several(2, "a berth")
	d.due()
	guided := d.titled("Open the gate")
	c, err := d.Add(cards.Draft{Project: "ledger", Text: "the sums", Autonomous: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Shape(c.ID, cards.Shape{Goal: new("Sum it."), DoneWhen: new("A test sums it."), Kind: new("small")}); err != nil {
		t.Fatal(err)
	}
	d.due()
	d.called("a guided card and one of another Project", 4)
	if got := d.atWork(); !slices.Contains(got, guided) || !slices.Contains(got, c.ID) {
		t.Errorf("in work are %v", got)
	}
}

func TestAQuestionAndAStartUnderWayAreInWork(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.home.clock = d.home.clock.Add(StartAfter)
	d.look()
	if d.g.calling != ids[0] {
		t.Fatalf("under way is %q", d.g.calling)
	}
	d.untilItEnds()
	d.says("the second one, in the line", ids[1], "its owner starts after the one before it")
	d.held("one starts and one is next", ids[2], HoldWork, heldByWork)
	d.looks()
	d.called("then", 2)
}

func TestFiveEndsHoldNewStarts(t *testing.T) {
	d := newOwnerDesk(t)
	d.owners["ledger"], d.home.open["local/ledger"] = "pilot", true
	var ends []string
	for i := range 5 {
		end := []*kalfa.End{nil, stopped, {Is: kalfa.EndDesign, Page: "docs/form.md"}}[i%3]
		ends = append(ends, d.ended(fmt.Sprintf("the map %d", i), fmt.Sprintf("map-%d", i), end))
	}
	next, guided := d.shaped("a berth"), d.titled("Open the gate")
	d.due()
	d.held("with five ends", next, HoldEnds, heldByEnds)
	d.inWork("a guided card", guided, "w1")

	d.overviewAnew()
	d.core()
	d.looksOnce()
	if len(d.calls) != 1 {
		t.Fatalf("a core that has not read the Tasks yet started %+v", d.calls)
	}
	d.reread()

	d.answer(ends[1], kalfa.ReplyGoOn, "Yes, take it.")
	d.looks()
	d.inWork("the answered card goes on, and four ends hold nothing", next, "w3")
	if d.calls[1].Note != ends[1] {
		t.Errorf("the answered card came after a new one: %+v", d.calls)
	}
}

func (d *ownerDesk) looksOnce() {
	d.t.Helper()
	d.look()
	d.untilItEnds()
	d.look()
}

func TestTheLimitOfThePlanHoldsUntilItsReset(t *testing.T) {
	d := newOwnerDesk(t)
	answered := d.ended("the map", "map-one", nil)
	id, guided := d.shaped("a berth"), d.titled("Open the gate")
	d.answer(answered, kalfa.ReplyGoOn, "Go on.")
	reset := d.home.clock.Add(StartAfter + time.Hour)
	d.limits = &agentwork.Limits{FiveHour: &agentwork.Window{Percent: 95, ResetsAt: reset}, SevenDay: &agentwork.Window{Percent: 40, ResetsAt: reset.Add(time.Hour)}}
	d.due()
	want := "held: the limit of the plan is nearly used, until " + reset.Local().Format("15:04")
	d.held("a new card", id, HoldLimit, want)
	d.held("an answered card", answered, HoldLimit, want)
	d.inWork("a guided card", guided, "w1")
	if !d.g.next.Equal(reset) {
		t.Errorf("the Giver looks again at %s, want %s", d.g.next, reset)
	}
	d.home.clock = reset
	d.looks()
	d.called("after the reset", 3)
}

func TestThePauseHoldsEveryStart(t *testing.T) {
	d := newOwnerDesk(t)
	answered := d.ended("the map", "map-one", nil)
	id := d.shaped("a berth")
	if err := d.Pause(true); err != nil {
		t.Fatal(err)
	}
	guided := d.titled("Open the gate")
	d.answer(answered, kalfa.ReplyGoOn, "Go on.")
	d.due()
	d.core()
	d.looks()
	for what, id := range map[string]string{"a marked card": id, "a guided card": guided, "an answered card": answered} {
		d.held(what+", over a stop of the core", id, HoldPause, heldByPause)
	}
	d.called("in the pause", 0)
	if err := d.Pause(false); err != nil {
		t.Fatal(err)
	}
	d.looks()
	d.called("once they go on", 3)
	if d.PausedSince() != nil {
		t.Error("the pause is still there")
	}
}

func TestThePauseHoldsAStartThatWasCutOff(t *testing.T) {
	for cut, want := range map[string]int{cutBeforeTheTie: 1, cutAfterTheTie: 2} {
		d := newOwnerDesk(t)
		d.cut = cut
		id := d.titled("Open the gate")
		d.looks()
		if err := d.Pause(true); err != nil {
			t.Fatal(err)
		}
		d.cut = ""
		d.core()
		d.looks()
		d.called("cut off "+cut+", then the pause", want)
		if want == 1 {
			d.held("cut off "+cut, id, HoldPause, heldByPause)
		}
		if err := d.Pause(false); err != nil {
			t.Fatal(err)
		}
		d.looks()
		d.called("cut off "+cut+", once it goes on", 2)
		d.inWork("cut off "+cut, id, "w1")
	}
}

func TestThePauseDoesNotKeepAnOwnerAsleep(t *testing.T) {
	d := newOwnerDesk(t)
	first, second := d.titled("Open the gate"), d.titled("Paint the gate")
	d.looks()
	d.waitFor(second, first)
	if err := d.Pause(true); err != nil {
		t.Fatal(err)
	}
	d.finish(first, nil)
	d.looks()
	d.looks()
	if len(d.lines["w2"]) != 1 {
		t.Errorf("the owner that waited got %v", d.lines["w2"])
	}
}

func TestOneHoldIsNamed(t *testing.T) {
	marked := cards.Card{ID: "a", Project: "harbor", Column: cards.Inbox, Goal: "g", DoneWhen: "d", Kind: "small", Mode: &cards.Mode{Changed: noon}}
	answered := marked
	answered.Reply = &cards.Reply{Is: kalfa.ReplyGoOn, Written: noon}
	guided := cards.Card{ID: "a", Project: "harbor", Column: cards.Ready, Approved: new(noon)}
	all := []Hold{HoldPause, HoldCard, HoldLimit, HoldEnds, HoldTime, HoldWork}
	for _, one := range []struct {
		what string
		card cards.Card
		want []Hold
	}{
		{"marked", marked, append(slices.Clone(all), "")},
		{"answered", answered, []Hold{HoldPause, HoldCard, HoldLimit, HoldWork, HoldWork, HoldWork, ""}},
		{"guided", guided, []Hold{HoldPause, HoldCard, "", "", "", "", ""}},
	} {
		for i := range len(all) + 1 {
			on := func(h Hold) bool { return slices.Index(all, h) >= i }
			n := now{after: StartAfter, clock: noon.Add(StartAfter), starts: cards.Starts{Waits: map[string]cards.Wait{}}}
			if on(HoldPause) {
				n.starts.Paused = new(noon)
			}
			if on(HoldCard) {
				n.starts.Waits["a"] = cards.Wait{For: "b"}
			}
			if on(HoldTime) {
				n.clock = noon
			}
			if got := n.holdOf(one.card, on(HoldLimit), on(HoldEnds), on(HoldWork)); got != one.want[i] {
				t.Errorf("%s, with all from hold %d on: %q, want %q", one.what, i+1, got, one.want[i])
			}
			n.starts.Now, n.starts.Waits = map[string]cards.StartNow{"a": {Yes: noon}}, nil
			if got := n.holdOf(one.card, on(HoldLimit), on(HoldEnds), on(HoldWork)); got != "" {
				t.Errorf("%s, started now: held by %q", one.what, got)
			}
		}
	}
}

func TestTwoOwnersThatWaitForHeldCardsDoNotStandForEver(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(5, "a berth")
	d.due()
	d.waitFor(ids[3], ids[4])
	d.waitFor(ids[0], ids[3])
	d.waitFor(ids[1], ids[2])
	d.looks()
	if got := d.atWork(); len(got) != 4 || !slices.Contains(got, ids[2]) || !slices.Contains(got, ids[4]) {
		t.Fatalf("in work are %v of %v, want the two that wait and the two that they wait for", got, ids)
	}
	d.says("the one between", ids[3], "waits for "+ids[4]+" (a berth 5): both change the gate")
	d.finish(ids[4], nil)
	d.looks()
	if !slices.Contains(d.atWork(), ids[3]) {
		t.Errorf("the one between did not start: %+v", d.get(ids[3]).Start)
	}
	other := d.shaped("one more")
	d.due()
	d.held("a card that nobody waits for", other, HoldWork, heldByWork)
}

func TestAnAnswerIsNoThirdInWork(t *testing.T) {
	d := newOwnerDesk(t)
	answered := d.ended("the map", "map-one", nil)
	ids := d.several(4, "a berth")
	d.due()
	d.answer(answered, kalfa.ReplyGoOn, "Go on.")
	d.looks()
	d.held("while two are in work", answered, HoldWork, heldByWork)
	d.finish(ids[1], nil)
	d.looks()
	if got := d.calls[len(d.calls)-1].Note; got != answered || len(d.calls) != 3 {
		t.Errorf("the free place went to %s: %+v", got, d.calls)
	}
	d.held("a new one", ids[2], HoldWork, heldByWork)
}

func TestAnEndWithNoResultHoldsWhatWaitsForIt(t *testing.T) {
	for _, one := range []struct {
		end     *kalfa.End
		isThere bool
	}{{stopped, false}, {&kalfa.End{Is: kalfa.EndDesign, Page: "docs/form.md"}, false}, {nil, true}} {
		d := newOwnerDesk(t)
		first := d.shaped("the gate")
		second := d.shaped("the paint of the gate")
		d.waitFor(second, first)
		d.due()
		d.finish(first, one.end)
		d.looks()
		if got := d.get(second); (got.Column == InWork) != one.isThere {
			t.Errorf("the other one ended with %+v: %s, %+v", one.end, got.Column, got.Start)
		}
		if !one.isThere {
			d.accept(first)
			d.looks()
			d.inWork("once the other one is closed", second, "w2")
		}
	}
}

func TestStartNowPassesEachHold(t *testing.T) {
	ends := func(d *ownerDesk, n int) {
		for i := range n {
			d.ended(fmt.Sprintf("the map %d", i), fmt.Sprintf("map-%d", i), nil)
		}
	}
	for by, holds := range map[Hold]func(d *ownerDesk) string{
		HoldTime: func(d *ownerDesk) string { return d.shaped("a berth") },
		HoldEnds: func(d *ownerDesk) string { ends(d, 5); return d.shaped("a berth") },
		HoldWork: func(d *ownerDesk) string { ids := d.several(3, "a berth"); d.due(); return ids[2] },
		HoldLimit: func(d *ownerDesk) string {
			d.limits = &agentwork.Limits{SevenDay: &agentwork.Window{Percent: 99, ResetsAt: d.home.clock.Add(90 * time.Hour)}}
			return d.shaped("a berth")
		},
		HoldCard: func(d *ownerDesk) string {
			id := d.shaped("a berth")
			d.waitFor(id, d.marked("no goal yet"))
			return id
		},
		HoldPause: func(d *ownerDesk) string {
			if err := d.Pause(true); err != nil {
				d.t.Fatal(err)
			}
			return d.titled("Open the gate")
		},
	} {
		d := newOwnerDesk(t)
		id := holds(d)
		d.looks()
		if s := d.get(id).Start; s == nil || s.Hold != by {
			t.Errorf("%s: before, it is %+v", by, s)
			continue
		}
		before := len(d.calls)
		d.startNow(id)
		if _, err := d.Wait(id, d.marked("another one"), "it changes the gate"); !errors.Is(err, cards.ErrInvalid) {
			t.Errorf("%s: an agent holds it again: %v", by, err)
		}
		d.core()
		d.looks()
		call := d.called(string(by), before+1)
		if call.Note != id || d.get(id).Column != InWork {
			t.Errorf("%s: started %+v, and the card is in %s", by, call, d.get(id).Column)
		}
		if has := strings.Contains(call.Text, "The Operator has it start now all the same."); has != (by == HoldCard) {
			t.Errorf("%s: the text says that it waited: %v", by, has)
		}
	}
}

func TestStartNowIsForOneYes(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.startNow(ids[2])
	if _, err := d.Edit(ids[2], cards.Edit{Goal: new("Another goal.")}); err != nil {
		t.Fatal(err)
	}
	d.due()
	d.held("with other words", ids[2], HoldWork, heldByWork)

	guided := d.titled("Open the gate")
	if _, err := d.StartNow(guided); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("a card that nothing holds: %v", err)
	}
	d.looks()
	if _, err := d.StartNow(guided); !errors.Is(err, cards.ErrNotReady) {
		t.Errorf("a card in work: %v", err)
	}
}

func TestTheHoldsBesideAKalfaThatStartsNoOwner(t *testing.T) {
	d := newAutonomousDesk(t)
	ids := d.several(4, "a berth")
	d.later(StartAfter)
	d.take("m1", true)
	d.look()
	d.waiting("the second one", "m1", 1)
	d.held("the main session has one, and one waits in its line", ids[2], HoldWork, heldByWork)

	if err := d.Pause(true); err != nil {
		t.Fatal(err)
	}
	guided := d.ready("harbor", "open the gate")
	d.look()
	d.waiting("in the pause", "m1", 0)
	d.held("the one of the line", ids[1], HoldPause, heldByPause)
	d.held("a guided card", guided, HoldPause, heldByPause)
	d.startNow(guided)
	d.next(guided)
	if err := d.Pause(false); err != nil {
		t.Fatal(err)
	}
	d.next(ids[1])
	d.look()
	d.held("two were given and have no Task yet", ids[2], HoldWork, heldByWork)

	d.close(ids[0], "berth-one", nil)
	d.look()
	d.answer(ids[0], kalfa.ReplyGoOn, "Go on.")
	d.next(ids[0])
	d.look()
	d.held("the answered card took the place", ids[2], HoldWork, heldByWork)
}

func TestAnAnswerTakesThePlaceOfANewCardInTheLine(t *testing.T) {
	d := newAutonomousDesk(t)
	answered := d.ended("the map", "map-one", nil)
	ids := d.several(2, "a berth")
	d.later(StartAfter)
	d.take("m1", true)
	d.look()
	d.waiting("the second new card", "m1", 1)
	d.answer(answered, kalfa.ReplyGoOn, "Go on.")
	d.next(answered)
	d.look()
	d.held("the new card stepped back", ids[1], HoldWork, heldByWork)
}

func TestTheSortNamesTheCardThatAMarkedOneWaitsFor(t *testing.T) {
	d := newOwnerDesk(t)
	d.owners["ledger"], d.home.open["local/ledger"] = "pilot", true
	first, second, thin := d.marked("the gate"), d.marked("the paint of the gate"), d.marked("the bell")
	guided, err := d.Add(cards.Draft{Project: "harbor", Text: "the lamp"})
	if err != nil {
		t.Fatal(err)
	}
	found := func(id, of string) cards.Found {
		return cards.Found{Card: id, Goal: "G", DoneWhen: "D", Kind: "small", WaitsFor: of, WaitsWhy: "It paints that gate."}
	}
	d.home.clock = d.home.clock.Add(time.Minute)
	raw := found(thin, first)
	raw.DoneWhen = ""
	refused, err := d.Sort(cards.Sorting{At: d.home.clock, Cards: []cards.Found{found(first, second), found(second, first), raw, found(guided.ID, first)}})
	if err != nil || len(refused) != 1 || !errors.Is(refused[0], cards.ErrInvalid) {
		t.Errorf("refused is only the ring: %v, %v", refused, err)
	}
	waits := d.startsOf().Waits
	if len(waits) != 2 || waits[first].For != second || waits[first].Reason != "It paints that gate." || waits[thin].For != first {
		t.Errorf("the waits: %+v", waits)
	}
	d.due()
	d.held("while the other one is in work", first, HoldCard, "waits for "+second+" (the paint of the gate): It paints that gate.")
	d.inWork("the other one", second, "w1")
	d.finish(second, nil)
	d.looks()
	d.looks()
	if call := d.called("then", 2); call.Note != first || !strings.Contains(call.Text, "The card waited for "+second) {
		t.Errorf("the start: %+v", call)
	}
	if c := d.get(thin); c.Column != cards.Inbox || c.Start != nil {
		t.Errorf("one with no Done when: %s, %+v", c.Column, c.Start)
	}
	if _, err := d.Shape(thin, cards.Shape{DoneWhen: new("A test rings it.")}); err != nil {
		t.Fatal(err)
	}
	d.due()
	d.held("once it has its Done when", thin, HoldCard, "waits for "+first+" (the gate): It paints that gate.")
}

func TestTheFirstStartOfACoreReadsWhoStartsOwners(t *testing.T) {
	d := newOwnerDesk(t)
	d.desk.start("m", "pilot")
	answered := d.ended("the map", "map-one", nil)
	d.answer(answered, kalfa.ReplyGoOn, "Go on.")
	d.core()
	d.isUnread = true
	d.looks()
	if call := d.called("before anything else read the Agents", 1); call.Note != answered {
		t.Errorf("the start: %+v", call)
	}
	d.noTurnInAMain("before anything else read the Agents")
}

func TestAHeldAnswerLetsAGuidedCardGo(t *testing.T) {
	d := newOwnerDesk(t)
	answered := d.ended("the map", "map-one", nil)
	d.several(3, "a berth")
	d.due()
	d.answer(answered, kalfa.ReplyGoOn, "Go on.")
	guided := d.ready("harbor", "open the gate")
	d.looks()
	d.held("while two are in work", answered, HoldWork, heldByWork)
	if got := d.calls[len(d.calls)-1].Note; got != guided || len(d.calls) != 3 {
		t.Errorf("the guided card did not start: %+v", d.calls)
	}
}

func TestAnAnswerThatNothingHoldsGoesBeforeAGuidedCard(t *testing.T) {
	d := newOwnerDesk(t)
	answered := d.ended("the map", "map-one", nil)
	guided := d.ready("harbor", "open the gate")
	d.answer(answered, kalfa.ReplyGoOn, "Go on.")
	d.looks()
	if len(d.calls) != 2 || d.calls[0].Note != answered || d.calls[1].Note != guided {
		t.Errorf("the starts: %+v", d.calls)
	}
}
