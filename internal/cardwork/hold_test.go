package cardwork

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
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
	d.finishTask(d.get(id).Task.ID, end)
}

func (d *ownerDesk) finishTask(task string, end *kalfa.End) {
	d.t.Helper()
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

func (d *ownerDesk) working(isMeant func(Card) bool) (ids []string) {
	d.t.Helper()
	for _, id := range d.atWork() {
		if c := d.get(id); isMeant(c) && (c.Work.Waits == nil || c.Work.Waits.Over) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (d *ownerDesk) work(when string, want ...string) {
	d.t.Helper()
	d.areAtWork(when, d.working(func(c Card) bool { return c.Mode != nil }), want)
}

func (d *ownerDesk) workWithGuided(when string, want ...string) {
	d.t.Helper()
	d.areAtWork(when, d.working(func(Card) bool { return true }), want)
}

func (d *ownerDesk) areAtWork(when string, got, want []string) {
	d.t.Helper()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		d.t.Errorf("%s: at work are %v, want %v", when, got, want)
	}
}

func (d *ownerDesk) isRefused(when string, err error, awaited string, by ...string) {
	d.t.Helper()
	if err == nil {
		d.t.Errorf("%s: it is taken", when)
		return
	}
	for _, want := range append(by, "leave your Task open and end your turn", "booster wakes you with a prompt when "+awaited) {
		if !strings.Contains(err.Error(), want) {
			d.t.Errorf("%s: %q does not say %q", when, err, want)
		}
	}
}

func (d *ownerDesk) placeGiven() (a, b, x string) {
	d.t.Helper()
	ids := d.several(3, "a berth")
	d.due()
	d.waitFor(ids[0], ids[2])
	d.looks()
	d.work("in the place of the one that waits", ids[1], ids[2])
	return ids[0], ids[1], ids[2]
}

func TestAWaitIsNotTakenBackWhileItsPlaceIsTaken(t *testing.T) {
	d := newOwnerDesk(t)
	a, b, x := d.placeGiven()
	_, err := d.Unwait(a)
	d.isRefused("while two others work", err, x, b+" (a berth 2)", x+" (a berth 3)")
	d.looks()
	d.work("after the refusal", b, x)
	if c := d.get(a); c.Work.Waits == nil || c.Work.Waits.For != x {
		t.Errorf("it waits for %+v", c.Work.Waits)
	}
	d.finish(x, nil)
	d.looks()
	d.looks()
	d.waiting("the owner once the other one has its result", "w1", 1)
	d.work("then", a, b)
}

func TestAWaitIsTakenBackWithAPlaceFree(t *testing.T) {
	d := newOwnerDesk(t)
	a, b, x := d.placeGiven()
	d.finish(b, nil)
	if c, err := d.Unwait(a); err != nil || c.Work.Waits != nil {
		t.Fatalf("%+v, %v", c.Work, err)
	}
	other := d.shaped("one more")
	d.due()
	d.work("both of them", a, x)
	d.held("a new one", other, HoldWork, heldByWork)
}

func TestAWaitIsAimedAtNothingThatLetsAThirdWork(t *testing.T) {
	d := newOwnerDesk(t)
	a, b, x := d.placeGiven()
	guided, y := d.titled("Open the gate"), d.shaped("one more")
	d.due()
	d.inWork("a guided card", guided, "w4")
	for what, other := range map[string]string{"a held card": y, "a card that ends soon": guided} {
		_, err := d.Wait(a, other, "it changes the gate")
		d.isRefused(what, err, x, b, x)
		d.looks()
		d.work("aimed at "+what, b, x)
	}
	d.held("nobody waits for it", y, HoldWork, heldByWork)
	d.waitFor(a, b)
	d.looks()
	d.finish(b, nil)
	d.looks()
	d.work("aimed at one of the two that work", a, x)
}

func TestAWaitForAnotherKindOfCardKeepsItsPlace(t *testing.T) {
	d := newOwnerDesk(t)
	ids, guided := d.several(3, "a berth"), d.titled("Open the gate")
	d.due()
	d.waitFor(ids[0], guided)
	d.waitFor(ids[1], ids[2])
	d.looks()
	d.work("one waits for a guided card, the other one for a held card", ids[2])
	_, err := d.Unwait(ids[1])
	d.isRefused("while the other one can go on at any time", err, ids[2], ids[0], ids[2])
	d.finish(guided, nil)
	d.looks()
	d.work("once the guided one is done", ids[0], ids[2])
}

func TestAnAwaitedCardIsHeldWhileTwoOthersWork(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(4, "a berth")
	d.due()
	d.startNow(ids[2])
	d.looks()
	d.waitFor(ids[0], ids[3])
	d.looks()
	d.work("with one more by the Operator", ids[1], ids[2])
	d.held("while two others work", ids[3], HoldWork, heldByWork)
	d.finish(ids[1], nil)
	d.looks()
	d.work("once one of them is done", ids[2], ids[3])
}

func TestAWaitIsNotTakenBackBesideAStart(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.waitFor(ids[0], ids[2])
	goesOn, starts := make(chan struct{}), d.g.src.StartOwner
	d.g.src.StartOwner = func(ctx context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error) {
		<-goesOn
		return starts(ctx, s)
	}
	d.look()
	if d.g.calling != ids[2] {
		t.Fatalf("under way is %q", d.g.calling)
	}
	_, err := d.Unwait(ids[0])
	close(goesOn)
	d.isRefused("while the other one starts", err, ids[2], ids[1], ids[2])
	d.looks()
	d.work("after the start", ids[1], ids[2])
}

func TestAStartLooksAgainAtThePlaces(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.waitFor(ids[0], ids[2])
	isBack := false
	d.g.src.Limits = func() *agentwork.Limits {
		if !isBack {
			isBack = true
			if _, err := d.Unwait(ids[0]); err != nil {
				t.Errorf("before the start: %v", err)
			}
		}
		return nil
	}
	d.looks()
	d.looks()
	d.work("taken back after the look at the places", ids[0], ids[1])
	d.held("the one that it waited for", ids[2], HoldWork, heldByWork)
	d.called("no third start", 2)
}

func TestAStartThatFailedTakesNoPlace(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.waitFor(ids[0], ids[2])
	d.cut = cutBeforeTheTie
	d.looks()
	if _, err := d.Unwait(ids[0]); err != nil {
		t.Errorf("the other one did not start: %v", err)
	}
}

func TestAGuidedCardTakesItsWaitBackWhileTwoWork(t *testing.T) {
	d := newOwnerDesk(t)
	ids, guided := d.several(2, "a berth"), d.titled("Open the gate")
	d.due()
	d.waitFor(guided, ids[0])
	if c, err := d.Unwait(guided); err != nil || c.Work.Waits != nil {
		t.Errorf("%+v, %v", c.Work, err)
	}
}

func TestOneTaskOnTwoCardsTakesOnePlace(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(4, "a berth")
	d.due()
	if _, err := d.Link(ids[2], cards.Links{Task: d.get(ids[0]).Task}); err != nil {
		t.Fatal(err)
	}
	d.finish(ids[1], nil)
	d.looks()
	if got := d.atWork(); len(got) != 3 || !slices.Contains(got, ids[3]) {
		t.Errorf("in work are %v of %v, want the two of one Task and the last one", got, ids)
	}
	d.waitFor(ids[0], d.shaped("one more"))
	d.due()
	d.called("in the place of the Task that waits", 4)
	_, err := d.Unwait(ids[0])
	d.isRefused("for its other card too", err, "", ids[3])
}

func (d *ownerDesk) keepsItsTask(when, id string, to cards.Task) {
	d.t.Helper()
	was := d.get(id)
	if _, err := d.Link(id, cards.Links{Task: &to}); !errors.Is(err, ErrBegun) || !strings.Contains(err.Error(), was.Task.ID) {
		d.t.Errorf("%s, tied to %q: %v", when, to.ID, err)
	}
	if c := d.get(id); c.Mode == nil || c.Task == nil || *c.Task != *was.Task || c.Column != was.Column {
		d.t.Errorf("%s, tied to %q: in %s with the mark %+v and the Task %+v", when, to.ID, c.Column, c.Mode, c.Task)
	}
}

func TestAnAgentTakesNoTaskFromAnOwnerAtWork(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	closed := noon
	d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: "feat-done", Status: kalfa.StatusClosed, ClosedAt: &closed})
	d.reread()
	task := *d.get(ids[0]).Task
	isKept := func(when string) {
		t.Helper()
		for _, to := range []cards.Task{{}, *d.get(ids[1]).Task, {ID: "feat-done"}, {ID: "feat-nothing"}} {
			d.keepsItsTask(when, ids[0], to)
		}
		d.looks()
		d.called(when, 2)
		d.held(when, ids[2], HoldWork, heldByWork)
	}
	isKept("while its owner works")
	d.sessions[0] = inState(d.sessions[0], agentstate.Status{State: agentstate.Waiting}, agentstate.Question{})
	isKept("while its owner asks")
	d.end("w1")
	d.reread()
	isKept("with its Task open and its session gone")
	if c, err := d.Link(ids[0], cards.Links{Task: &cards.Task{ID: task.ID}, PullRequest: new("https://github.com/harbor/app/pull/4")}); err != nil || *c.Task != task || c.Mode == nil || c.PullRequest == "" {
		t.Errorf("the same Task with a pull request: %+v, %v", c, err)
	}
}

