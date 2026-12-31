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

func (s *state) shapeMode(c *Card, to *string) error {
	switch {
	case to == nil:
	case *to == modeGuided:
		if c.Mode != nil && c.HasWork() {
			s.starts.keepsPlace(c.ID)
		}
		c.unmark()
	case *to == kalfa.ModeAutonomous:
		return ErrMode
	default:
		return fmt.Errorf("%w: a mode is %q or %q", ErrInvalid, modeGuided, kalfa.ModeAutonomous)
	}
	return nil
}

func (s *Starts) keepsPlace(id string) {
	if s.GuidedInWork == nil {
		s.GuidedInWork = map[string]bool{}
	}
	s.GuidedInWork[id] = true
}

func (s *state) dropGuidedInWork() {
	maps.DeleteFunc(s.starts.GuidedInWork, func(id string, _ bool) bool {
		c, err := s.open(id)
		if err != nil {
			return !(s.unsure && errors.Is(err, ErrNotFound))
		}
		return c.Mode != nil || !c.HasWork()
	})
}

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
