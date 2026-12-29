package cli

import (
	"testing"

	"github.com/stevetosak/booster/internal/proctest"
)

func init() { loseASignal = proctest.LosePreemptionSignal }

// TestACoreWhoseSignalIsLostStillTakesOver: with a lost signal syscall.Exec waits
// for ever, and each of these cores has lost one.
func TestACoreWhoseSignalIsLostStillTakesOver(t *testing.T) {
	i := putInPlace(t)
	i.mark(i.at, losesSignal)
	i.start()
	i.works()
	pid := i.pid()
	for range 3 {
		if out, err := i.run(i.build(losesSignal), "install", i.at); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if i.pid() != pid || !i.runsOn() || i.client.Ping() != nil {
			t.Fatal("the command in the session does not run on in a core that answers")
		}
	}
}
