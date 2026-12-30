package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"

	"github.com/stevetosak/booster/internal/agents"
	"github.com/stevetosak/booster/internal/session"
)

// TestShellEnv: only zsh is led to booster's startup file, and the folder of the
// user's own startup files goes with it.
func TestShellEnv(t *testing.T) {
	for _, c := range []struct {
		name, shell, zdotdir string
		want                 []string
	}{
		{"zsh", "/usr/bin/zsh", "", []string{"ZDOTDIR=/state"}},
		{"zsh with a folder of the user's own", "/opt/homebrew/bin/zsh", "/home/a/.config/zsh", []string{"BOOSTER_ZDOTDIR=/home/a/.config/zsh", "ZDOTDIR=/state"}},
		{"bash", "/bin/bash", "", nil},
		{"bash beside a zsh setup", "/bin/bash", "/home/a/.config/zsh", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("SHELL", c.shell)
			t.Setenv("ZDOTDIR", c.zdotdir)
			got := slices.Sorted(slices.Values(programs(agents.Files{Zshenv: "/state/.zshenv"})[session.KindShell].Env))
			if !slices.Equal(got, c.want) {
				t.Errorf("the shell gets %q, want %q", got, c.want)
			}
		})
	}
}

// TestZshMarksItsCommands starts a real zsh as the core does and checks that it
// says when each command starts and finished, and reads the user's own files.
func TestZshMarksItsCommands(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("no zsh here")
	}
	for _, own := range []bool{false, true} {
		name := "files in the home folder"
		if own {
			name = "files in a folder of the user's own"
		}
		t.Run(name, func(t *testing.T) {
			theirs := t.TempDir()
			if err := os.WriteFile(filepath.Join(theirs, ".zshrc"), []byte("print the user\\'s zshrc\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("SHELL", zsh)
			t.Setenv("HOME", theirs)
			t.Setenv("ZDOTDIR", "")
			if own {
				t.Setenv("HOME", t.TempDir())
				t.Setenv("ZDOTDIR", theirs)
			}
			environ := os.Environ() // the core takes it before it makes the programs
			files, err := agents.Write(filepath.Join(t.TempDir(), "state"), "/booster", environ)
			if err != nil {
				t.Fatal(err)
			}
			program := programs(files)[session.KindShell]
			cmd := exec.Command(program.Argv[0], program.Argv[1:]...)
			cmd.Env = append(environ, program.Env...)
			out := readPty(t, cmd, []string{"true\r", "false\r"}, []string{"D;0", "C", "D;0", "C", "D;1"})
			if !strings.Contains(out, "the user's zshrc") {
				t.Errorf("zsh did not read the user's own .zshrc: %q", out)
			}
		})
	}
}

var commandMark = regexp.MustCompile(`\x1b\]133;([^\x07]*)\x07`)

// readPty runs a shell, types each line once the shell stands at a prompt, and
// fails unless its marks are want. It returns all that the shell wrote.
func readPty(t *testing.T, cmd *exec.Cmd, lines, want []string) string {
	t.Helper()
	f, err := pty.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	chunks := make(chan string)
	done := make(chan struct{})
	go func() {
		defer close(chunks)
		buf := make([]byte, 4096)
		for {
			n, err := f.Read(buf)
			if err != nil {
				return
			}
			select {
			case chunks <- string(buf[:n]):
			case <-done:
				return
			}
		}
	}()
	t.Cleanup(func() {
		close(done)
		_ = cmd.Process.Kill()
		_ = f.Close()
		_ = cmd.Wait()
	})
	var out string
	marks := func() (got []string) {
		for _, m := range commandMark.FindAllStringSubmatch(out, -1) {
			got = append(got, m[1])
		}
		return got
	}
	timeout := time.After(5 * time.Second)
	for prompts := 1; len(marks()) < len(want); {
		select {
		case s, ok := <-chunks:
			if !ok {
				t.Fatalf("the shell ended, its marks: %q, its output: %q", marks(), out)
			}
			out += s
		case <-timeout:
			t.Fatalf("the shell's marks are %q, want %q; its output: %q", marks(), want, out)
		}
		finished := 0
		for _, m := range marks() {
			if strings.HasPrefix(m, "D") {
				finished++
			}
		}
		if finished >= prompts && len(lines) > 0 {
			if _, err := f.WriteString(lines[0]); err != nil {
				t.Fatal(err)
			}
			lines, prompts = lines[1:], prompts+1
		}
	}
	if got := marks(); !slices.Equal(got, want) {
		t.Errorf("the shell's marks are %q, want %q", got, want)
	}
	return out
}
