package closings

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

func closedAt(id string, day int) Closed {
	at := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).AddDate(0, 0, day)
	return Closed{Task: kalfa.Task{ID: id, Status: kalfa.StatusClosed, ClosedAt: &at}, Parts: []kalfa.Part{{Name: kalfa.PartDone, Text: "built " + id}}}
}

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func keep(t *testing.T, s *Store, closed []Closed, linked ...string) {
	t.Helper()
	if err := s.Keep("Harbor", closed, linked); err != nil {
		t.Fatal(err)
	}
}

func TestACloseOutlivesTheCore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "card-results.json")
	keep(t, open(t, path), []Closed{closedAt("feat-gate", 0)}, "feat-gate")
	s := open(t, path)
	keep(t, s, nil, "feat-gate")
	if got := s.Of("harbor")["feat-gate"]; len(got.Parts) != 1 || got.Parts[0].Text != "built feat-gate" || got.Task.ClosedAt == nil {
		t.Errorf("after a restart: %+v", got)
	}
	if got := s.Of("ledger"); len(got) != 0 {
		t.Errorf("of another Project: %+v", got)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the file: %v, %v", info, err)
	}
}

func TestALinkedOneNeverGoes(t *testing.T) {
	s := &Store{}
	keep(t, s, []Closed{closedAt("waits", 0), closedAt("oldest", 1)}, "waits")
	for i := range spare {
		keep(t, s, []Closed{closedAt(fmt.Sprintf("later-%d", i), 2+i)}, "waits")
	}
	got := s.Of("harbor")
	_, waits := got["waits"]
	_, oldest := got["oldest"]
	if !waits || oldest || len(got) != spare+1 {
		t.Errorf("waits %v, oldest %v, %d in all", waits, oldest, len(got))
	}
}

func TestAWriteThatFailedIsMadeAgain(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.WriteFile(dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := &Store{path: filepath.Join(dir, "card-results.json")}
	if err := s.Keep("harbor", []Closed{closedAt("feat-gate", 0)}, nil); err == nil {
		t.Fatal("a file stands where the folder is to be, and the write says nothing")
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	keep(t, s, nil)
	if got := open(t, s.path).Of("harbor"); len(got) != 1 {
		t.Errorf("on the disk: %+v", got)
	}
}

func TestAFileThatCannotBeReadIsKeptBeside(t *testing.T) {
	for _, text := range []string{"{", `{"version": 9}`} {
		path := filepath.Join(t.TempDir(), "card-results.json")
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := open(t, path).Of("harbor"); len(got) != 0 {
			t.Errorf("%s: %+v", text, got)
		}
		if beside, _ := filepath.Glob(path + ".bad-*"); len(beside) != 1 {
			t.Errorf("%s: beside it %q", text, beside)
		}
	}
}
