package cardwork

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

var stopped = &kalfa.End{Is: kalfa.EndStopped, For: "payment"}

func (d *autonomousDesk) ended(text, task string, end *kalfa.End) string {
	d.t.Helper()
	id := d.shaped(text)
	d.close(id, task, end)
	return id
}

func (d *autonomousDesk) close(id, task string, end *kalfa.End) {
	d.t.Helper()
	at := d.home.clock
	d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: task, Status: kalfa.StatusClosed, ClosedAt: &at, Mode: kalfa.ModeAutonomous, End: end, Branch: "feat/" + task})
	d.kalfa.close[task] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — PR #4"}}
	if d.kalfa.briefs == nil {
		d.kalfa.briefs = map[string]*kalfa.Brief{}
	}
	d.kalfa.briefs[task] = &kalfa.Brief{Changed: "What " + task + " changed."}
	d.task(id, task)
	d.overviewAnew()
	d.reread()
}

func (d *autonomousDesk) answer(id, is, text string) Card {
	d.t.Helper()
	c, err := d.Reply(id, Answer{Is: is, Text: text})
	if err != nil {
		d.t.Fatal(err)
	}
	return c
}

func (d *autonomousDesk) next(want string) string {
	d.t.Helper()
	d.look()
	got := d.take("m1", true)
	if !strings.Contains(got, "The card "+want+",") {
		d.t.Errorf("the next one is not %s:\n%s", want, got)
	}
	return got
}

func TestAnAnswerGoesBeforeEveryNewCard(t *testing.T) {
	for _, one := range []struct {
		is, text string
		end      *kalfa.End
		says     string
	}{
		{kalfa.ReplyGoOn, "A switch in place of the link.", nil, "It goes on with their words in a new Task"},
		{kalfa.ReplyGoOn, "Yes, take it.", stopped, "It goes on with their words in a new Task"},
		{kalfa.ReplyUndo, "It broke the search.", nil, "They want its work undone"},
	} {
		d := newAutonomousDesk(t)
		id := d.ended("the map", "map-one", one.end)
		marked, ready := d.shaped("a line for each month"), d.ready("harbor", "open the gate")
		d.home.clock = d.home.clock.Add(StartAfter)
		c := d.answer(id, one.is, one.text)
		if c.Column != InWork || c.Work.Result != nil || c.Reply == nil || c.Reply.Text != one.text || c.Reply.Task != "map-one" {
			t.Fatalf("%s: once it is answered: %s, %+v, %+v", one.is, c.Column, c.Work, c.Reply)
		}
		d.says("before the look", id, "goes to its Agent now")
		got := d.next(id)
		for _, want := range []string{"map-one", one.says, "The Operator's answer, of", one.text, "kalfa agents worker --note " + id + " --branch", "no --base", "booster card refused"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: the prompt has no %q:\n%s", one.is, want, got)
			}
		}
		if strings.Contains(got, "["+one.is) {
			t.Errorf("the prompt shows the line that kalfa knows the answer by:\n%s", got)
		}
		d.next(marked)
		d.next(ready)

		d.task(id, "map-two")
		d.look()
		d.core()
		d.later(time.Hour)
		d.waiting("with its next Task", "m1", 0)
		if c := d.get(id); c.Reply != nil || c.Start != nil {
			t.Errorf("%s: with its next Task: %+v, %+v", one.is, c.Reply, c.Start)
		}
	}
}

