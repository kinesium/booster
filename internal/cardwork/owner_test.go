package cardwork

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/ownstart"
	"github.com/stevetosak/booster/internal/session"
)

var errCutOff = errors.New("signal: killed")

const (
	cutBeforeTheTie = "before the tie"
	cutAfterTheTie  = "after the tie"
	cutAtTheEnd     = "after the session"
)

type ownerDesk struct {
	*autonomousDesk
	calls   []kalfa.OwnerStart
	refuses map[string]string
	cut     string
	started int
	causes  []ownstart.Cause
	keys    []string
}

func newOwnerDesk(t *testing.T) *ownerDesk {
	t.Helper()
	d := &ownerDesk{autonomousDesk: newAutonomousDesk(t), refuses: map[string]string{}}
	d.agents = []kalfa.Agent{{Name: "pilot", Starts: []string{kalfa.ModeGuided, kalfa.ModeAutonomous}}}
	d.startOwner = d.start
	d.core()
	return d
}

func (d *ownerDesk) tie(id, task string) {
	d.home.edit(id, func(n map[string]any) {
		n["task"] = map[string]any{"id": task}
		if mode, ok := n["mode"].(map[string]any); ok {
			n["mode"] = map[string]any{"is": mode["is"], "at": mode["at"], "machine": mode["machine"], "changed": mode["changed"]}
		}
	})
	d.sign(id)
}

func (d *ownerDesk) sign(id string) {
	dir := d.home.place("harbor").Dir
	if err := errors.Join(os.MkdirAll(dir, 0o700), os.WriteFile(filepath.Join(dir, id+".json"), []byte(strings.Repeat("x", d.home.writes)), 0o600)); err != nil {
		d.t.Fatal(err)
	}
}

func (d *ownerDesk) start(_ context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error) {
	cause, _ := d.starts.Cause(s.Key)
	d.causes, d.keys, s.Key = append(d.causes, cause), append(d.keys, s.Key), ""
	d.calls = append(d.calls, s)
	no := func(reason string) (kalfa.StartedOwner, error) {
		return kalfa.StartedOwner{}, &kalfa.Refusal{Reason: reason, Message: "kalfa says " + reason}
	}
	if reason := d.refuses[s.Branch+s.Name]; reason != "" {
		return no(reason)
	}
	if d.cut == cutBeforeTheTie {
		return kalfa.StartedOwner{}, errCutOff
	}
	note := d.home.notes[s.Note]
	if note == nil || note["state"] != "ready" && note["mode"] == nil {
		return no("not-ready")
	}
	task := strings.ReplaceAll(s.Branch+s.Name, "/", "-")
	i := slices.IndexFunc(d.kalfa.tasks, func(t kalfa.Task) bool { return t.ID == task })
	if i < 0 {
		d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: task, Status: kalfa.StatusOpen, StartedAt: at(len(d.calls))})
		i = len(d.kalfa.tasks) - 1
		d.tie(s.Note, task)
	}
	if d.cut == cutAfterTheTie {
		return kalfa.StartedOwner{}, errCutOff
	}
	how := "here"
	if has := d.kalfa.tasks[i].Session; has == nil || !d.lives(has.ID) {
		how = "started"
		d.started++
		id := fmt.Sprintf("w%d", d.started)
		d.sessions = append(d.sessions, session.Info{ID: id, Title: "the owner", Kind: session.KindClaude, Dir: "/src/harbor", KalfaAgent: "pilot", KalfaRole: s.Role, Started: noon})
		d.kalfa.tasks[i].Session = &kalfa.HostSession{Host: kalfa.HostBooster, ID: id}
	}
	if d.cut == cutAtTheEnd {
		return kalfa.StartedOwner{}, errCutOff
	}
	return kalfa.StartedOwner{Note: s.Note, Task: task, Role: s.Role, How: how, Session: *d.kalfa.tasks[i].Session}, nil
}

func (d *ownerDesk) looks() {
	d.t.Helper()
	d.untilItEnds()
	for d.look(); d.g.calling != ""; d.look() {
		d.untilItEnds()
	}
	d.reread()
}

