package feed

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

// world is what the feed reads; the test changes it.
type world struct {
	mu       sync.Mutex
	sessions []session.Info
	projects []project.Detail
	cards    []cardwork.Card
	topics   []cards.Topic
	results  []results.Waiting
	over     map[string]session.Over
	shortIDs map[string]string
	err      error
	looks    int // how often the sessions were read
	reads    int // how often the Projects were read
	hold     chan struct{}
	// firstWait replaces the feed's own when it is set.
	firstWait time.Duration
}

func (w *world) set(change func()) {
	w.mu.Lock()
	defer w.mu.Unlock()
	change()
}

func (w *world) count() (looks, reads int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.looks, w.reads
}

func (w *world) start(t *testing.T) (*Feed, <-chan View) {
	t.Helper()
	f := New(Sources{
		Sessions: func() []session.Info {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.looks++
			return append([]session.Info(nil), w.sessions...)
		},
		Projects: func() (project.Overview, error) {
			w.mu.Lock()
			hold := w.hold
			w.reads++
			w.mu.Unlock()
			if hold != nil {
				<-hold
			}
			w.mu.Lock()
			defer w.mu.Unlock()
			return project.Overview{Projects: w.projects}, w.err
		},
		Cards: func([]session.Info, []project.Detail) []cardwork.Card {
			w.mu.Lock()
			defer w.mu.Unlock()
			return w.cards
		},
		Topics: func() []cards.Topic {
			w.mu.Lock()
			defer w.mu.Unlock()
			return w.topics
		},
		Over: func() map[string]session.Over {
			w.mu.Lock()
			defer w.mu.Unlock()
			return maps.Clone(w.over)
		},
		ShortIDs: func([]session.Info, []project.Detail) map[string]string {
			w.mu.Lock()
			defer w.mu.Unlock()
			return maps.Clone(w.shortIDs)
		},
		Results: func(live []session.Info) []results.Waiting {
			w.mu.Lock()
			defer w.mu.Unlock()
			out := slices.Clone(w.results)
			for i := range out {
				if len(live) > 0 {
					out[i].Session = live[0].ID
				}
			}
			return out
		},
	})
	if w.firstWait > 0 {
		f.firstWait = w.firstWait
	}
	views, stop := f.Subscribe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); f.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done; stop() })
	return f, views
}

// until reads views until one passes.
func until(t *testing.T, views <-chan View, what string, ok func(View) bool) View {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case v := <-views:
			if ok(v) {
				return v
			}
		case <-timeout:
			t.Fatalf("no view with %s", what)
		}
	}
}

func none(t *testing.T, views <-chan View, what string) {
	t.Helper()
	select {
	case v := <-views:
		t.Fatalf("%s gave a view: %+v", what, v)
	case <-time.After(4 * settle):
	}
}

func app(branch string) project.Detail {
	return project.Detail{Project: project.Project{Name: "app", Dir: "/p/app"}, Worktrees: []project.Worktree{{Dir: "/p/app", Branch: branch}}}
}

func agentIn(id, dir string, state agentstate.State) session.Info {
	return session.Info{ID: id, Dir: dir, Kind: session.KindClaude, Status: &agentstate.Status{State: state}}
}

func TestViewsFollowTheSessionsAndTheProjects(t *testing.T) {
	w := &world{projects: []project.Detail{app("main")}, sessions: []session.Info{agentIn("a", "/p/app/src", agentstate.Idle), {ID: "b", Dir: "/tmp"}}}
	f, views := w.start(t)
	v := until(t, views, "the Project", func(v View) bool { return len(v.Projects) == 1 })
	if a := v.Sessions[0]; a.Project != "app" || a.Worktree != "/p/app" || a.Branch != "main" {
		t.Errorf("the session in the Project: %+v", a)
	}
	if b := v.Sessions[1]; b.Project != "" || b.Worktree != "" {
		t.Errorf("the session elsewhere: %+v", b)
	}

	w.set(func() { w.sessions[0] = agentIn("a", "/p/app/src", agentstate.Working) })
	f.Changed()
	until(t, views, "the new state", func(v View) bool { return v.Sessions[0].Status.State == agentstate.Working })

	w.set(func() { w.projects = []project.Detail{app("feature")} })
	f.Refresh()
	until(t, views, "the new branch", func(v View) bool { return v.Sessions[0].Branch == "feature" })
}