func TestAWrongLinkIsTakenBack(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(4, "a berth")
	d.due()
	guided := d.inInbox("Open the gate")
	d.link(guided, d.get(ids[0]).Task.ID)
	if c := d.get(guided); c.Column != InWork {
		t.Fatalf("tied to a Task in work: %s", c.Column)
	}
	if c, err := d.Link(guided, cards.Links{Task: &cards.Task{}}); err != nil || c.Task != nil || c.Column != cards.Inbox {
		t.Errorf("a guided card: in %s with %+v, %v", c.Column, c.Task, err)
	}
	d.link(ids[3], "feat-nothing")
	if c, err := d.Link(ids[3], cards.Links{Task: &cards.Task{}}); err != nil || c.Task != nil {
		t.Errorf("a marked card with a Task that kalfa does not know: %+v, %v", c.Task, err)
	}
	d.looks()
	d.work("after both", ids[0], ids[1])
	d.called("after both", 2)
	d.held("after both", ids[2], HoldWork, heldByWork)
}

func TestAResultStaysUntilTheOperatorAnswersIt(t *testing.T) {
	d := newOwnerDesk(t)
	var ends []string
	for i, end := range []*kalfa.End{nil, stopped, {Is: kalfa.EndDesign, Page: "docs/form.md"}, nil, stopped} {
		ends = append(ends, d.ended(fmt.Sprintf("the map %d", i), fmt.Sprintf("map-%d", i), end))
	}
	next := d.shaped("a berth")
	d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: "feat-again", Status: kalfa.StatusOpen, StartedAt: at(9)})
	d.reread()
	for _, id := range ends {
		for _, to := range []cards.Task{{}, {ID: "feat-again"}, {ID: "feat-nothing"}} {
			d.keepsItsTask("with its result in For you", id, to)
		}
		if c := d.get(id); c.Column != ForYou || c.Work.Result == nil {
			t.Errorf("its result is not shown any more: %s, %+v", c.Column, c.Work)
		}
	}
	d.due()
	d.held("five results still wait", next, HoldEnds, heldByEnds)
	if len(d.calls) != 0 {
		t.Errorf("a sixth card started: %+v", d.calls)
	}
	if c, err := d.Link(ends[0], cards.Links{Task: &cards.Task{ID: "map-0"}, PullRequest: new("https://github.com/harbor/app/pull/4")}); err != nil || c.Column != ForYou || c.PullRequest == "" {
		t.Errorf("the same Task with a pull request: %+v, %v", c, err)
	}
	d.accept(ends[0])
	d.looks()
	d.inWork("once one is accepted", next, "w1")
}

