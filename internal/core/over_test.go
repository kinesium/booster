package core

import (
	"net/http"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

func TestASessionStaysUntilItsReportIsSeen(t *testing.T) {
	forms := map[string]func(*Client, string) error{
		"this booster's command": func(c *Client, id string) error {
			return c.WorkOver(id, session.Over{Task: "feat-gate", Text: "PR #4"})
		},
		"an older one's command": func(c *Client, id string) error {
			return c.do(http.MethodDelete, "/api/sessions/"+id+"?whenIdle", closeRequest{Finished: &overRequest{Task: "feat-gate", Text: "PR #4"}}, nil)
		},
	}
	for name, close := range forms {
		t.Run(name, func(t *testing.T) {
			p, _, gate := workCore(t)
			c := NewClient(p)
			worker, err := c.Create(session.Spec{Kind: "agent", Dir: gate, KalfaAgent: "harbour", KalfaRole: kalfa.RoleWorker})
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range []agentstate.Event{agentstate.Prompted, agentstate.Finished} {
				if err := c.Report(t.Context(), worker.ID, agentstate.Report{Event: e}); err != nil {
					t.Fatal(err)
				}
			}
			if err := c.Result("harbour", "", "", "Task feat-gate closed by its worker, Done when not met"); err != nil {
				t.Fatal(err)
			}
			if err := close(c, worker.ID); err != nil {
				t.Fatal(err)
			}
			find := func() (session.Info, bool) {
				all, err := c.List()
				if err != nil {
					t.Fatal(err)
				}
				for _, s := range all {
					if s.ID == worker.ID {
						return s, true
					}
				}
				return session.Info{}, false
			}
			time.Sleep(time.Second)
			if got, lives := find(); !lives || got.Over == nil || got.Over.Task != "feat-gate" {
				t.Fatalf("after the close it lives: %v, %+v", lives, got.Over)
			}
			info, err := ReadInfo(p)
			if err != nil {
				t.Fatal(err)
			}
			view := listen(t, info).until("the report", func(e event) bool { return len(e.Reports) == 1 })
			if code := callAsWindow(t, p, "DELETE", "/api/reports/"+view.Reports[0].ID, nil, nil); code != http.StatusOK {
				t.Fatalf("Seen: %d", code)
			}
			for until := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
				if _, lives := find(); !lives {
					return
				}
				if time.Now().After(until) {
					t.Fatal("it lives on after Seen")
				}
			}
		})
	}
}
