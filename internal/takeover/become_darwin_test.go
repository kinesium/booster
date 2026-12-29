package takeover

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/proctest"
)

func init() { losesASignal = proctest.LosePreemptionSignal }

func TestAProcessGoesOnThoughASignalIsLost(t *testing.T) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "TEST_IMAGE=1", "TEST_LOSES_SIGNAL=1", "TEST_DIR="+t.TempDir())
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	hangs := time.AfterFunc(30*time.Second, func() { _ = cmd.Process.Kill() })
	err := cmd.Wait()
	if !hangs.Stop() {
		t.Fatal("the process hangs in its exec")
	}
	if err != nil || !strings.Contains(out.String(), "image 0 in true") {
		t.Fatalf("%v: %s", err, out.String())
	}
}

func TestAnExecThatFailsKeepsTheSignals(t *testing.T) {
	got := make(chan os.Signal, 1)
	signal.Notify(got, syscall.SIGURG)
	defer signal.Stop(got)
	var before, after syscall.Rlimit
	_ = syscall.Getrlimit(syscall.RLIMIT_NOFILE, &before)
	if err := Become(t.TempDir()+"/none", []string{"none"}, nil); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	_ = syscall.Getrlimit(syscall.RLIMIT_NOFILE, &after)
	if before != after {
		t.Errorf("the limit of open files is %v and was %v", after, before)
	}
	for len(got) > 0 {
		<-got
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGURG); err != nil {
		t.Fatal(err)
	}
	select {
	case <-got:
	case <-time.After(5 * time.Second):
		t.Error("the signal does not arrive any more")
	}
}
