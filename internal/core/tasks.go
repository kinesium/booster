package core

import (
	"regexp"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/feed"
	"github.com/stevetosak/booster/internal/kalfa"
)

var (
	// taskCommand is a command that writes a Task Record: a part that a session gives
	// away stands in the Record of its own Task.
	taskCommand   = regexp.MustCompile(`\bkalfa (planner |agents )?(task|section|worker|orchestrator|request)\b`)
	threadCommand = regexp.MustCompile(`\bkalfa (agents )?request\b`)
)

// followTasks has the Tasks of a Project and the request threads read again when
// something says that they changed, so that the window shows it within seconds and
// nothing runs at rest. The signs in the feed are: an agent's session that starts, ends
// or leaves its turn, and a card that is tied to another Task. The end of one of kalfa's
// commands (see afterCommand), the word that a session's work is over and a result that
// comes are signs of their own calls.
func (s *Server) followTasks() {
	views, stop := s.feed.Subscribe()
	defer stop()
	var last taskSigns
	for {
		select {
		case <-s.stopping:
			return
		case v := <-views:
			next := signsOf(v)
			projects, threads := next.changedSince(last)
			for project := range projects {
				s.overview.Changed(project)
			}
			if threads {
				s.overview.ThreadsChanged()
			}
			last = next
		}
	}
}

// afterCommand hears of a command by the agent's own report: the feed gathers the
// tools of a second, so a shorter command is in none of its views.
func (s *Server) afterCommand(id string, tool *agentwork.ToolReport) {
	if tool == nil || tool.Event != agentwork.Ended || !taskCommand.MatchString(tool.Detail) {
		return
	}
	if info, err := s.session(id); err == nil {
		s.overview.ChangedIn(info.ProjectDir())
	}
	if threadCommand.MatchString(tool.Detail) {
		s.overview.ThreadsChanged()
	}
}

// taskSigns is what a view says of where the Tasks may change.
type taskSigns struct {
	agents map[string]agentSign // by the session's id
	linked map[cards.Task]bool  // the Tasks that open cards are tied to, or wait for
}

type agentSign struct {
	project string // "" in none
	request bool   // it works on a request thread
	working bool
}

func signsOf(v feed.View) taskSigns {
	out := taskSigns{agents: map[string]agentSign{}, linked: map[cards.Task]bool{}}
	for _, ses := range v.Sessions {
		if ses.Status != nil {
			out.agents[ses.ID] = agentSign{
				project: ses.Project,
				request: ses.KalfaRole == kalfa.RoleRequest,
				working: ses.Status.State == agentstate.Working,
			}
		}
	}
	for _, c := range v.Cards {
		if c.Task != nil && c.Closed == nil && !c.Made {
			out.linked[*c.Task] = true
		}
		if c.Start != nil {
			if project, task, ok := cardwork.TaskOf(c.Start.For); ok {
				out.linked[cards.Task{Project: project, ID: task}] = true
			}
		}
	}
	return out
}

// changedSince gives the Projects whose Tasks may have changed since last, and
// whether the request threads may have.
func (now taskSigns) changedSince(last taskSigns) (projects map[string]bool, threads bool) {
	projects = map[string]bool{}
	moved := func(a agentSign) {
		if a.project != "" {
			projects[a.project] = true
		}
		threads = threads || a.request
	}
	for id, a := range now.agents {
		if before, had := last.agents[id]; !had || before.project != a.project || before.working && !a.working {
			moved(a)
		}
	}
	for id, a := range last.agents {
		if _, lives := now.agents[id]; !lives {
			moved(a)
		}
	}
	for task := range now.linked {
		if !last.linked[task] {
			projects[task.Project] = true
		}
	}
	return projects, threads
}