func TestAResultThatIsNotReadYetKeepsItsTask(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.ended("the map", "map-one", nil)
	d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: "feat-again", Status: kalfa.StatusOpen, StartedAt: at(9)})
	d.overviewAnew()
	d.core()
	for _, to := range []cards.Task{{}, {ID: "feat-again"}} {
		d.keepsItsTask("before its result is read", id, to)
	}
}

func TestACardThatWasSentBackTakesOnlyItsNextTask(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.finish(ids[0], nil)
	d.keepsItsTask("before the Operator answers", ids[0], cards.Task{})
	d.home.clock = d.home.clock.Add(time.Minute)
	if _, err := d.SendBack(ids[0], "it squeaks", func(Card, string) (cards.Session, error) { return cards.Session{ID: "w1"}, nil }); err != nil {
		t.Fatal(err)
	}
	d.keepsItsTask("sent back", ids[0], cards.Task{})
	d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: "feat-again", Status: kalfa.StatusOpen, StartedAt: at(9)})
	d.reread()
	if c, err := d.Link(ids[0], cards.Links{Task: &cards.Task{ID: "feat-again"}}); err != nil || c.Task.ID != "feat-again" || c.Column != InWork || c.Mode == nil {
		t.Errorf("tied to its next Task: %+v, %v", c, err)
	}
	d.keepsItsTask("with its next Task", ids[0], cards.Task{})
}

