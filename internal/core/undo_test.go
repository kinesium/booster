package core

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/reports"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

type oneNote struct {
	mu    *sync.Mutex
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
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.note) == 0 {
		return kalfa.NoteList{Machine: "desk", Places: []kalfa.NotePlace{o.place}}, nil
	}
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
			o.mu.Lock()
			o.note["reply"] = map[string]any{"is": reply["is"], "task": "feat-gate", "written": time.Now()}
			o.note["version"] = "two"
			o.mu.Unlock()
		}
	}
	return o.ListNotes(ctx)
}

const aStop = "The tiles cost money, so the Task is closed as stopped.\n\nMay I buy the tiles?"

type answersCore struct {
	Paths
	gate     string
	home     oneNote
	store    *cards.Store
	deck     *cardwork.Deck
	told     reports.Sources
	results  *results.Store
	projects cardwork.ProjectsRead
}

func autonomousCore(t *testing.T, end *kalfa.End) (a answersCore) {
	t.Helper()
	marked := time.Now().Add(-2 * time.Hour)
	mark := map[string]any{"is": kalfa.ModeAutonomous, "at": marked, "changed": marked, "machine": "desk"}
	note := map[string]any{
		"id": "c1", "version": "one", "layer": "project", "key": "local/app", "state": "inbox", "title": "The gate", "goal": "It opens.", "doneWhen": "A test opens it.", "kind": "small",
		"made": map[string]any{"at": marked, "machine": "desk"}, "words": []map[string]any{{"text": "open the gate", "written": marked}}, "mode": mark, "task": map[string]any{"id": "feat-gate"},
	}
	a.Paths, _, a.gate = workCore(t, func(cfg *Config) {
		dir := t.TempDir()
		home := oneNote{mu: &sync.Mutex{}, place: kalfa.NotePlace{Layer: kalfa.LayerProject, Key: "local/app", Dir: filepath.Join(dir, "app"), Form: kalfa.FormNote}, note: note}
		store := cards.New(dir, home, nil)
		store.UseNotes(home)
		if err := store.Load(); err != nil {
			t.Fatal(err)
		}
		cfg.Cards = cardwork.New(store, cardwork.Sources{Sessions: cfg.Backend.List, Projects: cfg.Projects.Overview, Tasks: cfg.Overview.Tasks, Settle: cfg.Backend.Settle})
		cfg.Reports.Card = store.Tied
		a.home, a.store, a.deck = home, store, cfg.Cards
		a.told, a.results, a.projects = cfg.Reports, cfg.Results, cfg.Projects.Overview
	})
	theClosedTasks(t, a.Paths, end, nil)
	for _, id := range []string{"feat-gate", "feat-lamp"} {
		if err := NewClient(a.Paths).Result("harbour", "", "", "Task "+id+" closed, Done when holds"); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

func theClosedTasks(t *testing.T, p Paths, end *kalfa.End, on *kalfa.HostSession) {
	t.Helper()
	ended := time.Now().Add(-time.Hour)
	day := ended.Format(time.DateOnly)
	closed := func(id string, on *kalfa.HostSession) kalfa.Task {
		return kalfa.Task{ID: id, Status: kalfa.StatusClosed, Mode: kalfa.ModeAutonomous, End: end, Session: on, Branch: "feat/gate", Started: day, Closed: day, ClosedAt: &ended, Record: "/r"}
	}
	kalfaSays(t, p, "task-list", map[string]any{"schema": 1, "tasks": []kalfa.Task{closed("feat-gate", on), closed("feat-lamp", nil)}})
	if code := call(t, p, "GET", "/api/overview?refresh=1", nil, nil); code != http.StatusOK {
		t.Fatalf("the overview: %d", code)
	}
}

func TestAnAnsweredCardSettlesItsOldSession(t *testing.T) {
	stopped := &kalfa.End{Is: kalfa.EndStopped, For: "payment"}
	goOn := cardwork.Answer{Is: kalfa.ReplyGoOn, Text: "Yes, buy them."}
	for name, one := range map[string]struct {
		role      string
		path      string
		body      any
		inItsTurn bool
		asksOn    bool
	}{
		"answered":                      {path: "reply", body: goOn},
		"undone":                        {path: "reply", body: cardwork.Answer{Is: kalfa.ReplyUndo}},
		"put back":                      {path: "leave"},
		"accepted":                      {path: "close", body: cards.Closing{How: cards.Accepted}},
		"answered before the last word": {path: "reply", body: goOn, inItsTurn: true},
		"made guided":                   {path: "guided", asksOn: true},
		"done by a main session":        {role: kalfa.RoleMain, path: "reply", body: goOn, asksOn: true},
	} {
		t.Run(name, func(t *testing.T) {
			a := autonomousCore(t, stopped)
			p, gate := a.Paths, a.gate
			c := NewClient(p)
			worker, err := c.Create(session.Spec{Kind: "agent", Dir: gate, KalfaAgent: "harbour", KalfaRole: cmp.Or(one.role, kalfa.RoleWorker)})
			if err != nil {
				t.Fatal(err)
			}
			if one.role != "" {
				theClosedTasks(t, p, stopped, &kalfa.HostSession{Host: kalfa.HostBooster, ID: worker.ID})
			}
			report := func(r agentstate.Report) {
				t.Helper()
				if err := c.Report(t.Context(), worker.ID, r); err != nil {
					t.Fatal(err)
				}
			}
			find := func() (session.Info, bool) {
				t.Helper()
				list, err := c.List()
				if err != nil {
					t.Fatal(err)
				}
				i := slices.IndexFunc(list, func(s session.Info) bool { return s.ID == worker.ID })
				if i < 0 {
					return session.Info{}, false
				}
				return list[i], true
			}
			shows := func(when string, state agentstate.State, question string) {
				t.Helper()
				if s, lives := find(); !lives || s.Shown.State != state || s.Shown.Question != question {
					t.Fatalf("%s: it lives: %v, and shows %+v, want %s with %q", when, lives, s.Shown, state, question)
				}
			}
			ends := agentstate.Report{Event: agentstate.Finished, Text: aStop}
			report(agentstate.Report{Event: agentstate.Prompted})
			if !one.inItsTurn {
				report(ends)
				shows("before the answer", agentstate.Waiting, "May I buy the tiles?")
			}
			waitCard(t, p, "c1", "the stop, with its session", func(c cardwork.Card) bool {
				return c.Work != nil && c.Work.Result != nil && c.Work.Result.End != nil && c.Work.Session == worker.ID
			})
			if code := callAsWindow(t, p, "POST", "/api/cards/c1/"+one.path, one.body, nil); code != http.StatusOK {
				t.Fatalf("%s: %d", one.path, code)
			}
			if one.inItsTurn {
				report(ends)
			}
			if one.asksOn {
				shows("after it", agentstate.Waiting, "May I buy the tiles?")
				return
			}
			if s, lives := find(); lives && s.Shown.State != agentstate.Idle {
				t.Fatalf("after it: it shows %+v", s.Shown)
			}
		})
	}
}

func TestAnAnswerTakesTheReportOnTheWorkAway(t *testing.T) {
	stopped := &kalfa.End{Is: kalfa.EndStopped, For: "payment"}
	for name, one := range map[string]struct {
		end   *kalfa.End
		path  string
		body  any
		stays bool
	}{
		"Undo the work":  {path: "reply", body: cardwork.Answer{Is: kalfa.ReplyUndo}},
		"Change":         {path: "reply", body: cardwork.Answer{Is: kalfa.ReplyGoOn, Text: "A green one."}},
		"Answer":         {end: stopped, path: "reply", body: cardwork.Answer{Is: kalfa.ReplyGoOn, Text: "Yes, buy them."}},
		"Put it back":    {end: stopped, path: "leave"},
		"Make it guided": {end: stopped, path: "guided", stays: true},
	} {
		t.Run(name, func(t *testing.T) {
			p := autonomousCore(t, one.end).Paths
			info, err := ReadInfo(p)
			if err != nil {
				t.Fatal(err)
			}
			window := listen(t, info)
			window.until("the reports on both Tasks", func(e event) bool {
				return e.Type == "feed" && len(e.Reports) == 2 && e.Reports[0].Task != "" && e.Reports[1].Task != ""
			})
			waitCard(t, p, "c1", "the result", func(c cardwork.Card) bool { return c.Work != nil && c.Work.Result != nil })
			if code := callAsWindow(t, p, "POST", "/api/cards/c1/"+one.path, one.body, nil); code != http.StatusOK {
				t.Fatalf("%s: %d", one.path, code)
			}
			if one.stays {
				if err := NewClient(p).Result("harbour", "", "", "Task feat-later closed, Done when holds"); err != nil {
					t.Fatal(err)
				}
				window.until("a later report beside both", func(e event) bool { return e.Type == "feed" && len(e.Reports) == 3 })
				return
			}
			window.until("the report on the other Task alone", func(e event) bool {
				return e.Type == "feed" && len(e.Reports) == 1 && e.Reports[0].Task == "feat-lamp"
			})
		})
	}
}

func TestTheReportOfAnAcceptedCardStaysAway(t *testing.T) {
	for name, one := range map[string]struct {
		method, path string
		body         any
	}{
		"left in Done":          {},
		"deleted for good":      {method: http.MethodDelete},
		"put back from Done":    {method: http.MethodPost, path: "/back", body: cards.Back{}},
		"the Accept taken back": {method: http.MethodPost, path: "/back", body: cards.Back{Mark: true}},
	} {
		t.Run(name, func(t *testing.T) {
			p, _, _ := workCore(t)
			c := NewClient(p)
			comes := func(task string) {
				t.Helper()
				if err := c.Result("harbour", "", "", "Task "+task+" closed, Done when holds"); err != nil {
					t.Fatal(err)
				}
			}
			card := addCard(t, p, addCardRequest{Project: "app", Title: "The gate"})
			theClosedTasks(t, p, nil, nil)
			if _, err := c.LinkCard(card.ID, cards.Links{Task: &cards.Task{ID: "feat-gate"}}); err != nil {
				t.Fatal(err)
			}
			comes("feat-gate")
			comes("feat-lamp")
			waitCard(t, p, card.ID, "the result", stands(cardwork.ForYou))
			info, err := ReadInfo(p)
			if err != nil {
				t.Fatal(err)
			}
			window := listen(t, info)
			shows := func(what string, tasks ...string) {
				t.Helper()
				window.until(what, func(e event) bool {
					return e.Type == "feed" && slices.EqualFunc(e.Reports, tasks, func(r reports.Report, task string) bool { return r.Task == task })
				})
			}
			shows("the reports on both Tasks", "feat-gate", "feat-lamp")
			if code := callAsWindow(t, p, "POST", "/api/cards/"+card.ID+"/close", cards.Closing{How: cards.Accepted}, nil); code != http.StatusOK {
				t.Fatalf("accept: %d", code)
			}
			if one.method != "" {
				if code := callAsWindow(t, p, one.method, "/api/cards/"+card.ID+one.path, one.body, nil); code != http.StatusOK {
					t.Fatalf("%s: %d", name, code)
				}
			}
			const unread = ""
			comes("feat-later")
			shows("a later report beside the one on the other Task alone", "feat-lamp", unread)
			comes("feat-gate")
			shows("the report on a later result of the same Task", "feat-lamp", unread, "feat-gate")
		})
	}
}
