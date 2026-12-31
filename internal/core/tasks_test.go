package core

import (
	"context"
	"net/http"
	"testing"

	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/session"
)

// TestASentRequestIsKnownAtTheEndOfItsCommand: also when the command is shorter than the
// second in which the feed gathers the tools.
func TestASentRequestIsKnownAtTheEndOfItsCommand(t *testing.T) {
	p, _, _ := startCore(t)
	c := NewClient(p)
	sender, err := c.Create(session.Spec{Kind: "agent", Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.do(http.MethodGet, "/api/agents", nil, nil); err != nil {
		t.Fatal(err)
	}
	knows := func(id string) bool {
		var tree overview.Tree
		if err := c.do(http.MethodGet, "/api/agents?known=1", nil, &tree); err != nil {
			t.Fatal(err)
		}
		for _, a := range tree.Agents {
			for _, r := range a.Threads {
				if r.ID == id {
					return true
				}
			}
		}
		return false
	}
	runs := func(command string) {
		t.Helper()
		for _, tool := range []agentwork.ToolReport{{Event: agentwork.Started, ID: "t", Name: "Bash", Detail: command}, {Event: agentwork.Ended, ID: "t", Detail: command}} {
			if err := c.ReportWork(context.Background(), sender.ID, agentwork.Report{Tool: &tool}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, r := range []struct{ id, command string }{
		{"price-of-a-berth", `printf 'What: the cost.\n' | kalfa agents request new --to kalfa --summary "The price"`},
		{"depth-of-the-pier", `cd /src && kalfa request new --to kalfa --summary "The depth"`},
	} {
		kalfaSays(t, p, "request-list", map[string]any{"schema": 1, "requests": []map[string]any{{"id": r.id, "to": "kalfa", "status": "open"}}, "problems": []string{}})
		if knows(r.id) {
			t.Fatalf("%s is known before its command ended", r.id)
		}
		runs(r.command)
		waitFor(t, r.id+" in the known tree", func() bool { return knows(r.id) })
	}
}

func TestWhichCommandsWriteARecordOrAThread(t *testing.T) {
	for command, want := range map[string]struct{ task, thread bool }{
		`cd x && kalfa task start "g"`:            {true, false},
		"kalfa planner section close Gate":        {true, false},
		`kalfa agents worker --branch feat/x "g"`: {true, false},
		"kalfa agents request answer r-1":         {true, true},
		"kalfa request done r-1":                  {true, true},
		"kalfa memory search request":             {},
		"make check":                              {},
	} {
		if task, thread := taskCommand.MatchString(command), threadCommand.MatchString(command); task != want.task || thread != want.thread {
			t.Errorf("%s: a Record %v, a thread %v, want %+v", command, task, thread, want)
		}
	}
}
