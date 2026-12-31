package arrangement

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var agents = []string{"harbor", "ledger", "tally", "atlas"}

func at(t *testing.T) *Store { return New(filepath.Join(t.TempDir(), "agents-tree.json")) }

func drawn(t *testing.T, s *Store, agents ...string) string {
	t.Helper()
	a, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	list := slices.Clone(agents)
	slices.SortStableFunc(list, func(x, y string) int { return cmp.Compare(a.Place(x), a.Place(y)) })
	for i, name := range list {
		if a.Hides(name) {
			list[i] = "(" + name + ")"
		}
	}
	return strings.Join(list, " ")
}

func TestAnAgentMovesAndStaysThere(t *testing.T) {
	s := at(t)
	if got := drawn(t, s, agents...); got != "harbor ledger tally atlas" {
		t.Fatalf("with no file: %s", got)
	}
	for _, step := range []struct{ agent, before, want string }{
		{"atlas", "harbor", "atlas harbor ledger tally"},
		{"atlas", "tally", "harbor ledger atlas tally"},
		{"harbor", "", "ledger atlas tally harbor"},
		{"harbor", "", "ledger atlas tally harbor"},
	} {
		if err := s.Move(step.agent, step.before, agents); err != nil {
			t.Fatal(err)
		}
		if got := drawn(t, New(s.path), agents...); got != step.want {
			t.Errorf("%s before %q: %s, want %s", step.agent, step.before, got, step.want)
		}
	}
}

func TestANewAgentComesLastAndIsShown(t *testing.T) {
	s := at(t)
	if err := s.Move("atlas", "harbor", agents); err != nil {
		t.Fatal(err)
	}
	if got := drawn(t, s, "harbor", "pier", "ledger", "buoy", "tally", "atlas"); got != "atlas harbor ledger tally pier buoy" {
		t.Errorf("two new Agents: %s", got)
	}
}

func TestAnAgentThatTheRegistryLeavesOutKeepsItsPlace(t *testing.T) {
	s := at(t)
	if err := errors.Join(s.Move("atlas", "harbor", agents), s.Hide("ledger", true, agents)); err != nil {
		t.Fatal(err)
	}
	if err := s.Move("tally", "harbor", []string{"harbor", "tally", "atlas"}); err != nil {
		t.Fatal(err)
	}
	if got := drawn(t, s, agents...); got != "atlas tally harbor (ledger)" {
		t.Errorf("once ledger is there again: %s", got)
	}
}

func TestHidingMovesNoAgent(t *testing.T) {
	s := at(t)
	for _, step := range []struct {
		agent  string
		hidden bool
		want   string
	}{
		{"ledger", true, "harbor (ledger) tally atlas"},
		{"atlas", true, "harbor (ledger) tally (atlas)"},
		{"atlas", true, "harbor (ledger) tally (atlas)"},
		{"ledger", false, "harbor ledger tally (atlas)"},
	} {
		if err := s.Hide(step.agent, step.hidden, agents); err != nil {
			t.Fatal(err)
		}
		if got := drawn(t, New(s.path), agents...); got != step.want {
			t.Errorf("%s hidden %v: %s, want %s", step.agent, step.hidden, got, step.want)
		}
	}
}

func TestARemovedAgentComesAgainAsANewOne(t *testing.T) {
	s := at(t)
	if err := errors.Join(s.Move("tally", "harbor", agents), s.Hide("tally", true, agents), s.Forget("tally")); err != nil {
		t.Fatal(err)
	}
	if got := drawn(t, s, agents...); got != "harbor ledger atlas tally" {
		t.Errorf("tally is there again: %s", got)
	}
}

func TestOnlyAnAgentOfTheRegistryIsMovedOrHidden(t *testing.T) {
	s := at(t)
	for name, err := range map[string]error{
		"an unknown one":        s.Move("nobody", "harbor", agents),
		"before an unknown one": s.Move("harbor", "../ledger", agents),
		"no name":               s.Move("", "harbor", agents),
		"hide an unknown one":   s.Hide("nobody", true, agents),
		"hide no name":          s.Hide("", true, agents),
	} {
		if !errors.Is(err, ErrNoAgent) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := s.Move("harbor", "harbor", agents); !errors.Is(err, ErrInvalid) {
		t.Errorf("before itself: %v", err)
	}
	if _, err := os.Stat(s.path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused change wrote the file: %v", err)
	}
}

func TestAFileWrittenByHandIsChecked(t *testing.T) {
	s := at(t)
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(s.path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"version": 1, "order": ["atlas", "", "Not A Name", "atlas", "../harbor", "ledger"], "hidden": ["tally", "tally", "\u001b[2J"]}`)
	if got := drawn(t, s, agents...); got != "atlas ledger harbor (tally)" {
		t.Errorf("a file with faults in its names: %s", got)
	}
	for name, text := range map[string]string{
		"broken": `{"version": 1, "order": [`, "of another shape": `{"version": 1, "order": "atlas"}`, "of a later booster": `{"version": 2, "order": ["atlas"]}`,
	} {
		write(text)
		if _, err := s.Read(); err == nil {
			t.Errorf("a file that is %s was read", name)
		}
		if err := s.Hide("atlas", true, agents); err == nil {
			t.Errorf("a file that is %s was changed", name)
		}
		if err := CanRead(s.path); err == nil {
			t.Errorf("a takeover would begin with a file that is %s", name)
		}
		if kept, err := os.ReadFile(s.path); err != nil || string(kept) != text {
			t.Errorf("a file that is %s does not stay as it is: %s, %v", name, kept, err)
		}
	}
}
