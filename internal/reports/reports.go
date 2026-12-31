// Package reports tells the Operator what came of the work that a session gave
// away: a worker's or an orchestrator's Task that was closed, and a request that
// was answered or ended. The line that kalfa left of it (package results) names
// the work, and the rest is read from kalfa: the Task's close, or the thread. A
// report of which kalfa says no more than that line has the line alone.
package reports

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

// End is how the work ended; "" where kalfa does not say it.
type End string

const (
	Done    End = "done"
	NotDone End = "not-done"
	// Asks is a request of a conversation on which the other Agent asks back.
	Asks End = "asks"
)

// Report is what came of one piece of work.
type Report struct {
	ID string `json:"id"`
	// Agent is the one whose work it was; none for a request of a conversation.
	Agent string `json:"agent,omitempty"`
	// Session is the live session that it lies beside; for one of the Agent the
	// first thread. None while no thread of the Agent lives, and for a conversation
	// that is closed.
	Session string `json:"session,omitempty"`
	// OfAgent says that it lies beside each thread of the Agent, since no live
	// session started the work.
	OfAgent bool      `json:"ofAgent,omitempty"`
	At      time.Time `json:"at"`
	End     End       `json:"end,omitempty"`
	// Task is the closed Task; none for a request.
	Task    string `json:"task,omitempty"`
	Name    string `json:"name"`
	ShortID string `json:"shortId,omitempty"`
	// Project is the one of the Task.
	Project string `json:"project,omitempty"`
	// To is the Agent that a request went to.
	To string `json:"to,omitempty"`
	// Says is what is there now that was not there before.
	Says string `json:"says,omitempty"`
	// Proof shows that it is done, or why it is not.
	Proof string `json:"proof,omitempty"`
	Next  string `json:"next,omitempty"`

	NotChecked string     `json:"notChecked,omitempty"`
	NextCards  []NextCard `json:"nextCards,omitempty"`
	// Waits says that the next prompt still brings it to the agent.
	Waits bool `json:"waits,omitempty"`
	// By is the live session that did the work.
	By string `json:"by,omitempty"`

	Work   results.Work `json:"-"`
	WorkID string       `json:"-"`
	// Repository is the one of the Task, by its kalfa project key; none where kalfa
	// did not name it with the result.
	Repository string `json:"-"`

	cardClosed bool
}

// Starter is the session to which the report of a next card comes back; none where it is
// the Agent's, as this one is.
func (r Report) Starter() string {
	if r.OfAgent {
		return ""
	}
	return r.Session
}

// Sources is what the reports are made from.
type Sources struct {
	Results func([]session.Info) []results.Report
	Tasks   func([]session.Info, []project.Detail) overview.Tasks
	Agents  func() []kalfa.Agent
	// Card gives the title of the card that is tied to a Task, and when it was closed;
	// the zero time for an open one.
	Card func(project, task string) (title string, closed time.Time)

	Cards func([]session.Info, []project.Detail) func(id string) (cardwork.Card, bool)
}

// maxName is how many characters a request's summary may have as a name.
const maxName = 60

// Reports are those that the Operator has not put away, the oldest first. A result
// whose card was closed after it came has no report any more.
func (s Sources) Reports(sessions []session.Info, projects []project.Detail) []Report {
	return slices.DeleteFunc(s.kept(sessions, projects), func(r Report) bool { return r.cardClosed })
}

func (s Sources) kept(sessions []session.Info, projects []project.Detail) []Report {
	left := s.Results(sessions)
	out := make([]Report, 0, len(left)) // in JSON a list is never null
	if len(left) == 0 {
		return out
	}
	tasks, agents := s.Tasks(sessions, projects), s.Agents()
	works := worksOf(sessions, tasks)
	cards := sync.OnceValue(func() func(string) (cardwork.Card, bool) { return s.Cards(sessions, projects) })
	for _, l := range left {
		r := Report{ID: l.ID, Agent: l.Agent, Session: l.Session, OfAgent: l.OfAgent, At: l.At, Name: l.Text, Waits: l.Waits, Repository: l.Repository}
		if r.Agent == kalfa.RoleConversation {
			r.Agent = ""
		}
		r.Work, r.WorkID, _ = results.Names(l.Text)
		switch id := r.WorkID; r.Work {
		case results.OfTask:
			if t, ok := taskOf(id, l, tasks, projects, agents); ok {
				title, closed := s.Card(t.Project, t.ID)
				r.cardClosed = !closed.Before(l.At)
				r.ofTask(t, title)
				r.By = workerOn(func(w overview.SessionWork) bool { return w.Task == id && w.Repository == t.Repository }, l.Agent, works)
				if len(t.NextCards) > 0 && !r.cardClosed {
					find := cards()
					for _, id := range t.NextCards {
						r.NextCards = append(r.NextCards, nextCardOf(id, find))
					}
				}
			}
		case results.OfRequest:
			if thread, answer, ok := tasks.Thread(id); ok {
				r.ofRequest(thread, answer)
				r.By = workerOn(func(w overview.SessionWork) bool { return w.Thread == id }, thread.To, works)
			}
		}
		out = append(out, r)
	}
	return out
}