func (d *ownerDesk) untilItEnds() {
	d.t.Helper()
	if d.g.calling == "" {
		return
	}
	select {
	case o := <-d.g.outcomes:
		d.g.outcomes <- o
	case <-time.After(5 * time.Second):
		d.t.Fatal("the start of an owner does not end")
	}
}

func (d *ownerDesk) titled(title string) string {
	d.t.Helper()
	id := d.inInbox(title)
	d.place(id, cards.Ready)
	return id
}

func (d *ownerDesk) inInbox(title string) string {
	d.t.Helper()
	c, err := d.Add(cards.Draft{Project: "harbor", Text: "the words of the Operator"})
	if err != nil {
		d.t.Fatal(err)
	}
	if _, err := d.Shape(c.ID, cards.Shape{Title: &title}); err != nil {
		d.t.Fatal(err)
	}
	return c.ID
}

func (d *ownerDesk) inWork(when, id, by string) Card {
	d.t.Helper()
	c := d.get(id)
	if c.Column != InWork || c.Work == nil || c.Work.Session != by || c.Start != nil {
		d.t.Errorf("%s: in %s, %s", when, c.Column, jsonOf(d.t, c.Work))
	}
	return c
}

func (d *ownerDesk) noTurnInAMain(when string) {
	d.t.Helper()
	if d.opened != 0 || len(d.lines) != 0 {
		d.t.Errorf("%s: %d main sessions started, and in the lines waits %v", when, d.opened, d.lines)
	}
}

func (d *ownerDesk) called(when string, want int) kalfa.OwnerStart {
	d.t.Helper()
	if len(d.calls) != want {
		d.t.Fatalf("%s: %d calls of kalfa, want %d: %+v", when, len(d.calls), want, d.calls)
	}
	if want == 0 {
		return kalfa.OwnerStart{}
	}
	return d.calls[want-1]
}

func TestAReadyCardGetsAnOwner(t *testing.T) {
	d := newOwnerDesk(t)
	d.desk.start("m", "pilot")
	id := d.titled("Name the gate in the mail")
	d.looks()
	call := d.called("after the move", 1)
	if call.Note != id || call.Role != kalfa.RoleWorker || call.Branch != "feat/name-the-gate-in-the-mail" || call.Name != "" || call.Starter != "" {
		t.Errorf("the call: %+v", call)
	}
	if !strings.Contains(call.Text, "booster card wait -for <the other card> -reason \"<why>\" "+id) {
		t.Errorf("the text does not say how the owner waits: %s", call.Text)
	}
	c := d.inWork("with its owner", id, "w1")
	if c.Task.ID != "feat-name-the-gate-in-the-mail" {
		t.Errorf("tied to %+v", c.Task)
	}
	d.noTurnInAMain("after the start")
	d.looks()
	d.core()
	d.looks()
	d.called("after more looks and another core", 1)
}

func TestTheStartOfAnOwnerSaysWhatTheOperatorDid(t *testing.T) {
	d := newOwnerDesk(t)
	readied := d.titled("Name the gate in the mail")
	d.looks()
	marked := d.shaped("Paint the gate")
	d.later(StartAfter)
	d.looks()
	d.called("after a move and a mark", 2)
	if want := []ownstart.Cause{{Act: ownstart.Readied, Card: readied}, {Act: ownstart.Marked, Card: marked}}; !slices.Equal(d.causes, want) {
		t.Errorf("got  %+v\nwant %+v", d.causes, want)
	}
	for _, key := range d.keys {
		if cause, ok := d.starts.Cause(key); ok || key == "" {
			t.Errorf("the key %q holds after its run: %+v", key, cause)
		}
	}
}

func (d *ownerDesk) fromReport(id string) cards.StartedFrom {
	d.t.Helper()
	from := cards.StartedFrom{Report: "r1", Session: "talk"}
	if _, err := d.Place(id, cards.Place{Column: new(cards.Ready), From: &from}); err != nil {
		d.t.Fatal(err)
	}
	return from
}

