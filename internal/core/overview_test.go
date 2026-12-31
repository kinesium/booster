package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/keeper"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/session"
)

// TestOverviewOverSocket drives the Overview's API as the CLI does, with a stand-in
// for kalfa that counts its runs.
func TestOverviewOverSocket(t *testing.T) {
	gittest.Isolate(t)
	app := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	p, _, _ := startCore(t)
	c := NewClient(p)
	if _, err := c.AddProject(app, ""); err != nil {
		t.Fatal(err)
	}
	view := func(refresh bool, wantRuns string) {
		t.Helper()
		v, err := c.Overview(context.Background(), refresh)
		if err != nil || len(v.Projects) != 1 || len(v.Projects[0].Tasks) != 1 {
			t.Fatalf("Overview: %+v, %v", v, err)
		}
		if task := v.Projects[0].Tasks[0]; task.ID != "build" || task.Worktree != app {
			t.Errorf("Task: %+v", task)
		}
		if a := v.Agents; len(a.Agents) != 1 || a.Agents[0].Name != "kalfa" || len(a.Errors) != 0 {
			t.Errorf("Agents: %+v", a)
		}
		runs, err := os.ReadFile(filepath.Join(p.Dir, "kalfa-runs"))
		if err != nil || string(runs) != wantRuns {
			t.Errorf("kalfa runs %q, %v, want %q", runs, err, wantRuns)
		}
	}
	known := func() (tree *overview.Tree) {
		t.Helper()
		if err := c.do(http.MethodGet, "/api/agents?known=1", nil, &tree); err != nil {
			t.Error(err)
		}
		return tree
	}
	if tree := known(); tree != nil {
		t.Errorf("a tree is known before kalfa ran: %+v", tree)
	}
	// Three runs for the Project, one for the personal layer, two for the
	// Agents and their threads; a test core does not nudge.
	view(false, "......")
	if tree := known(); tree == nil || len(tree.Agents) != 1 {
		t.Errorf("the known tree: %+v", tree)
	}
	view(false, "......")
	view(true, "............")

	// The name from before answers the same.
	var now, before json.RawMessage
	if err := errors.Join(c.do(http.MethodGet, "/api/overview", nil, &now), c.do(http.MethodGet, "/api/board", nil, &before)); err != nil || !bytes.Equal(now, before) {
		t.Errorf("/api/board: %v\n%s\nwant what /api/overview says:\n%s", err, before, now)
	}

	// The Agents tree comes from the same reads.
	var tree overview.Tree
	if err := c.do(http.MethodGet, "/api/agents", nil, &tree); err != nil || len(tree.Agents) != 1 || tree.Agents[0].Name != "kalfa" || len(tree.Folders) != 0 {
		t.Errorf("the Agents tree: %+v, %v", tree, err)
	}
	view(false, "............")
	if err := c.do(http.MethodGet, "/api/agents?refresh=1", nil, &tree); err != nil {
		t.Error(err)
	}
	view(false, "..................")
}

