package ptyhost

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/session"
)

// TemporaryAfter is how long a temporary shell stays after its last command
// finished.
const TemporaryAfter = 10 * time.Minute

// expiry ends a temporary shell that was quiet for too long. The session's lock
// guards it.
type expiry struct {
	after time.Duration // how long the shell may be quiet
	quiet time.Time     // since when it is; zero while a command runs
	timer *time.Timer
}

// newExpiry calls end once the shell was quiet for after. The time starts with
// the first command that finished, or the first prompt, so a shell that sends
// no marks never ends by itself.
func newExpiry(after time.Duration, end func()) *expiry {
	e := &expiry{after: after, timer: time.AfterFunc(after, end)}
	e.timer.Stop()
	return e
}

// heard takes a message of the shell: "C" when a command starts, "D" or
// "D;0" when it finished.
func (e *expiry) heard(mark string) {
	switch {
	case strings.HasPrefix(mark, "C"):
		e.timer.Stop()
		e.quiet = time.Time{}
	case strings.HasPrefix(mark, "D"):
		e.goOn(time.Now())
	}
}

// give stops the time and says since when the shell is quiet, for the next core.
func (e *expiry) give() time.Time {
	e.timer.Stop()
	return e.quiet
}

func (e *expiry) goOn(quiet time.Time) {
	if quiet.IsZero() {
		return
	}
	e.quiet = quiet
	e.timer.Reset(time.Until(quiet.Add(e.after)))
}

// closeQuiet ends the shell, but not one with a job in the background or a
// stopped one, which has no mark: that one gets the whole time again.
func (s *ptySession) closeQuiet() {
	if s.hasEnded() {
		return
	}
	if running, err := s.commands(); err == nil && len(running) == 0 {
		_ = s.close()
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.expiry.quiet.IsZero() {
		s.expiry.goOn(time.Now())
	}
}

func (p Program) notTemporary(kind session.Kind) error {
	if p.hasSession() {
		return fmt.Errorf("%w: only a shell can be, and %s is an agent", session.ErrNotTemporary, kind)
	}
	return fmt.Errorf("%w: it needs zsh, which says when a command ends, and your shell is %s", session.ErrNotTemporary, filepath.Base(p.Argv[0]))
}