func TestTheStarterIsTheSessionOfTheReport(t *testing.T) {
	d := newOwnerDesk(t)
	c, err := d.Add(cards.Draft{Project: "harbor", Text: "paint the gate"})
	if err != nil {
		t.Fatal(err)
	}
	from := d.fromReport(c.ID)
	d.core()
	d.looks()
	if call := d.called("from a report", 1); call.Starter != "talk" {
		t.Errorf("the starter: %q", call.Starter)
	}
	if got := d.startsOf().From[c.ID]; got != from {
		t.Errorf("where it came from, once it is in work: %+v", got)
	}

	d.home.clock = d.home.clock.Add(time.Minute)
	other := d.ready("harbor", "one from the Board")
	d.looks()
	if call := d.called("from the Board", 2); call.Note != other || call.Starter != "" {
		t.Errorf("the call: %+v", call)
	}
}

func TestTheNameOfTheWork(t *testing.T) {
	plan := &cards.Joined{Plan: true, How: cards.ByTopic}
	for _, c := range []struct {
		what string
		card cards.Card
		took int
		want cards.Call
	}{
		{"a title of an agent", cards.Card{Title: "Find a boat, by its name!"}, 0, cards.Call{Owner: "worker", Branch: "feat/find-a-boat-by-its-name"}},
		{"a small one", cards.Card{Title: "Find a boat", Kind: "small"}, 0, cards.Call{Owner: "worker", Branch: "fix/find-a-boat"}},
		{"research", cards.Card{Title: "Find a boat", Kind: "research"}, 0, cards.Call{Owner: "worker", Name: "find-a-boat"}},
		{"several parts", cards.Card{Title: "Find a boat", Owner: "orchestrator"}, 0, cards.Call{Owner: "orchestrator", Name: "find-a-boat"}},
		{"a topic as one Plan", cards.Card{Title: "Boats", Joined: plan}, 0, cards.Call{Owner: "orchestrator", Name: "boats"}},
		{"a Plan that an agent gives to a worker", cards.Card{Title: "Boats", Joined: plan, Owner: "worker"}, 0, cards.Call{Owner: "worker", Branch: "feat/boats"}},
		{"an owner of a newer booster", cards.Card{Title: "Boats", Owner: "fleet"}, 0, cards.Call{Owner: "worker", Branch: "feat/boats"}},
		{"the Operator's own title", cards.Card{Title: "Call Ana", Yours: []cards.Part{cards.PartTitle}}, 0, cards.Call{Owner: "worker", Branch: "feat/card-c1"}},
		{"no title", cards.Card{}, 0, cards.Call{Owner: "worker", Branch: "feat/card-c1"}},
		{"another alphabet", cards.Card{Title: "Најди брод"}, 0, cards.Call{Owner: "worker", Branch: "feat/card-c1"}},
		{"a number first", cards.Card{Title: "3 boats"}, 0, cards.Call{Owner: "worker", Branch: "feat/card-c1"}},
		{"a long title", cards.Card{Title: "Find every boat by the name that its owner gave"}, 0, cards.Call{Owner: "worker", Branch: "feat/find-every-boat-by-the-name-that-its"}},
		{"a name that is taken", cards.Card{Title: "Boats"}, 1, cards.Call{Owner: "worker", Branch: "feat/boats-2"}},
		{"the next Task", cards.Card{Title: "Boats", Task: &cards.Task{ID: "feat-boats"}}, 0, cards.Call{Owner: "worker", Branch: "feat/boats-2", After: "feat-boats"}},
	} {
		c.card.ID = "c1"
		g := &Giver{renamed: map[string]int{"c1": c.took}}
		if got := g.callFor(c.card, cards.Starts{}); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.what, got, c.want)
		}
	}
}