func (d *ownerDesk) guidedByAnAgent(id string) {
	d.t.Helper()
	if c, err := d.Shape(id, cards.Shape{Mode: new("guided")}); err != nil || c.Mode != nil || c.Task == nil || c.Column != InWork {
		d.t.Fatalf("made guided by an agent: %+v, %v", c, err)
	}
}

func (d *ownerDesk) sentBack(id string) {
	d.t.Helper()
	d.home.clock = d.home.clock.Add(time.Minute)
	if _, err := d.SendBack(id, "it squeaks", func(Card, string) (cards.Session, error) { return cards.Session{ID: "w1"}, nil }); err != nil {
		d.t.Fatal(err)
	}
	d.home.clock = d.home.clock.Add(time.Minute)
}

func TestACardThatAnAgentMakesGuidedInWorkKeepsItsPlace(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.workWithGuided("before", ids[0], ids[1])
	d.Store.OnTell(d.g.Tell)
	d.guidedByAnAgent(ids[0])
	if told := d.lines["w1"]; len(told) != 1 || !strings.Contains(told[0].Text, "made this work guided") {
		t.Errorf("its owner is told %+v", told)
	}
	task := d.get(ids[0]).Task.ID
	isKept := func(when string) {
		t.Helper()
		d.looks()
		d.called(when, 2)
		d.held(when, ids[2], HoldWork, heldByWork)
		if _, err := d.Link(ids[0], cards.Links{Task: &cards.Task{}}); !errors.Is(err, ErrBegun) || !strings.Contains(err.Error(), task) {
			t.Errorf("%s, untied: %v", when, err)
		}
	}
	isKept("made guided")
	d.core()
	isKept("after a restart")
	d.finish(ids[0], nil)
	d.looks()
	d.called("once it has a result", 3)
	d.workWithGuided("once it has a result", ids[1], ids[2])
}

func TestACardMadeGuidedAfterItWasSentBackKeepsItsPlace(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.finish(ids[0], nil)
	d.sentBack(ids[0])
	d.guidedByAnAgent(ids[0])
	d.looks()
	d.held("with its closed Task", ids[2], HoldWork, heldByWork)
	d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: "feat-again", Status: kalfa.StatusOpen, StartedAt: at(9)})
	d.reread()
	d.link(ids[0], "feat-again")
	d.looks()
	d.held("with its next Task", ids[2], HoldWork, heldByWork)
	d.finish(ids[0], nil)
	d.looks()
	d.workWithGuided("once that has a result", ids[1], ids[2])
}

