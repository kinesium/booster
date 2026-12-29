package ptyhost

import (
	"strings"
	"time"
)

// quietTime is how long a temporary shell stays after its last command
// finished. Only the tests change it.
var quietTime = 10 * time.Minute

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
