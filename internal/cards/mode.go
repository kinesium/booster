package cards

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

type Mode struct {
	At      time.Time `json:"at,omitzero"`
	Changed time.Time `json:"changed,omitzero"`
	Machine string    `json:"-"`
}

const modeGuided = "guided"

func (c Card) Needs() []Part {
	if c.Mode == nil || c.Closed != nil || c.Task != nil {
		return nil
	}
	var out []Part
	for _, p := range []struct {
		part Part
		says string
	}{{PartGoal, c.Goal}, {PartDoneWhen, c.DoneWhen}, {PartKind, c.Kind}} {
		if p.says == "" {
			out = append(out, p.part)
		}
	}
	return out
}

func (c Card) StartsItself() bool {
	return c.Mode != nil && c.Column == Inbox && c.Closed == nil && !c.Later && c.Mark == nil && c.isWhole()
}

func (c Card) isWhole() bool { return c.Goal != "" && c.DoneWhen != "" && c.Kind != "" }

func (c Card) Yes() (at time.Time, ok bool) {
	switch {
	case c.Closed != nil:
		return time.Time{}, false
	case c.Column == Ready && c.Approved != nil:
		return *c.Approved, true
	case c.StartsItself() && c.Reply != nil:
		return c.Reply.Written, true
	case c.StartsItself():
		return c.Mode.Changed, true
	}
	return time.Time{}, false
}

func (c Card) StartsOn() string {
	if c.Mode != nil {
		return c.Mode.Machine
	}
	return c.ReadyOn
}

func (c Card) sortsOn() string {
	if c.Mode != nil {
		return c.Mode.Machine
	}
	return c.Machine
}

func (c Card) markedElsewhere(machine string) bool {
	return c.Mode != nil && c.Mode.Machine != machine
}

func (sh Shape) hasWords() bool {
	return sh.Title != nil || sh.Goal != nil || sh.DoneWhen != nil || sh.Kind != nil
}

func (c *Card) putOff(later bool) {
	c.Later = later
	if later {
		c.unmark()
	}
}

func (s *state) mark(c *Card, now time.Time) error {
	if !s.where.isNote(s.folderOf(*c)) {
		return fmt.Errorf("%w: kalfa does not keep the cards of %s as Notes here, so none can be autonomous", ErrInvalid, c.Project)
	}
	c.Mode = &Mode{At: now, Machine: s.machine}
	return nil
}

func (s *Store) MakeAutonomous(id string) (Card, error) {
	return s.changeOne(Operator, id, func(st *state) error {
		c, err := st.open(id)
		if err != nil || c.Mode != nil {
			return err
		}
		if err := st.checkMayMark(*c); err != nil {
			return err
		}
		if err := c.putIn(Inbox, s.clock(), st.machine); err != nil {
			return err
		}
		st.startsFrom(c, nil)
		return st.mark(c, s.clock())
	})
}

func (s *state) checkMayMark(c Card) error {
	switch g, given := s.starts.Given[c.ID]; {
	case c.Task != nil:
		return fmt.Errorf("%w: its work has begun", ErrInvalid)
	case c.isTopic():
		return fmt.Errorf("%w: it is a whole topic, whose Plan an agent writes first", ErrInvalid)
	case c.Later:
		return fmt.Errorf("%w: it is deferred: take it out of Deferred first", ErrInvalid)
	case c.Mark != nil:
		return fmt.Errorf("%w: an agent marked it: confirm the mark or refuse it first", ErrInvalid)
	case given && g.For(c) && g.State != Refused:
		return ErrOnItsWay
	}
	return nil
}

func (s *Store) AnswerAsk(id, text string) (Card, error) {
	if text = strings.TrimSpace(text); text == "" {
		return Card{}, fmt.Errorf("%w: the answer has no words", ErrInvalid)
	}
	return s.changeOne(Operator, id, func(st *state) error {
		c, err := st.open(id)
		if err != nil {
			return err
		}
		if c.Asks == "" {
			return fmt.Errorf("%w: it asks nothing", ErrInvalid)
		}
		c.Notes = append([]Note{{Text: text, Written: s.clock(), Context: fmt.Sprintf("the question “%s”", c.Asks), Of: c.Project}}, c.Notes...)
		c.Asks = ""
		return nil
	})
}