func TestAWaitOfACardMadeGuidedIsNotTakenBackWhileItsPlaceIsTaken(t *testing.T) {
	d := newOwnerDesk(t)
	a, b, x := d.placeGiven()
	d.guidedByAnAgent(a)
	_, err := d.Unwait(a)
	d.isRefused("made guided", err, x, b, x)
	d.looks()
	d.workWithGuided("after the refusal", b, x)
}

func TestAGuidedCardThatTheOperatorSendsBackTakesNoPlace(t *testing.T) {
	for who, guide := range map[string]func(d *ownerDesk, id string){
		"the Operator, with its result": func(d *ownerDesk, id string) {
			d.finish(id, stopped)
			if c, err := d.Guide(id); err != nil || c.Mode != nil || c.Column != ForYou {
				t.Fatalf("made guided in the window: %+v, %v", c, err)
			}
		},
		"an agent, in work": func(d *ownerDesk, id string) {
			d.guidedByAnAgent(id)
			d.finish(id, nil)
		},
	} {
		d := newOwnerDesk(t)
		ids := d.several(4, "a berth")
		d.due()
		guide(d, ids[0])
		d.looks()
		d.sentBack(ids[0])
		d.looks()
		d.workWithGuided("made guided by "+who, slices.Clone(ids[:3])...)
		d.held("made guided by "+who, ids[3], HoldWork, heldByWork)
		d.finish(ids[1], nil)
		d.looks()
		d.workWithGuided("made guided by "+who+", with one place free", ids[0], ids[2], ids[3])
	}
}

func TestAnUnreadTaskIsNotTakenAway(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.several(1, "a berth")[0]
	d.due()
	d.kalfa.tasks = nil
	d.overviewAnew()
	d.reread()
	if c := d.get(id); c.Work == nil || c.Work.Problem != "its Task is not read yet" {
		t.Fatalf("its work is %+v", c.Work)
	}
	d.keepsItsTask("before kalfa names its Task", id, cards.Task{})
}

func (d *ownerDesk) resultGuidedByAnAgent(id string) {
	d.t.Helper()
	if c, err := d.Shape(id, cards.Shape{Mode: new("guided")}); err != nil || c.Mode != nil || c.Column != ForYou || c.Work.Result == nil {
		d.t.Fatalf("a result made guided by an agent: %+v, %v", c, err)
	}
}

func (d *ownerDesk) fiveEnds() (ends []string) {
	d.t.Helper()
	for i := range 5 {
		ends = append(ends, d.ended(fmt.Sprintf("the map %d", i), fmt.Sprintf("map-%d", i), []*kalfa.End{nil, stopped}[i%2]))
	}
	return ends
}

func TestAResultThatAnAgentMakesGuidedStillCounts(t *testing.T) {
	d := newOwnerDesk(t)
	ends := d.fiveEnds()
	next := d.shaped("a berth")
	d.resultGuidedByAnAgent(ends[0])
	d.due()
	isKept := func(when string) {
		t.Helper()
		d.looks()
		d.called(when, 0)
		d.held(when, next, HoldEnds, heldByEnds)
		for _, to := range []cards.Task{{}, {ID: "feat-nothing"}} {
			if _, err := d.Link(ends[0], cards.Links{Task: &to}); !errors.Is(err, ErrBegun) || !strings.Contains(err.Error(), "map-0") {
				t.Errorf("%s, tied to %q: %v", when, to.ID, err)
			}
		}
		if c := d.get(ends[0]); c.Column != ForYou || c.Work.Result == nil || c.Task.ID != "map-0" {
			t.Errorf("%s: %s, %+v", when, c.Column, c.Work)
		}
	}
	isKept("made guided by an agent")
	d.core()
	d.reread()
	isKept("after a restart")
	d.accept(ends[0])
	d.looks()
	d.inWork("once it is accepted", next, "w1")
}

