package main

import (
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
