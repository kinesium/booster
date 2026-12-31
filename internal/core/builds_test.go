package core

import (
	"net/http"
	"testing"

	"github.com/stevetosak/booster/internal/kalfabuilds"
)

func TestOnlyTheWindowChangesTheBuildOfKalfa(t *testing.T) {
	p, _, info := startCore(t)
	window := listen(t, info)
	window.until("how kalfa stands", func(e event) bool { return e.Type == "builds" })
	for path, want := range map[string]int{
		"/api/kalfa/builds/back":  http.StatusUnprocessableEntity,
		"/api/kalfa/builds/shown": http.StatusOK,
	} {
		told := kalfabuilds.News{Is: kalfabuilds.Fell, Key: "k"}
		if code := call(t, p, http.MethodPost, path, told, nil); code != http.StatusForbidden {
			t.Errorf("POST %s on the socket, where the agents are: %d, want 403", path, code)
		}
		if code := callAsWindow(t, p, http.MethodPost, path, told, nil); code != want {
			t.Errorf("POST %s from the window: %d, want %d", path, code, want)
		}
	}
}