// TestOpenAnAgentOverSocket: the window opens an Agent, which starts its main
// session once; an Agent that can have none says why.
func TestOpenAnAgentOverSocket(t *testing.T) {
	gittest.Isolate(t)
	app := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	p, _, _ := startCoreAt(t, coreDir(t), func(any, string) {}, func(cfg *Config) {
		cfg.Keeper = keeper.New(keeper.Sources{
			Agents: func(context.Context) ([]kalfa.Agent, error) {
				o, err := cfg.Projects.Overview()
				if err != nil || len(o.Projects) != 1 {
					t.Fatalf("the Projects: %+v, %v", o, err)
				}
				return []kalfa.Agent{{Name: "app", Store: o.Projects[0].Worktrees[0].Key}, {Name: "finki"}}, nil
			},
			Projects: cfg.Projects.Overview,
			Sessions: cfg.Backend.List,
			Start:    cfg.Backend.Create, Due: func() []session.Info { return nil },
		}, keeper.Options{})
	})
	c := NewClient(p)
	if _, err := c.AddProject(app, ""); err != nil {
		t.Fatal(err)
	}
	var first, again session.Info
	size := map[string]any{"size": session.Size{Cols: 90, Rows: 20}}
	if err := c.do(http.MethodPost, "/api/agents/app/main", size, &first); err != nil {
		t.Fatal(err)
	}
	if first.KalfaAgent != "app" || first.KalfaRole != kalfa.RoleMain || first.Dir != app || first.Size.Cols != 90 {
		t.Errorf("started %+v", first)
	}
	if err := c.do(http.MethodPost, "/api/agents/app/main", size, &again); err != nil || again.ID != first.ID {
		t.Errorf("opened again: %+v, %v, want %s", again, err, first.ID)
	}
	if err := c.do(http.MethodPost, "/api/agents/finki/main", size, nil); err == nil || !strings.Contains(err.Error(), "it has no store") {
		t.Errorf("an Agent with no store: %v", err)
	}
	if list, err := c.List(); err != nil || len(list) != 1 {
		t.Errorf("the sessions: %+v, %v", list, err)
	}

	const threads = "/api/agents/app/threads"
	words := session.Spec{Kind: session.KindClaude, Prompt: "The tide table", Size: session.Size{Cols: 90, Rows: 20}}
	if err := c.do(http.MethodPost, threads, words, nil); err == nil || !strings.Contains(err.Error(), errOperator.Error()) {
		t.Errorf("an agent began a thread: %v", err)
	}
	var second session.Info
	if status := callAsWindow(t, p, http.MethodPost, threads, words, &second); status != http.StatusOK || second.ID == first.ID || !second.IsThreadOf("app") || second.Dir != app || second.First != "The tide table" {
		t.Errorf("the window began %+v, status %d", second, status)
	}
	words.Prompt = ""
	if status := callAsWindow(t, p, http.MethodPost, threads, words, nil); status != http.StatusBadRequest {
		t.Errorf("a thread with no words: status %d", status)
	}
	if err := c.do(http.MethodPost, "/api/agents/app/main", size, &again); err != nil || again.ID != first.ID {
		t.Errorf("opened beside the second one: %+v, %v, want %s", again, err, first.ID)
	}
}

// TestTheListOfTheSessionsHasTheShortIDs that kalfa gives their work, and a main
// session has none.
func TestTheListOfTheSessionsHasTheShortIDs(t *testing.T) {
	gittest.Isolate(t)
	app := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	dir := coreDir(t)
	p, _, _ := startCoreAt(t, dir, func(any, string) {})
	c := NewClient(p)
	if _, err := c.AddProject(app, ""); err != nil {
		t.Fatal(err)
	}
	worker, err := c.Create(session.Spec{Kind: session.KindClaude, Dir: app, KalfaAgent: "kalfa", KalfaRole: kalfa.RoleWorker})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Create(session.Spec{Kind: session.KindClaude, Dir: app, KalfaAgent: "kalfa", KalfaRole: kalfa.RoleMain}); err != nil {
		t.Fatal(err)
	}
	said := `{"schema":2,"tasks":[{"id":"look","shortId":"m3e3","status":"open","session":{"host":"booster","id":"` + worker.ID + `"}}]}`
	if err := os.WriteFile(filepath.Join(dir, "kalfa-task-list.json"), []byte(said), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Overview(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline) && got[worker.ID] == ""; time.Sleep(20 * time.Millisecond) {
		list, err := c.List()
		if err != nil {
			t.Fatal(err)
		}
		got = map[string]string{}
		for _, s := range list {
			got[s.ID] = s.ShortID
		}
	}
	if len(got) != 2 || got[worker.ID] != "m3e3" {
		t.Errorf("got %v", got)
	}
	for id, short := range got {
		if id != worker.ID && short != "" {
			t.Errorf("the main session has %q", short)
		}
	}
}