func TestANeedOfAYesIsNoReasonToLeaveACard(t *testing.T) {
	d := newAutonomousDesk(t)
	marked, answered, undone := d.shaped("the paid tiles"), d.ended("the map", "map-one", stopped), d.ended("the tide", "tide-one", nil)
	guided := d.ready("harbor", "open the gate")
	d.answer(answered, kalfa.ReplyGoOn, "Yes, take it.")
	d.answer(undone, kalfa.ReplyUndo, "")
	const (
		yeses = "a payment, a change of infrastructure, an install, a secret"
		stays = "is no reason to leave the card, also when the repository shows it before the start: start its session all the same."
		stops = "stops there by itself and brings the question to the card"
		only  = "Only a refusal of kalfa goes there"
		takes = "also where they say yes to one of these: " + yeses
	)
	for id, takesPayment := range map[string]bool{marked: false, answered: true, undone: true} {
		got := d.startPrompt(d.get(id).Card)
		for _, want := range []string{yeses, stays, stops, only, "kalfa agents worker --note " + id, "-reason \"<the words of kalfa>\" " + id} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: the prompt has no %q:\n%s", id, want, got)
			}
		}
		if strings.Contains(got, takes) != takesPayment || strings.Contains(got, "worked without") || strings.Contains(got, "%!") {
			t.Errorf("%s: what the yes is for:\n%s", id, got)
		}
	}
	if got := d.startPrompt(d.get(guided).Card); strings.Contains(got, stays) || strings.Contains(got, only) {
		t.Errorf("a guided card has the words of an autonomous one:\n%s", got)
	}
}

func TestAnAgentLeavesTheWordsThatWereAnswered(t *testing.T) {
	d := newAutonomousDesk(t)
	marked := d.shaped("the paid tiles")
	id := d.ended("the map", "map-one", stopped)
	words := map[string]cards.Shape{"title": {Title: new("Other")}, "goal": {Goal: new("Other")}, "Done when": {DoneWhen: new("Other")}, "kind": {Kind: new("research")}, "goal, with the mark": {Goal: new("Other"), Mode: new("guided")}}
	for what, sh := range words {
		if _, err := d.Shape(marked, sh); err != nil {
			t.Errorf("the %s of a card in its fifteen minutes: %v", what, err)
		}
	}
	d.answer(id, kalfa.ReplyGoOn, "Yes.")
	before := d.get(id)
	refused := func(when string) {
		t.Helper()
		for what, sh := range words {
			if _, err := d.Shape(id, sh); !errors.Is(err, cards.ErrAnswered) {
				t.Errorf("%s, the %s: %v", when, what, err)
			}
		}
		if c := d.get(id); c.Title != before.Title || c.Goal != before.Goal || c.DoneWhen != before.DoneWhen || c.Kind != before.Kind || c.Mode == nil || c.Reply == nil {
			t.Errorf("%s: %+v", when, c.Card)
		}
	}
	refused("answered")
	d.look()
	refused("in the line")
	if got := d.next(id); !strings.Contains(got, "Goal: "+before.Goal) {
		t.Errorf("its next Task has another goal:\n%s", got)
	}
	d.look()
	refused("given to its agent")
	d.task(id, "map-two")
	if _, err := d.Shape(id, cards.Shape{Goal: new("Other")}); err != nil {
		t.Errorf("once its next Task has started: %v", err)
	}
}

func TestANewCardStepsBackBehindAnAnswer(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.ended("the map", "map-one", nil)
	ready := d.ready("harbor", "open the gate")
	d.look()
	d.waiting("the new card is in the line", "m1", 1)
	d.answer(id, kalfa.ReplyGoOn, "Smaller.")
	d.look()
	d.waiting("only one stands in the line", "m1", 1)
	d.says("the new one", ready, "goes to its Agent after the card before it")
	d.next(id)
	d.next(ready)
}

func TestAnAnswerOutlivesACoreAndIsGivenOnce(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.ended("the map", "map-one", nil)
	d.answer(id, kalfa.ReplyGoOn, "Smaller.")
	d.core()
	d.look()
	d.waiting("after a stop before it was given", "m1", 1)
	d.core()
	d.look()
	d.waiting("after a stop while it waits in the line", "m1", 1)
	d.take("m1", true)
	d.look()
	d.core()
	d.later(time.Hour)
	d.waiting("after a stop once the agent has it", "m1", 0)
	d.says("the agent has it", id, "given to session m1")
}

