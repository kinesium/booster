// Package over ends the sessions whose work is over: a worker or an orchestrator whose
// Task was closed, whatever the answer to its Done when, and a request session whose
// request has ended. Such a session has no row in the Agents tree, unless its agent
// works or asks again. It can still be asked about its work until the Operator has seen
// the report on it (package reports), and sleeps after some rest.
//
// The end comes when the report is gone, in whatever way. The result of a part goes to
// an orchestrator or a request session as a prompt, so there is no report on it, and it
// ends with that session, its whole. One with neither ends after the rest. No end takes
// what the Operator left in a session: it comes once that is gone (Backend.End).
//
// kalfa says that the work is over with a call of its own, else the result that it
// leaves says so, else its list of the Tasks and the requests. Where a later read of that
// list has the work open again, nothing ends.
//
// An answered request goes on until its asker says done. Where a conversation asked and was
// closed, nobody says it, and kalfa cannot tell a closed conversation from one that sleeps.
// So the answer is the end then, until the conversation is brought back.
//
// A thread, which has no such end, sleeps after the same rest.
package over

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/feed"
	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/reports"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

// After is how long a session whose work is over rests before it sleeps, or ends where
// nothing else would end it.
const After = time.Hour

const (
	askAgain  = time.Second
	tryAgain  = time.Minute
	lookEvery = 10 * time.Minute
	readTakes = time.Minute
)

type Sources struct {
	Sessions func() []session.Info
	Works    func([]session.Info, []project.Detail) map[string]overview.SessionWork
	Reports  func([]session.Info, []project.Detail) []reports.Report
	End      func(id string, why session.Over) (session.WaitReason, error)
	Rest     func(id string) error
	// ReadTasks asks for a read of kalfa's Tasks in a folder, and ReadRequests for one of
	// its requests. Neither waits for it.
	ReadTasks    func(dir string)
	ReadRequests func()
	OnChange     func()
	After        time.Duration
}

type mark struct {
	session.Over
	// Whole is the session that got the result as a prompt.
	Whole string `json:"whole,omitempty"`
	// Told says that there was a report.
	Told bool `json:"told,omitempty"`
}

type file struct {
	Sessions map[string]mark `json:"sessions"`
}

type Ends struct {
	src  Sources
	path string
	now  func() time.Time
	poke chan struct{}

	looking sync.Mutex // held while the marks are worked out, and taken before mu

	mu     sync.Mutex
	marks  map[string]mark
	holds  map[string]session.WaitReason
	due    map[string]time.Time // since when a session is to end
	looks  map[any]string       // per window, the session on its screen
	leftAt map[string]time.Time // when a session left the last screen
	readOf map[string]time.Time // the last turn of a session for which a read was asked
}

func Open(path string, src Sources) (*Ends, error) {
	e := &Ends{src: src, path: path, now: time.Now, poke: make(chan struct{}, 1), holds: map[string]session.WaitReason{}, due: map[string]time.Time{}, looks: map[any]string{}, leftAt: map[string]time.Time{}, readOf: map[string]time.Time{}}
	if e.src.After <= 0 {
		e.src.After = After
	}
	var f file
	if _, err := jsonfile.Read(path, &f); err != nil {
		aside, rerr := jsonfile.SetAside(path)
		if rerr != nil {
			return nil, errors.Join(err, rerr)
		}
		log.Printf("over: %v; the file is kept as %s, and kalfa says again whose work is over", err, aside)
		f = file{}
	}
	e.marks = f.Sessions
	return e, nil
}

// Say takes kalfa's word that the work of a session is over.
func (e *Ends) Say(id string, how session.Over) error {
	how, err := how.Clean()
	if err != nil {
		return err
	}
	sessions := e.src.Sessions()
	i := slices.IndexFunc(sessions, func(s session.Info) bool { return s.ID == id })
	switch {
	case i < 0:
		return fmt.Errorf("%w: %q", session.ErrNoSession, id)
	case !sessions[i].HasOwnWork():
		return fmt.Errorf("%w: session %s was not started for a Task or a request", session.ErrBadOver, id)
	}
	e.looking.Lock()
	defer e.looking.Unlock()
	next := e.copied()
	m, isMarked := next[id]
	if !isMarked || m.Task != how.Task || m.Thread != how.Thread {
		m = mark{Over: how}
	}
	if isSameEnd := !m.At.IsZero() && !stateSince(sessions[i]).After(m.At); !isSameEnd {
		m.At = e.now().Round(0)
	}
	m.Text = how.Text
	next[id] = m
	if err := e.keep(next); err != nil {
		return err
	}
	e.Changed()
	return nil
}

