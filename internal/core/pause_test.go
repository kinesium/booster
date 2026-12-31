package core

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/pause"
	"github.com/stevetosak/booster/internal/session"
)

func TestTheWindowPausesAllWorkAndGoesOn(t *testing.T) {
	var starts []bool
	pauses, err := pause.Open(filepath.Join(t.TempDir(), "pause.json"), pause.Sources{
		Sessions:    func() []session.Info { return []session.Info{{ID: "one"}} },
		PauseStarts: func(paused bool) error { starts = append(starts, paused); return nil },
		OnChange:    func() {},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, _, _ := startCoreAt(t, coreDir(t), func(any, string) {}, func(c *Config) { c.Pause = pauses })
	if code := call(t, p, "POST", "/api/pause", pauseAllRequest{Paused: true}, nil); code != http.StatusForbidden || pauses.State() != nil {
		t.Errorf("an agent pauses the work: %d, %+v", code, pauses.State())
	}
	if code := callAsWindow(t, p, "POST", "/api/pause", pauseAllRequest{Paused: true}, nil); code != http.StatusOK || pauses.State() == nil {
		t.Errorf("the pause: %d, %+v", code, pauses.State())
	}
	if code := call(t, p, "POST", "/api/pause/cut", cutRequest{Session: "one"}, nil); code != http.StatusForbidden {
		t.Errorf("an agent cuts a command off: %d", code)
	}
	for id, want := range map[string]int{"one": http.StatusOK, "none": http.StatusNotFound, "": http.StatusNotFound} {
		if code := callAsWindow(t, p, "POST", "/api/pause/cut", cutRequest{Session: id}, nil); code != want {
			t.Errorf("a cut in the session %q: %d, want %d", id, code, want)
		}
	}
	if err := NewClient(p).DeliverNow("any"); err == nil || !strings.Contains(err.Error(), errPaused.Error()) {
		t.Errorf("an agent delivers in the pause: %v", err)
	}
	if code := callAsWindow(t, p, "POST", "/api/pause", pauseAllRequest{}, nil); code != http.StatusOK || pauses.State() != nil {
		t.Errorf("go on: %d, %+v", code, pauses.State())
	}
	if code := callAsWindow(t, p, "POST", "/api/pause/cut", cutRequest{Session: "one"}, nil); code != http.StatusConflict {
		t.Errorf("a cut with no pause: %d", code)
	}
	if len(starts) != 2 || !starts[0] || starts[1] {
		t.Errorf("the starts of cards were paused %v", starts)
	}
}
