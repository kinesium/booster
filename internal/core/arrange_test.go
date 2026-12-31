package core

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/overview"
)

func treeAsDrawn(t *testing.T, p Paths, query string) (string, overview.Tree) {
	t.Helper()
	var tree overview.Tree
	if code := callAsWindow(t, p, http.MethodGet, "/api/agents"+query, nil, &tree); code != http.StatusOK {
		t.Fatalf("GET /api/agents%s: %d", query, code)
	}
	var names []string
	for _, a := range tree.Agents {
		if a.Hidden {
			a.Name = "(" + a.Name + ")"
		}
		names = append(names, a.Name)
	}
	return strings.Join(names, " "), tree
}

func TestTheOperatorArrangesTheAgents(t *testing.T) {
	p, _ := kalfaCore(t, "harbor harbor\nledger ledger\nboats boats\n")
	draws := func(what, want string) {
		t.Helper()
		for _, query := range []string{"", "?known=1", "?refresh=1", "?past=1"} {
			if got, _ := treeAsDrawn(t, p, query); got != want {
				t.Errorf("%s, asked with %q: %s, want %s", what, query, got, want)
			}
		}
	}
	does := func(want int, method, path string, body any) {
		t.Helper()
		if code := callAsWindow(t, p, method, path, body, nil); code != want {
			t.Errorf("%s %s with %v: %d, want %d", method, path, body, code, want)
		}
	}
	draws("before", "harbor ledger boats")
	does(http.StatusOK, http.MethodPost, "/api/agents/boats/move", moveAgentRequest{Before: "harbor"})
	draws("boats is moved", "boats harbor ledger")
	does(http.StatusOK, http.MethodPost, "/api/agents/harbor/hidden", hideAgentRequest{Hidden: true})
	draws("harbor is hidden", "boats (harbor) ledger")

	for path, body := range map[string]any{
		"/api/agents/nobody/move":             moveAgentRequest{},
		"/api/agents/nobody/hidden":           hideAgentRequest{Hidden: true},
		"/api/agents/..%2Fboats/hidden":       hideAgentRequest{Hidden: true},
		"/api/agents/boats%0A%1B%5B2J/hidden": hideAgentRequest{Hidden: true},
	} {
		does(http.StatusNotFound, http.MethodPost, path, body)
	}
	does(http.StatusNotFound, http.MethodPost, "/api/agents/boats/move", moveAgentRequest{Before: "nobody"})
	does(http.StatusBadRequest, http.MethodPost, "/api/agents/boats/move", moveAgentRequest{Before: "boats"})
	does(http.StatusBadRequest, http.MethodPost, "/api/agents/boats/move", []string{"harbor"})
	agent := NewClient(p)
	for path, body := range map[string]any{"move": moveAgentRequest{}, "hidden": hideAgentRequest{Hidden: true}} {
		if err := agent.do(http.MethodPost, "/api/agents/boats/"+path, body, nil); err == nil || !strings.Contains(err.Error(), errOperator.Error()) {
			t.Errorf("an agent at %s: %v", path, err)
		}
	}
	draws("after what was refused", "boats (harbor) ledger")

	does(http.StatusOK, http.MethodPost, "/api/agents/boats/hidden", hideAgentRequest{Hidden: true})
	does(http.StatusOK, http.MethodDelete, "/api/agents/boats", nil)
	does(http.StatusOK, http.MethodPost, "/api/projects/boats/agent", makeAgentRequest{Name: "boats"})
	draws("boats is removed and made again", "(harbor) ledger boats")
}

func TestAnOrderThatCannotBeReadHidesNoAgentAndSaysSo(t *testing.T) {
	p, _ := kalfaCore(t, "harbor harbor\nledger ledger\n")
	file := filepath.Join(p.Dir, "agents-tree.json")
	if err := os.WriteFile(file, []byte(`{"version": 1, "hidden": ["harbor"`), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		got, tree := treeAsDrawn(t, p, "")
		if faults := strings.Join(tree.Errors, "\n"); got != "harbor ledger" || strings.Count(faults, "the order of the Agents cannot be read") != 1 || !strings.Contains(faults, file) {
			t.Errorf("the tree: %s, its faults: %s", got, faults)
		}
	}
	if code := callAsWindow(t, p, http.MethodPost, "/api/agents/harbor/hidden", hideAgentRequest{Hidden: true}, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("a change of a file that cannot be read: %d", code)
	}
}