// Over are the live sessions whose work is over, by their ids.
func (e *Ends) Over() map[string]session.Over {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make(map[string]session.Over, len(e.marks))
	for id, m := range e.marks {
		m.Holds = e.holds[id]
		out[id] = m.Over
	}
	return out
}

// Hearing leaves out the sessions whose work is over: as kalfa does it, no result goes
// to one of them any more.
func (e *Ends) Hearing(sessions []session.Info) []session.Info {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(sessions), func(s session.Info) bool {
		_, isOver := e.marks[s.ID]
		return isOver
	})
}

// Focus says which session a window shows, "" for none.
func (e *Ends) Focus(window any, id string) {
	e.mu.Lock()
	if before := e.looks[window]; before != "" && before != id {
		e.leftAt[before] = e.now()
	}
	if id == "" {
		delete(e.looks, window)
	} else {
		e.looks[window] = id
	}
	e.mu.Unlock()
	e.Changed()
}

// Changed says that kalfa was read or that a report came or went. It does not block.
func (e *Ends) Changed() {
	select {
	case e.poke <- struct{}{}:
	default:
	}
}

// Run ends the sessions until ctx ends. It begins once the sessions of the last core
// live again: a whole that is not there yet would end its parts.
func (e *Ends) Run(ctx context.Context, views <-chan feed.View) {
	var projects []project.Detail
	var isRead bool
	for {
		wait := lookEvery
		if isRead {
			wait = e.look(projects)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case v := <-views:
			projects, isRead = v.Projects, true
		case <-e.poke:
		case <-timer.C:
		}
		timer.Stop()
	}
}

// look works out whose work is over, ends or lays to sleep those whose time has come,
// and says when to look again.
func (e *Ends) look(projects []project.Detail) time.Duration {
	steps, wait := e.steps(projects)
	for _, s := range steps {
		switch s.does {
		case readsTasks:
			e.src.ReadTasks(s.dir)
			continue
		case readsRequests:
			e.src.ReadRequests()
			continue
		case sleeps:
			if err := e.src.Rest(s.id); err != nil {
				wait = min(wait, tryAgain)
			}
			continue
		}
		holds, err := e.src.End(s.id, s.why)
		switch {
		case errors.Is(err, session.ErrNoSession):
		case err != nil:
			log.Printf("session %s: its work is over, and it does not end: %v", s.id, err)
			wait = min(wait, tryAgain)
		case holds != "":
			wait = min(wait, askAgain)
		default:
			log.Printf("session %s: its work is over, and it ended", s.id)
		}
		e.held(s.id, holds)
	}
	return wait
}

type step struct {
	id   string
	does deed
	why  session.Over // of an end
	dir  string       // of a read: the folder whose Tasks are read
}

type deed string

const (
	ends          deed = "ends"
	sleeps        deed = "sleeps"
	readsTasks    deed = "reads the Tasks"
	readsRequests deed = "reads the requests"
)

func (e *Ends) steps(projects []project.Detail) (steps []step, wait time.Duration) {
	e.looking.Lock()
	defer e.looking.Unlock()
	now, sessions := e.now(), e.src.Sessions()
	v := view{live: map[string]session.Info{}, work: e.src.Works(sessions, projects), told: e.src.Reports(sessions, projects), marks: map[string]mark{}}
	had := e.copied()
	for _, s := range sessions {
		v.live[s.ID] = s
	}
	v.endAnswered()
	for _, s := range sessions {
		before, isMarked := had[s.ID]
		if m, isOver := v.markOf(s, before, isMarked, now); isOver {
			v.marks[s.ID] = m
		}
	}
	for id, m := range v.marks {
		m.Told = m.Told || v.reportOf(m, v.live[id]) != nil
		if m.Whole == "" && !m.Told {
			m.Whole = v.wholeOf(m, v.live[id])
		}
		v.marks[id] = m
	}
	if err := e.keep(v.marks); err != nil {
		log.Printf("over: %v", err)
	}
	return e.stepsOf(v, now)
}

