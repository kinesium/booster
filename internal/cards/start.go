package cards

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// What became of the cards of Ready: which session got each one, and which one
// waits for another. The Giver of package cardwork gives them; here is what
// outlives a core, so that none is given twice and none is forgotten.

var (
	// ErrNotReady refuses what only a card of Ready takes.
	ErrNotReady = errors.New("the card does not stand in Ready")
	// ErrOnItsWay refuses to give a card that a session gets already.
	ErrOnItsWay = errors.New("the card is on its way already")
)

// Given is the prompt by which a session got a card of Ready.
type Given struct {
	Session Session `json:"session"`
	// Project and Yes are the card's Project and its move to Ready then: a card
	// with another one of them has this prompt no more.
	Project string    `json:"project"`
	Yes     time.Time `json:"yes"`
	At      time.Time `json:"at"`
	State   GiveState `json:"state"`
	// Begun says that the card was tied to a Task since, so the yes was used.
	Begun  bool   `json:"begun,omitempty"`
	Reason string `json:"reason,omitempty"`
	Call   *Call  `json:"call,omitempty"`
}

type Call struct {
	Owner   string `json:"owner"`
	Branch  string `json:"branch,omitempty"`
	Name    string `json:"name,omitempty"`
	Starter string `json:"starter,omitempty"`
	After   string `json:"after,omitempty"`
}

func (g Given) IsCallToMake() bool { return g.Call != nil && g.State == Sending }

func (g Given) MadeWork(c Card) bool {
	return g.Call != nil && c.HasWork() && c.Task.ID != g.Call.After
}

type StartedFrom struct {
	Report  string `json:"report"`
	Session string `json:"session,omitempty"`
}

// GiveState is how far a prompt came.
type GiveState string

const (
	// Sending is written before the session's host gets the prompt: a core that
	// stops between the two finds out whether it did.
	Sending GiveState = "sending"
	Queued  GiveState = "queued" // it waits in the session for its turn
	Taken   GiveState = "taken"  // the agent has it
	Refused GiveState = "refused"
)

// same says that g and o are the same prompt, however far it came.
func (g Given) same(o Given) bool { return g.Session.ID == o.Session.ID && g.At.Equal(o.At) }

// For says that the prompt is for the yes that the card has now.
func (g Given) For(c Card) bool {
	yes, ok := c.Yes()
	return ok && yes.Equal(g.Yes) && c.Project == g.Project
}

// Wait says that the work of a card of Ready waits for another card.
type Wait struct {
	// For is the id of that card, also of one that booster made from a Task.
	For    string    `json:"for"`
	Reason string    `json:"reason"`
	Since  time.Time `json:"since"`
	// Over says that the other one has its result or is closed: the card is to be
	// given again.
	Over bool `json:"over,omitempty"`

	Task    string    `json:"task,omitempty"`
	Project string    `json:"project,omitempty"`
	Card    string    `json:"card,omitempty"`
	Told    GiveState `json:"told,omitempty"`
	Session string    `json:"session,omitempty"`
}

// Starts is what became of the cards of Ready, by their ids. A Given stays after
// its card left Ready, until the session was told.
type Starts struct {
	Given map[string]Given
	Waits map[string]Wait
	From  map[string]StartedFrom
	Notes map[string]bool

	Paused *time.Time
	Now    map[string]StartNow

	Counted map[string]bool
	Ties    []Tie
	// Machine is the name of this one: what became of a card that got its yes on
	// another one is known there alone.
	Machine string
	// Waiting are the cards with a change of the Operator's that kalfa has not yet:
	// the yes counts from when it has.
	Waiting map[string]bool
	// Unsure says that not every card can be read now, so that one that is not
	// there may come again.
	Unsure bool
}

type Tie struct {
	Card    string `json:"card"`
	Project string `json:"project"`
	Task    Task   `json:"task"`
}

func (s Starts) clone() Starts {
	s.Given, s.Waits, s.From, s.Now = maps.Clone(s.Given), maps.Clone(s.Waits), maps.Clone(s.From), maps.Clone(s.Now)
	s.Counted, s.Ties = maps.Clone(s.Counted), slices.Clone(s.Ties)
	return s
}

