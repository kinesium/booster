package cardwork

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
)

func (d *ownerDesk) guidedAtWork() (first, second string) {
	d.t.Helper()
	first, second = d.titled("Move the gate"), d.titled("Paint the gate")
	d.looks()
	return first, second
}

func (d *ownerDesk) markedAtWork() (first, second string) {
	d.t.Helper()
	ids := d.several(2, "a berth")
	d.due()
	return ids[0], ids[1]
}

var takesOff = map[string]func(d *ownerDesk, id string){
	"untied": func(d *ownerDesk, id string) { d.changedByKalfa(id, map[string]any{"task": nil}) },
	"untied while the core is down": func(d *ownerDesk, id string) {
		d.home.edit(id, func(n map[string]any) { delete(n, "task"); delete(n, "mode") })
		d.core()
	},
	"tied to another Task": func(d *ownerDesk, id string) {
		d.changedByKalfa(id, map[string]any{"task": map[string]any{"id": "feat-other"}})
	},
	"closed":  func(d *ownerDesk, id string) { d.changedByKalfa(id, map[string]any{"state": "dropped"}) },
	"removed": func(d *ownerDesk, id string) { d.byKalfa(id, kalfa.Change{"remove": id}) },
}

func (d *ownerDesk) isWokenOnce(first, session string) {
	d.t.Helper()
	d.looks()
	d.looks()
	d.waiting("once the other card has its result", session, 1)
	if text := d.take(session, true); !strings.Contains(text, "booster card show "+first) {
		d.t.Errorf("the prompt: %s", text)
	}
	d.looks()
	d.looks()
	d.waiting("after it was told", session, 0)
	if waits := d.startsOf().Waits; len(waits) != 0 {
		d.t.Errorf("it was told, and it still waits: %+v", waits)
	}
}

func TestAnOwnerWhoseTaskKalfaTakesOffItsCardIsWoken(t *testing.T) {
	for kind, atWork := range map[string]func(d *ownerDesk) (string, string){"guided": (*ownerDesk).guidedAtWork, "autonomous": (*ownerDesk).markedAtWork} {
		for how, take := range takesOff {
			t.Run(kind+", "+how, func(t *testing.T) {
				t.Parallel()
				d := newOwnerDesk(t)
				first, second := atWork(d)
				task := *d.get(second).Task
				d.waits(second, first)
				take(d, second)
				d.looks()
				d.core()
				d.looks()
				d.waiting("before the end", "w2", 0)
				if !d.Store.WaitsForCard("harbor", task.ID) {
					t.Error("its Task waits for no card, so its owner looks stuck")
				}
				if w := d.get(idOfTask(task)).Work.Waits; w == nil || w.For != first || w.Over {
					t.Errorf("what the Board says of its Task: %+v", w)
				}
				d.finish(first, nil)
				d.isWokenOnce(first, "w2")
			})
		}
	}
}

func idOfTask(t cards.Task) string { return madeID + t.Project + ":" + t.ID }

func TestAPromptInTheLineStaysOnceKalfaUntiesTheCard(t *testing.T) {
	d := newOwnerDesk(t)
	first, second := d.guidedAtWork()
	d.waits(second, first)
	d.finish(first, nil)
	d.looks()
	d.looks()
	d.waiting("before the untie", "w2", 1)
	d.changedByKalfa(second, map[string]any{"task": nil})
	d.isWokenOnce(first, "w2")
}

func TestAWaitGoesBackToTheCardThatKalfaTiesAgain(t *testing.T) {
	d := newOwnerDesk(t)
	first, second := d.guidedAtWork()
	task := d.get(second).Task.ID
	d.waits(second, first)
	d.changedByKalfa(second, map[string]any{"task": nil})
	d.changedByKalfa(second, map[string]any{"task": map[string]any{"id": task}})
	d.looks()
	if w := d.inWork("tied again", second, "w2").Work.Waits; w == nil || w.For != first {
		t.Errorf("tied again: %+v", w)
	}
	d.finish(first, nil)
	d.isWokenOnce(first, "w2")
}

func TestAWaitOfAnOlderBoosterFollowsItsTask(t *testing.T) {
	d := newOwnerDesk(t)
	first, second := d.guidedAtWork()
	d.waits(second, first)
	path := filepath.Join(d.dir, "cards-starts.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var starts map[string]any
	if err := json.Unmarshal(b, &starts); err != nil {
		t.Fatal(err)
	}
	wait := starts["waits"].(map[string]any)[second].(map[string]any)
	delete(wait, "project")
	delete(wait, "card")
	if err := os.WriteFile(path, []byte(jsonOf(t, starts)), 0o600); err != nil {
		t.Fatal(err)
	}
	d.core()
	d.looks()
	d.changedByKalfa(second, map[string]any{"task": nil})
	d.finish(first, nil)
	d.isWokenOnce(first, "w2")
}

func TestACardThatKalfaUntiesWaitsNoMoreItself(t *testing.T) {
	d := newOwnerDesk(t)
	first, second := d.guidedAtWork()
	d.waits(second, first)
	d.changedByKalfa(second, map[string]any{"task": nil})
	if w, waits := d.startsOf().WaitsOn(second); waits {
		t.Errorf("the card with no Task waits: %+v", w)
	}
}

func TestAWaitEndsWithItsTaskOrWithWhatBoosterUnties(t *testing.T) {
	for how, end := range map[string]func(d *ownerDesk, id string){
		"its Task has a result": func(d *ownerDesk, id string) {
			task := d.get(id).Task.ID
			d.changedByKalfa(id, map[string]any{"task": nil})
			d.finishTask(task, nil)
		},
		"its Task is gone": func(d *ownerDesk, id string) {
			task := d.get(id).Task.ID
			d.changedByKalfa(id, map[string]any{"task": nil})
			d.kalfa.tasks = slices.DeleteFunc(d.kalfa.tasks, func(t kalfa.Task) bool { return t.ID == task })
			d.reread()
		},
		"untied with booster": func(d *ownerDesk, id string) {
			if _, err := d.Link(id, cards.Links{Task: &cards.Task{}}); err != nil {
				d.t.Fatal(err)
			}
		},
	} {
		t.Run(how, func(t *testing.T) {
			d := newOwnerDesk(t)
			first, second := d.guidedAtWork()
			d.waits(second, first)
			end(d, second)
			d.looks()
			if waits := d.startsOf().Waits; len(waits) != 0 {
				t.Errorf("it still waits: %+v", waits)
			}
			d.finish(first, nil)
			d.looks()
			d.looks()
			d.waiting("then", "w2", 0)
		})
	}
}

func TestACardThatAnUntiedTaskWaitsForGetsItsPlace(t *testing.T) {
	d := newOwnerDesk(t)
	ids := d.several(3, "a berth")
	d.due()
	d.held("two are in work", ids[2], HoldWork, heldByWork)
	d.waitFor(ids[0], ids[2])
	d.changedByKalfa(ids[0], map[string]any{"task": nil})
	d.looks()
	if call := d.called("in the place of the Task that waits", 3); call.Note != ids[2] {
		t.Errorf("%s started, want %s", call.Note, ids[2])
	}
	d.finish(ids[2], nil)
	d.isWokenOnce(ids[2], "w1")
}
