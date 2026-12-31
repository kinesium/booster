package owners

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

const requestKey = "request "

type view struct {
	now      time.Time
	ids      []string
	live     map[string]session.Info
	work     map[string]overview.SessionWork
	over     map[string]session.Over
	owner    map[string]string
	parts    map[string][]string
	requests []kalfa.Request
	machine  string
}

func (o *Owners) view(projects []project.Detail, now time.Time) view {
	sessions := o.src.Sessions()
	v := view{now: now, live: map[string]session.Info{}, work: o.src.Works(sessions, projects), over: o.src.Over(), owner: map[string]string{}, parts: map[string][]string{}, requests: o.src.Requests(), machine: o.src.Machine()}
	for _, s := range sessions {
		if s.Status != nil && s.Shown != nil {
			v.ids = append(v.ids, s.ID)
			v.live[s.ID] = s
		}
	}
	for _, id := range v.ids {
		if owner := v.ownerOf(v.live[id]); owner != "" {
			v.owner[id] = owner
			v.parts[owner] = append(v.parts[owner], id)
		}
	}
	return v
}

func (v view) hasOpenWork(s session.Info) bool {
	_, isOver := v.over[s.ID]
	w, isKnown := v.work[s.ID]
	return s.HasOwnWork() && !isOver && (!isKnown || w.Open)
}

func (v view) ownerOf(s session.Info) string {
	starter := cmp.Or(v.work[s.ID].Starter, s.StartedBy)
	of, lives := v.live[starter]
	if !lives || starter == s.ID || !s.HasOwnWork() || !v.hasOpenWork(of) || phaseOf(of) == ended {
		return ""
	}
	return starter
}

type phase string

const (
	ended   phase = "ended"
	asks    phase = "asks"
	wonders phase = "wonders"
	works   phase = "works"
	rests   phase = "rests"
)

func phaseOf(s session.Info) phase {
	switch {
	case s.Stopped != nil && !s.Stopped.Asleep:
		return ended
	case s.Status.State == agentstate.Waiting:
		return asks
	case s.Shown.Question != "":
		return wonders
	case s.Shown.State != agentstate.Idle, s.Status.Background > 0, s.Status.Planned > 0, s.Waiting != nil, s.Restart != "":
		return works
	}
	return rests
}

func questionOf(s session.Info) agentstate.Question {
	if phaseOf(s) != wonders {
		return agentstate.Question{}
	}
	return agentstate.Question{Text: s.Shown.Question, Asked: s.Shown.Since}
}

func isSame(q, other agentstate.Question) bool {
	return q.Text == other.Text && q.Asked.Equal(other.Asked)
}

func restsSince(s session.Info) time.Time {
	if s.Stopped != nil {
		return s.Stopped.At
	}
	return s.Status.Since
}

func askerOf(r kalfa.Request) string {
	if r.From.Session == nil || r.From.Session.Host != kalfa.HostBooster {
		return ""
	}
	return r.From.Session.ID
}

func (v view) requestOf(key string) (kalfa.Request, bool) {
	id, isRequest := strings.CutPrefix(key, requestKey)
	if !isRequest {
		return kalfa.Request{}, false
	}
	for _, r := range v.requests {
		if r.ID == id {
			return r, true
		}
	}
	return kalfa.Request{}, true
}

func (v view) worksOn(r kalfa.Request) bool {
	for _, ref := range receiversOf(r) {
		if _, lives := v.live[ref.ID]; lives {
			return true
		}
	}
	return false
}

func receiversOf(r kalfa.Request) []kalfa.HostSession {
	var out []kalfa.HostSession
	if r.Taker != nil {
		out = append(out, *r.Taker)
	}
	if r.Sessions != nil && r.Sessions.Receiver != nil {
		out = append(out, *r.Sessions.Receiver)
	}
	return out
}

func (v view) isElsewhere(r kalfa.Request) bool {
	refs := receiversOf(r)
	if len(refs) == 0 && r.From.Session != nil {
		refs = append(refs, *r.From.Session)
	}
	for _, ref := range refs {
		if ref.Machine != "" && ref.Machine != v.machine {
			return true
		}
	}
	return false
}

func (v view) isLeft(r kalfa.Request) bool {
	return r.Live() && !r.WaitsForAsker() && r.Waits != kalfa.WaitsOperator && !v.worksOn(r) && !v.isElsewhere(r) && v.now.Sub(r.Last.At) >= startsWithin
}

func (v view) sentBy(id string) (left *kalfa.Request, goes bool) {
	for _, r := range v.requests {
		switch {
		case askerOf(r) != id || !r.Live() || r.WaitsForAsker() || v.worksOn(r):
		case v.isLeft(r):
			left = &r
		default:
			return nil, true
		}
	}
	return left, false
}

func (v view) whyOf(id string, stops map[string]stop) string {
	for _, part := range v.parts[id] {
		st, name := stops[part], v.live[part].Label()
		switch {
		case !st.isGivenTo(id) || !v.hasOpenWork(v.live[part]):
		case st.Question.Text != "":
			return fmt.Sprintf("It gave no answer to its part “%s”, which asks: %s", name, st.Question.Text)
		default:
			return fmt.Sprintf("Its part “%s” stopped, and nothing else goes on.", name)
		}
	}
	if r, _ := v.sentBy(id); r != nil {
		return fmt.Sprintf("No session works on its request to %s: %s", r.To, r.Summary)
	}
	return "It stopped and does not say what it waits for."
}

func promptOf(part session.Info, w overview.SessionWork, st stop) string {
	name := part.Label()
	if part.ShortID != "" {
		name += " (" + part.ShortID + ")"
	}
	work := "request " + w.Thread
	if w.Thread == "" {
		work = "Task " + w.Task
	}
	if st.Question.Text == "" {
		return fmt.Sprintf(`booster part %[1]s stopped: “%[2]s”, a part of your Task, ended its turn. Its work is open, and it names nothing that it waits for.

Its work is %[3]s. Its last words: booster transcript %[1]s. Have it go on with booster prompt %[1]s '<what to do>', or do what it needs. When it waits for something that neither of you can bring about, leave it and end your turn: booster tells the Operator that your Task stands still.`, part.ID, name, work)
	}
	return fmt.Sprintf(`booster part %[1]s asks: “%[2]s”, a part of your Task, ended its turn with a question. You are its owner, so the answer is yours to give, and the Operator does not see the question.

It asks: %[4]s

Its work is %[3]s. All that it said: booster transcript %[1]s. Answer from the goal and the decisions of your Task: booster prompt %[1]s '<the answer>'. When only the Operator can answer, ask them here, in your own words and with what is at stake, and give the part their answer after that. A step that needs the Operator's own yes, such as a release or an install, you do yourself after that yes.`, part.ID, name, work, st.Question.Text)
}
