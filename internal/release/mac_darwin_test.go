package main

import (
	"os/exec"
	"testing"
	"time"
)

func TestAMacThatIsAwakeDoesNotSleep(t *testing.T) {
	t.Parallel()
	before, err := asleepSinceBoot()
	if err != nil || before < 0 {
		t.Fatalf("asleep for %v since the boot, %v", before, err)
	}
	time.Sleep(50 * time.Millisecond)
	if now, err := asleepSinceBoot(); err != nil || (now-before).Abs() > 10*time.Millisecond {
		t.Errorf("asleep for %v in 50 ms awake, %v", now-before, err)
	}
}

// TestAProgramThatYieldsAlready: the checks can be started with a lower priority than
// their own.
func TestAProgramThatYieldsAlready(t *testing.T) {
	t.Parallel()
	for _, by := range []string{"0", "18"} {
		hold := testProgram(t, nil, "hold")
		cmd := exec.Command("nice", append([]string{"-n", by}, hold.Args...)...)
		cmd.Env = hold.Env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("nice %s: %v\n%s", by, err, out)
		}
	}
}
