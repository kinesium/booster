package scope_test

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/proctest"
	"github.com/stevetosak/booster/internal/scope"
	"github.com/stevetosak/booster/internal/scope/scopetest"
)

// These tests run with the real systemd of the user, whose versions differ in
// what a scope does after the kernel ended a program in it.

// shell starts a script that prints lines, and gives those.
func shell(t *testing.T, start func(cmd *exec.Cmd, start func() error) error, script string) (*exec.Cmd, func() string) {
	t.Helper()
	cmd := exec.Command("sh", "-c", script)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := start(cmd, cmd.Start); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	lines := bufio.NewScanner(out)
	return cmd, func() string {
		if !lines.Scan() {
			t.Fatalf("no line more: %v", lines.Err())
		}
		return lines.Text()
	}
}

func in(s *scope.Scopes, session string) func(*exec.Cmd, func() error) error {
	return func(cmd *exec.Cmd, start func() error) error { return s.Start(session, cmd, start) }
}

func number(t *testing.T, text string) int {
	t.Helper()
	n, err := strconv.Atoi(text)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// group is the path of the group that a process is in.
func group(t *testing.T, pid int) string {
	t.Helper()
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(strings.TrimSpace(string(b)), "0::")
}

// file reads a file of that group.
func file(t *testing.T, pid int, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("/sys/fs/cgroup", group(t, pid), name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func TestAGreedyCommandEndsAlone(t *testing.T) {
	s := scopetest.New(t)
	defer s.End("greedy")
	cmd, line := shell(t, in(s, "greedy"), `sleep 60 & echo $!; `+scopetest.Greedy+`; echo $?; exec sleep 60`)
	sleeps := number(t, line())
	if got := number(t, line()); got != scopetest.Ended {
		t.Errorf("the greedy command ended with %d, want %d", got, scopetest.Ended)
	}
	time.Sleep(500 * time.Millisecond) // systemd hears of it a moment later
	if !proctest.Running(t, sleeps) || !proctest.Running(t, cmd.Process.Pid) {
		t.Error("what ran beside it ended too")
	}
}

func TestEndEndsWhatLeftTheSession(t *testing.T) {
	s := scopetest.New(t)
	_, line := shell(t, in(s, "left"), `setsid sh -c 'trap "" HUP; echo $$; exec sleep 60'`)
	other, _ := shell(t, in(s, "other"), `exec sleep 60`)
	defer s.End("other")
	pid := number(t, line())
	s.End("left")
	if !proctest.Gone(t, pid, 10*time.Second) {
		t.Error("a program that left its session runs on")
	}
	if !proctest.Running(t, other.Process.Pid) {
		t.Error("another session ended with it")
	}
}

func TestRenewChangesTheScopesThatRun(t *testing.T) {
	scopetest.New(t) // skips
	share := 10
	s := scope.New("booster-test-renew", func() int { return share })
	cmd, _ := shell(t, in(s, "a"), `exec sleep 60`)
	defer s.End("a")
	limit := func() int {
		n, _ := strconv.Atoi(file(t, cmd.Process.Pid, "memory.max")) // max has no number
		return n
	}
	ten := limit()
	share = 20
	s.Renew()
	if twenty := limit(); ten == 0 || twenty < 2*ten-1<<20 || twenty > 2*ten+1<<20 {
		t.Errorf("the limit is %d at 10 %% and %d at 20 %%", ten, twenty)
	}
	share = scope.NoLimit
	s.Renew()
	if memory, swap := file(t, cmd.Process.Pid, "memory.max"), file(t, cmd.Process.Pid, "memory.swap.max"); memory != "max" || swap != "max" {
		t.Errorf("without a limit the memory has %s and the swap %s", memory, swap)
	}
}

func TestAdoptTakesWhatRuns(t *testing.T) {
	s := scopetest.New(t)
	plain := func(_ *exec.Cmd, start func() error) error { return start() }
	cmd, line := shell(t, plain, `sleep 60 & echo $!; exec sleep 60`)
	child := number(t, line())
	elsewhere, _ := shell(t, in(s, "elsewhere"), `exec sleep 60`)
	defer s.End("elsewhere")
	ended := exec.Command("true")
	if err := ended.Run(); err != nil {
		t.Fatal(err)
	}
	pids := func() []int {
		return []int{cmd.Process.Pid, child, elsewhere.Process.Pid, ended.Process.Pid}
	}
	before, others := group(t, child), group(t, elsewhere.Process.Pid)
	s.Adopt("old", pids)
	defer s.End("old")
	// systemd moves one program after the other, and Adopt waits for the first.
	isMoved := func(pid int) bool { return group(t, pid) != before }
	for until := time.Now().Add(3 * time.Second); !(isMoved(child) && isMoved(cmd.Process.Pid)) && time.Now().Before(until); {
		time.Sleep(time.Millisecond)
	}
	moved := group(t, child)
	if program := group(t, cmd.Process.Pid); moved == before || moved != program || file(t, child, "memory.max") == "max" {
		t.Errorf("the program is in %q, its child in %q", program, moved)
	}
	if got := group(t, elsewhere.Process.Pid); got != others {
		t.Errorf("a program with a scope of its own was moved: it is in %q, was in %q", got, others)
	}
	s.Adopt("old", pids)
	if got := group(t, child); got != moved {
		t.Errorf("the second time moved it: it is in %q, was in %q", got, moved)
	}
}
