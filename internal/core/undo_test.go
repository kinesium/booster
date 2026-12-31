package core

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
)

type oneNote struct {
	place kalfa.NotePlace
	note  map[string]any
}

func (o oneNote) Version() string { return "one" }

func (o oneNote) Ask(ctx context.Context) (cards.Answer, error) {
	list, err := o.ListNotes(ctx)
	home := cards.Home{Project: "app", Key: o.place.Key, Folder: cards.Folder{Dir: o.place.Dir, Key: o.place.Key}}
	return cards.Answer{Layout: cards.Layout{Homes: []cards.Home{home}, Rest: cards.Folder{Dir: o.place.Dir + "-rest"}}, Notes: &list}, err
}

func (o oneNote) ListNotes(context.Context) (kalfa.NoteList, error) {
	b, err := json.Marshal(o.note)
	if err != nil {
		return kalfa.NoteList{}, err
	}
	n, err := kalfa.ReadNote(b)
	return kalfa.NoteList{Machine: "desk", Places: []kalfa.NotePlace{o.place}, Notes: []kalfa.Note{n}}, err
}

func (o oneNote) ApplyNotes(ctx context.Context, _ bool, changes []kalfa.Change) (kalfa.NoteList, error) {
	for _, c := range changes {
		if set, ok := c["set"].(map[string]any); ok && set["reply"] != nil {
			reply := set["reply"].(map[string]any)
			o.note["reply"] = map[string]any{"is": reply["is"], "task": "feat-gate", "written": time.Now()}
			o.note["version"] = "two"
		}
	}
	return o.ListNotes(ctx)
}

func TestUndoTakesTheReportOnTheWorkAway(t *testing.T) {
	marked := time.Now().Add(-2 * time.Hour)
	mark := map[string]any{"is": kalfa.ModeAutonomous, "at": marked, "changed": marked, "machine": "desk"}
	note := map[string]any{
		"id": "c1", "version": "one", "layer": "project", "key": "local/app", "state": "inbox", "title": "The gate", "goal": "It opens.", "doneWhen": "A test opens it.", "kind": "small",
		"made": map[string]any{"at": marked, "machine": "desk"}, "words": []map[string]any{{"text": "open the gate", "written": marked}}, "mode": mark, "task": map[string]any{"id": "feat-gate"},
	}
	p, _, _ := workCore(t, func(cfg *Config) {
		dir := t.TempDir()
		home := oneNote{place: kalfa.NotePlace{Layer: kalfa.LayerProject, Key: "local/app", Dir: filepath.Join(dir, "app"), Form: kalfa.FormNote}, note: note}
		store := cards.New(dir, home, nil)
		store.UseNotes(home)
		if err := store.Load(); err != nil {
			t.Fatal(err)
		}
		cfg.Cards = cardwork.New(store, cardwork.Sources{Sessions: cfg.Backend.List, Projects: cfg.Projects.Overview, Tasks: cfg.Overview.Tasks})
	})
	ended := time.Now().Add(-time.Hour)
	day := ended.Format(time.DateOnly)
	closed := func(id string) kalfa.Task {
		return kalfa.Task{ID: id, Status: kalfa.StatusClosed, Mode: kalfa.ModeAutonomous, Branch: "feat/gate", Started: day, Closed: day, ClosedAt: &ended, Record: "/r"}
	}
	kalfaSays(t, p, "task-list", map[string]any{"schema": 1, "tasks": []kalfa.Task{closed("feat-gate"), closed("feat-lamp")}})
	if code := call(t, p, "GET", "/api/overview", nil, nil); code != http.StatusOK {
		t.Fatalf("the overview: %d", code)
	}
	for _, id := range []string{"feat-gate", "feat-lamp"} {
		if err := NewClient(p).Result("harbour", "", "", "Task "+id+" closed, Done when holds"); err != nil {
			t.Fatal(err)
		}
	}
	info, err := ReadInfo(p)
	if err != nil {
		t.Fatal(err)
	}
	window := listen(t, info)
	window.until("the reports on both Tasks", func(e event) bool {
		return e.Type == "feed" && len(e.Reports) == 2 && e.Reports[0].Task != "" && e.Reports[1].Task != ""
	})
	waitCard(t, p, "c1", "the result", func(c cardwork.Card) bool { return c.Work != nil && c.Work.Result != nil })
	if code := callAsWindow(t, p, "POST", "/api/cards/c1/reply", cardwork.Answer{Is: kalfa.ReplyUndo}, nil); code != http.StatusOK {
		t.Fatalf("undo: %d", code)
	}
	window.until("the report on the other Task alone", func(e event) bool {
		return e.Type == "feed" && len(e.Reports) == 1 && e.Reports[0].Task == "feat-lamp"
	})
}
