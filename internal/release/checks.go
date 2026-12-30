package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/stevetosak/booster/internal/gitcli"
)

const checksUsage = `usage: go run ./internal/release checks <full commit id> [--urgent "<reason>"]`

// surroundings is what the two results need from outside.
type surroundings struct {
	hub    github
	source string // where git gets the commit, the branches and the tags
	out    io.Writer
	person terminal

	lock    string
	holdMac func(context.Context) (asleep func() (time.Duration, error), err error)
	pause   time.Duration // between two looks at a CI that still runs
	looks   int
}

// checks runs the full checks on the commit and writes their result, unless nothing was
// judged: then it says why.
func checks(ctx context.Context, args []string, s surroundings) (passed bool, err error) {
	if len(args) == 3 && args[1] == "--urgent" {
		return true, writeUrgent(ctx, s, args[0], checksResult, args[2])
	}
	if len(args) != 1 {
		return false, errors.New(checksUsage)
	}
	commit := args[0]
	if err := checkCommit(commit); err != nil {
		return false, err
	}
	next, err := releaseAt(ctx, s.hub, s.source, commit)
	if err != nil {
		return false, err
	}
	asleep, err := s.holdMac(ctx)
	if err != nil {
		return false, err
	}

	write := func(state, sentence string) (bool, error) {
		return state == good, writeResult(ctx, s.hub, s.out, commit, status{state, checksResult, sentence})
	}
	const notGreen = "The CI on Linux failed"
	ci, err := ciOn(ctx, s.hub, commit)
	if err != nil {
		return false, err
	}
	switch ci {
	case ciRed:
		return write(bad, notGreen)
	case ciNone:
		fmt.Fprintf(s.out, "the CI has not run on %s itself, so it starts now\n", commit)
		if err := startCI(ctx, s.hub, next.branch()); err != nil {
			return false, err
		}
	}

	onMac, err := passOnMac(ctx, s, commit)
	if err != nil {
		return false, err
	}
	if !onMac {
		slept, err := asleep()
		if err != nil {
			return false, err
		}
		if slept >= time.Second {
			return false, fmt.Errorf("a check failed, but the Mac slept for %v in the run, so that proves nothing. Run the checks again, with the lid open", slept.Round(time.Second))
		}
		return write(bad, "make check build failed on macOS")
	}
	switch ci, err = endOfCI(ctx, s.hub, commit, s.pause, s.looks); {
	case err != nil:
		return false, err
	case ci == ciRed:
		return write(bad, notGreen)
	case ci != ciGreen:
		return false, fmt.Errorf("macOS passed, but the CI on Linux has no answer: %s", ci)
	}
	return write(good, fmt.Sprintf("Every check of %v passed on macOS and in the CI on Linux", next.number))
}

// passOnMac runs the commit's own checks in a copy that holds nothing else. What fails
// before they begin, such as the network, is an error and no failed check.
func passOnMac(ctx context.Context, s surroundings, commit string) (bool, error) {
	dir, err := os.MkdirTemp("", "booster-release-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"fetch", "--quiet", "--depth=1", s.source, commit},
		{"checkout", "--quiet", "--detach", commit},
	} {
		if _, err := git(ctx, dir, args...); err != nil {
			return false, err
		}
	}
	free, err := oneSuiteAtATime(ctx, s.lock, s.out)
	if err != nil {
		return false, err
	}
	defer free()

	if err := runMake(ctx, s.out, dir, "fetch"); err != nil {
		return false, fmt.Errorf("the checks could not begin: %w", err)
	}
	err = runMake(ctx, s.out, dir, "check", "build", "TESTFLAGS=-count=1")
	var exit *exec.ExitError
	if ctx.Err() != nil || err != nil && !(errors.As(err, &exit) && exit.Exited()) {
		return false, fmt.Errorf("the checks did not run to their end: %w", errors.Join(ctx.Err(), err))
	}
	at, gitErr := git(ctx, dir, "rev-parse", "HEAD")
	changes, statusErr := git(ctx, dir, "status", "--porcelain")
	if gitErr = errors.Join(gitErr, statusErr); gitErr != nil {
		return false, gitErr
	}
	if at != commit || changes != "" {
		return false, fmt.Errorf("the checks changed the files that they judge:\n%s", changes)
	}
	return err == nil, nil
}

// changesMake are the variables through which this shell, or a make that started the
// program, would change what the checks do: with -n in MAKEFLAGS everything passes.
var changesMake = []string{"MAKEFLAGS", "MFLAGS", "GNUMAKEFLAGS", "MAKEFILES", "MAKELEVEL", "MAKEOVERRIDES", "TAGS", "TESTFLAGS", "GOFLAGS"}

func runMake(ctx context.Context, out io.Writer, dir string, args ...string) error {
	cmd := exec.CommandContext(ctx, "make", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, out, out
	cmd.Env = slices.DeleteFunc(gitcli.WithoutRepoEnv(os.Environ()), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(changesMake, name)
	})
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 10 * time.Second
	return cmd.Run()
}

const (
	lockEvery   = time.Second
	lastHandle  = 255
	firstHandle = 3
)

// oneSuiteAtATime waits until no other full suite runs on this machine, of whatever
// repository. A program that started this one can hold the lock for it already.
func oneSuiteAtATime(ctx context.Context, lock string, out io.Writer) (free func(), err error) {
	file, err := os.OpenFile(lock, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o666)
	if err != nil {
		return nil, err
	}
	if heldFor(file) {
		return func() {}, file.Close()
	}
	for told := false; ; told = true {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { file.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			file.Close()
			return nil, fmt.Errorf("the lock %s: %w", lock, err)
		}
		if !told {
			fmt.Fprintf(out, "another full suite has the lock %s, and the checks wait for it\n", lock)
		}
		select {
		case <-ctx.Done():
			file.Close()
			return nil, fmt.Errorf("stopped: %w", ctx.Err())
		case <-time.After(lockEvery):
		}
	}
}

// heldFor says whether a handle that this program got at its start is one on the lock
// and holds it: only through that one the lock can be taken once more.
func heldFor(lock *os.File) bool {
	var want, is syscall.Stat_t
	if syscall.Fstat(int(lock.Fd()), &want) != nil {
		return false
	}
	for handle := firstHandle; handle <= lastHandle; handle++ {
		if handle == int(lock.Fd()) || syscall.Fstat(handle, &is) != nil || is.Dev != want.Dev || is.Ino != want.Ino {
			continue
		}
		if syscall.Flock(handle, syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			return true
		}
	}
	return false
}
