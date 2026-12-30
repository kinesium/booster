package cardwork

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

// WorkNames are the names of the work that the sessions have from kalfa, by the
// session's id: the title of the card that is tied to its Task, else the Task's
// own name, and for a request session what its thread asks. A main session has
// none, since it has any number of works one after the other, and neither has a
// session of no such work, or one of which kalfa did not say it yet.
func (d *Deck) WorkNames(sessions []session.Info, projects []project.Detail) map[string]string {
	n := d.at(sessions, projects)
	out := map[string]string{}
	for _, s := range sessions {
		if s.Kind == session.KindShell || s.KalfaRole == kalfa.RoleMain {
			continue
		}
		if name := n.workName(s); name != "" {
			out[s.ID] = name
		}
	}
	return out
}

func (d *Deck) SessionOn(task string) (session.Info, error) {
	n, err := d.now()
	if err != nil {
		return session.Info{}, err
	}
	var found *session.Info
	for _, t := range n.tasks.Live() {
		if t.ID != task {
			continue
		}
		if slices.ContainsFunc(n.stored, func(c cards.Card) bool { return c.Closed == nil && isTask(c.Task, t) }) {
			return *t.Session, nil
		}
		found = cmp.Or(found, t.Session)
	}
	if found == nil {
		return session.Info{}, fmt.Errorf("%w: none works on the Task %s", session.ErrNoSession, task)
	}
	return *found, nil
}

func (n now) workName(s session.Info) string {
	if thread, ok := n.tasks.ThreadOf(s); ok {
		return thread.Summary
	}
	task, ok := n.tasks.Of(s)
	if !ok {
		return ""
	}
	for _, c := range n.stored {
		if c.Title != "" && isTask(c.Task, task) {
			return c.Title
		}
	}
	return task.Name()
}
