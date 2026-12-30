package cli

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/stevetosak/booster/internal/agents"
	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

// TestPrograms: what each agent gets so that the core knows its state.
func TestPrograms(t *testing.T) {
	got := programs(agents.Files{ClaudeSettings: "/s/claude.json", PiExtension: "/s/pi.ts"})
	for kind, want := range map[session.Kind]struct {
		argv, env, prompt []string
		source            agentstate.Source
	}{
		session.KindClaude: {argv: []string{"--settings", "/s/claude.json"}, prompt: []string{"{prompt}"}, source: agentstate.Titles},
		session.KindPi:     {argv: []string{"--extension", "/s/pi.ts"}, env: []string{"PI_PROGRAM_STATUS=1"}, prompt: []string{"--", "{prompt}"}, source: agentstate.Programs},
		session.KindCastro: {argv: []string{"--extension", "/s/pi.ts"}, env: []string{"PI_PROGRAM_STATUS=1"}, prompt: []string{"--", "{prompt}"}, source: agentstate.ProgramsLate},
	} {
		p := got[kind]
		if !slices.Equal(p.Argv[1:], want.argv) || !slices.Equal(p.Env, want.env) || !slices.Equal(p.Prompt, want.prompt) || p.Source != want.source {
			t.Errorf("%s: %+v", kind, p)
		}
	}
	if pi, castro := got[session.KindPi].Argv[0], got[session.KindCastro].Argv[0]; pi != "pi" || castro != "castro" {
		t.Errorf("pi runs %q and castro %q", pi, castro)
	}
	if claude, pi, castro := got[session.KindClaude].FileMark, got[session.KindPi].FileMark, got[session.KindCastro].FileMark; claude != "" || pi != "@" || castro != "@" {
		t.Errorf("a file begins with %q for Claude Code, %q for pi and %q for castro", claude, pi, castro)
	}
	if len(got[session.KindShell].Prompt) != 0 {
		t.Errorf("a shell takes a first prompt: %+v", got[session.KindShell])
	}
}

// TestOutliveTerminal: the core lives through SIGHUP, and its children do not.
func TestOutliveTerminal(t *testing.T) {
	outliveTerminal()
	if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatal(err)
	}
	// A child that inherits an ignored signal lives on and says so.
	out, err := exec.Command("sh", "-c", "kill -HUP $$; echo lives").Output()
	if err == nil || len(out) > 0 {
		t.Errorf("a child ignores SIGHUP: %q, %v", out, err)
	}
}

func TestTheListHasTheShortIDs(t *testing.T) {
	var out strings.Builder
	printSessions(&out, []session.Info{
		{ID: "w", Kind: session.KindClaude, Dir: "/src/app", WorkName: "Tide tables", ShortID: "m3e3", KalfaAgent: "app", KalfaRole: kalfa.RoleWorker},
		{ID: "m", Kind: session.KindClaude, Dir: "/src/app", WorkName: "The week", KalfaAgent: "app", KalfaRole: kalfa.RoleMain},
	}, now)
	want := `w  claude    0x0    clients 0  /src/app  "Tide tables"  short id m3e3  for app (worker)
m  claude    0x0    clients 0  /src/app  "The week"  for app (main)
`
	if out.String() != want {
		t.Errorf("got\n%swant\n%s", out.String(), want)
	}
}
