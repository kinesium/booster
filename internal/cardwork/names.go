package cardwork

import (
	"errors"
	"fmt"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

var errWhichTask = errors.New("it is not known which Task is meant")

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

func (d *Deck) SessionOn(task string, projects ...string) (session.Info, error) {
	return d.sessionOn(d.src.Projects, task, projects...)
}

func (d *Deck) sessionOn(read ProjectsRead, task string, projects ...string) (session.Info, error) {
	n, err := d.nowIn(read)
	if err != nil {
		return session.Info{}, err
	}
	var found []overview.WorkedTask
	for _, project := range projects {
		t, err := n.tasks.Find(project, task)
		switch {
		case errors.Is(err, overview.ErrNoTask):
		case err != nil:
			return session.Info{}, err
		case t.Status == kalfa.StatusOpen:
			found = append(found, t)
		}
	}
	if len(found) > 1 {
		return session.Info{}, fmt.Errorf("%w: several Projects have an open Task %s", errWhichTask, task)
	}
	if len(found) == 0 || found[0].Session == nil {
		return session.Info{}, fmt.Errorf("%w: none works on the Task %s", session.ErrNoSession, task)
	}
	return *found[0].Session, nil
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
