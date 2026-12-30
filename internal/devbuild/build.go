package devbuild

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/stevetosak/booster/internal/gitcli"
	"github.com/stevetosak/booster/internal/priority"
	"github.com/stevetosak/booster/internal/versions"
)

const (
	askTime   = 30 * time.Second
	fetchTime = 5 * time.Minute
	// buildTime is far more than the first build takes, which gets the page's packages.
	buildTime = 15 * time.Minute
	lockPoll  = 100 * time.Millisecond
)

// target is what the Makefile makes for `make install`, and where it lies.
func target() (name, item string) {
	if runtime.GOOS == "darwin" {
		return "app", "bin/booster.app"
	}
	return "program", "bin/install/booster"
}

// notForMake are variables of the environment that the Makefile would take for its own:
// those of a make that started the core, and those that choose another build.
var notForMake = []string{"MAKEFLAGS", "MFLAGS", "MAKELEVEL", "MAKEOVERRIDES", "TAGS", "NUMBER", "APPDIR", "PREFIX", "GOFLAGS"}

func (s *Source) copy() string { return filepath.Join(s.dir, "source") }

// Build makes the build of a commit that a look or Branch found, and puts it into the
// empty folder dir.
func (s *Source) Build(ctx context.Context, hash, dir string) (versions.Item, error) {
	ctx, stop := context.WithTimeout(ctx, buildTime)
	defer stop()
	free, err := s.lock(ctx)
	if err != nil {
		return "", err
	}
	defer free()
	for _, args := range [][]string{
		{"checkout", "--quiet", "--force", "--detach", hash},
		{"clean", "--quiet", "-ffdx", "--exclude=/frontend/node_modules"},
	} {
		if _, err := s.git(ctx, s.copy(), args...); err != nil {
			return "", err
		}
	}
	name, made := target()
	cmd := s.command(ctx, s.copy(), "make", name)
	cmd.Env = slices.DeleteFunc(cmd.Env, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(notForMake, name)
	})
	priority.Lower(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%s does not build on this machine: %w: %s", short(hash), ended(ctx, err), lastLines(out))
	}
	item := versions.Item(filepath.Join(dir, filepath.Base(made)))
	if err := versions.Put(versions.Item(filepath.Join(s.copy(), made)), item); err != nil {
		return "", err
	}
	if got := versions.Commit(item.Program()); got != hash {
		return "", fmt.Errorf("the build of %s says that it is of %q", short(hash), got)
	}
	return item, nil
}

func short(hash string) string { return hash[:min(len(hash), 7)] }

// lastLines are those in which a build says why it failed.
func lastLines(out []byte) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	said := strings.Join(lines[max(0, len(lines)-5):], "\n")
	return said[max(0, len(said)-600):]
}

// ended has an end by the limit say so.
func ended(ctx context.Context, err error) error { return cmp.Or(ctx.Err(), err) }

// lock is held while the copy is read or changed. The command of a try works in it beside
// the core.
func (s *Source) lock(ctx context.Context) (free func(), err error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(s.dir, "source.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			s.dropLocks()
			return func() { _ = f.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.Join(err, f.Close())
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(errors.New("another build goes on in the copy of the source"), f.Close())
		case <-time.After(lockPoll):
		}
	}
}

// git runs git with no login and without the user's configuration: the repository is
// public, and which login or address git finds there would depend on the folder.
// dropLocks removes the lock files of a git that was ended in its work: while booster has
// the copy for itself no other git works there, and one that stays stops each later one.
func (s *Source) dropLocks() {
	_ = filepath.WalkDir(filepath.Join(s.copy(), ".git"), func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && d.Name() == "objects":
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(path, ".lock"):
			_ = os.Remove(path)
		}
		return nil
	})
}

func (s *Source) git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := s.command(ctx, dir, "git", append([]string{"-c", "credential.helper="}, args...)...)
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=", "GIT_OPTIONAL_LOCKS=0")
	var said bytes.Buffer
	cmd.Stderr = &said
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], ended(ctx, err), strings.TrimSpace(said.String()))
	}
	return string(out), nil
}

// command is one whose whole group ends with ctx: make and git start programs of their
// own.
func (s *Source) command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Env = dir, gitcli.WithoutRepoEnv(s.Env)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	return cmd
}