// taskOf finds the closed Task of a result by its id in the repository that kalfa named,
// else in those of the Agent, where of several with the id none is taken.
func taskOf(id string, of results.Report, tasks overview.Tasks, projects []project.Detail, agents []kalfa.Agent) (overview.WorkedTask, bool) {
	var found []overview.WorkedTask
	among := slices.DeleteFunc(slices.Clone(projects), func(p project.Detail) bool { return overview.Owner(p, agents) != of.Agent })
	if of.Repository != "" {
		among = nil
		if p, ok := project.WithKey(of.Repository, projects); ok {
			among = []project.Detail{p}
		}
	}
	for _, p := range among {
		if t, err := tasks.Find(p.Name, id); err == nil {
			found = append(found, t)
		}
	}
	if len(found) != 1 || found[0].Closing == nil || found[0].Closing.Err != "" {
		return overview.WorkedTask{}, false
	}
	return found[0], true
}

func (r *Report) ofTask(t overview.WorkedTask, title string) {
	r.Task, r.Name, r.ShortID, r.Project = t.ID, cmp.Or(title, t.Name()), t.ShortID, t.Project
	r.Says, r.Next = t.Closing.Text(kalfa.PartDone), said(t.Closing.Text(kalfa.PartNext))
	r.NotChecked = said(t.Closing.Text(kalfa.PartNotChecked))
	verdict, proof := kalfa.Answer(t.Closing.Text(kalfa.PartDoneWhen))
	r.Proof = proof
	switch verdict {
	case kalfa.Holds:
		r.End = Done
	case kalfa.NotMet:
		r.End = NotDone
	}
	if b := t.Closing.Brief; b != nil {
		r.Says, r.Proof = cmp.Or(b.Changed, r.Says), cmp.Or(b.Proof, b.Why, r.Proof)
		r.NotChecked = cmp.Or(said(b.NotChecked), r.NotChecked)
	}
	if end := t.HowItEnded(); end != nil && end.Is == kalfa.EndStopped {
		r.End = NotDone
	}
}

func (r *Report) ofRequest(t kalfa.Request, answer string) {
	r.Name, r.To, r.Proof = nameOf(t.Summary), t.To, strings.TrimSpace(answer)
	if t.ShortIDs != nil {
		r.ShortID = t.ShortIDs.Asker
	}
	switch t.Status {
	case "done", "answered":
		r.End = Done
	case "dropped":
		r.End = NotDone
	case "question":
		r.End = Asks
	}
	if r.Name != t.Summary {
		r.Says = t.Summary
	}
}

type liveWork struct {
	overview.SessionWork
	session, agent string
}

func worksOf(sessions []session.Info, tasks overview.Tasks) []liveWork {
	var out []liveWork
	for _, s := range sessions {
		if w, ok := tasks.WorkOf(s); ok {
			out = append(out, liveWork{w, s.ID, s.KalfaAgent})
		}
	}
	return out
}

// workerOn is the live session of an Agent that did the work of a Task or a request,
// else another one on it.
func workerOn(is func(overview.SessionWork) bool, agent string, works []liveWork) string {
	found := ""
	for _, w := range works {
		if is(w.SessionWork) && (found == "" || w.agent == agent) {
			found = w.session
		}
	}
	return found
}

// nameOf is a request's summary, or its first words.
func nameOf(summary string) string {
	r := []rune(summary)
	if len(r) <= maxName {
		return summary
	}
	first := string(r[:maxName])
	if i := strings.LastIndex(first, " "); i > 0 {
		first = first[:i]
	}
	return strings.TrimRight(first, ",;: ") + "…"
}

// said is a part of a close, or "" where its agent wrote that there is nothing.
func said(part string) string {
	switch strings.ToLower(strings.Trim(part, " .\n")) {
	case "none", "nothing", "-", "–", "—":
		return ""
	}
	return part
}
