package core

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/memsync"
	"github.com/stevetosak/booster/internal/session"
)

// blockedKalfa is a stand-in for a kalfa whose sync has a block.
type blockedKalfa struct {
	block atomic.Pointer[kalfa.SyncBlock]
	runs  atomic.Int32
}

// twoTexts is one that two texts of a file block.
func twoTexts(file string) *blockedKalfa {
	k := &blockedKalfa{}
	k.block.Store(&kalfa.SyncBlock{Kind: kalfa.BlockMerge, Reason: "two texts", Since: time.Date(2026, 12, 26, 20, 0, 0, 0, time.UTC), Files: []string{file}})
	return k
}

func (k *blockedKalfa) SyncState(context.Context) (kalfa.SyncAnswer, error) {
	answer := kalfa.SyncAnswer{Syncs: true, Sync: kalfa.Sync{State: kalfa.SyncInStep}}
	if b := k.block.Load(); b != nil {
		answer.State, answer.Block = kalfa.SyncBlocked, b
	}
	return answer, nil
}
func (k *blockedKalfa) RunSync(ctx context.Context, _ kalfa.SyncAsk) (kalfa.SyncAnswer, error) {
	defer k.runs.Add(1)
	return k.SyncState(ctx)
}
func (*blockedKalfa) OtherMachines(context.Context) ([]string, error) {
	return []string{"macbook"}, nil
}

// syncCore starts a core with these syncs and with Projects of these names.
func syncCore(t *testing.T, syncs *memsync.Runner, names ...string) (Paths, Info) {
	t.Helper()
	gittest.Isolate(t)
	at := gittest.Dir(t)
	p, _, info := startCoreAt(t, coreDir(t), func(any, string) {}, func(c *Config) { c.Syncs = syncs })
	for _, name := range names {
		repo := gittest.Repo(t, filepath.Join(at, name))
		gittest.Run(t, repo, "remote", "add", "origin", "git@github.com:pier/"+name+".git")
		if _, err := NewClient(p).CreateProject(repo, ""); err != nil {
			t.Fatal(err)
		}
	}
	return p, info
}

func TestABlockOverTheAPI(t *testing.T) {
	says := twoTexts("projects/github.com/pier/boats/tasks/a.md")
	syncs := memsync.New(memsync.Options{Kalfa: says})
	p, _ := syncCore(t, syncs, "app", "boats")
	syncs.Now(t.Context(), kalfa.SyncAsk{})

	var view memsync.View
	look := func() *memsync.Block {
		t.Helper()
		view = memsync.View{}
		if code := callAsWindow(t, p, http.MethodGet, "/api/sync", nil, &view); code != http.StatusOK || view.Stand != memsync.On || len(view.Machines) != 1 {
			t.Fatalf("GET /api/sync: %d, %+v", code, view)
		}
		return view.Block
	}
	b := look()
	if !b.Same(kalfa.BlockMerge, says.block.Load().Since) || b.Shown {
		t.Fatalf("the block: %+v", b)
	}
	seen, size := shownRequest{b.Kind, b.Since}, joinRequest{session.Size{Cols: 80, Rows: 24}}
	for path, in := range map[string]any{"/api/sync/shown": seen, "/api/sync/join": size, "/api/sync/opened": nil, "/api/kalfa/update": nil} {
		if code := call(t, p, http.MethodPost, path, in, nil); code != http.StatusForbidden {
			t.Errorf("POST %s on the socket, where the agents are: %d, want 403", path, code)
		}
	}
	if code := callAsWindow(t, p, http.MethodPost, "/api/sync/shown", seen, nil); code != http.StatusOK || !look().Shown {
		t.Errorf("a window showed it: %d, %+v", code, view.Block)
	}

	var first, second session.Info
	for _, info := range []*session.Info{&first, &second} {
		if code := callAsWindow(t, p, http.MethodPost, "/api/sync/join", size, info); code != http.StatusOK {
			t.Fatalf("POST /api/sync/join: %d", code)
		}
	}
	if first.Kind != session.KindClaude || filepath.Base(first.Dir) != "boats" || first.ID == "" || second.ID != first.ID {
		t.Errorf("two clicks: %+v in %s, then %s, want one agent in the Project that the text is about", first.ID, first.Dir, second.ID)
	}
	if text := joinPrompt(b); !strings.Contains(text, b.Files[0]) || !strings.Contains(text, "kalfa sync now") {
		t.Errorf("the prompt: %s", text)
	}

	says.block.Store(nil)
	syncs.Now(t.Context(), kalfa.SyncAsk{})
	if code := callAsWindow(t, p, http.MethodPost, "/api/sync/join", size, nil); look() != nil || code != http.StatusConflict {
		t.Errorf("with nothing to join: %d, %+v", code, view.Block)
	}
	if code := callAsWindow(t, p, http.MethodPost, "/api/kalfa/update", nil, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("an update of a kalfa that runs from no checkout: %d, want 422", code)
	}
}

// TestTheOpenedSyncAsksTheRemote: the Operator repaired something, and looks whether it helped.
func TestTheOpenedSyncAsksTheRemote(t *testing.T) {
	says := twoTexts("projects/github.com/pier/app/tasks/a.md")
	syncs := memsync.New(memsync.Options{Kalfa: says})
	p, _ := syncCore(t, syncs)
	go syncs.Run(t.Context())
	ran := func(what string, runs int32) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); says.runs.Load() < runs || syncs.View().Sync.Busy; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%s: %d runs, want %d", what, says.runs.Load(), runs)
			}
		}
	}
	ran("the start", 1)
	says.block.Store(nil)
	if code := callAsWindow(t, p, http.MethodPost, "/api/sync/opened", nil, nil); code != http.StatusOK {
		t.Fatalf("POST /api/sync/opened: %d", code)
	}
	ran("the Operator opened it", 2)
	if v := syncs.View(); v.Block != nil || v.Sync.State != kalfa.SyncInStep {
		t.Errorf("after the repair: %+v, blocked by %+v", v.Sync, v.Block)
	}
}

// TestTheTextsAreJoined: no window says that the sync stands still once the agent that
// joins the texts has ended its turn.
func TestTheTextsAreJoined(t *testing.T) {
	says := twoTexts("projects/github.com/pier/app/tasks/a.md")
	syncs := memsync.New(memsync.Options{Kalfa: says})
	p, info := syncCore(t, syncs, "app")
	c, l := NewClient(p), listen(t, info)
	go syncs.Run(t.Context())
	for end := time.Now().Add(10 * time.Second); syncs.View().Block == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no sync ran at the start")
		}
	}
	var agent session.Info
	if code := callAsWindow(t, p, http.MethodPost, "/api/sync/join", joinRequest{session.Size{Cols: 80, Rows: 24}}, &agent); code != http.StatusOK {
		t.Fatalf("POST /api/sync/join: %d", code)
	}
	working(c, l, agent.ID, agentstate.Prompted, agentstate.Working)
	before := says.runs.Load()
	says.block.Store(nil)
	time.Sleep(1500 * time.Millisecond) // longer than events wait for each other
	if now := says.runs.Load(); now != before || syncs.View().Block == nil {
		t.Fatalf("%d syncs ran while the agent was at work", now-before)
	}
	for end := time.Now().Add(10 * time.Second); syncs.View().Block != nil; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no sync ran at the end of the turn")
		}
		// Again and again: the feed gives only its last view, so a short turn can be missed.
		working(c, l, agent.ID, agentstate.Finished, agentstate.Idle)
		working(c, l, agent.ID, agentstate.Prompted, agentstate.Working)
	}
}
