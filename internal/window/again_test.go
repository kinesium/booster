package window

import (
	"errors"
	"testing"

	"github.com/stevetosak/booster/internal/core"
)

func TestTheWindowOfAnotherBuildComesOnce(t *testing.T) {
	var opened []string
	closed, seen, fault := 0, false, errors.New("no such file")
	a := &again{
		open: func(program, session string, s Stands) error {
			if fault == nil {
				opened = append(opened, program+" "+session)
			}
			return fault
		},
		stands: func() (Stands, bool) { return Stands{}, seen },
		close:  func() { closed++ },
	}
	a.ask("s") // the core is still of this build
	a.core.Store(&core.Info{Program: "/bin/booster"})
	a.ask("s") // the window is minimised
	seen = true
	a.ask("s") // the new one does not start
	if len(opened) != 0 || closed != 0 {
		t.Fatalf("opened %q and closed %d times, want nothing", opened, closed)
	}
	fault = nil
	a.ask("s")
	a.ask("s")
	if len(opened) != 1 || opened[0] != "/bin/booster s" || closed != 1 {
		t.Errorf("opened %q and closed %d times, want once", opened, closed)
	}
}
