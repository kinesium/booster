package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

func (o oneNote) comesAnswered(t *testing.T, text string) {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	now := time.Now()
	o.note["words"] = append([]map[string]any{{"text": "[go-on feat-gate]\n" + text, "written": now}}, o.note["words"].([]map[string]any)...)
	o.note["reply"] = map[string]any{"is": kalfa.ReplyGoOn, "task": "feat-gate", "text": text, "written": now}
	o.note["version"] = "from the other machine"
	if err := os.MkdirAll(o.place.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(o.place.Dir, "c1.md"), []byte("it came with a sync"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (a answersCore) follows(t *testing.T) {
	t.Helper()
	gives := cardwork.NewGiver(a.deck, cardwork.GiverSources{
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
	for name, isInItsTurn := range map[string]bool{"at rest": false, "in its last turn": true} {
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
			a.follows(t)

			asks := agentstate.Report{Event: agentstate.Finished, Text: aStop}
			report(agentstate.Report{Event: agentstate.Prompted})
			if !isInItsTurn {
				report(asks)
			}
			waitCard(t, a.Paths, "c1", "the stop, with its session", func(c cardwork.Card) bool {
				return c.Work != nil && c.Work.Result != nil && c.Work.Session == worker.ID
			})
			if !isInItsTurn {
				shows("before the answer", agentstate.Waiting, "May I buy the tiles?")
			}
			a.home.comesAnswered(t, "Yes, buy them.")
			waitCard(t, a.Paths, "c1", "the answer of the other machine", func(c cardwork.Card) bool { return c.Reply != nil })
			if isInItsTurn {
				report(asks)
			}
			shows("after the answer", agentstate.Idle, "")

			report(agentstate.Report{Event: agentstate.Prompted})
			report(agentstate.Report{Event: agentstate.Finished, Text: "Which colour?"})
			shows("with a new question", agentstate.Waiting, "Which colour?")
		})
	}
}
