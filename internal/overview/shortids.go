package overview

import (
	"slices"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

// ShortIDs are kalfa's short ids of what the sessions work on, by the session's
// id: that of its Task for a worker and an orchestrator, and for a request session
// that of its side of the thread. Any other session has none, and neither has one
// of which kalfa did not say it. To make them runs no kalfa.
func (o *Overview) ShortIDs(sessions []session.Info, projects []project.Detail) map[string]string {
	t := o.Tasks(nil, projects)
	o.mu.Lock()
	agents, finished := o.owners, o.finished
	o.mu.Unlock()
	threads, owners := slices.Concat(t.threads, finished), ownersOf(agents)
	out := map[string]string{}
	for _, s := range sessions {
		id := ""
		switch s.KalfaRole {
		case kalfa.RoleRequest:
			id = shortIDOn(threads, s.ID)
		case kalfa.RoleWorker, kalfa.RoleOrchestrator:
			if task := t.everTaskOf(s, owners); task != nil {
				id = task.ShortID
			}
		}
		if id != "" {
			out[s.ID] = id
		}
	}
	return out
}

// everTaskOf is the Task of a session, also of one that finished it, and one that
// was closed too long ago for the Overview.
func (k known) everTaskOf(s session.Info, owners owners) *kalfa.Task {
	if s.Finished != nil {
		agent, ok := owners.agentOf(s, k.projects)
		if !ok {
			return nil
		}
		return k.finishedTask(s.Finished.Task, owners, agent)
	}
	if _, task := k.taskOf(s); task != nil {
		return task
	}
	_, task := k.oldTaskOf(s)
	return task
}

// shortIDOn is that of a request session's side of its thread, the first one that
// it works on.
func shortIDOn(threads []kalfa.Request, session string) string {
	for _, r := range threads {
		switch {
		case r.ShortIDs == nil:
		case receives(r, session):
			return r.ShortIDs.Receiver
		case asks(r, session):
			return r.ShortIDs.Asker
		}
	}
	return ""
}