func TestKalfaRefusesTheNextTask(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.ended("the map", "map-one", stopped)
	d.answer(id, kalfa.ReplyGoOn, "Yes.")
	d.look()
	d.take("m1", true)
	d.look()
	if _, err := d.Refused(id, "the work lies on another machine"); err != nil {
		t.Fatal(err)
	}
	d.core()
	d.look()
	d.says("refused, over a stop", id, "not given: the work lies on another machine")
	if _, err := d.GiveAgain(id); err != nil {
		t.Fatal(err)
	}
	d.look()
	d.waiting("given again", "m1", 1)
	if _, err := d.Guide(id); err != nil {
		t.Fatal(err)
	}
	d.look()
	d.waiting("made guided, and it is out of the line", "m1", 0)
	if c := d.get(id); c.Column != ForYou || c.Mode != nil || c.Reply != nil || c.Work.Result == nil {
		t.Errorf("made guided: %s, %+v, %+v", c.Column, c.Mode, c.Work)
	}
}

func TestWhatTakesNoAnswer(t *testing.T) {
	d := newAutonomousDesk(t)
	done := d.ended("the map", "map-one", nil)
	drawn := d.ended("the note", "note-one", &kalfa.End{Is: kalfa.EndDesign, Page: "docs/note.md"})
	raw := d.shaped("the gate")
	guided := d.ended("the pier", "pier-one", stopped)
	if _, err := d.Guide(guided); err != nil {
		t.Fatal(err)
	}
	for what, one := range map[string]struct {
		id string
		Answer
		want error
	}{
		"no words":      {done, Answer{kalfa.ReplyGoOn, "  "}, cards.ErrInvalid},
		"another word":  {done, Answer{"accept", "Yes."}, cards.ErrInvalid},
		"a design":      {drawn, Answer{kalfa.ReplyGoOn, "Yes."}, cards.ErrInvalid},
		"no result":     {raw, Answer{kalfa.ReplyGoOn, "Yes."}, ErrNoResult},
		"a guided card": {guided, Answer{kalfa.ReplyGoOn, "Yes."}, cards.ErrInvalid},
		"no such card":  {"nope", Answer{kalfa.ReplyGoOn, "Yes."}, cards.ErrNotFound},
	} {
		if _, err := d.Reply(one.id, one.Answer); !errors.Is(err, one.want) {
			t.Errorf("%s: %v, want %v", what, err, one.want)
		}
	}
	d.home.open["local/harbor"] = false
	if _, err := d.Reply(done, Answer{Is: kalfa.ReplyUndo}); !errors.Is(err, kalfa.ErrRefused) || !strings.Contains(err.Error(), "closed to autonomous work") {
		t.Errorf("in a closed Project: %v", err)
	}
	if c := d.get(done); c.Column != ForYou || c.Reply != nil {
		t.Errorf("refused: %s, %+v", c.Column, c.Reply)
	}
	d.home.open["local/harbor"] = true
	d.answer(done, kalfa.ReplyUndo, "")
	if _, err := d.Reply(done, Answer{Is: kalfa.ReplyUndo}); !errors.Is(err, ErrNoResult) {
		t.Errorf("a second click: %v", err)
	}
	if _, err := d.Edit(done, cards.Edit{Title: new("Other")}); !errors.Is(err, ErrBegun) {
		t.Errorf("an edit of an answered card: %v", err)
	}
}

func TestACardIsPutBack(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.ended("the map", "map-one", stopped)
	c, _, err := d.Leave(id)
	if err != nil || c.Column != cards.Inbox || c.Mode != nil || c.Task != nil || c.Goal == "" {
		t.Fatalf("put back: %+v, %v", c, err)
	}
	d.later(time.Hour)
	d.waiting("nothing starts it", "m1", 0)
	if _, _, err := d.Leave(id); !errors.Is(err, ErrNoResult) {
		t.Errorf("once more: %v", err)
	}
}