func TestAStartThatWasCutOffGoesOnOnce(t *testing.T) {
	for _, cut := range []string{cutBeforeTheTie, cutAfterTheTie, cutAtTheEnd} {
		for _, isMarked := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, marked %v", cut, isMarked), func(t *testing.T) {
				d := newOwnerDesk(t)
				id, starter := "", ""
				if isMarked {
					id = d.shaped("find a boat")
					d.home.clock = d.home.clock.Add(StartAfter)
				} else {
					id = d.inInbox("Find a boat")
					starter = d.fromReport(id).Session
				}
				d.cut = cut
				d.look()
				first := <-d.g.outcomes
				if first.err == nil {
					t.Fatal("the start was not cut off")
				}
				d.g.Stop()
				d.cut = ""
				d.core()
				d.looks()
				if len(d.calls) != 2 || d.calls[0] != d.calls[1] || d.calls[1].Starter != starter {
					t.Fatalf("the calls: %+v", d.calls)
				}
				if len(d.kalfa.tasks) != 1 || d.started != 1 {
					t.Errorf("%d Tasks and %d sessions", len(d.kalfa.tasks), d.started)
				}
				d.inWork("after the next core", id, "w1")
				d.noTurnInAMain("after the next core")
				d.looks()
				d.core()
				d.looks()
				d.called("at the end", 2)
			})
		}
	}
}

func (d *ownerDesk) seesTheTie(id string) {
	d.t.Helper()
	ctx, cancel := context.WithCancel(d.t.Context())
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		d.Store.Run(ctx)
	}()
	d.Store.Look()
	within(d.t, 5*time.Second, "the card has its Task", func() bool { c, err := d.Store.Get(id); return err == nil && c.Task != nil })
	cancel()
	<-ended
}

func TestAStartThatEndsAtTheLimitGoesOn(t *testing.T) {
	for _, cut := range []string{cutBeforeTheTie, cutAfterTheTie, cutAtTheEnd} {
		t.Run(cut, func(t *testing.T) {
			d := newOwnerDesk(t)
			id := d.inInbox("Find a boat")
			starter := d.fromReport(id).Session
			d.cut = cut
			d.look()
			d.untilItEnds()
			d.cut = ""
			if cut != cutBeforeTheTie {
				d.seesTheTie(id)
			}
			d.looks()
			if cut == cutBeforeTheTie {
				d.says("until a sign", id, "not started: "+errCutOff.Error())
				d.called("with no sign", 1)
				d.desk.start("s1", "other")
				d.looks()
			}
			if again := d.called("then", 2); again != d.calls[0] || again.Starter != starter {
				t.Errorf("the calls: %+v", d.calls)
			}
			if len(d.kalfa.tasks) != 1 || d.started != 1 {
				t.Errorf("%d Tasks and %d sessions", len(d.kalfa.tasks), d.started)
			}
			d.inWork("then", id, "w1")
			d.noTurnInAMain("then")
		})
	}
}

func TestAStartThatFailedAfterTheTieIsGivenAgain(t *testing.T) {
	for _, isTieRead := range []bool{false, true} {
		t.Run(fmt.Sprintf("the tie is read %v", isTieRead), func(t *testing.T) {
			d := newOwnerDesk(t)
			release := make(chan struct{}, 2)
			release <- struct{}{}
			release <- struct{}{}
			d.startOwner = func(ctx context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error) {
				<-release
				return d.start(ctx, s)
			}
			d.core()
			id := d.titled("Find a boat")
			d.cut = cutAfterTheTie
			d.looks()
			calls := 1
			if isTieRead {
				d.seesTheTie(id)
				d.looks()
				calls = 2
				if c := d.get(id); c.Column != InWork || c.Work.Problem != errCutOff.Error() || c.Work.Starting || !c.Work.LacksOwner {
					t.Fatalf("after the second cut: in %s, %s", c.Column, jsonOf(t, c.Work))
				}
			} else {
				d.says("after the cut", id, "not started: "+errCutOff.Error())
			}
			d.looks()
			d.called("with no sign", calls)

			for len(release) > 0 {
				<-release
			}
			d.cut = ""
			if _, err := d.GiveAgain(id); err != nil {
				t.Fatalf("given again: %v", err)
			}
			d.look()
			if _, err := d.GiveAgain(id); !errors.Is(err, cards.ErrOnItsWay) {
				t.Errorf("given again while its owner starts: %v", err)
			}
			if c := d.get(id); c.Work != nil && c.Work.LacksOwner {
				t.Errorf("while its owner starts: %s", jsonOf(t, c.Work))
			}
			release <- struct{}{}
			d.looks()
			if again := d.called("given again", calls+1); again != d.calls[0] {
				t.Errorf("the calls: %+v", d.calls)
			}
			if len(d.kalfa.tasks) != 1 || d.started != 1 {
				t.Errorf("%d Tasks and %d sessions", len(d.kalfa.tasks), d.started)
			}
			d.inWork("then", id, "w1")
			if _, err := d.GiveAgain(id); !errors.Is(err, cards.ErrNotReady) {
				t.Errorf("given again with its owner at work: %v", err)
			}
			if c := d.get(id); c.Work.LacksOwner {
				t.Errorf("with its owner at work: %s", jsonOf(t, c.Work))
			}
			d.looks()
			d.called("at the end", calls+1)
		})
	}
}

