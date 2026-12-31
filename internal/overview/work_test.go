package overview

import (
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

func TestTheWorkOfASession(t *testing.T) {
	const worker, request, orchestrator = kalfa.RoleWorker, kalfa.RoleRequest, kalfa.RoleOrchestrator
	task := func(id, status, session, branch string, closed time.Duration) kalfa.Task {
		out := kalfa.Task{ID: id, Status: status, Branch: branch, Started: "2026-11-30"}
		if session != "" {
			out.Session = booster(session)
		}
		if at := noon.Add(closed); status == kalfa.StatusClosed {
			out.Closed, out.ClosedAt = at.Format(time.DateOnly), &at
		}
		return out
	}
	const open, over = kalfa.StatusOpen, kalfa.StatusClosed
	ended := thread("r-old", "infra", "kalfa", nil, nil, booster("q"))
	ended.Status, ended.Last.At = "done", noon.Add(-time.Hour)
	dropped := thread("r-dropped", "infra", "kalfa", booster("let-go"), booster("asker"), nil)
	dropped.Status, dropped.Last.At = "dropped", noon.Add(-time.Minute)
	w := pastWorld(t, nil)
	w.kalfa.requests = []kalfa.Request{ended, dropped, thread("r-1", "infra", "kalfa", booster("again"), booster("asker"), nil)}
	older := ended
	older.ID, older.Last.At = "r-older", noon.Add(-2*time.Hour)
	w.kalfa.requests = append(w.kalfa.requests, older)
	w.kalfa.tasks = map[string][]kalfa.Task{"/src/booster": {
		task("first", over, "w", "", -3*time.Hour), task("second", over, "w", "", -time.Hour),
		task("closed", over, "went-on", "", -time.Hour), task("newer", open, "went-on", "", 0),
		task("feat", over, "", "feat", -time.Hour),
	}, "/src/kalfa": {task("feat", open, "", "other", 0)}}
	w.viewUntilTheTasksAreKept(t)
	on := func(id, role, dir string) session.Info { return in(of(id, role, "m"), dir) }
	for _, c := range []struct {
		s            session.Info
		task, thread string
		isOpen       bool
		ended        time.Duration
	}{
		{on("w", worker, "/src/booster"), "second", "", false, -time.Hour},
		{on("went-on", orchestrator, "/src/booster"), "newer", "", true, 0},
		{on("by-branch", worker, "/src/booster-feat"), "feat", "", false, -time.Hour},
		{on("q", request, "/src/kalfa"), "", "r-old", false, -time.Hour},
		{on("again", request, "/src/kalfa"), "", "r-1", true, 0},
		{on("asker", request, "/src/kalfa"), "", "r-1", true, 0},
		{on("let-go", request, "/src/kalfa"), "", "r-dropped", false, -time.Minute},
		{on("none", request, "/src/kalfa"), "", "", false, 0},
		{on("w", kalfa.RoleMain, "/src/booster"), "", "", false, 0},
	} {
		got, ok := w.Tasks(nil, w.projects).WorkOf(c.s)
		if ok != (c.task+c.thread != "") || got.Task != c.task || got.Thread != c.thread || got.Open != c.isOpen || got.SameID != (c.task == "feat") || ok && got.Began.IsZero() {
			t.Errorf("%s: %+v, %v", c.s.ID, got, ok)
		}
		if want := map[bool]string{true: "o/booster"}[c.task != ""]; got.Repository != want {
			t.Errorf("%s: the repository %q, want %q", c.s.ID, got.Repository, want)
		}
		if ok && !c.isOpen && !got.Ended.Equal(noon.Add(c.ended)) {
			t.Errorf("%s ended at %v", c.s.ID, got.Ended)
		}
	}
}

func TestWhoseMoveTheWorkOfASessionIs(t *testing.T) {
	w := pastWorld(t, nil)
	w.kalfa.tasks = map[string][]kalfa.Task{"/src/booster": {{ID: "t", Status: kalfa.StatusOpen, Session: booster("w")}}}
	works := func(r kalfa.Request) map[string]SessionWork {
		w.kalfa.requests = []kalfa.Request{r}
		w.viewUntilTheTasksAreKept(t)
		on := func(id, role, dir string) session.Info { return in(of(id, role, "m"), dir) }
		tasks, out := w.Tasks(nil, w.projects), map[string]SessionWork{}
		for _, s := range []session.Info{on("asker", kalfa.RoleRequest, "/src/kalfa"), on("taker", kalfa.RoleRequest, "/src/kalfa"), on("w", kalfa.RoleWorker, "/src/booster")} {
			out[s.ID], _ = tasks.WorkOf(s)
		}
		return out
	}
	for _, c := range []struct {
		status, waits string
		asker, taker  bool
	}{
		{"open", "", true, false},
		{"question", "", false, true},
		{"answered", "", false, true},
		{"open", kalfa.WaitsOperator, true, true},
	} {
		r := thread("r-"+c.status+c.waits, "infra", "kalfa", booster("taker"), booster("asker"), nil)
		r.Status, r.Waits = c.status, c.waits
		w.now = w.now.Add(time.Hour)
		got := works(r)
		if got["asker"].Thread != r.ID || got["asker"].OthersMove != c.asker || got["taker"].OthersMove != c.taker {
			t.Errorf("%s %s: %+v", c.status, c.waits, got)
		}
		if got["w"].OthersMove || got["w"].Project != "booster" {
			t.Errorf("the worker: %+v", got["w"])
		}
	}
}

func TestAnAnswerThatWaitsForAConversation(t *testing.T) {
	w := pastWorld(t, nil)
	w.src.Machine = func() string { return "here" }
	of := func(agent, machine, status string) SessionWork {
		r := by(&kalfa.HostSession{Host: kalfa.HostBooster, ID: "talk", Machine: machine}, thread("r-"+agent+machine+status, agent, "kalfa", booster("q"), nil, nil))
		r.Status, r.Last.At = status, noon
		w.kalfa.requests = []kalfa.Request{r}
		w.now = w.now.Add(time.Hour)
		w.viewUntilTheTasksAreKept(t)
		got, ok := w.Tasks(nil, w.projects).WorkOf(in(session.Info{ID: "q", KalfaAgent: "kalfa", KalfaRole: kalfa.RoleRequest}, "/src/kalfa"))
		if !ok || got.Thread != r.ID || !got.Open || got.Starter != "talk" {
			t.Fatalf("%s: %+v, %v", r.ID, got, ok)
		}
		return got
	}
	for _, c := range []struct {
		agent, machine, status string
		waits                  bool
	}{
		{kalfa.RoleConversation, "here", "answered", true},
		{kalfa.RoleConversation, "", "answered", true},
		{kalfa.RoleConversation, "there", "answered", false},
		{kalfa.RoleConversation, "here", "question", false},
		{kalfa.RoleConversation, "here", "taken", false},
		{"infra", "here", "answered", false},
	} {
		if got := of(c.agent, c.machine, c.status); got.Answered.Equal(noon) != c.waits || got.Answered.IsZero() == c.waits {
			t.Errorf("%+v: answered %v", c, got.Answered)
		}
	}
}