func TestTheOtherMachineReadsThatACardWasPutBack(t *testing.T) {
	leave := func(d *autonomousDesk, id string) error { _, _, err := d.Leave(id); return err }
	for name, one := range map[string]struct {
		does         func(d *autonomousDesk, id string) error
		isAnswer     bool
		isKalfasTime bool
	}{
		"put back": {does: leave, isAnswer: true},
		"put back, and at work again": {isAnswer: true, does: func(d *autonomousDesk, id string) error {
			err := leave(d, id)
			d.task(id, "map-two")
			return err
		}},
		"put back, and made one with another card": {isAnswer: true, does: func(d *autonomousDesk, id string) error {
			if err := leave(d, id); err != nil {
				return err
			}
			_, err := d.Merge([]string{id, d.ready("harbor", "the tide")}, false, "")
			return err
		}},
		"accepted, and put back from Done": {isAnswer: true, isKalfasTime: true, does: func(d *autonomousDesk, id string) error {
			if _, err := d.Close(id, cards.Closing{How: cards.Accepted}); err != nil {
				return err
			}
			_, err := d.PutBack(id, cards.Back{})
			return err
		}},
		"untied by an agent": {does: func(d *autonomousDesk, id string) error {
			if _, err := d.Guide(id); err != nil {
				return err
			}
			_, err := d.Link(id, cards.Links{Task: &cards.Task{}})
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			d := newAutonomousDesk(t)
			id := d.ended("the map", "map-one", stopped)
			before := time.Now()
			if err := one.does(d, id); err != nil {
				t.Fatal(err)
			}
			other := cards.New(t.TempDir(), d.home, nil)
			other.UseNotes(d.home)
			if err := other.Load(); err != nil {
				t.Fatal(err)
			}
			for machine, store := range map[string]*cards.Store{"this machine": d.Store, "the other one": other} {
				at := store.Answered("harbor", "map-one")
				isRight := !at.Before(before) && !at.After(time.Now())
				switch {
				case !one.isAnswer:
					isRight = at.IsZero()
				case one.isKalfasTime:
					isRight = at.Equal(d.home.clock)
				}
				if !isRight {
					t.Errorf("%s: the answer to the Task is of %v", machine, at)
				}
				for what, of := range map[string]cards.Task{"another Task": {Project: "harbor", ID: "map-zero"}, "another Project": {Project: "ledger", ID: "map-one"}} {
					if at := store.Answered(of.Project, of.ID); !at.IsZero() {
						t.Errorf("%s: %s has an answer of %v", machine, what, at)
					}
				}
			}
		})
	}
}

