package main

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"time"

	"golang.org/x/sys/unix"
)

// yielding is the priority of the checks: the desktop comes first.
const yielding = 15

// holdMac keeps an idle Mac awake until this program ends, and says how long the Mac
// slept since then all the same: a closed lid puts it to sleep.
func holdMac(context.Context) (func() (time.Duration, error), error) {
	before, err := asleepSinceBoot()
	if err != nil {
		return nil, err
	}
	if err := unix.Setpriority(unix.PRIO_PROCESS, 0, yielding); err != nil {
		return nil, err
	}
	awake := exec.Command("/usr/bin/caffeinate", "-i", "-s", "-w", strconv.Itoa(os.Getpid()))
	if err := awake.Start(); err != nil {
		return nil, err
	}
	go awake.Wait()
	return func() (time.Duration, error) {
		now, err := asleepSinceBoot()
		return now - before, err
	}, nil
}

// asleepSinceBoot is by how much the clock that stands still in a sleep is behind the
// one that goes on.
func asleepSinceBoot() (time.Duration, error) {
	var all, awake unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_MONOTONIC_RAW, &all); err != nil {
		return 0, err
	}
	if err := unix.ClockGettime(unix.CLOCK_UPTIME_RAW, &awake); err != nil {
		return 0, err
	}
	return time.Duration(all.Nano() - awake.Nano()), nil
}