func (e *Ends) stepsOf(v view, now time.Time) (steps []step, wait time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	wait = lookEvery
	for _, id := range slices.Sorted(maps.Keys(v.marks)) {
		m, s := v.marks[id], v.live[id]
		isShown := slices.Contains(slices.Collect(maps.Values(e.looks)), id)
		rest, isAtRest := e.restOf(m, s, now)
		isRested := isAtRest && !isShown && rest >= e.src.After
		isDue := isRested
		switch {
		case v.reportOf(m, s) != nil:
			isDue = false
		case m.Told:
			isDue = true
		case m.Whole != "":
			_, lives := v.live[m.Whole]
			isDue = !lives
		}
		if !isDue {
			delete(e.due, id)
			delete(e.holds, id)
		} else if e.due[id].IsZero() {
			e.due[id] = now
		}
		switch {
		case isDue && isShown && stateSince(s).After(e.due[id]):
		case isDue && v.isStale(m, s, now):
			wait = min(wait, askAgain)
			if turn := stateSince(s); !e.readOf[id].Equal(turn) {
				e.readOf[id] = turn
				read := step{id: id, does: readsTasks, dir: s.Dir}
				if v.work[id].Thread != "" {
					read = step{id: id, does: readsRequests}
				}
				steps = append(steps, read)
			}
		case isDue:
			steps = append(steps, step{id: id, does: ends, why: m.Over})
		case isRested && !s.IsAsleep():
			steps = append(steps, step{id: id, does: sleeps})
		case isAtRest && !isShown && !s.IsAsleep():
			wait = min(wait, max(e.src.After-rest, 0)+time.Millisecond)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(v.live)) {
		s := v.live[id]
		if !s.IsThread() || !isQuiet(s) || slices.Contains(slices.Collect(maps.Values(e.looks)), id) {
			continue
		}
		if rest := now.Sub(e.lastStir(s, time.Time{})); rest >= e.src.After {
			steps = append(steps, step{id: id, does: sleeps})
		} else {
			wait = min(wait, e.src.After-rest+time.Millisecond)
		}
	}
	for _, times := range []map[string]time.Time{e.leftAt, e.readOf} {
		maps.DeleteFunc(times, func(id string, _ time.Time) bool { _, lives := v.live[id]; return !lives })
	}
	return steps, wait
}

// restOf is how long nothing happened in a session since its work ended.
func (e *Ends) restOf(m mark, s session.Info, now time.Time) (rest time.Duration, isAtRest bool) {
	if s.Waiting != nil || s.Stopped == nil && (s.Shown == nil || s.Shown.State != agentstate.Idle || s.Shown.Background > 0) {
		return 0, false
	}
	return now.Sub(e.lastStir(s, m.At)), true
}

// isQuiet says that nothing runs in a thread. A question at the end of its last answer
// stays there while it sleeps, so unlike in a finished session it keeps no thread awake.
func isQuiet(s session.Info) bool {
	return s.Stopped == nil && s.Waiting == nil && s.Status != nil && s.Status.State == agentstate.Idle && (s.Shown == nil || s.Shown.Background == 0)
}

// lastStir is the last moment after since at which something changed in a session or it
// was on a screen.
func (e *Ends) lastStir(s session.Info, since time.Time) time.Time {
	for _, at := range []time.Time{stateSince(s), e.leftAt[s.ID]} {
		if at.After(since) {
			since = at
		}
	}
	return since
}

func stateSince(s session.Info) time.Time {
	switch {
	case s.Stopped != nil:
		return s.Stopped.At
	case s.Status != nil:
		return s.Status.Since
	}
	return time.Time{}
}

// held keeps what the Operator has to see to before a session ends. A turn that runs
// and a background task end by themselves, and the session shows them.
func (e *Ends) held(id string, holds session.WaitReason) {
	switch holds {
	case session.WaitDraft, session.WaitPanel, session.WaitQueue:
	default:
		holds = ""
	}
	e.mu.Lock()
	isNew := e.holds[id] != holds
	if holds == "" {
		delete(e.holds, id)
	} else {
		e.holds[id] = holds
	}
	e.mu.Unlock()
	if isNew {
		e.src.OnChange()
	}
}

func (e *Ends) copied() map[string]mark {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make(map[string]mark, len(e.marks))
	maps.Copy(out, e.marks)
	return out
}

func (e *Ends) keep(next map[string]mark) error {
	if maps.Equal(next, e.copied()) {
		return nil
	}
	err := jsonfile.Write(e.path, file{Sessions: next})
	e.mu.Lock()
	e.marks = next
	maps.DeleteFunc(e.holds, func(id string, _ session.WaitReason) bool { _, ok := next[id]; return !ok })
	maps.DeleteFunc(e.due, func(id string, _ time.Time) bool { _, ok := next[id]; return !ok })
	e.mu.Unlock()
	e.src.OnChange()
	return err
}

// view is what is known at one look.
type view struct {
	live  map[string]session.Info
	work  map[string]overview.SessionWork
	told  []reports.Report
	marks map[string]mark
}

func (v view) endAnswered() {
	for id, w := range v.work {
		if _, lives := v.live[w.Starter]; !lives && !w.Answered.IsZero() {
			w.Open, w.Ended = false, w.Answered
			v.work[id] = w
		}
	}
}

// markOf says whether the work of a session is over, and since when.
func (v view) markOf(s session.Info, had mark, isMarked bool, now time.Time) (mark, bool) {
	if !s.HasOwnWork() {
		return mark{}, false
	}
	w, isKnown := v.work[s.ID]
	isOther := isKnown && isMarked && (w.Task != had.Task || w.Thread != had.Thread)
	if isOther && !w.Open && w.Ended.After(had.At) {
		had, isMarked = mark{}, false
	}
	asked := had
	if !isMarked {
		asked.Task, asked.Thread = w.Task, w.Thread
	}
	report := v.reportOf(asked, s)
	isCertain := report != nil && report.Repository != "" && report.Repository == w.Repository
	if !isMarked && w.Open && (asked.Thread != "" || w.SameID && !isCertain) {
		report = nil // the other Agent only asked back, or the result can be of the other Task
	}
	switch {
	case isKnown && w.Open && w.Began.After(endOf(had, report)):
		return mark{}, false
	case isMarked:
		return had, true
	case !isKnown || w.Open && report == nil:
		return mark{}, false
	}
	m := mark{Over: session.Over{At: w.Ended, Task: w.Task, Thread: w.Thread}}
	if report != nil {
		m.At = report.At
	}
	if m.At.IsZero() {
		m.At = now
	}
	m.At = m.At.Round(0)
	return m, true
}

func endOf(m mark, r *reports.Report) time.Time {
	if r != nil && r.At.After(m.At) {
		return r.At
	}
	return m.At
}

func (v view) reportOf(m mark, s session.Info) *reports.Report {
	repository := ""
	if w := v.work[s.ID]; w.Task == m.Task {
		repository = w.Repository
	}
	i := slices.IndexFunc(v.told, func(r reports.Report) bool {
		switch r.Work {
		case results.OfTask:
			return m.Task != "" && r.WorkID == m.Task && r.Agent == s.KalfaAgent && (r.Repository == "" || repository == "" || r.Repository == repository)
		case results.OfRequest:
			return m.Thread != "" && r.WorkID == m.Thread
		}
		return false
	})
	if i < 0 {
		return nil
	}
	return &v.told[i]
}

// wholeOf is the live session that got the result of s as a prompt: kalfa types it into
// one that has work of its own, while that goes on.
func (v view) wholeOf(m mark, s session.Info) string {
	starter := s.StartedBy
	if w, ok := v.work[s.ID]; ok {
		starter = w.Starter
	}
	of, lives := v.live[starter]
	if !lives || !of.HasOwnWork() {
		return ""
	}
	if its, isOver := v.marks[starter]; isOver && its.At.Before(m.At) {
		return ""
	}
	return starter
}

// isStale says that the agent had a turn since kalfa was read, in which it could open
// the work again.
func (v view) isStale(m mark, s session.Info, now time.Time) bool {
	w, ok := v.work[s.ID]
	at := stateSince(s)
	return ok && (w.Task != "" || !w.Answered.IsZero()) && s.Stopped == nil && at.After(m.At) && at.After(w.Began) && now.Sub(at) < readTakes
}