func TestARefusalThatLasts(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.titled("Find a boat")
	d.refuses["feat/find-a-boat"] = "not-in-booster"
	d.looks()
	d.says("after the refusal", id, "not started: kalfa says not-in-booster")
	d.looks()
	d.desk.start("m", "pilot")
	d.looks()
	d.called("with no change of the card or the registry", 1)

	delete(d.refuses, "feat/find-a-boat")
	d.agents = []kalfa.Agent{{Name: "pilot", Systems: []string{"the harbor"}, Starts: d.agents[0].Starts}}
	d.looks()
	d.called("after a change of the registry", 2)
	d.inWork("then", id, "w1")
	d.waiting("the main session", "m", 0)
}

func TestARefusalThatPasses(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.titled("Find a boat")
	d.refuses["feat/find-a-boat"] = "busy"
	d.looks()
	d.looks()
	d.says("after the first", id, "not started: kalfa says busy")
	d.called("with no sign", 1)
	for i := range 5 {
		d.desk.start(fmt.Sprintf("s%d", i), "other")
		d.looks()
	}
	d.called("after five signs", mostTries)

	if _, err := d.GiveAgain(id); err != nil {
		t.Fatal(err)
	}
	delete(d.refuses, "feat/find-a-boat")
	d.looks()
	if again := d.called("given again", mostTries+1); again.Branch != "feat/find-a-boat" {
		t.Errorf("another name: %+v", again)
	}
	d.inWork("then", id, "w1")
}

func TestANameThatIsTaken(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.titled("Find a boat")
	d.refuses["feat/find-a-boat"], d.refuses["feat/find-a-boat-2"] = kalfa.RefusedNameTaken, kalfa.RefusedNameTaken
	d.looks()
	d.looks()
	d.looks()
	if last := d.called("with two names taken", 3); last.Branch != "feat/find-a-boat-3" {
		t.Errorf("the name: %+v", last)
	}
	d.inWork("then", id, "w1")
}

func TestOneStartAtATime(t *testing.T) {
	d := newOwnerDesk(t)
	release := make(chan struct{})
	d.startOwner = func(ctx context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error) {
		<-release
		return d.start(ctx, s)
	}
	d.core()
	a, b, c := d.titled("One"), d.titled("Two"), d.titled("Three")
	d.look()
	d.look()
	d.says("the first", a, "its owner starts")
	d.says("the second", b, "its owner starts after the one before it")
	d.says("the third", c, "its owner starts after the 2 before it")
	close(release)
	d.looks()
	d.called("then", 3)
	for i, id := range []string{a, b, c} {
		if d.calls[i].Note != id {
			t.Errorf("call %d is of %s", i, d.calls[i].Note)
		}
	}
	d.noTurnInAMain("after three")
}

func TestAYesThatIsGoneDuringTheStart(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.titled("Find a boat")
	hold, release := make(chan struct{}), make(chan struct{})
	d.startOwner = func(ctx context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error) {
		close(hold)
		<-release
		return d.start(ctx, s)
	}
	d.core()
	d.look()
	<-hold
	d.place(id, cards.Inbox)
	close(release)
	d.looks()
	if c := d.get(id); c.Column != cards.Inbox || c.Start != nil || d.started != 0 {
		t.Errorf("in %s with %+v, %d sessions", c.Column, c.Start, d.started)
	}
	if _, given := d.startsOf().Given[id]; given {
		t.Error("the start is still written down")
	}
}