func TestNoViewWithoutAChange(t *testing.T) {
	w := &world{sessions: []session.Info{agentIn("a", "/p/app", agentstate.Idle)}}
	f, views := w.start(t)
	until(t, views, "the session", func(v View) bool { return len(v.Sessions) == 1 })
	time.Sleep(2 * settle) // the read that the new session asked for
	for len(views) > 0 {
		<-views
	}
	f.Changed()
	f.Refresh()
	none(t, views, "no change")
}

// TestANewSessionReadsTheProjects: an agent may start in a worktree that was
// just made.
func TestANewSessionReadsTheProjects(t *testing.T) {
	w := &world{projects: []project.Detail{app("main")}}
	f, views := w.start(t)
	until(t, views, "the Project", func(v View) bool { return len(v.Projects) == 1 })
	w.set(func() {
		p := app("main")
		p.Worktrees = append(p.Worktrees, project.Worktree{Dir: "/p/app-new", Branch: "new"})
		w.projects = []project.Detail{p}
		w.sessions = []session.Info{{ID: "c", Dir: "/p/app-new"}}
	})
	f.Changed()
	until(t, views, "the session's branch", func(v View) bool { return len(v.Sessions) == 1 && v.Sessions[0].Branch == "new" })
}

// TestAReadThatRunsIsFollowedByAnother: what is asked for during a read may
// have come too late for it.
func TestAReadThatRunsIsFollowedByAnother(t *testing.T) {
	w := &world{projects: []project.Detail{app("main")}}
	f, views := w.start(t)
	until(t, views, "the Project", func(v View) bool { return len(v.Projects) == 1 })
	hold := make(chan struct{})
	w.set(func() { w.hold, w.projects = hold, []project.Detail{app("feature")} })
	_, before := w.count()
	for range 5 {
		f.Refresh()
		time.Sleep(2 * time.Millisecond)
	}
	// The sessions are not held up by git.
	w.set(func() { w.sessions = []session.Info{{ID: "a", Dir: "/tmp"}} })
	f.Changed()
	until(t, views, "the session", func(v View) bool { return len(v.Sessions) == 1 })
	if _, reads := w.count(); reads != before+1 {
		t.Errorf("%d reads while one runs, want 1", reads-before)
	}
	close(hold)
	until(t, views, "the new branch", func(v View) bool { return v.Projects[0].Worktrees[0].Branch == "feature" })
	time.Sleep(4 * settle)
	if _, reads := w.count(); reads != before+2 {
		t.Errorf("%d reads, want the one that ran and one more", reads-before)
	}
}

// TestTheFirstViewHasTheProjects: a window that connects at the core's start
// must not take the Projects for gone.
func TestTheFirstViewHasTheProjects(t *testing.T) {
	hold := make(chan struct{})
	w := &world{projects: []project.Detail{app("main")}, sessions: []session.Info{agentIn("a", "/p/app", agentstate.Idle)}, hold: hold}
	_, views := w.start(t)
	none(t, views, "the first read that runs")
	close(hold)
	v := until(t, views, "the first view", func(v View) bool { return true })
	if len(v.Projects) != 1 || v.Sessions[0].Project != "app" {
		t.Errorf("the first view: %+v", v)
	}
}

// TestAHungReadDoesNotHoldTheFirstView: the sessions come without the Projects.
func TestAHungReadDoesNotHoldTheFirstView(t *testing.T) {
	hold := make(chan struct{})
	t.Cleanup(func() { close(hold) })
	w := &world{projects: []project.Detail{app("main")}, sessions: []session.Info{{ID: "a", Dir: "/p/app"}}, hold: hold, firstWait: 4 * settle}
	_, views := w.start(t)
	v := until(t, views, "the session", func(v View) bool { return len(v.Sessions) == 1 })
	if len(v.Projects) != 0 {
		t.Errorf("the Projects of a read that hangs: %+v", v.Projects)
	}
}

func TestAReadThatFailsKeepsTheProjects(t *testing.T) {
	w := &world{projects: []project.Detail{app("main")}}
	f, views := w.start(t)
	until(t, views, "the Project", func(v View) bool { return len(v.Projects) == 1 })
	w.set(func() { w.err = errors.New("no such file") })
	f.Refresh()
	v := until(t, views, "the fault", func(v View) bool { return v.Error != "" })
	if len(v.Projects) != 1 {
		t.Errorf("the Projects went away: %+v", v)
	}
	w.set(func() { w.err = nil })
	f.Refresh()
	until(t, views, "no fault", func(v View) bool { return v.Error == "" })
}