// Here says that a card of Ready got its yes on this machine, which starts it.
func (s Starts) Here(c Card) bool { return c.StartsOn() == s.Machine }

// Elsewhere says that a card got its yes on another machine.
func (s Starts) Elsewhere(c Card) bool { return c.StartsOn() != "" && !s.Here(c) }

// WaitsOn says whether a card waits for another one now.
func (s Starts) WaitsOn(id string) (Wait, bool) {
	w, ok := s.Waits[id]
	return w, ok && !w.Over
}

// startable finds a card whose work may start: one of Ready, or one that starts by
// itself, with no Task or with an answer to the one that it has.
func (s *state) startable(id string) (*Card, error) {
	c, err := s.open(id)
	if err == nil && (c.Column != Ready && !c.StartsItself() || c.HasWork()) {
		err = ErrNotReady
	}
	return c, err
}

func (s *state) isTiedByCallToMake(id string) bool {
	c, err := s.open(id)
	g := s.starts.Given[id]
	return err == nil && g.IsCallToMake() && g.MadeWork(*c)
}

func (s *state) settleWaits(before *state) {
	taken := map[string]Wait{}
	for id, w := range s.starts.Waits {
		c, err := s.waitable(id, w.Task)
		switch {
		case err == nil && w.Task != "" && w.Project == "":
			w.Card, w.Project = id, c.Task.Project
			s.starts.Waits[id] = w
		case err == nil, s.unsure && errors.Is(err, ErrNotFound) && id != w.ofTask().Key():
		default:
			delete(s.starts.Waits, id)
			if w.Project != "" && !before.isAtWork(id, w.Task) {
				taken[id] = w
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(taken)) {
		w := taken[id]
		to := w.ofTask().Key()
		if s.isAtWork(w.Card, w.Task) {
			to = w.Card
		}
		if _, has := s.starts.Waits[to]; !has {
			s.starts.Waits[to] = w
		}
	}
}

func (w Wait) ofTask() Task { return Task{Project: w.Project, ID: w.Task} }

func (s *state) isAtWork(id, task string) bool {
	c, err := s.open(id)
	return err == nil && c.Task != nil && c.Task.ID == task
}

func (s *state) dropFrom() {
	maps.DeleteFunc(s.starts.From, func(id string, _ StartedFrom) bool {
		c, err := s.open(id)
		if err != nil {
			return !(s.unsure && errors.Is(err, ErrNotFound))
		}
		return c.Column != Ready && !c.HasWork()
	})
}

func (s *state) waitable(id, task string) (*Card, error) {
	c, err := s.open(id)
	if err != nil {
		return nil, err
	}
	isBeforeStart := (c.Column == Ready || c.Mode != nil) && !c.HasWork()
	if task == "" && !isBeforeStart || task != "" && (!c.HasWork() || c.Task.ID != task) {
		return c, ErrNotReady
	}
	return c, nil
}

func (s *state) startsFrom(c *Card, from *StartedFrom) {
	if from == nil || c.Column != Ready {
		delete(s.starts.From, c.ID)
		return
	}
	if s.starts.From == nil {
		s.starts.From = map[string]StartedFrom{}
	}
	s.starts.From[c.ID] = *from
}

// moveWaits has what waited for one of the cards wait for the one that they
// became.
func (s *state) moveWaits(from []string, to string) {
	for id, w := range s.starts.Waits {
		if slices.Contains(from, w.For) {
			w.For = to
			s.starts.Waits[id] = w
		}
	}
}

// Board gives the cards of the Board in its order, with what became of those of
// Ready, at one moment.
func (s *Store) Board() ([]Card, Starts) {
	s.mu.Lock()
	defer s.mu.Unlock()
	starts := s.state.starts.clone()
	starts.Machine, starts.Unsure, starts.Waiting = s.state.machine, s.state.unsure, s.state.waits
	list := s.state.listed()
	starts.Notes = map[string]bool{}
	for _, c := range list {
		if s.state.where.isNote(s.state.folderOf(c)) {
			starts.Notes[c.ID] = true
		}
	}
	return list, starts
}

func (s *Store) WaitsForCard(project, task string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, w := range s.state.starts.Waits {
		if !w.Over && w.Task != "" && w.Task == task && strings.EqualFold(w.Project, project) {
			return true
		}
	}
	return false
}

func (s *Store) Machine() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.machine
}

// Give writes down that a session is to get a card, before it does. It is refused
// once the card has another yes than the caller read, or none.
func (s *Store) Give(id string, yes time.Time, to Session) (Given, error) {
	return s.give(id, yes, Given{Session: to})
}

func (s *Store) GiveToOwner(id string, yes time.Time, call Call) (Given, error) {
	return s.give(id, yes, Given{Call: &call})
}

func (s *Store) give(id string, yes time.Time, g Given) (Given, error) {
	err := s.changeHere(func(st *state) error {
		c, err := st.startable(id)
		if err != nil {
			return err
		}
		if _, given := st.starts.Given[id]; given {
			return ErrOnItsWay
		}
		now, ok := c.Yes()
		if _, waits := st.starts.WaitsOn(id); waits || st.waits[id] || c.StartsOn() != st.machine || !ok || !now.Equal(yes) {
			return ErrNotReady
		}
		if st.starts.Paused != nil && !st.starts.StartsNow(*c) {
			return ErrNotReady
		}
		g.Project, g.Yes, g.At, g.State = c.Project, yes, s.clock(), Sending
		if st.starts.Given == nil {
			st.starts.Given = map[string]Given{}
		}
		st.starts.Given[id] = g
		return nil
	})
	return g, err
}

// Came says how far the prompt g of a card came. With the agent's having it, the
// wait that it ended is over for good.
func (s *Store) Came(id string, g Given, far GiveState) error {
	return s.changeHere(func(st *state) error {
		now, ok := st.starts.Given[id]
		if !ok || !now.same(g) {
			return nil
		}
		now.State = far
		st.starts.Given[id] = now
		if w := st.starts.Waits[id]; far == Taken && w.Over {
			delete(st.starts.Waits, id)
		}
		return nil
	})
}

// Ungive forgets the prompt g of a card: no session has it.
func (s *Store) Ungive(id string, g Given) error {
	return s.changeHere(func(st *state) error {
		if now, ok := st.starts.Given[id]; ok && now.same(g) {
			delete(st.starts.Given, id)
		}
		return nil
	})
}

// GiveAgain has a card of Ready given again that a session had, or that waits for
// another one. One that got its yes on another machine starts here from then on. It
// gives the wait that this ends, if there was one.
func (s *Store) GiveAgain(id string) (c Card, ended *Wait, err error) {
	c, err = s.changeOne(Operator, id, func(st *state) error {
		if st.isTiedByCallToMake(id) {
			return nil
		}
		c, err := st.startable(id)
		if err != nil {
			return err
		}
		switch {
		case c.Mode != nil && c.StartsOn() != st.machine:
			return fmt.Errorf("%w: the machine %s starts it by itself", ErrInvalid, c.StartsOn())
		case c.Mode != nil:
		case c.ReadyOn == "" && st.where.isNote(st.folderOf(*c)):
			return fmt.Errorf("%w: kalfa does not say on which machine it got its yes: put it in Inbox, and in Ready again", ErrInvalid)
		default:
			c.ReadyOn = st.machine
		}
		g, given := st.starts.Given[id]
		if given && g.IsCallToMake() {
			return nil
		}
		if given && g.State != Taken && g.State != Refused {
			return fmt.Errorf("%w: it waits for its turn in the session %s", ErrOnItsWay, g.Session.ID)
		}
		if w, ok := st.starts.WaitsOn(id); ok {
			ended = &w
		}
		delete(st.starts.Given, id)
		delete(st.starts.Waits, id)
		return nil
	})
	return c, ended, err
}

// Wait says that the work of a card of Ready waits for another card, and why.
func (s *Store) Wait(id, other, reason string) (Card, error) {
	if reason = strings.TrimSpace(reason); reason == "" {
		return Card{}, fmt.Errorf("%w: it does not say why the card waits", ErrInvalid)
	}
	return s.waitOne(id, func(st *state) error { return st.wait(id, other, reason, s.clock()) })
}

func (s *state) wait(id, other, reason string, now time.Time) error {
	c, err := s.waitable(id, s.taskAtWork(id))
	if err != nil {
		return err
	}
	if _, h := s.part(other); h != nil { // what becomes of it is its holder's
		other = h.ID
	}
	if c.holds(other) {
		return fmt.Errorf("%w: a card does not wait for itself", ErrInvalid)
	}
	if _, given := s.starts.Given[id]; !given && s.starts.StartsNow(*c) {
		return fmt.Errorf("%w: the Operator has it start now", ErrInvalid)
	}
	for next, seen := other, 0; seen <= len(s.starts.Waits); seen++ {
		w, waits := s.starts.WaitsOn(next)
		if !waits {
			break
		}
		if next = w.For; next == id {
			return fmt.Errorf("%w: %q waits for this card already, so neither would start", ErrInvalid, other)
		}
	}
	if s.starts.Waits == nil {
		s.starts.Waits = map[string]Wait{}
	}
	s.starts.Waits[id] = Wait{For: other, Reason: reason, Since: now, Task: s.taskAtWork(id)}
	return nil
}

// Unwait takes back that a card waits; the session that has it goes on with it.
func (s *Store) Unwait(id string) (Card, error) {
	return s.waitOne(id, func(st *state) error {
		if _, err := st.waitable(id, st.taskAtWork(id)); err != nil {
			return err
		}
		delete(st.starts.Waits, id)
		return nil
	})
}

// WaitIsOver says that what a card waited for is there, so that it is given
// again.
func (s *Store) WaitIsOver(id string, w Wait) error {
	return s.changeHere(func(st *state) error {
		now, ok := st.starts.WaitsOn(id)
		if !ok || now != w {
			return nil
		}
		now.Over = true
		st.starts.Waits[id] = now
		if w.Task == "" {
			delete(st.starts.Given, id)
		}
		return nil
	})
}

func (s *state) taskAtWork(id string) string {
	if c, err := s.open(id); err == nil && c.HasWork() {
		return c.Task.ID
	}
	return ""
}

func (s *Store) Telling(id string, w Wait, session string, far GiveState) (Wait, error) {
	told := w
	told.Session, told.Told = session, far
	return told, s.changeHere(func(st *state) error {
		if now, ok := st.starts.Waits[id]; ok && now == w {
			st.starts.Waits[id] = told
		}
		return nil
	})
}

func (s *Store) DropWait(id string, w Wait) error {
	return s.changeHere(func(st *state) error {
		if now, ok := st.starts.Waits[id]; ok && now == w {
			delete(st.starts.Waits, id)
		}
		return nil
	})
}

func (s *Store) OwnerStarted(id string, g Given, by Session, begun bool) error {
	return s.changeHere(func(st *state) error {
		now, ok := st.starts.Given[id]
		if !ok || !now.same(g) {
			return nil
		}
		now.State, now.Session, now.Begun = Taken, by, begun
		st.starts.Given[id] = now
		if w := st.starts.Waits[id]; w.Over && w.Task == "" {
			delete(st.starts.Waits, id)
		}
		return nil
	})
}

// changeHere changes what this machine keeps alone of the cards.
func (s *Store) changeHere(edit func(*state) error) error {
	_, err := s.apply(change{edit: edit, quiet: true})
	return err
}

func (s *Store) waitOne(id string, edit func(*state) error) (Card, error) {
	now, err := s.apply(change{edit: edit, quiet: true})
	if err != nil {
		return Card{}, err
	}
	return now.shown(id)
}

// Plans are the Tasks of a Project whose card is a Plan, by their ids, with the
// card's title.
func (s *Store) Plans(project string) map[string]string {
	out := map[string]string{}
	s.eachLinked(project, func(c Card) {
		if c.IsPlan() {
			out[c.Task.ID] = c.Title
		}
	})
	return out
}