func TestAResultWhoseAnswerAnAgentTakesAwayStillCounts(t *testing.T) {
	d := newOwnerDesk(t)
	ends := d.fiveEnds()
	next := d.shaped("a berth")
	if err := d.Pause(true); err != nil {
		t.Fatal(err)
	}
	d.answer(ends[0], kalfa.ReplyGoOn, "Smaller.")
	d.resultGuidedByAnAgent(ends[0])
	if err := d.Pause(false); err != nil {
		t.Fatal(err)
	}
	d.due()
	d.called("with its answer gone", 0)
	d.held("with its answer gone", next, HoldEnds, heldByEnds)
}

func TestAResultThatTheOperatorTakesOutOfTheFiveCountsNoMore(t *testing.T) {
	for what, take := range map[string]func(d *ownerDesk, id string) error{
		"made guided in the window": func(d *ownerDesk, id string) error { return second(d.Guide(id)) },
		"made guided by both": func(d *ownerDesk, id string) error {
			d.resultGuidedByAnAgent(id)
			return second(d.Guide(id))
		},
		"put back": func(d *ownerDesk, id string) error {
			d.resultGuidedByAnAgent(id)
			_, _, err := d.Leave(id)
			return err
		},
		"sent back": func(d *ownerDesk, id string) error {
			d.resultGuidedByAnAgent(id)
			d.sentBack(id)
			return nil
		},
	} {
		d := newOwnerDesk(t)
		ends := d.fiveEnds()
		next := d.shaped("a berth")
		if err := take(d, ends[0]); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		d.due()
		d.called(what, 1)
		if d.calls[0].Note != next {
			t.Errorf("%s: %+v started", what, d.calls)
		}
		if c, err := d.Link(ends[0], cards.Links{Task: &cards.Task{}}); err != nil || c.Task != nil {
			t.Errorf("%s, untied: %+v, %v", what, c.Task, err)
		}
	}
}

func (d *ownerDesk) byKalfa(id string, change kalfa.Change) {
	d.t.Helper()
	if _, err := d.home.ApplyNotes(d.t.Context(), false, []kalfa.Change{change}); err != nil {
		d.t.Fatal(err)
	}
	d.sign(id)
	if err := d.Store.DropWait("", cards.Wait{}); err != nil {
		d.t.Fatal(err)
	}
}

func (d *ownerDesk) changedByKalfa(id string, set map[string]any) {
	d.t.Helper()
	d.byKalfa(id, kalfa.Change{"change": id, "set": set})
}

func (d *ownerDesk) guidedByKalfa(id string) {
	d.t.Helper()
	was := d.get(id)
	d.changedByKalfa(id, map[string]any{"mode": nil})
	if c := d.get(id); c.Mode != nil || c.Task == nil || *c.Task != *was.Task || c.Column != was.Column {
		d.t.Fatalf("made guided with kalfa: %+v", c)
	}
}

func TestACardThatKalfaMakesGuidedInWorkKeepsItsPlace(t *testing.T) {
	for when, guide := range map[string]func(d *ownerDesk, id string){
		"while the core runs": func(d *ownerDesk, id string) { d.guidedByKalfa(id) },
		"while the core is down": func(d *ownerDesk, id string) {
			d.home.edit(id, func(n map[string]any) { delete(n, "mode") })
			d.core()
		},
		"marked on another machine": func(d *ownerDesk, id string) {
			d.markIsOf(id, "laptop")
			d.guidedByKalfa(id)
		},
	} {
		t.Run(when, func(t *testing.T) {
			d := newOwnerDesk(t)
			ids := d.several(3, "a berth")
			d.due()
			d.workWithGuided("before", ids[0], ids[1])
			guide(d, ids[0])
			isKept := func(when string) {
				t.Helper()
				d.looks()
				d.called(when, 2)
				d.held(when, ids[2], HoldWork, heldByWork)
				if _, err := d.Link(ids[0], cards.Links{Task: &cards.Task{}}); !errors.Is(err, ErrBegun) {
					t.Errorf("%s, untied: %v", when, err)
				}
			}
			isKept("made guided")
			d.core()
			isKept("after a restart")
			d.finish(ids[0], nil)
			d.looks()
			d.called("once it has a result", 3)
			d.workWithGuided("once it has a result", ids[1], ids[2])
			if c := d.get(ids[0]); c.Column != ForYou || !c.Work.Result.Counted {
				t.Errorf("its result: in %s, %+v", c.Column, c.Work)
			}
		})
	}
}