// TestTheViewSaysWhatWasNotRestored: a window that opens later hears of it too.
func TestTheViewSaysWhatWasNotRestored(t *testing.T) {
	const why = "sessions.json: version 99"
	f := New(Sources{
		Sessions:    func() []session.Info { return nil },
		Projects:    func() (project.Overview, error) { return project.Overview{}, nil },
		NotRestored: func() string { return why },
	})
	go f.Run(t.Context())
	for _, window := range []string{"the first window", "a later one"} {
		views, stop := f.Subscribe()
		until(t, views, "why, for "+window, func(v View) bool { return v.NotRestored == why })
		stop()
	}
}

func TestTheViewSaysWhereConversationsGetTheirFolders(t *testing.T) {
	f := New(Sources{
		Sessions:      func() []session.Info { return nil },
		Projects:      func() (project.Overview, error) { return project.Overview{}, nil },
		Conversations: func() string { return "/home/me/Conversations" },
	})
	go f.Run(t.Context())
	views, stop := f.Subscribe()
	defer stop()
	until(t, views, "the folder", func(v View) bool { return v.Conversations == "/home/me/Conversations" })
}

// TestAStartingAgentIsLookedAt: its state changes by the time alone.
func TestAStartingAgentIsLookedAt(t *testing.T) {
	w := &world{sessions: []session.Info{agentIn("a", "/tmp", agentstate.Starting)}}
	_, views := w.start(t)
	until(t, views, "the agent", func(v View) bool { return len(v.Sessions) == 1 })
	time.Sleep(2 * settle) // the reads of the start are done
	w.set(func() { w.sessions = []session.Info{agentIn("a", "/tmp", agentstate.Waiting)} })
	until(t, views, "the state that the time changed", func(v View) bool { return v.Sessions[0].Status.State == agentstate.Waiting })
	time.Sleep(2 * settle)
	before, _ := w.count()
	time.Sleep(startTick + 200*time.Millisecond)
	if after, _ := w.count(); after != before {
		t.Errorf("%d looks with no agent that starts", after-before)
	}
}

// TestListsAreNeverNull: the page reads them as lists.
func TestListsAreNeverNull(t *testing.T) {
	f, views := (&world{}).start(t)
	for range 2 {
		f.Refresh()
		time.Sleep(2 * settle)
	}
	if v := <-views; v.Projects == nil || v.Sessions == nil || v.Cards == nil || v.Topics == nil || v.Results == nil {
		t.Errorf("%+v", v)
	}
	none(t, views, "nothing that changed")
}

// TestViewsFollowTheCards: a change of the cards, or of a topic alone, is a new
// view.
func TestViewsFollowTheCards(t *testing.T) {
	w := &world{}
	f, views := w.start(t)
	until(t, views, "the first view", func(v View) bool { return true })
	w.set(func() {
		w.cards = []cardwork.Card{{Card: cards.Card{ID: "n1", Project: "app"}, Column: cards.Inbox}}
	})
	f.Changed()
	until(t, views, "the card", func(v View) bool {
		return len(v.Cards) == 1 && v.Cards[0].ID == "n1"
	})
	w.set(func() { w.topics = []cards.Topic{{ID: "t1", Name: "The mail"}} })
	f.Changed()
	until(t, views, "the topic", func(v View) bool { return len(v.Topics) == 1 })
	f.Changed()
	none(t, views, "cards that did not change")
}

// TestViewsFollowTheResults: a new result is a new view, and so is a session
// that it then waits for.
func TestViewsFollowTheResults(t *testing.T) {
	w := &world{}
	f, views := w.start(t)
	until(t, views, "the first view", func(v View) bool { return true })
	w.set(func() { w.results = []results.Waiting{{ID: "r1", Agent: "shop", OfAgent: true, Text: "done"}} })
	f.Changed()
	until(t, views, "the result", func(v View) bool { return len(v.Results) == 1 && v.Results[0].Session == "" })
	w.set(func() { w.sessions = []session.Info{{ID: "m", Dir: "/tmp"}} })
	f.Changed()
	until(t, views, "its session", func(v View) bool { return len(v.Results) == 1 && v.Results[0].Session == "m" })
}

