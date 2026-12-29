package proctest

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	sysPthreadSigmask = 329
	sigBlock          = 1
)

// LosePreemptionSignal has Go count a preemption signal of this process that never
// arrives, for as long as the process runs: from then on syscall.Exec waits for ever.
func LosePreemptionSignal() {
	spun := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		urgent := uint32(1) << (uint(syscall.SIGURG) - 1)
		_, _, _ = syscall.RawSyscall(sysPthreadSigmask, sigBlock, uintptr(unsafe.Pointer(&urgent)), 0)
		for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); {
			for n := range 1000000 {
				step(n)
			}
		}
		close(spun)
		select {}
	}()
	for {
		select {
		case <-spun:
			return
		default:
			runtime.GC()
		}
	}
}

//go:noinline
func step(n int) int { return n + 1 }
