package cardwork

import (
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/closings"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

func (d *autonomousDesk) begins(id, task, mode string) {
	d.t.Helper()
	started := d.home.clock
	d.kalfa.tasks = append(d.kalfa.tasks, kalfa.Task{ID: task, Status: kalfa.StatusOpen, StartedAt: &started, Mode: mode, Branch: "feat/" + task})
	if id != "" {
		d.task(id, task)
	}
	d.reread()
}

func (d *autonomousDesk) ends(task string) {
	d.t.Helper()
	at := d.home.clock
	i := slices.IndexFunc(d.kalfa.tasks, func(t kalfa.Task) bool { return t.ID == task })
	d.kalfa.tasks[i].Status, d.kalfa.tasks[i].ClosedAt = kalfa.StatusClosed, &at
	d.kalfa.close[task] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — PR #4"}}
	d.reread()
}

func (d *autonomousDesk) writes(id, task, machine string) {
	d.t.Helper()
	d.home.notes[id] = map[string]any{
		"id": id, "layer": "project", "key": "local/harbor", "state": "inbox", "title": "The buoy has no light", "body": "Found on the way.",
		"made": map[string]any{"at": d.home.clock, "machine": machine}, "task": map[string]any{"id": task}, "version": "1",
	}
	d.core()
}

func (d *autonomousDesk) standsIn(when, id string, want cards.Column) {
	d.t.Helper()
	if c := d.get(id); c.Column != want {
		d.t.Errorf("%s: %s stands in %s, want %s", when, id, c.Column, want)
	}
}

func (d *autonomousDesk) forYou() (ids []string) {
	d.t.Helper()
	list, err := d.List()
	if err != nil {
		d.t.Fatal(err)
	}
	for _, c := range list {
		if c.Column == ForYou {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

func TestAFindOfAWorkerIsACardOfInbox(t *testing.T) {
	for _, mode := range []string{kalfa.ModeAutonomous, ""} {
		t.Run("mode "+mode, func(t *testing.T) {
			d := newAutonomousDesk(t)
			own := d.shaped("find a boat by its name")
			d.home.clock = d.home.clock.Add(time.Minute)
			d.begins(own, "feat-boat", mode)
			d.home.clock = d.home.clock.Add(time.Minute)
			d.writes("f1", "feat-boat", "desk")

			if c := d.get("f1"); c.Column != cards.Inbox || c.Task != nil || c.Work != nil || c.Mode != nil {
				t.Errorf("before a look: %s, %+v, %+v", c.Column, c.Task, c.Work)
			}
			d.standsIn("while it works", own, InWork)
			d.look()
			if d.home.notes["f1"]["task"] != nil || taskOfNote(d.home.notes[own]) != "feat-boat" {
				t.Errorf("kalfa has the find tied to %v and the card to %v", d.home.notes["f1"]["task"], d.home.notes[own]["task"])
			}

			d.ends("feat-boat")
			d.standsIn("once the Task is closed", "f1", cards.Inbox)
			if got := d.forYou(); !slices.Equal(got, []string{own}) {
				t.Errorf("For you has %v, want %s alone", got, own)
			}
			if _, err := d.Place("f1", cards.Place{Column: new(cards.Ready)}); err != nil {
				t.Errorf("the find cannot start: %v", err)
			}
		})
	}
}

func TestAFindIsNoResultWithNoLookBefore(t *testing.T) {
	d := newAutonomousDesk(t)
	own := d.shaped("find a boat by its name")
	d.begins(own, "feat-boat", kalfa.ModeAutonomous)
	d.home.clock = d.home.clock.Add(time.Minute)
	d.writes("f1", "feat-boat", "desk")
	d.ends("feat-boat")
	if got := d.forYou(); !slices.Equal(got, []string{own}) {
		t.Errorf("For you has %v, want %s alone", got, own)
	}
	if _, err := d.Close("f1", cards.Closing{How: cards.Accepted}); !errors.Is(err, ErrNoResult) {
		t.Errorf("an Accept of the find: %v", err)
	}
	if _, err := d.Close(own, cards.Closing{How: cards.Accepted}); err != nil {
		t.Fatal(err)
	}
	d.standsIn("once the result is accepted", "f1", cards.Inbox)
}

func TestACardOfTheTaskKeepsIt(t *testing.T) {
	for name, make := range map[string]func(d *autonomousDesk) string{
		"an agent wrote it before the Task": func(d *autonomousDesk) string {
			d.begins("", "feat-boat", kalfa.ModeAutonomous)
			d.home.clock = d.home.clock.Add(-time.Minute)
			d.writes("c1", "feat-boat", "desk")
			return "c1"
		},
		"the Operator wrote it during the Task": func(d *autonomousDesk) string {
			d.begins("", "feat-boat", kalfa.ModeAutonomous)
			d.home.clock = d.home.clock.Add(time.Minute)
			c, err := d.Add(cards.Draft{Project: "harbor", Text: "and by its berth"})
			if err != nil {
				d.t.Fatal(err)
			}
			d.link(c.ID, "feat-boat")
			return c.ID
		},
		"it is the only card of a guided Task": func(d *autonomousDesk) string {
			d.begins("", "feat-boat", "")
			d.home.clock = d.home.clock.Add(time.Minute)
			d.writes("c1", "feat-boat", "desk")
			return "c1"
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newAutonomousDesk(t)
			id := make(d)
			d.look()
			d.standsIn("after a look", id, InWork)
			if taskOfNote(d.home.notes[id]) != "feat-boat" {
				t.Errorf("kalfa has it tied to %v", d.home.notes[id]["task"])
			}
		})
	}
}

func TestOnlyTheMachineOfAFindWritesIt(t *testing.T) {
	d := newAutonomousDesk(t)
	d.begins(d.shaped("find a boat by its name"), "feat-boat", kalfa.ModeAutonomous)
	d.home.clock = d.home.clock.Add(time.Minute)
	d.writes("f1", "feat-boat", "ship")
	d.look()
	d.standsIn("on another machine", "f1", cards.Inbox)
	if taskOfNote(d.home.notes["f1"]) != "feat-boat" {
		t.Error("another machine wrote the find")
	}
}

func TestAFindWithARealKalfa(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(t.Context(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Autonomous == nil {
		t.Skip("this kalfa knows no autonomous work")
	}
	h.kalfa("", "", "agents", "change", "clerk", "--autonomous", "open")
	s := h.store()
	own := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for each month", Autonomous: true}))(t)
	h.task(own.ID, "month-one", "status: closed\nclosed: 2026-01-06\nclosed-at: 2026-01-06T10:00:00.000Z\nupdated: 2026-01-06T10:00:00.000Z\n")
	must(s.Link(own.ID, cards.Links{Task: &cards.Task{ID: "month-one"}}))(t)
	h.kalfa("ledger", "Found on the way.", "planner", "note", "add", "--title", "The sums have no year", "--task", "month-one")
	h.kalfa("ledger", "Found on the way too.", "planner", "note", "add", "--title", "The pages have no number")

	s = h.store()
	ledger := h.projects[slices.IndexFunc(h.projects, func(p project.Project) bool { return p.Name == "ledger" })]
	projects := project.Overview{Projects: []project.Detail{{Project: ledger}}}
	closed, err := closings.Open(filepath.Join(h.dir, "card-results.json"))
	if err != nil {
		t.Fatal(err)
	}
	src := Sources{Sessions: func() []session.Info { return nil }, Projects: func() (project.Overview, error) { return projects, nil }}
	read := make(chan struct{}, 1)
	o := overview.New(overview.Sources{Closed: closed, Kalfa: h.client, Projects: src.Projects, Sessions: src.Sessions, Linked: s.Linked, OnTasks: func() { read <- struct{}{} }})
	src.Tasks = o.Tasks
	d := New(s, src)
	if _, err := o.View(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	<-read

	columns := func() map[string]cards.Column {
		t.Helper()
		out := map[string]cards.Column{}
		for _, c := range must(d.List())(t) {
			out[c.Name()] = c.Column
		}
		return out
	}
	want := map[string]cards.Column{own.Name(): ForYou, "The sums have no year": cards.Inbox, "The pages have no number": cards.Inbox}
	if got := columns(); !maps.Equal(got, want) {
		t.Errorf("before a look: %v, want %v", got, want)
	}
	NewGiver(d, GiverSources{}).untieFinds()
	if got := columns(); !maps.Equal(got, want) {
		t.Errorf("after a look: %v, want %v", got, want)
	}
	for _, c := range s.List() {
		if task := h.note(c.ID)["task"]; (task != nil) != (c.ID == own.ID) {
			t.Errorf("kalfa has %q tied to %v", c.Name(), task)
		}
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}
