package overview

import (
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

func withShortIDs(r kalfa.Request, asker, receiver string) kalfa.Request {
	r.ShortIDs = &struct {
		Asker    string `json:"asker,omitempty"`
		Receiver string `json:"receiver,omitempty"`
	}{asker, receiver}
	return r
}

func shortIDsWorld(t *testing.T, short bool) *world {
	t.Helper()
	const worker, request, main, orchestrator = kalfa.RoleWorker, kalfa.RoleRequest, kalfa.RoleMain, kalfa.RoleOrchestrator
	w := treeWorld(
		of("m", main, ""), of("o", orchestrator, "m"), in(of("w", worker, "m"), "/src/kalfa-fix"), of("named", worker, "o"), of("no-task", worker, "m"),
		of("receives", request, ""), of("takes", request, ""), of("asks", request, ""), of("answered", request, ""), of("no-thread", request, ""),
		in(of("mine", "", ""), "/src/kalfa-fix"), in(session.Info{ID: "sh", Kind: session.KindShell}, "/src/kalfa-fix"),
		in(of("late", worker, "m"), "/src/booster-feat"),
	)
	old := noon.AddDate(0, 0, -ClosedDays-1).Format(time.DateOnly)
	tasks := []kalfa.Task{
		{ID: "on-main", ShortID: "a2a2", Status: "open", Branch: "main"},
		{ID: "whole", ShortID: "k7p4", Status: "open", Session: booster("o")},
		{ID: "fix", ShortID: "m3e3", Status: "open", Branch: "fix"},
		{ID: "look", ShortID: "b5c6", Status: "open", Session: booster("named")},
	}
	late := []kalfa.Task{{ID: "late", ShortID: "h8h9", Status: "closed", Closed: old, Branch: "feat"}}
	threads := []kalfa.Request{
		withShortIDs(thread("r1", "infra", "kalfa", nil, nil, booster("receives")), "c3c3", "d4d4"),
		withShortIDs(thread("r2", "infra", "kalfa", booster("takes"), nil, nil), "e5e5", "f6f6"),
		withShortIDs(thread("r3", "kalfa", "infra", booster("elsewhere"), booster("asks"), booster("elsewhere")), "g7g7", "h8h8"),
		withShortIDs(thread("r4", "infra", "kalfa", booster("m"), nil, booster("answered")), "j9j9", "n2n2"),
	}
	threads[3].Status = "done"
	if !short {
		for _, of := range [][]kalfa.Task{tasks, late} {
			for i := range of {
				of[i].ShortID = ""
			}
		}
		for i := range threads {
			threads[i].ShortIDs = nil
		}
	}
	w.kalfa.tasks = map[string][]kalfa.Task{"/src/kalfa": tasks, "/src/booster": late}
	w.kalfa.requests = threads
	w.kalfa.errs = map[string]error{}
	kept := make(chan struct{}, len(w.projects))
	w.src.OnTasks = func() { kept <- struct{}{} }
	w.view(t, true)
	for range w.projects {
		<-kept
	}
	w.src.OnTasks = nil
	return w
}

// TestShortIDs: a worker, an orchestrator and a request session have the one of
// their own work, on either side of a thread and after its end; a main session, one
// of the Operator's, a shell and one with no work have none.
func TestShortIDs(t *testing.T) {
	w := shortIDsWorld(t, true)
	want := map[string]string{"o": "k7p4", "w": "m3e3", "named": "b5c6", "late": "h8h9", "receives": "d4d4", "takes": "f6f6", "asks": "g7g7", "answered": "n2n2"}
	if got := w.ShortIDs(w.sessions, w.projects); !maps.Equal(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	w.kalfa.errs["requests /home/op"], w.kalfa.errs["tasks /src/kalfa"] = errors.New("no answer"), errors.New("no answer")
	w.kalfa.requests = nil
	w.view(t, true)
	if got := w.ShortIDs(w.sessions, w.projects); !maps.Equal(got, want) {
		t.Errorf("with kalfa gone: %v", got)
	}
}

func TestAnOlderKalfaGivesNoShortIDs(t *testing.T) {
	w := shortIDsWorld(t, false)
	if got := w.ShortIDs(w.sessions, w.projects); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

// TestAFinishedSessionKeepsItsShortID, also with its worktree gone.
func TestAFinishedSessionKeepsItsShortID(t *testing.T) {
	w := shortIDsWorld(t, true)
	done := in(of("w", kalfa.RoleWorker, "m"), "/src/kalfa-fix")
	done.Finished = &session.Finish{Task: "fix", Text: "merged"}
	w.projects[0].Worktrees = w.projects[0].Worktrees[:1:1]
	if got := w.ShortIDs([]session.Info{done}, w.projects); got["w"] != "m3e3" {
		t.Errorf("got %v", got)
	}
}

func TestShortIDsBeforeTheFirstRead(t *testing.T) {
	w := newWorld(detail("app", project.Worktree{Dir: "/src/app", Branch: "main"}))
	if got := w.ShortIDs([]session.Info{agent("w", "/src/app", kalfa.RoleWorker, "", 0)}, w.projects); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}