func TestAMarkedCardStartsItsOwnerAtItsTime(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.shaped("find a boat")
	d.looks()
	d.called("before its time", 0)
	d.home.clock = d.home.clock.Add(StartAfter)
	guided := d.titled("Paint the gate")
	d.looks()
	d.called("at its time", 2)
	if d.calls[0].Note != id || d.calls[0].Branch != "fix/card-"+id || d.calls[1].Note != guided {
		t.Errorf("the calls: %+v", d.calls)
	}
	d.inWork("then", id, "w1")
	d.noTurnInAMain("after both")
}

func TestARefusalOfAMarkedCardStaysOnIt(t *testing.T) {
	d := newOwnerDesk(t)
	id := d.shaped("find a boat")
	d.refuses["fix/card-"+id] = "project-closed"
	d.home.clock = d.home.clock.Add(StartAfter)
	d.looks()
	d.says("after the refusal", id, "not started: kalfa says project-closed")
	d.core()
	d.agents = nil
	d.looks()
	d.says("with the next core", id, "not started: kalfa says project-closed")
	d.called("after all", 1)
}

func TestTheOlderWaysStay(t *testing.T) {
	d := newOwnerDesk(t)
	d.agents = []kalfa.Agent{{Name: "pilot", Starts: []string{kalfa.ModeAutonomous}}}
	id := d.titled("Find a boat")
	d.looks()
	d.called("with no sign for guided cards", 0)
	d.says("then", id, "waits for its turn in session m1")

	plain := newDesk(t)
	plain.agents = []kalfa.Agent{{Name: "pilot", Starts: []string{kalfa.ModeGuided}}}
	plain.startOwner = func(context.Context, kalfa.OwnerStart) (kalfa.StartedOwner, error) {
		t.Error("a card that is no Note is given to kalfa")
		return kalfa.StartedOwner{}, errCutOff
	}
	plain.giver()
	other := plain.ready("harbor", "open the gate")
	plain.look()
	plain.says("a card that is no Note", other, "waits for its turn in session m1")
}

func (d *ownerDesk) waits(id, other string) Card {
	d.t.Helper()
	c, err := d.Wait(id, other, "both change the gate")
	if err != nil {
		d.t.Fatal(err)
	}
	return c
}

func TestAnOwnerWaitsAndIsWokenOnce(t *testing.T) {
	for _, stops := range []bool{false, true} {
		t.Run(fmt.Sprintf("another core in between %v", stops), func(t *testing.T) {
			d := newOwnerDesk(t)
			first, second := d.titled("Move the gate"), d.titled("Paint the gate")
			d.looks()
			d.waits(second, first)
			c := d.inWork("while it waits", second, "w2")
			if w := c.Work.Waits; w == nil || w.For != first || w.ForName != "Move the gate" || w.Reason != "both change the gate" || w.Over {
				t.Fatalf("what the card says: %+v", w)
			}
			if _, err := d.Wait(first, second, "the other way round"); !errors.Is(err, cards.ErrInvalid) {
				t.Errorf("the two wait for each other: %v", err)
			}
			if _, err := d.Wait(first, "task:harbor:feat-paint-the-gate", "by its Task"); !errors.Is(err, cards.ErrInvalid) {
				t.Errorf("the two wait for each other, by the Task: %v", err)
			}
			d.looks()
			d.waiting("before the end", "w2", 0)

			d.kalfa.close["feat-move-the-gate"] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — it moved"}}
			d.kalfa.tasks[0].Status, d.kalfa.tasks[0].ClosedAt = kalfa.StatusClosed, at(30)
			d.reread()
			d.looks()
			if stops {
				d.core()
			}
			d.looks()
			d.waiting("after the end", "w2", 1)
			if text := d.take("w2", !stops); !strings.Contains(text, "booster card show "+first) {
				t.Errorf("the prompt: %s", text)
			}
			d.looks()
			d.looks()
			d.waiting("after it was told", "w2", 0)
			if w := d.inWork("then", second, "w2").Work.Waits; w != nil {
				t.Errorf("it still waits: %+v", w)
			}
			d.called("no card starts again", 2)
		})
	}
}

