package core

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

func TestAConversationSleepsAndGetsItsResults(t *testing.T) {
	dir := coreDir(t)
	p, srv, _ := startCoreAt(t, dir, func(any, string) {})
	c := NewClient(p)
	talk, err := c.Create(session.Spec{Kind: session.KindClaude, KalfaRole: kalfa.RoleConversation, Prompt: "Two offers for a heating"})
	if err != nil {
		t.Fatal(err)
	}
	if name := filepath.Base(talk.Dir); !strings.HasSuffix(name, "-two-offers-for-a-heating") {
		t.Errorf("its folder is %s", talk.Dir)
	}
	if used := srv.recent.List().Folders; len(used) != 0 {
		t.Errorf("its folder is offered for new sessions: %v", used)
	}
	if err := c.Sleep(talk.ID); err == nil || !strings.Contains(err.Error(), session.ErrAwake.Error()) {
		t.Errorf("at its start it sleeps: %v", err)
	}
	for _, e := range []agentstate.Event{agentstate.Started, agentstate.Prompted, agentstate.Finished} {
		if err := c.Report(t.Context(), talk.ID, agentstate.Report{Event: e}); err != nil {
			t.Fatal(err)
		}
	}
	for until := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		if err = c.Sleep(talk.ID); err == nil || time.Now().After(until) {
			break
		}
	}
	list, lerr := c.List()
	if err != nil || lerr != nil || len(list) != 1 || !list[0].IsAsleep() {
		t.Fatalf("it does not sleep: %v, %v, %+v", err, lerr, list)
	}

	plain, err := c.Create(session.Spec{Kind: session.KindClaude, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Arrange([]string{plain.ID, talk.ID}); err != nil {
		t.Fatal(err)
	}
	if list, err := c.List(); err != nil || len(list) != 2 || list[0].Tab != 2 || list[1].Tab != 1 {
		t.Errorf("the tabs as they were arranged: %+v, %v", list, err)
	}
	for _, id := range []string{plain.ID, "unknown", ""} {
		if err := c.Result("", id, "", "x"); err == nil || !strings.Contains(err.Error(), "invalid result") {
			t.Errorf("a result with no Agent for %q: %v", id, err)
		}
	}
	if err := c.Result("", talk.ID, "", "while it sleeps"); err != nil {
		t.Error(err)
	}
	if err := c.Close(talk.ID); err != nil {
		t.Fatal(err)
	}
	if err := c.Result("", talk.ID, "", "after its close"); err != nil {
		t.Error(err)
	}
	if got := srv.results.Waiting(nil); len(got) != 2 || got[1].Text != "after its close" || got[1].OfAgent {
		t.Errorf("the results that wait: %+v", got)
	}
	if _, err := c.Prompt(talk.ID, session.Prompt{Text: "x", Submit: true, WhenIdle: true}); err == nil || !strings.Contains(err.Error(), session.ErrNoSession.Error()) {
		t.Errorf("a prompt to a closed one: %v", err)
	}
}
