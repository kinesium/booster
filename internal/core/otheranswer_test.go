package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

func (o oneNote) comes(t *testing.T, edit func(note map[string]any)) {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	edit(o.note)
	o.note["version"] = fmt.Sprintf("from the other machine at %d", time.Now().UnixNano())
	o.saw(t)
}

func (o oneNote) isDeletedElsewhere(t *testing.T) {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	clear(o.note)
	o.saw(t)
}

func (o oneNote) saw(t *testing.T) {
	t.Helper()
	if err := os.MkdirAll(o.place.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(o.place.Dir, "c1.md"), []byte("it came with a sync at "+time.Now().String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

func answeredElsewhere(is, text string) func(map[string]any) {
	return func(note map[string]any) {
		now := time.Now()
		note["words"] = append([]map[string]any{{"text": "[" + is + " feat-gate]\n" + text, "written": now}}, note["words"].([]map[string]any)...)
		note["reply"] = map[string]any{"is": is, "task": "feat-gate", "text": text, "written": now}
	}
}

func acceptedElsewhere(note map[string]any) {
	note["state"], note["closed"] = "done", map[string]any{"at": time.Now()}
	note["booster"] = map[string]any{"schema": 1, "closed": map[string]any{"how": string(cards.Accepted)}}
	delete(note, "mode")
}

func putBackElsewhere(note map[string]any) {
	untiedElsewhere(note)
	delete(note, "mode")
	note["booster"] = map[string]any{"schema": 1, "settled": map[string]any{"task": map[string]any{"id": "feat-gate"}, "at": time.Now()}}
}

func untiedElsewhere(note map[string]any) { delete(note, "task") }

func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%s: it does not come", what)
		}
	}
}

func (a answersCore) follows(t *testing.T, onLooked func(cardwork.ProjectsRead)) {
	t.Helper()
	gives := cardwork.NewGiver(a.deck, cardwork.GiverSources{
		OnLooked: onLooked,
		Sessions: func() []session.Info {
			list, _ := NewClient(a.Paths).List()
			return list
		},
		KnownOwner: func([]project.Detail, string) (string, bool) { return "", false },
		Owner: func(context.Context, []project.Detail, string) (string, error) {
			return "", errors.New("no Agent is here")
		},
	})
	gives.Start()
	ctx, stop := context.WithCancel(context.Background())
	var runs sync.WaitGroup
	runs.Go(func() { a.store.Run(ctx) })
	runs.Go(func() {
		for ctx.Err() == nil {
			gives.Wake()
			time.Sleep(20 * time.Millisecond)
		}
	})
	t.Cleanup(func() { stop(); runs.Wait(); gives.Stop() })
}

func TestAnAnswerThatComesWithTheNotesSettlesTheOldSession(t *testing.T) {
	answered := answeredElsewhere(kalfa.ReplyGoOn, "Yes, buy them.")
	for name, one := range map[string]struct {
		comes     func(note map[string]any)
		inItsTurn bool
		asksOn    bool
	}{
		"answered, at rest":           {comes: answered},
		"answered, in its last turn":  {comes: answered, inItsTurn: true},
		"put back, at rest":           {comes: putBackElsewhere},
		"put back, in its last turn":  {comes: putBackElsewhere, inItsTurn: true},
		"untied by an agent, at rest": {comes: untiedElsewhere, asksOn: true},
	} {
		t.Run(name, func(t *testing.T) {
			a := autonomousCore(t, &kalfa.End{Is: kalfa.EndStopped, For: "payment"})
			c := NewClient(a.Paths)
			worker, err := c.Create(session.Spec{Kind: "agent", Dir: a.gate, KalfaAgent: "harbour", KalfaRole: kalfa.RoleWorker})
			if err != nil {
				t.Fatal(err)
			}
			report := func(r agentstate.Report) {
				t.Helper()
				if err := c.Report(t.Context(), worker.ID, r); err != nil {
					t.Fatal(err)
				}
			}
			shows := func(when string, state agentstate.State, question string) {
				t.Helper()
				var last *agentstate.Shown
				for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
					list, err := c.List()
					if err != nil {
						t.Fatal(err)
					}
					if i := slices.IndexFunc(list, func(s session.Info) bool { return s.ID == worker.ID }); i >= 0 {
						if last = list[i].Shown; last.State == state && last.Question == question {
							return
						}
					}
				}
				t.Fatalf("%s: it shows %+v, want %s with %q", when, last, state, question)
			}
			var looks atomic.Int64
			a.follows(t, func(cardwork.ProjectsRead) { looks.Add(1) })

			asks := agentstate.Report{Event: agentstate.Finished, Text: aStop}
			report(agentstate.Report{Event: agentstate.Prompted})
			if !one.inItsTurn {
				report(asks)
			}
			waitCard(t, a.Paths, "c1", "the stop, with its session", func(c cardwork.Card) bool {
				return c.Work != nil && c.Work.Result != nil && c.Work.Session == worker.ID
			})
			if !one.inItsTurn {
				shows("before the answer", agentstate.Waiting, "May I buy the tiles?")
			}
			a.home.comes(t, one.comes)
			waitCard(t, a.Paths, "c1", "the Note of the other machine", func(c cardwork.Card) bool { return c.Reply != nil || c.Task == nil })
			if one.inItsTurn {
				report(asks)
			}
			if one.asksOn {
				from := looks.Load()
				waitUntil(t, "two looks", func() bool { return looks.Load() >= from+2 })
				shows("after two looks", agentstate.Waiting, "May I buy the tiles?")
				return
			}
			shows("after the answer", agentstate.Idle, "")

			report(agentstate.Report{Event: agentstate.Prompted})
			report(agentstate.Report{Event: agentstate.Finished, Text: "Which colour?"})
			shows("with a new question", agentstate.Waiting, "Which colour?")
		})
	}
}