func TestTheFirstLineOfAnAnswerIsHiddenAndKept(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.ended("the map of the harbor", "map-one", nil)
	d.answer(id, kalfa.ReplyGoOn, "Smaller.\n[undo map-one] is no mark here")
	d.close(id, "map-two", nil)
	d.answer(id, kalfa.ReplyUndo, "")
	d.home.edit(id, func(n map[string]any) { delete(n, "task"); delete(n, "mode") })
	d.core()

	c := d.get(id)
	if c.Name() != "the map of the harbor" || c.Column != cards.Inbox || len(c.Notes) != 3 {
		t.Fatalf("an undone card: %q, %s, %+v", c.Name(), c.Column, c.Notes)
	}
	for i, want := range []cards.Note{{First: "[undo map-two]"}, {First: "[go-on map-one]\n", Text: "Smaller.\n[undo map-one] is no mark here"}, {Text: "the map of the harbor"}} {
		if got := c.Notes[i]; got.First != want.First || got.Text != want.Text {
			t.Errorf("note %d: %q, %q", i, got.First, got.Text)
		}
	}
	if text := d.cardText(c.Card); strings.Contains(text, "[go-on") || strings.Contains(text, "[undo map-two]") || !strings.Contains(text, "Smaller.") {
		t.Errorf("a prompt says\n%s", text)
	}
	before := wordsOf(d.home.notes[id])
	if _, err := d.Edit(id, cards.Edit{Text: new("the map of the whole harbor")}); err != nil {
		t.Fatal(err)
	}
	after := wordsOf(d.home.notes[id])
	if len(after) != 3 || fmt.Sprint(after[:2]) != fmt.Sprint(before[:2]) || after[2]["text"] != "the map of the whole harbor" {
		t.Errorf("written back:\n%v\nfrom\n%v", after, before)
	}

	other := d.shaped("the tide")
	merged, err := d.Merge([]string{other, id}, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(merged.Notes, func(n cards.Note) bool { return n.First != "" || n.Text == "" }) || len(merged.Notes) != 3 {
		t.Errorf("merged: %+v", merged.Notes)
	}
	if _, err := d.Split(merged.ID, ""); err != nil {
		t.Errorf("apart again: %v", err)
	}
}

func TestAnAnswerMakesNoCardNewForASort(t *testing.T) {
	for _, c := range []struct {
		first   string
		written time.Duration
		want    bool
	}{{"[undo map-one]\n", time.Minute, false}, {"", time.Minute, true}, {"", -time.Second, true}} {
		d := newAutonomousDesk(t)
		id := d.ended("the map", "map-one", nil)
		so := d.Read(cards.Kind{}).Sorting()
		so.At = time.Now().Add(time.Minute)
		if _, err := d.Sort(so); err != nil {
			t.Fatal(err)
		}
		d.home.edit(id, func(n map[string]any) {
			n["words"] = append([]map[string]any{{"text": c.first + "It broke the search.", "written": so.At.Add(c.written)}}, wordsOf(n)...)
			delete(n, "task")
			delete(n, "mode")
		})
		d.core()
		if got := d.get(id); got.Fresh != c.want || got.Column != cards.Inbox {
			t.Errorf("with the newest words %q, written %s after the sort: fresh %v, %s", c.first, c.written, got.Fresh, got.Column)
		}
	}
}

func TestAPastedMarkIsNoAnswer(t *testing.T) {
	d := newAutonomousDesk(t)
	if _, err := d.Add(cards.Draft{Project: "harbor", Text: "[go-on map-one]\nGo."}); !errors.Is(err, kalfa.ErrRefused) {
		t.Errorf("a pasted mark: %v", err)
	}
}

func TestTheSessionOfAGuidedCardIsTold(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.shaped("the gate")
	for _, one := range []struct {
		state    agentstate.State
		whenIdle bool
	}{{agentstate.Working, false}, {agentstate.Idle, true}, {agentstate.Waiting, true}} {
		d.kalfa.tasks = []kalfa.Task{{ID: "feat-gate", Status: kalfa.StatusOpen, Branch: "feat/gate", Mode: kalfa.ModeAutonomous}}
		d.sessions = []session.Info{worker("w", one.state, "")}
		d.home.edit(id, func(n map[string]any) {
			n["mode"] = map[string]any{"is": kalfa.ModeAutonomous, "at": d.home.clock, "machine": "desk", "changed": d.home.clock}
		})
		d.task(id, "feat-gate")
		d.overviewAnew()
		d.reread()
		d.Store.OnTell(d.g.Tell)
		d.lines = map[string][]session.Prompt{}
		c, err := d.Shape(id, cards.Shape{Mode: new("guided")})
		if err != nil || c.Mode != nil || c.Column == cards.Inbox {
			t.Fatalf("%s: %+v, %v", one.state, c, err)
		}
		if len(d.lines["w"]) != 1 {
			t.Fatalf("%s: its session is told %d times", one.state, len(d.lines["w"]))
		}
		if p := d.lines["w"][0]; !strings.Contains(p.Text, "made this work guided") || !p.Submit || p.WhenIdle != one.whenIdle {
			t.Errorf("%s: %+v", one.state, p)
		}
	}
}

func TestABriefCoversTheEarlierTasks(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.ended("the map", "map-one", nil)
	first := noon
	d.kalfa.before = map[string][]kalfa.Earlier{"map-two": {{ID: "map-one", ClosedAt: &first, Brief: &kalfa.Brief{Changed: "The first map."}}}}
	d.close(id, "map-two", nil)
	for _, when := range []string{"read from kalfa", "archived by kalfa"} {
		if r := d.get(id).Work.Result; r == nil || len(r.Before) != 1 || r.Before[0].Brief.Changed != "The first map." {
			t.Errorf("%s: %+v", when, r)
		}
		d.kalfa.tasks = nil
		d.overviewAnew()
		d.reread()
	}
}

func TestAMarkedCardStaysInWorkUntilItsTaskIsRead(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.ended("the map", "map-one", nil)
	d.answer(id, kalfa.ReplyGoOn, "Smaller.")
	d.task(id, "map-two")
	if c := d.get(id); c.Column != InWork || c.Work.Problem == "" {
		t.Errorf("with a Task that is not read yet: %s, %+v", c.Column, c.Work)
	}
}

func TestAnAnswerFromTheOtherMachineSettlesTheOldSession(t *testing.T) {
	answered := noon.Add(3 * time.Hour)
	reply := func(line string) func(map[string]any) {
		return func(n map[string]any) {
			n["words"] = append([]map[string]any{{"text": line + "\nYes, take it.", "written": answered}}, wordsOf(n)...)
			n["mode"] = map[string]any{"is": kalfa.ModeAutonomous, "at": answered, "machine": "laptop", "changed": answered}
		}
	}
	closed := func(n map[string]any) {
		n["state"], n["closed"] = "done", map[string]any{"at": answered}
		delete(n, "mode")
	}
	for name, one := range map[string]struct {
		edit    func(map[string]any)
		role    string
		isOpen  bool
		settles bool
	}{
		"answered": {edit: reply("[go-on gate]"), settles: true},
		"undone, and its next Task has started": {edit: func(n map[string]any) {
			reply("[undo gate]")(n)
			n["task"] = map[string]any{"id": "gate-two"}
		}, settles: true},
		"accepted": {edit: func(n map[string]any) {
			closed(n)
			n["booster"] = map[string]any{"schema": 1, "closed": map[string]any{"how": string(cards.Accepted)}}
		}, settles: true},
		"closed in kalfa":             {edit: closed},
		"an answer to another Task":   {edit: reply("[go-on gate-old]")},
		"new words with no answer":    {edit: reply("Also the lamp.")},
		"the Task is open again":      {edit: reply("[go-on gate]"), isOpen: true},
		"a main session did the work": {edit: reply("[go-on gate]"), role: kalfa.RoleMain},
	} {
		t.Run(name, func(t *testing.T) {
			d := newAutonomousDesk(t)
			id := d.ended("the gate", "gate", stopped)
			old := inState(worker("w", "", ""), agentstate.Status{State: agentstate.Idle, Since: noon}, agentstate.Question{Text: "May I buy it?", Asked: noon})
			if one.role != "" {
				old.KalfaRole = one.role
				d.kalfa.tasks[0].Session = &kalfa.HostSession{Host: kalfa.HostBooster, ID: old.ID}
			}
			if one.isOpen {
				d.kalfa.tasks[0].Status, d.kalfa.tasks[0].ClosedAt = kalfa.StatusOpen, nil
			}
			d.reread()
			d.sessions = append(d.sessions, old)
			var settled []string
			d.src.Settle = func(id string, at time.Time) error {
				settled = append(settled, id+" "+at.UTC().Format(time.RFC3339))
				return nil
			}
			d.look()
			if len(settled) != 0 {
				t.Fatalf("before the answer: %v", settled)
			}
			d.home.edit(id, one.edit)
			d.core()
			d.look()
			var want []string
			if one.settles {
				want = []string{"w " + answered.Format(time.RFC3339)}
			}
			if !slices.Equal(settled, want) {
				t.Errorf("settled: %v, want %v", settled, want)
			}
		})
	}
}
