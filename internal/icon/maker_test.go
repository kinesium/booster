package icon

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// answering is a claude that gives one of the answers for each message, the last one
// again and again, and writes down what it was asked.
func answering(t *testing.T, answers ...string) (program, asked string) {
	t.Helper()
	dir := t.TempDir()
	for n, a := range answers {
		text, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		event := `{"type":"stream_event","parent_tool_use_id":null,"event":{"type":"content_block_delta","delta":{"type":"text_delta","text":` + string(text) + "}}}\n" + `{"type":"result","subtype":"success"}` + "\n"
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprint(n)), []byte(event), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	program, asked = filepath.Join(dir, "claude"), filepath.Join(dir, "asked")
	script := fmt.Sprintf("#!/bin/sh\ncd '%s'\nn=0\nwhile read -r line; do printf '%%s\\n' \"$line\" >> asked; cat \"$n\"; test $n -lt %d && n=$((n+1)); done\n", dir, len(answers)-1)
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return program, asked
}

func drawWith(t *testing.T, o Order, answers ...string) (got *Icon, why string, asked []string) {
	t.Helper()
	program, file := answering(t, answers...)
	folder := t.TempDir()
	m := NewMaker(Options{Folder: folder, Program: program, Env: os.Environ()})
	t.Cleanup(m.Close)
	o.Project, o.Dir = "harbor", t.TempDir()
	o.Keep = func(i Icon) error { got = &i; return nil }
	if err := m.Draw(o); err != nil {
		t.Fatal(err)
	}
	m.runs.Wait()
	if left, _ := os.ReadDir(folder); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	b, _ := os.ReadFile(file)
	return got, m.Of("harbor").Error, strings.Split(strings.TrimSpace(string(b)), "\n")
}

const crooked = `<svg viewBox="0 0 16 16"><title>a box</title><script>x()</script></svg>`

func TestARunDrawsAndLooks(t *testing.T) {
	ball := Icon{Shows: "a ball", Shapes: parsed(t, drawing(`<circle fill="ink" cx="8" cy="8" r="5"/>`)).Shapes}
	got, why, asked := drawWith(t, Order{Words: "a tower,\nplease", Before: &Icon{Shows: "an old crane"}, Others: []Icon{ball}}, "Here it is:\n"+lighthouse, "Good.")
	if got == nil || got.Shows != "a lighthouse" || why != "" {
		t.Fatalf("%+v, %q", got, why)
	}
	for _, want := range []string{"The owner says: a tower, please", "an old crane", "take another one: a ball", "in the same water"} {
		if !strings.Contains(asked[0], want) {
			t.Errorf("the run is not told %q", want)
		}
	}
	if len(asked) != 2 || !strings.Contains(asked[1], pictureName) {
		t.Errorf("it is asked %d times, and shown no picture", len(asked))
	}
}

func TestARefusedDrawingGoesBackToItsAgent(t *testing.T) {
	got, why, asked := drawWith(t, Order{}, crooked, lighthouse, "good")
	if got == nil || why != "" || len(asked) != 3 || !strings.Contains(asked[1], "script") {
		t.Errorf("%+v, %q, asked %q", got, why, asked[1:])
	}
}

func TestADrawingThatNeverPassesIsNotKept(t *testing.T) {
	got, why, asked := drawWith(t, Order{}, crooked)
	if got != nil || !strings.Contains(why, "no drawing passed the check") || len(asked) != corrections+1 {
		t.Errorf("%+v, %q, asked %d times", got, why, len(asked))
	}
}

func TestADrawingLikeAnotherOneIsNotKept(t *testing.T) {
	got, why, asked := drawWith(t, Order{Others: []Icon{parsed(t, lighthouse)}}, lighthouse)
	if got != nil || why == "" || !strings.Contains(asked[1], "looks like the icon of another Project") {
		t.Errorf("%+v, %q", got, why)
	}
}

func TestAWorseSecondDrawingLeavesTheFirst(t *testing.T) {
	if got, why, _ := drawWith(t, Order{}, lighthouse, crooked); got == nil || got.Shows != "a lighthouse" || why != "" {
		t.Errorf("%+v, %q", got, why)
	}
}

func TestOneIsDrawnAtATime(t *testing.T) {
	program := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(program, []byte("#!/bin/sh\nread -r line\nread -r line\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := NewMaker(Options{Folder: t.TempDir(), Program: program, Env: os.Environ()})
	if err := m.Draw(Order{Project: "harbor", Dir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if err := m.Draw(Order{Project: "ledger", Dir: t.TempDir()}); err != ErrBusy || m.Of("harbor").State != "drawing" || !m.Drawing() {
		t.Errorf("a second one: %v", err)
	}
	start := time.Now()
	m.Close()
	if s := m.Of("harbor"); s.State != "none" || m.Draw(Order{Project: "harbor"}) != ErrClosed || time.Since(start) > 10*time.Second {
		t.Errorf("after the end of the core: %+v", s)
	}
}
