// Package owners has a part of a Task ask the one session that holds the whole, and
// finds the work that stands still while nothing says what it waits for.
package owners

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/feed"
	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

const (
	Rest = time.Minute

	startsWithin = 10 * time.Minute
	trustsAfter  = 10 * time.Minute
	lookEvery    = 10 * time.Minute
	tryAgain     = time.Minute
	longestName  = 60
)

type Sources struct {
	Sessions     func() []session.Info
	Works        func([]session.Info, []project.Detail) map[string]overview.SessionWork
	Over         func() map[string]session.Over
	Requests     func() []kalfa.Request
	Machine      func() string
	WaitsForCard func(project, task string) bool
	Paused       func() bool
	Prompt       func(id string, p session.Prompt) (session.Delivery, error)
	Withdraw     func(id, key string) (bool, error)
	DropQuestion func(id string) error
	AskAgain     func(id string, q agentstate.Question) error
	ReadTasks    func(dir string)
	ReadRequests func()
	OnChange     func()
	Rest         time.Duration
}

type stop struct {
	Since    time.Time           `json:"since"`
	Owner    string              `json:"owner,omitempty"`
	Question agentstate.Question `json:"question,omitzero"`
	Given    time.Time           `json:"given,omitzero"`
	Left     bool                `json:"left,omitempty"`
}

func (s stop) isGivenTo(owner string) bool { return s.Owner == owner && !s.Given.IsZero() }

type file struct {
	Stops map[string]stop `json:"stops"`
}

var ErrNotStuck = errors.New("nothing is stuck there now")

type Owners struct {
	src  Sources
	path string
	now  func() time.Time
	poke chan struct{}

	looking sync.Mutex

	mu        sync.Mutex
	stops     map[string]stop
	resumes   map[string]bool
	owner     map[string]string
	stuck     []feed.Stuck
	looks     map[any]string
	leftAt    map[string]time.Time
	readOf    map[string]time.Time
	quietFrom time.Time
}

func Open(path string, src Sources) (*Owners, error) {
	return open(path, src, time.Now)
}

func open(path string, src Sources, now func() time.Time) (*Owners, error) {
	src.Rest = cmp.Or(src.Rest, Rest)
	o := &Owners{src: src, path: path, now: now, poke: make(chan struct{}, 1), resumes: map[string]bool{}, looks: map[any]string{}, leftAt: map[string]time.Time{}, readOf: map[string]time.Time{}, quietFrom: now()}
	var f file
	if _, err := jsonfile.Read(path, &f); err != nil {
		aside, rerr := jsonfile.SetAside(path)
		if rerr != nil {
			return nil, errors.Join(err, rerr)
		}
		log.Printf("owners: %v; the file is kept as %s, and an owner can be told of a part once more", err, aside)
		f = file{}
	}
	o.stops = f.Stops
	for id := range f.Stops {
		o.resumes[id] = true
	}
	return o, nil
}

func (o *Owners) Mark(sessions []session.Info) []session.Info {
	if o == nil {
		return sessions
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	out := slices.Clone(sessions)
	for i := range out {
		s := &out[i]
		owner := o.owner[s.ID]
		if owner == "" {
			continue
		}
		s.Owner = &session.Owner{Session: owner, Question: o.stops[s.ID].Question.Text}
		if s.Status != nil && s.Shown != nil && s.Shown.Question != "" {
			s.Owner.Question = s.Shown.Question
			shown := agentstate.ShownOf(*s.Status, agentstate.Question{}, s.Shown.Background)
			s.Shown = &shown
		}
	}
	return out
}

func (o *Owners) Stuck() []feed.Stuck {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.stuck)
}

func (o *Owners) Leave(key string) error {
	o.looking.Lock()
	defer o.looking.Unlock()
	o.mu.Lock()
	i := slices.IndexFunc(o.stuck, func(s feed.Stuck) bool { return s.Key == key })
	if i < 0 {
		o.mu.Unlock()
		return fmt.Errorf("%w: %q", ErrNotStuck, key)
	}
	row, next := o.stuck[i], maps.Clone(o.stops)
	o.mu.Unlock()
	if next == nil {
		next = map[string]stop{}
	}
	s := next[key]
	s.Since, s.Left = row.Since, true
	next[key] = s
	if err := o.keep(next); err != nil {
		return err
	}
	o.mu.Lock()
	o.stuck = slices.Delete(slices.Clone(o.stuck), i, i+1)
	o.mu.Unlock()
	o.src.OnChange()
	return nil
}

func (o *Owners) Focus(window any, id string) {
	o.mu.Lock()
	if before := o.looks[window]; before != "" && before != id {
		o.leftAt[before] = o.now()
	}
	if id == "" {
		delete(o.looks, window)
	} else {
		o.looks[window] = id
	}
	o.mu.Unlock()
	o.Changed()
}

