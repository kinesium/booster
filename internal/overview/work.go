package overview

import (
	"slices"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

// SessionWork is the piece of work that a session was started for, as kalfa said it
// last.
type SessionWork struct {
	Task, Thread string
	Repository   string // the kalfa project key of the Task's; none for a thread
	Open         bool
	Ended        time.Time // of work that is not open
	Began        time.Time // when the read of kalfa that says so began
	Starter      string    // the session that gets its result
	SameID       bool      // another Project has a Task with the same id
	Project      string    // of the Task; none for a thread
	OthersMove   bool      // the other side of its thread, or the Operator, has the next move
	Answered     time.Time // of an open thread that waits for the done of its Starter, a conversation on this machine
}

// Works are the pieces of work of the sessions that have one, by the sessions' ids.
func (o *Overview) Works(sessions []session.Info, projects []project.Detail) map[string]SessionWork {
	t, out := o.Tasks(sessions, projects), map[string]SessionWork{}
	for _, s := range sessions {
		if w, ok := t.WorkOf(s); ok {
			out[s.ID] = w
		}
	}
	return out
}

// WorkOf is the work of a worker, an orchestrator or a request session: its open Task
// or its live thread, else the last one that ended. ok is false for any other session,
// and where kalfa did not say it.
func (t Tasks) WorkOf(s session.Info) (_ SessionWork, ok bool) {
	if !s.HasOwnWork() {
		return SessionWork{}, false
	}
	i, task := t.taskOf(s)
	if task == nil {
		i, task = t.oldTaskOf(s)
	}
	isRequest := s.KalfaRole == kalfa.RoleRequest
	if task != nil && isTaskOf(*task, s) && (!isRequest || task.Status == kalfa.StatusOpen) {
		return SessionWork{Task: task.ID, Repository: repositoryOf(t.projects[i]), Open: task.Status == kalfa.StatusOpen, Ended: task.ClosedMoment(), Began: t.last[i].list.began, Starter: starterOf(s, task), SameID: t.isElsewhere(i, task.ID), Project: t.projects[i].Name}, true
	}
	if !isRequest {
		return SessionWork{}, false
	}
	isOn := func(r kalfa.Request) bool { return receives(r, s.ID) || asks(r, s.ID) }
	if i := slices.IndexFunc(t.threads, isOn); i >= 0 {
		r := t.threads[i]
		w := SessionWork{Thread: r.ID, Open: true, Began: t.asked, Starter: askerOf(r), OthersMove: r.Waits == kalfa.WaitsOperator || r.WaitsForAsker() == receives(r, s.ID)}
		if r.Status == "answered" && t.isOfConversationHere(r) {
			w.Answered = r.Last.At
		}
		return w, true
	}
	var last *kalfa.Request
	for _, r := range t.ended {
		if isOn(r) && (last == nil || r.Last.At.After(last.Last.At)) {
			last = &r
		}
	}
	if last == nil {
		return SessionWork{}, false
	}
	return SessionWork{Thread: last.ID, Ended: last.Last.At, Began: t.asked, Starter: askerOf(*last)}, true
}

func (t Tasks) isElsewhere(project int, task string) bool {
	for i, w := range t.work {
		if i != project && (hasTask(w.tasks, task) || hasTask(w.old, task)) {
			return true
		}
	}
	return false
}

func hasTask(tasks []kalfa.Task, id string) bool {
	for i := range tasks {
		if tasks[i].ID == id {
			return true
		}
	}
	return false
}

// isTaskOf says that a Task is the session's own, and not that of another session
// that worked on the same branch.
func isTaskOf(t kalfa.Task, s session.Info) bool {
	return is(t.Session, s.ID) || movedFrom(t, s) || t.Session == nil && s.KalfaRole == kalfa.RoleWorker
}

func (t Tasks) isOfConversationHere(r kalfa.Request) bool {
	return r.From.Agent == kalfa.RoleConversation && askerOf(r) != "" && (r.From.Session.Machine == "" || r.From.Session.Machine == t.machine)
}

func askerOf(r kalfa.Request) string {
	if r.From.Session == nil || r.From.Session.Host != kalfa.HostBooster {
		return ""
	}
	return r.From.Session.ID
}
