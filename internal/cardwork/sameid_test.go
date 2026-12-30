package cardwork

import (
	"slices"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

func inBothOrders(t *testing.T, test func(t *testing.T, order func(*world))) {
	t.Run("its Project first in the rail", func(t *testing.T) { test(t, func(*world) {}) })
	t.Run("the other Project first in the rail", func(t *testing.T) {
		test(t, func(w *world) { slices.Reverse(w.projects) })
	})
}

func (d *autonomousDesk) sameTaskInLedger(task string) {
	d.t.Helper()
	d.kalfa.ledger = []kalfa.Task{{ID: task, Status: kalfa.StatusOpen, Session: &kalfa.HostSession{Host: kalfa.HostBooster, ID: "other"}}}
	d.sessions = append(d.sessions, session.Info{ID: "other", Kind: session.KindClaude, Dir: "/src/ledger", KalfaAgent: "clerk", KalfaRole: kalfa.RoleWorker, Started: noon})
	c, err := d.Add(cards.Draft{Project: "ledger", Title: "Count the coins"})
	if err != nil {
		d.t.Fatal(err)
	}
	d.link(c.ID, task)
	d.reread()
	if s := d.get(c.ID).Work.Session; s != "other" {
		d.t.Fatalf("the Task of ledger is worked on by %q", s)
	}
}

func TestAWakeGoesToTheOwnerInTheProjectOfTheCard(t *testing.T) {
	inBothOrders(t, func(t *testing.T, order func(*world)) {
		d := newOwnerDesk(t)
		order(d.world)
		first, second := d.titled("Move the gate"), d.titled("Paint the gate")
		d.looks()
		d.sameTaskInLedger("feat-paint-the-gate")
		d.waits(second, first)
		d.end("w2")
		d.kalfa.close["feat-move-the-gate"] = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — it moved"}}
		d.kalfa.tasks[0].Status, d.kalfa.tasks[0].ClosedAt = kalfa.StatusClosed, at(30)
		d.reread()
		d.looks()
		d.looks()
		d.waiting("the other owner, while the one that waits has no session", "other", 0)
		if w := d.get(second).Work.Waits; w == nil || !w.Over {
			t.Errorf("before its owner is told: %+v", w)
		}

		d.sessions = append(d.sessions, session.Info{ID: "w9", Kind: session.KindClaude, Dir: "/src/harbor", KalfaAgent: "pilot", KalfaRole: kalfa.RoleWorker, Started: noon})
		d.kalfa.tasks[1].Session.ID = "w9"
		d.reread()
		d.looks()
		d.waiting("the owner that waits", "w9", 1)
		d.waiting("the other owner", "other", 0)
		if w, ok := d.startsOf().Waits[second]; !ok || w.Session != "w9" {
			t.Errorf("before its owner has the prompt: %+v", w)
		}
		if text := d.take("w9", true); !strings.Contains(text, "booster card show "+first) {
			t.Errorf("the prompt: %s", text)
		}
		d.looks()
		if waits := d.startsOf().Waits; len(waits) != 0 {
			t.Errorf("its owner was told, and it still waits: %+v", waits)
		}
		d.waiting("the other owner, at the end", "other", 0)
	})
}

func TestAGuidedCardTellsTheSessionInItsProject(t *testing.T) {
	inBothOrders(t, func(t *testing.T, order func(*world)) {
		for _, lives := range []bool{true, false} {
			d := newAutonomousDesk(t)
			order(d.world)
			id := d.shaped("the gate")
			d.kalfa.tasks = []kalfa.Task{{ID: "feat-gate", Status: kalfa.StatusOpen, Branch: "feat/gate", Mode: kalfa.ModeAutonomous}}
			if lives {
				d.sessions = []session.Info{worker("w", agentstate.Idle, "")}
			}
			d.home.edit(id, func(n map[string]any) {
				n["mode"] = map[string]any{"is": kalfa.ModeAutonomous, "at": d.home.clock, "machine": "desk", "changed": d.home.clock}
			})
			d.task(id, "feat-gate")
			d.sameTaskInLedger("feat-gate")
			d.Store.OnTell(d.g.Tell)
			if _, err := d.Shape(id, cards.Shape{Mode: new("guided")}); err != nil {
				t.Fatal(err)
			}
			want := 0
			if lives {
				want = 1
			}
			if got := len(d.lines["w"]); got != want {
				t.Errorf("its session lives %v, and is told %d times", lives, got)
			}
			if got := d.lines["other"]; len(got) != 0 {
				t.Errorf("its session lives %v, and the one of the other Project is told %+v", lives, got)
			}
		}
	})
}

func TestATellOfSeveralProjectsGoesOnlyWhereOneHasTheTask(t *testing.T) {
	inBothOrders(t, func(t *testing.T, order func(*world)) {
		d := newAutonomousDesk(t)
		order(d.world)
		both := []string{"harbor", "ledger"}
		tell := func(task string, projects ...string) {
			d.g.Tell([]kalfa.Tell{{Task: task, Text: "kalfa worker: guided", Projects: projects}})
		}
		d.sameTaskInLedger("feat-gate")
		tell("feat-gate")
		tell("feat-gate", "harbor")
		if got := d.lines["other"]; len(got) != 0 {
			t.Errorf("with no Project that has the Task: %+v", got)
		}
		tell("feat-gate", both...)
		if got := d.lines["other"]; len(got) != 1 {
			t.Errorf("one of the Projects has the Task: %+v", got)
		}
		d.kalfa.tasks = []kalfa.Task{gate(kalfa.StatusOpen)}
		d.reread()
		tell("feat-gate", both...)
		if got := d.lines["other"]; len(got) != 1 {
			t.Errorf("both Projects have the Task open: %+v", got)
		}
		d.kalfa.tasks = []kalfa.Task{gate(kalfa.StatusClosed)}
		d.reread()
		tell("feat-gate", both...)
		if got := d.lines["other"]; len(got) != 2 {
			t.Errorf("the Task of the other Project is closed: %+v", got)
		}
	})
}
