package cards

import (
	"errors"
	"fmt"
	"maps"
	"time"
)

type StartNow struct {
	Yes   time.Time `json:"yes"`
	At    time.Time `json:"at"`
	Ended *Wait     `json:"ended,omitempty"`
}

func (s Starts) StartsNow(c Card) bool {
	now, asked := s.Now[c.ID]
	yes, ok := c.Yes()
	return asked && ok && yes.Equal(now.Yes)
}

func (s *Store) Pause(on bool) error {
	return s.changeHere(func(st *state) error {
		switch {
		case !on:
			st.starts.Paused = nil
		case st.starts.Paused == nil:
			st.starts.Paused = new(s.clock())
		}
		return nil
	})
}

func (s *Store) PausedSince() *time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.starts.Paused
}

func (s *Store) StartNow(id string) (Card, error) {
	return s.waitOne(id, func(st *state) error {
		c, err := st.startable(id)
		if err != nil {
			return err
		}
		if c.StartsOn() != st.machine {
			return fmt.Errorf("%w: the machine %s starts it", ErrInvalid, c.StartsOn())
		}
		yes, ok := c.Yes()
		if !ok {
			return ErrNotReady
		}
		now := StartNow{Yes: yes, At: s.clock()}
		if g, given := st.starts.Given[id]; given && !g.IsCallToMake() {
			if _, waits := st.starts.WaitsOn(id); !waits || g.State != Taken {
				return fmt.Errorf("%w: the session %s has it", ErrOnItsWay, g.Session.ID)
			}
			delete(st.starts.Given, id)
		}
		if w, waits := st.starts.WaitsOn(id); waits {
			now.Ended = &w
			delete(st.starts.Waits, id)
		}
		if st.starts.Now == nil {
			st.starts.Now = map[string]StartNow{}
		}
		st.starts.Now[id] = now
		return nil
	})
}

func (s *state) dropStartsNow() {
	maps.DeleteFunc(s.starts.Now, func(id string, now StartNow) bool {
		c, err := s.startable(id)
		if err != nil {
			return !(s.unsure && errors.Is(err, ErrNotFound))
		}
		yes, ok := c.Yes()
		return !ok || !yes.Equal(now.Yes)
	})
}