func (o *Owners) Changed() {
	select {
	case o.poke <- struct{}{}:
	default:
	}
}

func (o *Owners) Run(ctx context.Context, views <-chan feed.View) {
	var projects []project.Detail
	var isRead bool
	for {
		wait := lookEvery
		if isRead {
			wait = o.look(projects)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case v := <-views:
			projects, isRead = v.Projects, true
		case <-o.poke:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (o *Owners) look(projects []project.Detail) (wait time.Duration) {
	o.looking.Lock()
	defer o.looking.Unlock()
	now := o.now()
	if o.src.Paused() {
		o.mu.Lock()
		o.quietFrom = now
		o.mu.Unlock()
		return tryAgain
	}
	v := o.view(projects, now)
	stops := o.follow(v)
	wait = o.tellOwners(v, stops)
	rows, next := o.stuckIn(v, stops)
	if err := o.keep(stops); err != nil {
		log.Printf("owners: %v", err)
		wait = min(wait, tryAgain)
	}
	o.show(v.owner, rows)
	return min(wait, next)
}

func (o *Owners) show(owner map[string]string, rows []feed.Stuck) {
	o.mu.Lock()
	isNew := !maps.Equal(o.owner, owner) || !slices.Equal(o.stuck, rows)
	o.owner, o.stuck = owner, rows
	o.mu.Unlock()
	if isNew {
		o.src.OnChange()
	}
}

func (o *Owners) keep(next map[string]stop) error {
	o.mu.Lock()
	isSame := reflect.DeepEqual(o.stops, next) || len(o.stops) == 0 && len(next) == 0
	o.mu.Unlock()
	if isSame {
		return nil
	}
	err := jsonfile.Write(o.path, file{Stops: next})
	o.mu.Lock()
	o.stops = maps.Clone(next)
	o.mu.Unlock()
	return err
}

func (o *Owners) follow(v view) map[string]stop {
	o.mu.Lock()
	next := maps.Clone(o.stops)
	resumes := o.resumes
	o.mu.Unlock()
	if next == nil {
		next = map[string]stop{}
	}
	for key, st := range next {
		if thread, isRequest := v.requestOf(key); isRequest {
			if !thread.Last.At.Equal(st.Since) {
				delete(next, key)
			}
			continue
		}
		s, lives := v.live[key]
		switch {
		case !lives:
			delete(next, key)
			o.takeBack(key, st)
		case phaseOf(s) == ended:
		case s.Status.State == agentstate.Starting:
			resumes[key] = true
		case s.Status.State != agentstate.Idle, !st.Since.Equal(restsSince(s)) && !resumes[key]:
			delete(next, key)
			o.takeBack(key, st)
		default:
			st.Since = restsSince(s)
			next[key] = st
			delete(resumes, key)
		}
	}
	return next
}

func (o *Owners) takeBack(part string, st stop) {
	if st.Owner == "" {
		return
	}
	if _, err := o.src.Withdraw(st.Owner, keyOf(part, st)); err != nil && !errors.Is(err, session.ErrNoSession) {
		log.Printf("owners: session %s is told of its part %s though that one goes on: %v", st.Owner, part, err)
	}
}

func (o *Owners) tellOwners(v view, stops map[string]stop) (wait time.Duration) {
	wait = lookEvery
	for _, id := range v.ids {
		s, owner, st := v.live[id], v.owner[id], stops[id]
		if owner == "" {
			o.askOperator(v, s, st, stops)
			continue
		}
		asks, at := questionOf(s), phaseOf(s)
		if !v.hasOpenWork(s) || at != rests && at != wonders || s.Status.State != agentstate.Idle || s.Waiting != nil {
			continue
		}
		if st.isGivenTo(owner) {
			if asks.Text != "" && asks.Is(st.Question) {
				o.drop(id)
			}
			continue
		}
		if asks.Text == "" {
			asks = st.Question
		}
		if asks.Text == "" {
			isDue, left := o.isStopped(v, s, stops)
			if wait = min(wait, left); !isDue {
				continue
			}
		}
		next := stop{Since: restsSince(s), Owner: owner, Question: asks}
		stops[id] = next
		if err := o.tell(v, s, next, stops); err != nil {
			wait = min(wait, tryAgain)
		}
	}
	return wait
}

func (o *Owners) askOperator(v view, s session.Info, st stop, stops map[string]stop) {
	if st.Owner == "" {
		return
	}
	delete(stops, s.ID)
	if st.Question.Text == "" || st.Given.IsZero() || !v.hasOpenWork(s) || phaseOf(s) == ended {
		return
	}
	if err := o.src.AskAgain(s.ID, st.Question); err != nil {
		log.Printf("owners: the question of session %s does not come back to the Operator: %v", s.ID, err)
	}
}

func (o *Owners) drop(id string) {
	if err := o.src.DropQuestion(id); err != nil && !errors.Is(err, session.ErrNoQuestion) && !errors.Is(err, session.ErrNoSession) {
		log.Printf("owners: the question of session %s went to its owner and stands all the same: %v", id, err)
	}
}

func (o *Owners) tell(v view, part session.Info, st stop, stops map[string]stop) error {
	if err := o.keep(stops); err != nil {
		return err
	}
	owner, key := v.live[st.Owner], keyOf(part.ID, st)
	if owner.Waiting == nil || !slices.Contains(owner.Waiting.Keys, key) {
		if _, err := o.src.Prompt(st.Owner, session.Prompt{Text: promptOf(part, v.work[part.ID], st), Submit: true, KeepOpen: true, Key: key}); err != nil {
			log.Printf("owners: session %s is not told of its part %s yet: %v", st.Owner, part.ID, err)
			return err
		}
	}
	st.Given = v.now
	stops[part.ID] = st
	if err := o.keep(stops); err != nil {
		return err
	}
	if st.Question.Text != "" {
		o.drop(part.ID)
	}
	return nil
}

func keyOf(part string, st stop) string {
	return fmt.Sprintf("part:%s:%d", part, st.Since.UnixNano())
}

func (o *Owners) isStopped(v view, s session.Info, stops map[string]stop) (is bool, wait time.Duration) {
	w, isKnown := v.work[s.ID]
	if !isKnown || !w.Open || w.OthersMove || phaseOf(s) != rests || o.src.WaitsForCard(w.Project, w.Task) {
		return false, lookEvery
	}
	for _, part := range v.parts[s.ID] {
		if o.goesOn(v, v.live[part], stops) {
			return false, lookEvery
		}
	}
	if _, goes := v.sentBy(s.ID); goes {
		return false, tryAgain
	}
	isShown, since := o.restOf(s)
	for _, part := range v.parts[s.ID] {
		if st := stops[part]; st.isGivenTo(s.ID) && st.Given.After(since) {
			since = st.Given
		}
	}
	rest := v.now.Sub(since)
	switch {
	case isShown:
		return false, lookEvery
	case rest < o.src.Rest:
		return false, o.src.Rest - rest + time.Millisecond
	case !w.Began.After(restsSince(s)) && rest < trustsAfter:
		o.read(s, w)
		return false, tryAgain
	}
	return true, lookEvery
}

func (o *Owners) goesOn(v view, s session.Info, stops map[string]stop) bool {
	switch at := phaseOf(s); {
	case at == asks || at == works:
		return true
	case !v.hasOpenWork(s):
		return false
	case at == ended:
		return true
	}
	return !stops[s.ID].isGivenTo(v.owner[s.ID]) && !v.work[s.ID].OthersMove
}

func (o *Owners) restOf(s session.Info) (isShown bool, since time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	since = restsSince(s)
	for _, at := range []time.Time{o.quietFrom, o.leftAt[s.ID]} {
		if at.After(since) {
			since = at
		}
	}
	return slices.Contains(slices.Collect(maps.Values(o.looks)), s.ID), since
}

func (o *Owners) read(s session.Info, w overview.SessionWork) {
	o.mu.Lock()
	since := restsSince(s)
	isAsked := o.readOf[s.ID].Equal(since)
	o.readOf[s.ID] = since
	o.mu.Unlock()
	switch {
	case isAsked:
	case w.Task != "":
		o.src.ReadTasks(s.Dir)
	default:
		o.src.ReadRequests()
	}
}

func (o *Owners) stuckIn(v view, stops map[string]stop) (rows []feed.Stuck, wait time.Duration) {
	wait = lookEvery
	for _, id := range v.ids {
		s := v.live[id]
		if v.owner[id] != "" || !s.HasOwnWork() {
			continue
		}
		if _, isOver := v.over[id]; isOver {
			continue
		}
		is, left := o.isStopped(v, s, stops)
		if wait = min(wait, left); !is || stops[id].Left {
			continue
		}
		rows = append(rows, feed.Stuck{Key: id, Session: id, Says: v.whyOf(id, stops), Since: restsSince(s)})
	}
	for _, r := range v.requests {
		if _, isAsked := v.live[askerOf(r)]; isAsked && v.hasOpenWork(v.live[askerOf(r)]) || !v.isLeft(r) || stops[requestKey+r.ID].Left {
			continue
		}
		rows = append(rows, feed.Stuck{Key: requestKey + r.ID, Agent: r.To, Says: "No session works on the request of " + r.From.Agent + ": " + r.Summary, Since: r.Last.At})
	}
	o.forget(v)
	return rows, wait
}

func (o *Owners) forget(v view) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, times := range []map[string]time.Time{o.leftAt, o.readOf} {
		maps.DeleteFunc(times, func(id string, _ time.Time) bool { _, lives := v.live[id]; return !lives })
	}
}
