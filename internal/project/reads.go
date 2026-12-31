package project

import (
	"slices"
	"sync"
)

type sharedReads struct {
	read    func() (Overview, error)
	running sync.Mutex

	mu      sync.Mutex
	waiting func() (Overview, error)
}

func (s *sharedReads) next() func() (Overview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.waiting == nil {
		s.waiting = sync.OnceValues(s.readAfterTheRunningOne)
	}
	shared := s.waiting
	return func() (Overview, error) {
		o, err := shared()
		return o.withOwnLists(), err
	}
}

func (s *sharedReads) readAfterTheRunningOne() (Overview, error) {
	s.running.Lock()
	defer s.running.Unlock()
	s.mu.Lock()
	s.waiting = nil
	s.mu.Unlock()
	return s.read()
}

func (o Overview) withOwnLists() Overview {
	o.Projects = slices.Clone(o.Projects)
	for i := range o.Projects {
		o.Projects[i].Worktrees = slices.Clone(o.Projects[i].Worktrees)
	}
	return o
}