func (c *Card) shapeMode(to *string) error {
	switch {
	case to == nil:
	case *to == modeGuided:
		c.unmark()
	case *to == kalfa.ModeAutonomous:
		return ErrMode
	default:
		return fmt.Errorf("%w: a mode is %q or %q", ErrInvalid, modeGuided, kalfa.ModeAutonomous)
	}
	return nil
}

func (s *state) countMarked() {
	for _, c := range s.board {
		if c.Closed != nil || c.Task == nil || c.isFreed() {
			continue
		}
		i := slices.IndexFunc(s.starts.Ties, func(t Tie) bool { return t.Card == c.ID && c.isTiedTo(t.Task) })
		if c.Mode == nil && !s.starts.Counted[c.ID] && i < 0 {
			continue
		}
		put(&s.starts.Counted, c.ID, true)
		if i < 0 {
			s.starts.Ties = append(s.starts.Ties, Tie{Card: c.ID, Project: c.Project, Task: *c.Task})
		}
	}
}

func (s *state) dropCounted() {
	maps.DeleteFunc(s.starts.Counted, func(id string, _ bool) bool {
		c, err := s.open(id)
		if err != nil {
			return !(s.unsure && errors.Is(err, ErrNotFound))
		}
		return c.Task == nil || c.isFreed()
	})
}

func (s *state) dropTies(before *state) {
	s.starts.Ties = slices.DeleteFunc(s.starts.Ties, func(t Tie) bool {
		if c, err := s.open(t.Card); err == nil && c.isTiedTo(t.Task) {
			return c.isFreed()
		}
		was, err := before.open(t.Card)
		return err == nil && was.isTiedTo(t.Task)
	})
}

func (s *Store) TieIsOver(t Tie) error {
	return s.changeHere(func(st *state) error {
		st.starts.Ties = slices.DeleteFunc(st.starts.Ties, func(o Tie) bool { return o == t })
		return nil
	})
}

func (c Card) isTiedTo(t Task) bool { return c.Task != nil && *c.Task == t }

func (c Card) isFreed() bool { return c.Freed && c.Mode == nil && c.Task != nil }

func (c *Card) shapeKind(kind *string) error {
	if kind == nil {
		return nil
	}
	if *kind != "" && !slices.Contains(kalfa.WorkKinds, *kind) {
		return fmt.Errorf("%w: a kind of work is one of %s", ErrInvalid, strings.Join(kalfa.WorkKinds, ", "))
	}
	return set(Agent, &c.Yours, PartKind, &c.Kind, *kind)
}

func (s *Store) Refused(id, reason string) (Card, error) {
	if reason = oneLine(reason); reason == "" {
		return Card{}, fmt.Errorf("%w: it does not say why", ErrInvalid)
	}
	return s.waitOne(id, func(st *state) error {
		c, err := st.startable(id)
		if err != nil {
			return err
		}
		g, given := st.starts.Given[id]
		if c.Mode == nil || !given || !g.For(*c) {
			return fmt.Errorf("%w: no session was asked to start it by itself", ErrInvalid)
		}
		g.State, g.Reason = Refused, reason
		st.starts.Given[id] = g
		return nil
	})
}

func (s *Store) Began(id string, g Given) error {
	return s.changeHere(func(st *state) error {
		if now, ok := st.starts.Given[id]; ok && now.same(g) {
			now.Begun = true
			st.starts.Given[id] = now
		}
		return nil
	})
}

func (c *Card) shapeOwner(owner *string) error {
	if owner == nil {
		return nil
	}
	if *owner != "" && !slices.Contains(kalfa.OwnerRoles, *owner) {
		return fmt.Errorf("%w: the owner of a card's work is one of %s", ErrInvalid, strings.Join(kalfa.OwnerRoles, ", "))
	}
	c.Owner = *owner
	return nil
}

func (c Card) OwnerRole() string {
	switch {
	case slices.Contains(kalfa.OwnerRoles, c.Owner):
		return c.Owner
	case c.IsPlan():
		return kalfa.RoleOrchestrator
	}
	return kalfa.RoleWorker
}