func TestAnAnswerThatComesWithTheNotesTakesTheReportAway(t *testing.T) {
	stopped := &kalfa.End{Is: kalfa.EndStopped, For: "payment"}
	for name, one := range map[string]struct {
		end       *kalfa.End
		comes     func(note map[string]any)
		isDeleted bool
		stays     bool
	}{
		"Accept":                          {comes: acceptedElsewhere},
		"Accept, and the card is deleted": {comes: acceptedElsewhere, isDeleted: true},
		"Change":                          {comes: answeredElsewhere(kalfa.ReplyGoOn, "A green one.")},
		"Change, and its next Task has begun": {comes: func(note map[string]any) {
			answeredElsewhere(kalfa.ReplyGoOn, "A green one.")(note)
			delete(note, "reply")
			note["task"] = map[string]any{"id": "feat-gate-green"}
		}},
		"Answer":                               {end: stopped, comes: answeredElsewhere(kalfa.ReplyGoOn, "Yes, buy them.")},
		"Undo the work":                        {comes: answeredElsewhere(kalfa.ReplyUndo, "")},
		"Put it back":                          {comes: putBackElsewhere},
		"Put it back, and the card is deleted": {comes: putBackElsewhere, isDeleted: true},
		"untied by an agent":                   {comes: untiedElsewhere, stays: true},
		"new words with no answer": {stays: true, comes: func(note map[string]any) {
			note["words"] = append([]map[string]any{{"text": "Also the lamp.", "written": time.Now()}}, note["words"].([]map[string]any)...)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			a := autonomousCore(t, one.end)
			shows := func(when string, want ...string) {
				t.Helper()
				waitUntil(t, when+": the reports", func() bool {
					all, err := a.projects()
					if err != nil {
						t.Fatal(err)
					}
					var got []string
					for _, id := range []string{"feat-gate", "feat-lamp"} {
						for range a.told.On(cards.Task{Project: "app", ID: id}, nil, all.Projects) {
							got = append(got, id)
						}
					}
					return slices.Equal(got, want)
				})
			}
			var looks atomic.Int64
			looksTwice := func() {
				t.Helper()
				from := looks.Load()
				waitUntil(t, "two looks", func() bool { return looks.Load() >= from+2 })
			}
			a.follows(t, func(projects cardwork.ProjectsRead) {
				a.told.PutAwayAnswered(nil, projects, a.store.Answered, a.results.PutAway)
				looks.Add(1)
			})
			looksTwice()
			shows("before the answer", "feat-gate", "feat-lamp")

			before := a.store.List()
			a.home.comes(t, one.comes)
			waitUntil(t, "the Note of the other machine", func() bool { return !reflect.DeepEqual(a.store.List(), before) })
			if one.stays {
				looksTwice()
				shows("after it", "feat-gate", "feat-lamp")
				return
			}
			shows("after the answer", "feat-lamp")
			if one.isDeleted {
				a.home.isDeletedElsewhere(t)
				waitUntil(t, "the card is gone", func() bool { return len(a.store.List())+len(a.store.Archive()) == 0 })
				looksTwice()
				shows("without the card", "feat-lamp")
			}

			if err := NewClient(a.Paths).Result("harbour", "", "", "Task feat-gate closed, Done when holds"); err != nil {
				t.Fatal(err)
			}
			shows("with a later result", "feat-gate", "feat-lamp")
			looksTwice()
			shows("with a later result, after a look", "feat-gate", "feat-lamp")
		})
	}
}