func TestViewsAndTheListSayWhomAPartAsksAndWhatIsStuck(t *testing.T) {
	owned := func(sessions []session.Info) []session.Info {
		out := slices.Clone(sessions)
		for i := range out {
			out[i].Owner = &session.Owner{Session: "o"}
		}
		return out
	}
	f := New(Sources{
		Sessions: func() []session.Info { return []session.Info{{ID: "p"}} },
		Projects: func() (project.Overview, error) { return project.Overview{}, nil },
		Owned:    owned,
		Stuck:    func() []Stuck { return []Stuck{{Key: "o", Session: "o", Says: "It stopped."}} },
	})
	views, stop := f.Subscribe()
	defer stop()
	go f.Run(t.Context())
	v := <-views
	if len(v.Sessions) != 1 || v.Sessions[0].Owner == nil || v.Sessions[0].Owner.Session != "o" || len(v.Stuck) != 1 || v.Stuck[0].Key != "o" {
		t.Fatalf("the view has %+v and %+v", v.Sessions, v.Stuck)
	}
	if list := f.Named([]session.Info{{ID: "p"}}); list[0].Owner == nil {
		t.Fatal("the list does not say whom a part asks")
	}
}

func TestViewsAndTheListSayWhoseWorkIsOver(t *testing.T) {
	w := &world{sessions: []session.Info{agentIn("w", "/p/app", agentstate.Idle), agentIn("m", "/p/app", agentstate.Idle)}}
	f, views := w.start(t)
	until(t, views, "both", func(v View) bool { return len(v.Sessions) == 2 && v.Sessions[0].Over == nil })
	w.set(func() { w.over = map[string]session.Over{"w": {Task: "cart", Text: "merged"}} })
	f.Changed()
	until(t, views, "the end of the work", func(v View) bool {
		return v.Sessions[0].Over != nil && v.Sessions[0].Over.Text == "merged" && v.Sessions[1].Over == nil
	})
	if got := f.Named([]session.Info{{ID: "m"}, {ID: "w"}}); got[0].Over != nil || got[1].Over == nil || got[1].Over.Task != "cart" {
		t.Errorf("the list: %+v", got)
	}
	w.set(func() { w.over = nil })
	f.Changed()
	until(t, views, "work that is open again", func(v View) bool { return v.Sessions[0].Over == nil })
}

// TestViewsHaveTheShortIDs: they come with a view of their own once kalfa said
// them, and a list of the sessions has the same.
func TestViewsHaveTheShortIDs(t *testing.T) {
	w := &world{
		sessions: []session.Info{agentIn("w", "/p/app", agentstate.Working), agentIn("m", "/p/app", agentstate.Idle)},
	}
	f, views := w.start(t)
	until(t, views, "no short id", func(v View) bool { return len(v.Sessions) == 2 && v.Sessions[0].ShortID == "" })
	w.set(func() { w.shortIDs = map[string]string{"w": "m3e3"} })
	f.Changed()
	until(t, views, "the short ids", func(v View) bool {
		return v.Sessions[0].ShortID == "m3e3" && v.Sessions[1].ShortID == ""
	})
	got := f.Named([]session.Info{{ID: "m"}, {ID: "w"}, {ID: "new"}})
	if got[0].ShortID != "" || got[1].ShortID != "m3e3" || got[2].ShortID != "" {
		t.Errorf("the list: %+v", got)
	}
}

func TestSubscribers(t *testing.T) {
	w := &world{}
	f, views := w.start(t)
	until(t, views, "nothing", func(v View) bool { return true })
	late, stop := f.Subscribe()
	until(t, late, "the last view at once", func(v View) bool { return v.Projects != nil && v.Sessions != nil })
	for _, id := range []string{"a", "b", "c"} {
		w.set(func() { w.sessions = []session.Info{{ID: id, Dir: "/tmp"}} })
		f.Changed()
		until(t, views, id, func(v View) bool { return len(v.Sessions) == 1 && v.Sessions[0].ID == id })
	}
	f.mu.Lock() // the view goes to one subscriber after the other, and late may be the last
	f.mu.Unlock()
	if v := <-late; v.Sessions[0].ID != "c" {
		t.Errorf("a subscriber behind got %+v, want the newest", v.Sessions)
	}
	stop()
	w.set(func() { w.sessions = nil })
	f.Changed()
	until(t, views, "no session", func(v View) bool { return len(v.Sessions) == 0 })
	none(t, late, "a subscriber that stopped")
}
