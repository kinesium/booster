//go:build !linux

package scope

import "os/exec"

// Scopes makes no scope here.
type Scopes struct{}

func New(string, func() int) *Scopes { return nil }

func (s *Scopes) Start(_ string, _ *exec.Cmd, start func() error) error { return start() }

func (s *Scopes) Adopt(string, func() []int) {}

func (s *Scopes) End(string) {}

func (s *Scopes) Renew() {}
