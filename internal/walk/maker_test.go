package walk

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// standIn is a claude that answers its first message with the lines of a file, waits
// where the test says so, and has nothing to correct.
func standIn(t *testing.T, lines, first string) string {
	t.Helper()
	dir := t.TempDir()
	text, err := json.Marshal(lines)
	if err != nil {
		t.Fatal(err)
	}
	event := `{"type":"stream_event","parent_tool_use_id":null,"event":{"type":"content_block_delta","delta":{"type":"text_delta","text":` + string(text) + `}}}`
	if err := os.WriteFile(filepath.Join(dir, "event"), []byte(event+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(dir, "claude")
	script := "#!/bin/sh\nread -r line\n" + first + "\ncat '" + dir + "/event'\necho '{\"type\":\"result\",\"subtype\":\"success\"}'\nwhile read -r line; do echo '{\"type\":\"result\",\"subtype\":\"success\"}'; done\n"
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return program
}

func until(t *testing.T, m *Maker, commit string, want string) State {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if s := m.Of(commit); s.State == want {
			return s
		}
	}
	t.Fatalf("the walk is %+v, want %s", m.Of(commit), want)
	return State{}
}

func TestMakeKeepsAWalk(t *testing.T) {
	dir := mergedWork(t)
	work, err := Last(dir)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	asked := ""
	m := New(Options{Folder: folder, Program: standIn(t, story, "test -f after/door.go && test -f before/door.go && grep -q secret material/work.md || exit 1"), Env: os.Environ(),
		Record: func(_ context.Context, _, branch string) string { asked = branch; return "secret" }})
	t.Cleanup(m.Close)
	if _, err := m.Walk(work.Commit); !errors.Is(err, ErrNone) {
		t.Errorf("before: %v", err)
	}
	if err := m.Make(dir, work, nil); err != nil {
		t.Fatal(err)
	}
	until(t, m, work.Commit, "ready")
	w, err := m.Walk(work.Commit)
	if err != nil || len(w.Parts) != 3 || !strings.Contains(w.Files["after/door.go"], "1234") {
		t.Errorf("the walk: %+v, %v", w, err)
	}
	if asked != "feat/lock" {
		t.Errorf("the record of %q was read", asked)
	}
	if left, _ := filepath.Glob(filepath.Join(folder, workPrefix+"*")); len(left) > 0 {
		t.Errorf("left behind: %q", left)
	}
}

func TestMakeStopsAndFails(t *testing.T) {
	dir := mergedWork(t)
	work, err := Last(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Options{Folder: t.TempDir(), Program: standIn(t, story, "sleep 60"), Env: os.Environ()})
	t.Cleanup(m.Close)
	if err := m.Make(dir, work, nil); err != nil {
		t.Fatal(err)
	}
	other := work
	other.Commit = strings.Repeat("a", 40)
	if err := m.Make(dir, other, nil); !errors.Is(err, ErrBusy) {
		t.Errorf("a second one: %v, want %v", err, ErrBusy)
	}
	m.Stop(work.Commit)
	until(t, m, work.Commit, "none")

	m.opts.Program = standIn(t, "I cannot do that.", "")
	if err := m.Make(dir, work, nil); err != nil {
		t.Fatal(err)
	}
	if s := until(t, m, work.Commit, "failed"); s.Error != "Claude Code wrote no walk" {
		t.Errorf("it failed with %q", s.Error)
	}
	m.Close()
	if err := m.Make(dir, work, nil); !errors.Is(err, ErrClosed) {
		t.Errorf("after the close: %v", err)
	}
}

func TestWalkTakesOnlyACommit(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "secret.json"), []byte(`{"title":"no"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m := New(Options{Folder: filepath.Join(folder, "walks")})
	if _, err := m.Walk("../secret"); !errors.Is(err, ErrNone) {
		t.Errorf("Walk: %v, want %v", err, ErrNone)
	}
}
