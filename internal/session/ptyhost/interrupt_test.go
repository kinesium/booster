package ptyhost

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/agents"
	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/session"
)

const kindStops = session.Kind("stops")

func TestAnInterruptGoesOnlyIntoATurn(t *testing.T) {
	o := restoreOptions(t)
	o.Programs[kindStops] = Program{
		Argv:   []string{"bash", "-c", `stty -echo -icanon; printf '\033]0;✳ x\007'; while IFS= read -r -n1 c; do case "$c" in w) printf '\033]0;◐ x\007';; $'\033') printf x >> stops; printf '\033]0;✳ x\007';; esac; done`, "stops"},
		Start:  []string{idArg},
		Resume: []string{idArg},
		Source: agentstate.Titles,
	}
	h := New(o)
	defer h.Shutdown()
	dir := t.TempDir()
	id := create(t, h, kindStops, dir).ID
	stops := func() string {
		b, _ := os.ReadFile(filepath.Join(dir, "stops"))
		return string(b)
	}
	interrupt := func() {
		t.Helper()
		if err := h.Interrupt(id); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(what string, want agentstate.State) {
		t.Helper()
		eventually(t, what, func() bool { return stateOf(t, h, id) == want })
	}
	wait("idle at the start", agentstate.Idle)
	interrupt()
	for _, want := range []string{"x", "xx"} {
		if err := h.Write(id, []byte("w")); err != nil {
			t.Fatal(err)
		}
		wait("working", agentstate.Working)
		interrupt()
		wait("stopped", agentstate.Idle)
		if got := stops(); got != want {
			t.Errorf("the program got %q, want %q", got, want)
		}
	}
	report(t, h, id, agentstate.Report{Event: agentstate.Asked, Detail: "Bash"})
	wait("asks", agentstate.Waiting)
	interrupt()
	if state := stateOf(t, h, id); state != agentstate.Waiting {
		t.Errorf("an interrupt took the question away: %s", state)
	}
	if err := h.Interrupt("none"); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("a session that is not there: %v", err)
	}
}

func TestTheStopOfSubagentsIsPressedTwiceAndNeverIntoAQuestion(t *testing.T) {
	o := restoreOptions(t)
	counts := Program{
		Argv:          []string{"bash", "-c", `stty -echo -icanon; printf '\033]0;✳ x\007'; while IFS= read -r -n1 c; do case "$c" in $'\030') printf x >> keys;; $'\013') printf k >> keys;; e) printf . >> keys;; esac; done`, "keys"},
		Start:         []string{idArg},
		Resume:        []string{idArg},
		Source:        agentstate.Titles,
		StopSubagents: agents.ClaudeStopSubagents,
	}
	o.Programs[kindStops] = counts
	const kindPlain = session.Kind("plain")
	counts.StopSubagents = ""
	o.Programs[kindPlain] = counts
	h := New(o)
	defer h.Shutdown()
	for _, tt := range []struct {
		what string
		kind session.Kind
		asks bool
		want string
	}{
		{"at rest", kindStops, false, "xkxk."},
		{"while it asks", kindStops, true, "."},
		{"a program with no such key", kindPlain, false, "."},
	} {
		dir := t.TempDir()
		id := create(t, h, tt.kind, dir).ID
		eventually(t, tt.what+": idle", func() bool { return stateOf(t, h, id) == agentstate.Idle })
		if tt.asks {
			report(t, h, id, agentstate.Report{Event: agentstate.Asked, Detail: "Bash"})
			eventually(t, tt.what, func() bool { return stateOf(t, h, id) == agentstate.Waiting })
		}
		if err := h.StopSubagents(id); err != nil {
			t.Fatal(err)
		}
		if err := h.Write(id, []byte("e")); err != nil {
			t.Fatal(err)
		}
		var got string
		eventually(t, tt.what+": the last key", func() bool {
			b, _ := os.ReadFile(filepath.Join(dir, "keys"))
			got = string(b)
			return strings.HasSuffix(got, ".")
		})
		if got != tt.want {
			t.Errorf("%s: the program got %q, want %q", tt.what, got, tt.want)
		}
	}
	if err := h.StopSubagents("none"); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("a session that is not there: %v", err)
	}
}
