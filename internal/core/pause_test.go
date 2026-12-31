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
		Sessions:    func() []session.Info { return nil },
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
	if err := NewClient(p).DeliverNow("any"); err == nil || !strings.Contains(err.Error(), errPaused.Error()) {
		t.Errorf("an agent delivers in the pause: %v", err)
	}
	if code := callAsWindow(t, p, "POST", "/api/pause", pauseAllRequest{}, nil); code != http.StatusOK || pauses.State() != nil {
		t.Errorf("go on: %d, %+v", code, pauses.State())
	}
	if len(starts) != 2 || !starts[0] || starts[1] {
		t.Errorf("the starts of cards were paused %v", starts)
	}
}
