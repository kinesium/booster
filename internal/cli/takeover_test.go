package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/proctest"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/takeover"
)

// copyOf puts this test's own binary, which is booster here, at another path.
func copyOf(t *testing.T, path string) string {
	t.Helper()
	from, err := os.Open(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	defer from.Close()
	to, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(to, from)
	if closed := to.Close(); err != nil || closed != nil {
		t.Fatal(err, closed)
	}
	return path
}

func scratchCore(t *testing.T) (dir string, paths core.Paths, client *core.Client) {
	t.Helper()
	dir, environ := scratchHome(t)
	paths, client = runningCore(t, dir, instance.Dev, environ)
	return dir, paths, client
}

func scratchHome(t *testing.T) (dir string, environ []string) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	dir, err = os.MkdirTemp("", "core") // short: a Unix socket's path has a limit
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir, []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH"), "SHELL=" + bash, "TERM=xterm", "XDG_RUNTIME_DIR=" + dir, "GORACE=atexit_sleep_ms=0", "TEST_RUN_BOOSTER=1"}
}

// TestAnotherBuildTakesOver: the core becomes another program and stays the same
// process, what runs in its sessions goes on, and no call fails on the way.
func TestAnotherBuildTakesOver(t *testing.T) {
	dir, paths, client := scratchCore(t)
	info, err := core.ReadInfo(paths)
	if err != nil {
		t.Fatal(err)
	}
	types := func(id, line string) {
		t.Helper()
		if _, err := client.Prompt(id, session.Prompt{Text: line, Submit: true}); err != nil {
			t.Fatal(err)
		}
	}
	says := func(file, want string) {
		t.Helper()
		eventually(t, file+" says "+want, func() bool {
			b, _ := os.ReadFile(filepath.Join(dir, file))
			return strings.TrimSpace(string(b)) == want
		})
	}
	busy, err := client.Create(session.Spec{Kind: session.KindShell, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	rests, err := client.Create(session.Spec{Kind: session.KindShell, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	types(busy.ID, "sleep 302")
	types(rests.ID, "kept=here; echo $kept > first")
	says("first", "here")
	eventually(t, "the shell runs its command", func() bool { return runs(t, paths, busy.ID, "sleep 302") })

	calls, stop := make(chan error, 1), make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				calls <- nil
				return
			case <-time.After(5 * time.Millisecond):
				if err := client.Ping(); err != nil {
					calls <- err
					return
				}
			}
		}
	}()
	for _, name := range []string{"second", "third", "fourth"} {
		program := copyOf(t, filepath.Join(dir, "booster-"+name))
		if err := client.TakeOver(program, nil); err != nil {
			t.Fatal(err)
		}
		if now, err := core.ReadInfo(paths); err != nil || now.PID != info.PID || now.Token == info.Token {
			t.Errorf("the core is %d, %v, want another one in the process %d", now.PID, err, info.PID)
		}
		if !runs(t, paths, busy.ID, "sleep 302") {
			t.Error("the command that ran does not run on")
		}
		types(rests.ID, "echo $kept by "+name+" > "+name)
		says(name, "here by "+name)
	}
	close(stop)
	if err := <-calls; err != nil {
		t.Errorf("a call failed on the way: %v", err)
	}

	list, err := client.List()
	if err != nil || len(list) != 2 {
		t.Errorf("the sessions are %+v, %v", list, err)
	}
	if err := client.Close(busy.ID); err != nil {
		t.Error(err)
	}
	if err := client.Shutdown(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the core ends", func() bool { return !proctest.Running(t, info.PID) })
}

// TestNoOtherBuildTakesOver: a program that cannot take over leaves all as it is.
func TestNoOtherBuildTakesOver(t *testing.T) {
	dir, paths, client := scratchCore(t)
	before, err := core.ReadInfo(paths)
	if err != nil {
		t.Fatal(err)
	}
	old := script(t, filepath.Join(dir, "old"), "echo 'flag provided but not defined: -takes' >&2\nexit 2\n")
	for program, want := range map[string]string{
		old:                                 "flag provided but not defined",
		filepath.Join(dir, "nothing there"): "no such file",
		"booster":                           "no whole path",
	} {
		if err := client.TakeOver(program, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s takes over: %v, want %q", program, err, want)
		}
	}
	if now, err := core.ReadInfo(paths); err != nil || now != before || client.Ping() != nil {
		t.Errorf("the core is %+v, %v, want %+v", now, err, before)
	}
}

func TestABuildThatIsGoneLeavesTheOneThatRuns(t *testing.T) {
	dir, paths, client := scratchCore(t)
	before, err := core.ReadInfo(paths)
	if err != nil {
		t.Fatal(err)
	}
	gone := script(t, filepath.Join(dir, "gone"), "rm \"$0\"\n")
	if err := client.TakeOver(gone, nil); err == nil || !strings.Contains(err.Error(), "the version before runs on") {
		t.Errorf("the takeover says %v", err)
	}
	if now, err := core.ReadInfo(paths); err != nil || now.PID != before.PID || client.Ping() != nil {
		t.Errorf("the core is %+v, %v, want one in the process %d", now, err, before.PID)
	}
}

func TestWhatABuildTakes(t *testing.T) {
	main := instance.Instance{Name: instance.Main}
	if err := canTake(main, takeover.Form, instance.Main); err != nil {
		t.Error(err)
	}
	if err := canTake(main, takeover.Form+1, instance.Main); err == nil {
		t.Error("it takes a form that it does not know")
	}
	if err := canTake(instance.Instance{Name: instance.Dev}, takeover.Form, instance.Main); err == nil {
		t.Error("a dev build takes the main core's place")
	}
}
