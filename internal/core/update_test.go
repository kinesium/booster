package core

import (
	"net/http"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/updates"
	"github.com/stevetosak/booster/internal/versions"
)

// TestOnlyTheWindowChangesTheVersion: an agent that looks at booster must not update it.
func TestOnlyTheWindowChangesTheVersion(t *testing.T) {
	looks := updates.New(updates.Options{Own: versions.Build{Number: "1.2.0"}, Store: versions.In(t.TempDir()), Every: time.Hour})
	p, _, info := startCoreAt(t, coreDir(t), func(any, string) {}, func(c *Config) { c.Updates = looks })
	window := listen(t, info)
	window.until("the version", func(e event) bool { return e.Type == "update" })
	shown := shownUpdateRequest{At: time.Now()}
	for path, want := range map[string]int{
		"/api/update":       http.StatusUnprocessableEntity, // no release is known
		"/api/update/look":  http.StatusOK,
		"/api/update/back":  http.StatusUnprocessableEntity, // none is kept
		"/api/update/shown": http.StatusOK,
	} {
		if code := call(t, p, http.MethodPost, path, shown, nil); code != http.StatusForbidden {
			t.Errorf("POST %s on the socket, where the agents are: %d, want 403", path, code)
		}
		if code := callAsWindow(t, p, http.MethodPost, path, shown, nil); code != want {
			t.Errorf("POST %s from the window: %d, want %d", path, code, want)
		}
	}
	window.until("that it looks", func(e event) bool { return e.Type == "update" && looks.View().Looking })
}

// TestABuildOfACheckoutKeepsItsVersion: its window has no click that changes it.
func TestABuildOfACheckoutKeepsItsVersion(t *testing.T) {
	p, _, _ := startCore(t)
	if code := callAsWindow(t, p, http.MethodPost, "/api/update/look", nil, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("a look: %d", code)
	}
}
