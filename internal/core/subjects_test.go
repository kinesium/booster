package core

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/keeper"
	"github.com/stevetosak/booster/internal/proposal"
	"github.com/stevetosak/booster/internal/session"
)

const otherWords = "The checks of each pull request take far too long, I want a way of work in which they are faster"

func TestTheWindowTakesAnOffer(t *testing.T) {
	gittest.Isolate(t)
	app := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	judge := filepath.Join(t.TempDir(), "judge")
	if err := os.WriteFile(judge, []byte("#!/bin/sh\ncat >/dev/null\nprintf '%s' '{\"type\":\"result\",\"subtype\":\"success\",\"result\":\"the mail / the checks\\n+ Faster checks\"}'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	var offers *proposal.Offers
	p, _, _ := startCoreAt(t, coreDir(t), func(any, string) {}, func(cfg *Config) {
		cfg.Keeper = keeper.New(keeper.Sources{
			Agents: func(context.Context) ([]kalfa.Agent, error) {
				o, err := cfg.Projects.Overview()
				if err != nil || len(o.Projects) != 1 {
					t.Fatalf("the Projects: %+v, %v", o, err)
				}
				return []kalfa.Agent{{Name: "app", Store: o.Projects[0].Worktrees[0].Key}}, nil
			},
			Projects: cfg.Projects.Overview, Sessions: cfg.Backend.List, Start: cfg.Backend.Create, Due: func() []session.Info { return nil },
		}, keeper.Options{})
		offers = proposal.New(proposal.Options{
			Sessions: cfg.Backend.List, On: func() bool { return true }, Limits: func() *agentwork.Limits { return nil },
			Program: judge, Env: os.Environ(), Dir: t.TempDir(), OnChange: func() {},
		})
		cfg.Proposals = offers
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go offers.Run(ctx)
	c := NewClient(p)
	if _, err := c.AddProject(app, ""); err != nil {
		t.Fatal(err)
	}
	size := map[string]any{"size": session.Size{Cols: 90, Rows: 20}}
	var first, next session.Info
	if err := c.do(http.MethodPost, "/api/agents/app/main", size, &first); err != nil {
		t.Fatal(err)
	}
	path := "/api/sessions/" + first.ID + "/proposal"
	if code := callAsWindow(t, p, "POST", path, size, nil); code != http.StatusNotFound {
		t.Errorf("with no offer: %d, want 404", code)
	}
	for _, words := range []string{"Mail on staging gets lost", otherWords} {
		offers.Heard(first.ID, agentstate.Report{Event: agentstate.Prompted, Prompt: words}, true)
	}
	for end := time.Now().Add(10 * time.Second); len(offers.Open()) == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no offer came in 10 s")
		}
	}
	if code := call(t, p, "POST", path, size, nil); code != http.StatusForbidden {
		t.Errorf("an agent takes it: %d, want 403", code)
	}
	if code := callAsWindow(t, p, "POST", path, size, &next); code != http.StatusOK || next.ID == first.ID || !next.IsThreadOf("app") || next.Dir != app {
		t.Errorf("the new thread: %d, %+v", code, next)
	}
	if len(offers.Open()) != 0 {
		t.Error("the offer still stands")
	}
}

func TestOnlyTheWindowSaysTheOperatorsWords(t *testing.T) {
	p, srv, _ := startCore(t)
	path := "/api/sessions/" + createIn(t, srv, session.KindClaude, t.TempDir()).ID + "/words"
	if code := call(t, p, "POST", path, map[string]string{"text": "go on"}, nil); code != http.StatusForbidden {
		t.Errorf("an agent says them: %d, want 403", code)
	}
	if code := callAsWindow(t, p, "POST", path, map[string]string{"text": " \n"}, nil); code != http.StatusBadRequest {
		t.Errorf("no words: %d, want 400", code)
	}
}