func TestAResultThatKalfaMakesGuidedStillCounts(t *testing.T) {
	d := newOwnerDesk(t)
	ends := d.fiveEnds()
	next := d.shaped("a berth")
	d.guidedByKalfa(ends[0])
	d.due()
	d.called("made guided with kalfa", 0)
	d.held("made guided with kalfa", next, HoldEnds, heldByEnds)
	d.accept(ends[0])
	d.looks()
	d.inWork("once it is accepted", next, "w1")
}

func TestTheOperatorTakesACardInWorkOutOfTheCounts(t *testing.T) {
	inTheWindow := func(d *ownerDesk, id string) {
		if c := d.get(id); !c.Work.Counted {
			d.t.Errorf("in work, and it does not count: %+v", c.Work)
		}
		if c, err := d.Guide(id); err != nil || c.Mode != nil || c.Column != InWork || c.Work.Counted {
			d.t.Fatalf("made guided in the window: %+v, %+v, %v", c, c.Work, err)
		}
	}
	for how, guide := range map[string]func(d *ownerDesk, id string){
		"in the window": inTheWindow,
		"in the window, after kalfa": func(d *ownerDesk, id string) {
			d.guidedByKalfa(id)
			inTheWindow(d, id)
		},
		"in the window of another machine": func(d *ownerDesk, id string) {
			here := d.dir
			d.dir = t.TempDir()
			d.core()
			inTheWindow(d, id)
			d.dir = here
			d.core()
		},
	} {
		t.Run(how, func(t *testing.T) {
			d := newOwnerDesk(t)
			ids := d.several(3, "a berth")
			d.due()
			guide(d, ids[0])
			d.looks()
			d.called("made guided", 3)
			d.workWithGuided("made guided", slices.Clone(ids)...)
			if c, err := d.Link(ids[0], cards.Links{Task: &cards.Task{}}); err != nil || c.Task != nil {
				t.Errorf("untied: %+v, %v", c.Task, err)
			}
		})
	}
}

func TestAGuidedCardWithTheTaskOfAnAutonomousOneTakesNoPlace(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(1, "a berth")
	d.due()
	guided := d.inInbox("Open the gate")
	task := d.get(ids[0]).Task
	d.link(guided, task.ID)
	d.looks()
	if c, err := d.Link(guided, cards.Links{Task: &cards.Task{}}); err != nil || c.Task != nil {
		t.Errorf("a wrong link stays: %+v, %v", c.Task, err)
	}
}

