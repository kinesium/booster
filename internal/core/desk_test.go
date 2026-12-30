package core

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/session"
)

type desk struct {
	t     *testing.T
	paths Paths
	root  string
}

func newDesk(t *testing.T) (*desk, *Client, *Server) {
	t.Helper()
	gittest.Isolate(t)
	d := &desk{t: t, root: gittest.Dir(t)}
	dir := coreDir(t)
	p, srv, _ := startCoreAt(t, dir, func(any, string) {})
	d.paths = p
	kalfaSays(t, p, "agent-list", map[string]any{"schema": 1, "problems": []string{}, "agents": []map[string]any{
		{"name": "harbour", "store": "local/harbour", "repositories": []string{"local/harbour"}, "systems": []string{}},
	}})
	return d, NewClient(p), srv
}

func (d *desk) asks(dir string) (int, deskFolder) {
	d.t.Helper()
	var found deskFolder
	status := callAsWindow(d.t, d.paths, http.MethodGet, "/api/desk/folder?dir="+strings.ReplaceAll(dir, "\x00", "%00"), nil, &found)
	return status, found
}

func (d *desk) opens(spec session.Spec) (int, session.Info) {
	d.t.Helper()
	spec.Desk = true
	var made session.Info
	status := callAsWindow(d.t, d.paths, http.MethodPost, "/api/sessions", spec, &made)
	return status, made
}

func TestTheOwnerOfAChosenFolder(t *testing.T) {
	d, _, _ := newDesk(t)
	owned := gittest.Repo(t, filepath.Join(d.root, "harbour"))
	linked := filepath.Join(d.root, "harbour-fix")
	gittest.Run(t, owned, "worktree", "add", "-q", "-b", "fix", linked)
	below := filepath.Join(owned, "docs", "plans")
	if err := os.MkdirAll(below, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(d.root, "shortcut")
	if err := os.Symlink(owned, link); err != nil {
		t.Fatal(err)
	}
	free := gittest.Repo(t, filepath.Join(d.root, "ferry-web"))
	for dir, agent := range map[string]string{owned: "harbour", linked: "harbour", below: "harbour", link: "harbour", free: "", d.root: ""} {
		if status, got := d.asks(dir); status != http.StatusOK || got.Agent != agent {
			t.Errorf("%s: %d, %+v, want the Agent %q", dir, status, got, agent)
		}
		status, _ := d.opens(session.Spec{Kind: session.KindClaude, Dir: dir, Prompt: "Look at it"})
		if refused := status == http.StatusConflict; refused != (agent != "") {
			t.Errorf("a tab in %s: %d", dir, status)
		}
	}
	if _, got := d.asks(link); got.Dir != owned {
		t.Errorf("a link gives %s, want %s", got.Dir, owned)
	}
}

func TestAFolderThatNoTabCanHave(t *testing.T) {
	d, client, _ := newDesk(t)
	file := filepath.Join(d.root, "notes.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"", "ferry-web", "../ferry-web", "~/ferry-web", filepath.Join(d.root, "gone"), file, "/\x00"} {
		if status, got := d.asks(dir); status != http.StatusBadRequest {
			t.Errorf("%q: %d, %+v", dir, status, got)
		}
	}
	for name, spec := range map[string]session.Spec{
		"no words":     {Kind: session.KindClaude, Dir: d.root, Prompt: " \n"},
		"an Agent":     {Kind: session.KindClaude, Dir: d.root, Prompt: "x", KalfaAgent: "harbour"},
		"a role":       {Kind: session.KindClaude, Dir: d.root, Prompt: "x", KalfaRole: "conversation"},
		"a shell":      {Kind: session.KindShell, Dir: d.root},
		"no folder":    {Kind: session.KindClaude, Prompt: "x"},
		"another kind": {Kind: "none", Dir: d.root, Prompt: "x"},
	} {
		if status, _ := d.opens(spec); status != http.StatusBadRequest {
			t.Errorf("a tab with %s: %d", name, status)
		}
	}
	if _, err := client.Create(session.Spec{Kind: session.KindClaude, Dir: d.root, Prompt: "x", Desk: true}); err == nil || !strings.Contains(err.Error(), errOperator.Error()) {
		t.Errorf("a tab that a program asks for: %v", err)
	}
	if list, err := client.List(); err != nil || len(list) != 0 {
		t.Errorf("the refused ones left %+v, %v", list, err)
	}
}

func TestATabInAProjectIsOnTheDeskAlone(t *testing.T) {
	d, client, srv := newDesk(t)
	repo := gittest.Repo(t, filepath.Join(d.root, "ferry-web"))
	if _, err := client.AddProject(repo, ""); err != nil {
		t.Fatal(err)
	}
	status, tab := d.opens(session.Spec{Kind: session.KindClaude, Dir: repo, Prompt: "Fix the login form"})
	if status != http.StatusOK || !tab.Desk || tab.Dir != repo || tab.First == "" {
		t.Fatalf("%d, %+v", status, tab)
	}
	plain, err := client.Create(session.Spec{Kind: session.KindClaude, Dir: repo})
	if err != nil {
		t.Fatal(err)
	}
	views, stop := srv.feed.Subscribe()
	defer stop()
	for late := time.After(10 * time.Second); ; {
		var in map[string]string
		select {
		case view := <-views:
			in = map[string]string{}
			for _, s := range view.Sessions {
				in[s.ID] = s.Project + s.Worktree + s.Branch
			}
		case <-late:
			t.Fatal("the feed has not both")
		}
		of, has := in[tab.ID]
		if !has || in[plain.ID] == "" {
			continue
		}
		if of != "" || !strings.HasPrefix(in[plain.ID], "ferry-web") {
			t.Errorf("the feed has %v", in)
		}
		return
	}
}

func TestTheFoldersOfTheDeskUsedBefore(t *testing.T) {
	d, client, srv := newDesk(t)
	owned := gittest.Repo(t, filepath.Join(d.root, "harbour"))
	web, api, gone := filepath.Join(d.root, "ferry-web"), filepath.Join(d.root, "ferry-api"), filepath.Join(d.root, "gone")
	for _, dir := range []string{web, api, gone} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{api, owned, gone, web} {
		if _, err := client.Create(session.Spec{Kind: session.KindClaude, Dir: dir}); err != nil {
			t.Fatal(err)
		}
	}
	if status, _ := d.opens(session.Spec{Kind: session.KindClaude, Dir: api, Prompt: "Count the berths"}); status != http.StatusOK {
		t.Fatal(status)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	var got []deskFolder
	if status := callAsWindow(t, d.paths, http.MethodGet, "/api/desk/folders", nil, &got); status != http.StatusOK || len(got) != 2 || got[0].Dir != api || got[1].Dir != web {
		t.Errorf("%d, %+v, want %s and %s", status, got, api, web)
	}
	if used := srv.recent.List().Desk; len(used) != 1 || used[0].Dir != api {
		t.Errorf("the Desk's own: %+v", used)
	}
}
