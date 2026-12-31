// Package ownstart knows the starts of sessions that booster has kalfa make because of
// something that the Operator did. kalfa asks the core for the session as any program
// does, so each run of kalfa gets a key in its environment, which it hands on to the
// booster that it runs. The key holds as long as that run.
package ownstart

import (
	"crypto/rand"
	"sync"
)

const EnvKey = "BOOSTER_START"

type Act string

const (
	Readied   Act = "ready"
	Marked    Act = "autonomous"
	Continued Act = "continue"
)

type Cause struct {
	Act  Act
	Card string
}

type Starts struct {
	mu     sync.Mutex
	causes map[string]Cause
}

func New() *Starts { return &Starts{causes: map[string]Cause{}} }

func (s *Starts) Begin(c Cause) (key string, end func()) {
	key = rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.causes[key] = c
	return key, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.causes, key)
	}
}

func (s *Starts) Cause(key string) (Cause, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.causes[key]
	return c, ok
}