func TestAnOwnerWithNoSessionIsToldLater(t *testing.T) {
	d := newOwnerDesk(t)
	first, second := d.titled("Move the gate"), d.titled("Paint the gate")
	d.looks()
	d.waits(second, first)
	d.end("w2")
	if _, err := d.Close(first, cards.Closing{How: cards.ByHand}); err == nil {
		t.Fatal("a card in work was closed by hand")
	}
	d.kalfa.close["feat-move-the-gate"] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — it moved"}}
	d.kalfa.tasks[0].Status, d.kalfa.tasks[0].ClosedAt = kalfa.StatusClosed, at(30)
	d.reread()
	d.looks()
	d.looks()
	if w := d.get(second).Work.Waits; w == nil || !w.Over {
		t.Errorf("with no session to tell: %+v", w)
	}
	d.sessions = append(d.sessions, session.Info{ID: "w9", Kind: session.KindClaude, Dir: "/src/harbor", KalfaAgent: "pilot", KalfaRole: kalfa.RoleWorker, Started: noon})
	d.kalfa.tasks[1].Session.ID = "w9"
	d.reread()
	d.looks()
	d.waiting("the next one that works on the Task", "w9", 1)
}

func TestAnOwnerTakesItsWaitBack(t *testing.T) {
	d := newOwnerDesk(t)
	first, second := d.titled("Move the gate"), d.titled("Paint the gate")
	d.looks()
	d.waits(second, first)
	if c, err := d.Unwait(second); err != nil || c.Work.Waits != nil {
		t.Errorf("%+v, %v", c.Work, err)
	}
	d.waits(second, first)
	d.kalfa.close["feat-paint-the-gate"] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — it is red"}}
	d.kalfa.tasks[1].Status, d.kalfa.tasks[1].ClosedAt = kalfa.StatusClosed, at(30)
	d.reread()
	d.looks()
	if waits := d.startsOf().Waits; len(waits) != 0 {
		t.Errorf("its Task is closed, and it still waits: %+v", waits)
	}
	if _, err := d.Wait(second, first, "too late"); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("a card whose Task is closed waits: %v", err)
	}
}

func TestTheOwnerOfARawCardGivesItATitle(t *testing.T) {
	d := newOwnerDesk(t)
	d.titled("Move the gate")
	d.looks()
	if text := d.called("a card with a title", 1).Text; strings.Contains(text, "-title") {
		t.Errorf("the owner of a card with a title is asked for one: %s", text)
	}
	raw := d.titled("")
	d.looks()
	text := d.called("a raw card", 2).Text
	asks, looks := strings.Index(text, `booster card shape -title "<what it is>" `+raw), strings.Index(text, "Look before you change a file")
	if asks < 0 || looks < asks {
		t.Errorf("the order of the text: %d, %d: %s", asks, looks, text)
	}
	owner := *d.kalfa.tasks[1].Session
	title := "Oil the hinge of the gate"
	if _, err := d.Shape(raw, cards.Shape{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if names := d.WorkNames(d.sessions, d.projects); names[owner.ID] != title {
		t.Errorf("the work of the owner is called %q", names[owner.ID])
	}
}

func TestTheTextOfAnOwner(t *testing.T) {
	d := newOwnerDesk(t)
	first := d.titled("Move the gate")
	d.looks()
	second := d.titled("Paint the gate")
	d.waits(second, first)
	d.looks()
	d.called("while the second waits in Ready", 1)
	d.kalfa.close["feat-move-the-gate"] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — it moved"}}
	d.kalfa.tasks[0].Status, d.kalfa.tasks[0].ClosedAt = kalfa.StatusClosed, at(30)
	d.reread()
	d.looks()
	d.looks()
	text := d.called("after the first", 2).Text
	wait, next, came := strings.Index(text, "booster card wait -for"), strings.Index(text, "planner task close --next-card <its id>"), strings.Index(text, "The card waited for "+first)
	if wait < 0 || next < wait || came < next || came > 4000 {
		t.Errorf("the order of the text: %d, %d, %d: %s", wait, next, came, text)
	}
	long := clipped(strings.Repeat("a🚤", mostText), "c1")
	if !strings.HasSuffix(long, "… booster card show c1 has the rest.") || len([]rune(long)) > 32_000 {
		t.Errorf("a long text has %d characters and ends with %q", len([]rune(long)), long[len(long)-40:])
	}
}