func TestATaskThatKalfaTakesOffItsCardKeepsItsPlace(t *testing.T) {
	for how, take := range map[string]func(d *ownerDesk, id string){
		"untied": func(d *ownerDesk, id string) { d.changedByKalfa(id, map[string]any{"task": nil}) },
		"untied while the core is down": func(d *ownerDesk, id string) {
			d.home.edit(id, func(n map[string]any) { delete(n, "task"); delete(n, "mode") })
			d.core()
		},
		"made guided, then untied": func(d *ownerDesk, id string) {
			d.guidedByKalfa(id)
			d.changedByKalfa(id, map[string]any{"task": nil})
		},
		"tied to a closed Task": func(d *ownerDesk, id string) {
			closed := noon
			d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: "feat-done", Status: kalfa.StatusClosed, ClosedAt: &closed})
			d.changedByKalfa(id, map[string]any{"task": map[string]any{"id": "feat-done"}})
			d.overviewAnew()
			d.reread()
		},
		"closed":  func(d *ownerDesk, id string) { d.changedByKalfa(id, map[string]any{"state": "dropped"}) },
		"removed": func(d *ownerDesk, id string) { d.byKalfa(id, kalfa.Change{"remove": id}) },
	} {
		t.Run(how, func(t *testing.T) {
			d := newOwnerDesk(t)
			ids := d.several(3, "a berth")
			d.due()
			d.workWithGuided("before", ids[0], ids[1])
			task := *d.get(ids[0]).Task
			take(d, ids[0])
			if c, err := d.Store.Get(ids[0]); err == nil && c.Closed == nil && c.Task != nil && *c.Task == task {
				t.Fatalf("the card is still tied to %+v", task)
			}
			isKept := func(when string) {
				t.Helper()
				d.looks()
				d.called(when, 2)
				d.held(when, ids[2], HoldWork, heldByWork)
			}
			isKept("off its card")
			d.core()
			isKept("after a restart")
			d.end("w1")
			d.reread()
			isKept("with its session gone")
			d.finishTask(task.ID, nil)
			d.looks()
			if call := d.called("once it has a result", 3); call.Note != ids[2] {
				t.Errorf("%s started, want %s", call.Note, ids[2])
			}
			if ties := d.startsOf().Ties; slices.ContainsFunc(ties, func(o cards.Tie) bool { return o.Task == task }) {
				t.Errorf("its tie is still kept: %+v", ties)
			}
		})
	}
}

func TestACardThatKalfaTiesAgainCountsAsBefore(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	task := d.get(ids[0]).Task.ID
	d.changedByKalfa(ids[0], map[string]any{"task": nil})
	d.changedByKalfa(ids[0], map[string]any{"task": map[string]any{"id": task}})
	d.looks()
	d.workWithGuided("tied again", ids[0], ids[1])
	d.held("tied again", ids[2], HoldWork, heldByWork)
	if _, err := d.Link(ids[0], cards.Links{Task: &cards.Task{}}); !errors.Is(err, ErrBegun) {
		t.Errorf("untied with booster: %v", err)
	}
	d.finish(ids[0], nil)
	d.looks()
	d.called("once it has a result", 3)
	if c := d.get(ids[0]); c.Column != ForYou || !c.Work.Result.Counted {
		t.Errorf("its result: in %s, %+v", c.Column, c.Work)
	}
}

func TestAWaitIsNotTakenBackWhileATaskWithNoCardHasAPlace(t *testing.T) {
	d := newOwnerDesk(t)
	a, b, x := d.placeGiven()
	task := d.get(b).Task.ID
	d.changedByKalfa(b, map[string]any{"task": nil})
	d.looks()
	_, err := d.Unwait(a)
	d.isRefused("with a Task that has no card", err, x, task, x)
	d.finishTask(task, nil)
	if _, err := d.Unwait(a); err != nil {
		t.Errorf("once that Task has a result: %v", err)
	}
}

func TestWhatBoosterTakesOffACardKeepsNoPlace(t *testing.T) {
	for how, take := range map[string]func(d *ownerDesk, id string) error{
		"deleted in the window": func(d *ownerDesk, id string) error { return d.Delete(id) },
		"made guided in the window and untied": func(d *ownerDesk, id string) error {
			if _, err := d.Guide(id); err != nil {
				return err
			}
			return second(d.Link(id, cards.Links{Task: &cards.Task{}}))
		},
	} {
		t.Run(how, func(t *testing.T) {
			d := newOwnerDesk(t)
			ids := d.several(3, "a berth")
			d.due()
			if err := take(d, ids[0]); err != nil {
				t.Fatal(err)
			}
			d.looks()
			d.called(how, 3)
		})
	}
}
