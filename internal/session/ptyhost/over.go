package ptyhost

import (
	"fmt"
	"time"

	"github.com/stevetosak/booster/internal/session"
)

func (h *Host) End(id string, why session.Over) (holds session.WaitReason, err error) {
	err = h.on(id, func(s *ptySession) error {
		if s.agent == nil {
			return fmt.Errorf("%w: session %s is no agent", session.ErrBadOver, id)
		}
		if !s.down.Load() {
			holds, err = s.endOver(why)
			return err
		}
		if holds = s.holdsEnd(); holds != "" {
			return nil
		}
		s.over.Store(&why)
		return h.dismiss(s)
	})
	return holds, err
}

func (s *ptySession) holdsEnd() session.WaitReason {
	switch {
	case s.queued() > 0:
		return session.WaitQueue
	case s.down.Load():
		return ""
	}
	return s.holdsClose(time.Now())
}

func (s *ptySession) endOver(why session.Over) (session.WaitReason, error) {
	s.delivery.typing.Lock()
	defer s.delivery.typing.Unlock()
	if err := s.delivery.takes(); err != nil {
		return "", err
	}
	if holds := s.holdsEnd(); holds != "" {
		return holds, nil
	}
	s.over.Store(&why)
	return "", s.close()
}

func (h *Host) Rest(id string) error { return h.on(id, h.layToSleep) }
