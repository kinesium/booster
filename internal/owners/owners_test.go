package owners

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

var noon = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

type world struct {
	t        *testing.T
	path     string
	owners   *Owners
	now      time.Time
	sessions []session.Info
	works    map[string]overview.SessionWork
	over     map[string]session.Over
	requests []kalfa.Request
	waits    map[string]bool
	paused   bool
	refuses  error
	did      []string
	prompts  []string
}

func newWorld(t *testing.T) *world {
	w := &world{t: t, path: filepath.Join(t.TempDir(), "owners.json"), now: noon, works: map[string]overview.SessionWork{}, over: map[string]session.Over{}, waits: map[string]bool{}}
	w.nextCore()
	w.now = noon.Add(time.Hour)
	return w
}

func (w *world) nextCore() {
	w.t.Helper()
	o, err := open(w.path, Sources{
		Sessions: func() []session.Info { return slices.Clone(w.sessions) },
		Works:    func([]session.Info, []project.Detail) map[string]overview.SessionWork { return maps.Clone(w.works) },
		Over:     func() map[string]session.Over { return maps.Clone(w.over) },
		Requests: func() []kalfa.Request { return slices.Clone(w.requests) },
		Machine:  func() string { return "mac" },
		WaitsForCard: func(_, task string) bool {
			return w.waits[task]
		},
		Paused: func() bool { return w.paused },
		Prompt: func(id string, p session.Prompt) (session.Delivery, error) {
			if w.refuses != nil {
				return session.Delivery{}, w.refuses
			}
			w.did = append(w.did, "tell "+id)
			w.prompts = append(w.prompts, p.Text)
			w.at(id).Waiting = &session.Waiting{Count: 1, Keys: []string{p.Key}}
			return session.Delivery{Queued: true}, nil
		},
		Withdraw: func(id, _ string) (bool, error) {
			w.did = append(w.did, "withdraw "+id)
			return true, nil
		},
		DropQuestion: func(id string) error {
			w.did = append(w.did, "drop "+id)
			w.at(id).Shown = &agentstate.Shown{State: agentstate.Idle, Since: w.at(id).Status.Since}
			return nil
		},
		AskAgain: func(id string, q agentstate.Question) error {
			w.did = append(w.did, "again "+id+" "+q.Text)
			w.at(id).Shown = &agentstate.Shown{State: agentstate.Waiting, Since: q.Asked, Question: q.Text}
			return nil
		},
		ReadTasks:    func(string) { w.did = append(w.did, "read") },
		ReadRequests: func() { w.did = append(w.did, "read requests") },
		OnChange:     func() {},
	}, func() time.Time { return w.now })
	if err != nil {
		w.t.Fatal(err)
	}
	w.owners = o
}

func (w *world) starts(id, role, by string) {
	s := session.Info{ID: id, Dir: "/src/shop", WorkName: "Work " + id, KalfaAgent: "shop", KalfaRole: role, StartedBy: by}
	w.sessions = append(w.sessions, s)
	w.does(id, agentstate.Working)
	if role != kalfa.RoleMain {
		w.works[id] = overview.SessionWork{Task: "task-" + id, Project: "shop", Open: true, Starter: by}
	}
}

func (w *world) at(id string) *session.Info {
	w.t.Helper()
	i := slices.IndexFunc(w.sessions, func(s session.Info) bool { return s.ID == id })
	if i < 0 {
		w.t.Fatalf("%s does not live", id)
	}
	return &w.sessions[i]
}

func (w *world) does(id string, state agentstate.State) {
	s := w.at(id)
	s.Waiting = nil
	s.Status, s.Shown = &agentstate.Status{State: state, Since: w.now}, &agentstate.Shown{State: state, Since: w.now}
}

func (w *world) ends(id, question string) {
	w.does(id, agentstate.Idle)
	if question != "" {
		w.at(id).Shown = &agentstate.Shown{State: agentstate.Waiting, Since: w.now, Question: question}
	}
	if work, ok := w.works[id]; ok {
		work.Began = w.now.Add(time.Second)
		w.works[id] = work
	}
}

func (w *world) after(d time.Duration, want ...string) {
	w.t.Helper()
	w.now, w.did = w.now.Add(d), nil
	w.owners.look(nil)
	if !slices.Equal(w.did, want) {
		w.t.Fatalf("at %s it did %q, want %q", w.now.Format(time.TimeOnly), w.did, want)
	}
}

func (w *world) stuck(want ...string) {
	w.t.Helper()
	var got []string
	for _, s := range w.owners.Stuck() {
		got = append(got, s.Key+": "+s.Says)
	}
	if !slices.Equal(got, want) {
		w.t.Fatalf("stuck are %q, want %q", got, want)
	}
}

func (w *world) operatorSees(want ...string) {
	w.t.Helper()
	var got []string
	for _, s := range w.owners.Mark(w.sessions) {
		if s.Shown.State == agentstate.Waiting {
			got = append(got, s.ID)
		}
	}
	if !slices.Equal(got, want) {
		w.t.Fatalf("the Operator sees questions of %q, want %q", got, want)
	}
}

const silent = "It stopped and does not say what it waits for."

func TestAnOwnerThatStoppedAndNamesNothingIsStuck(t *testing.T) {
	w := newWorld(t)
	w.starts("w", kalfa.RoleWorker, "")
	w.after(time.Hour)
	w.stuck()
	w.ends("w", "")
	w.after(30 * time.Second)
	w.stuck()
	w.after(40 * time.Second)
	w.stuck("w: " + silent)
	w.does("w", agentstate.Working)
	w.after(time.Second)
	w.stuck()
}

func TestWhatNamesWhyItRestsIsNotStuck(t *testing.T) {
	for name, names := range map[string]func(*world, *session.Info){
		"a card":              func(w *world, _ *session.Info) { w.waits["task-w"] = true },
		"a background task":   func(_ *world, s *session.Info) { s.Status.Background, s.Shown.Background = 1, 1 },
		"a planned wakeup":    func(_ *world, s *session.Info) { s.Status.Planned = 1 },
		"a prompt that waits": func(_ *world, s *session.Info) { s.Waiting = &session.Waiting{Count: 1} },
		"a question":          func(_ *world, s *session.Info) { s.Shown.State, s.Shown.Question = agentstate.Waiting, "Which one?" },
		"its program ended":   func(w *world, s *session.Info) { s.Stopped = &session.Stop{At: w.now} },
		"its work is over":    func(w *world, _ *session.Info) { w.over["w"] = session.Over{At: w.now} },
		"its Task is closed": func(w *world, _ *session.Info) {
			w.works["w"] = overview.SessionWork{Task: "task-w", Began: w.now.Add(time.Second)}
		},
		"the other side of its request": func(w *world, _ *session.Info) {
			w.works["w"] = overview.SessionWork{Thread: "r", Open: true, OthersMove: true, Began: w.now.Add(time.Second)}
		},
		"no word of kalfa yet": func(w *world, _ *session.Info) { delete(w.works, "w") },
		"no work of its own":   func(_ *world, s *session.Info) { s.KalfaRole = kalfa.RoleMain },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.starts("w", kalfa.RoleWorker, "")
			w.ends("w", "")
			names(w, w.at("w"))
			w.after(time.Hour)
			w.stuck()
		})
	}
}

func TestStuckIsSaidByWhatKalfaSaidAfterTheStop(t *testing.T) {
	w := newWorld(t)
	w.starts("w", kalfa.RoleWorker, "")
	w.ends("w", "")
	w.works["w"] = overview.SessionWork{Task: "task-w", Open: true, Began: w.now.Add(-time.Second)}
	w.after(2*time.Minute, "read")
	w.stuck()
	w.after(time.Minute)
	w.stuck()
	w.after(10 * time.Minute)
	w.stuck("w: " + silent)
}

func TestNothingIsStuckInAPauseOfAllWork(t *testing.T) {
	w := newWorld(t)
	w.starts("w", kalfa.RoleWorker, "")
	w.ends("w", "")
	w.paused = true
	w.after(time.Hour)
	w.stuck()
	w.paused = false
	w.after(30 * time.Second)
	w.stuck()
	w.after(40 * time.Second)
	w.stuck("w: " + silent)
}

func TestWhatIsOnTheScreenIsNotStuckBeforeTheOperatorLeavesIt(t *testing.T) {
	w := newWorld(t)
	w.starts("w", kalfa.RoleWorker, "")
	w.ends("w", "")
	w.owners.Focus("window", "w")
	w.after(time.Hour)
	w.stuck()
	w.owners.Focus("window", "")
	w.after(30 * time.Second)
	w.stuck()
	w.after(40 * time.Second)
	w.stuck("w: " + silent)
}

func TestAStuckOneThatIsLeftComesBackWithItsNextStop(t *testing.T) {
	w := newWorld(t)
	w.starts("w", kalfa.RoleWorker, "")
	w.ends("w", "")
	w.after(time.Hour)
	if err := w.owners.Leave("w"); err != nil {
		t.Fatal(err)
	}
	w.stuck()
	w.nextCore()
	w.after(time.Hour)
	w.stuck()
	if err := w.owners.Leave("w"); err == nil {
		t.Fatal("what is not stuck was put away")
	}
	w.does("w", agentstate.Working)
	w.after(time.Minute)
	w.ends("w", "")
	w.after(2 * time.Minute)
	w.stuck("w: " + silent)
}

func TestAPartAsksItsOwnerAndTheOperatorDoesNotSeeIt(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "main")
	w.starts("p", kalfa.RoleWorker, "o")
	w.after(time.Second)
	w.ends("p", "Which form?")
	w.operatorSees()
	w.after(time.Second, "tell o", "drop p")
	if text := w.prompts[0]; !strings.HasPrefix(text, "booster part p asks: ") || !strings.Contains(text, "Which form?") || !strings.Contains(text, "booster prompt p '") {
		t.Fatalf("the owner is told %q", text)
	}
	if o := w.owners.Mark(w.sessions)[1].Owner; o == nil || o.Session != "o" || o.Question != "Which form?" {
		t.Fatalf("the part says %+v of its owner", o)
	}
	w.operatorSees()
	w.does("o", agentstate.Working)
	w.after(time.Hour)
	w.ends("o", "Which form do you want?")
	w.after(time.Hour)
	w.operatorSees("o")
	w.stuck()
	w.does("o", agentstate.Working)
	w.does("p", agentstate.Working)
	w.after(time.Second, "withdraw o")
	if o := w.owners.Mark(w.sessions)[1].Owner; o.Question != "" {
		t.Fatalf("the part still asks %q", o.Question)
	}
}

func TestAnOwnerThatGivesNoAnswerIsStuckOnce(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "main")
	w.starts("p", kalfa.RoleWorker, "o")
	w.ends("p", "Which form?")
	w.after(time.Second, "tell o", "drop p")
	w.does("o", agentstate.Working)
	w.after(time.Minute)
	w.ends("o", "")
	w.after(2 * time.Minute)
	w.stuck("o: It gave no answer to its part “Work p”, which asks: Which form?")
	w.after(time.Hour)
	w.stuck("o: It gave no answer to its part “Work p”, which asks: Which form?")
}

func TestAPartThatStoppedIsToldToItsOwnerOnceAndThenTheWholeIsStuck(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "main")
	w.starts("p", kalfa.RoleWorker, "o")
	w.starts("q", kalfa.RoleWorker, "o")
	w.ends("o", "")
	w.after(time.Hour)
	w.stuck()
	w.ends("p", "")
	w.after(30 * time.Second)
	w.stuck()
	w.after(40*time.Second, "tell o")
	if text := w.prompts[0]; !strings.HasPrefix(text, "booster part p stopped: ") || !strings.Contains(text, "Task task-p") {
		t.Fatalf("the owner is told %q", text)
	}
	w.does("o", agentstate.Working)
	w.after(time.Second)
	w.ends("o", "")
	w.after(time.Hour)
	w.stuck()
	w.works["q"] = overview.SessionWork{Task: "task-q", Starter: "o"}
	w.over["q"] = session.Over{At: w.now}
	w.ends("q", "")
	w.after(time.Hour)
	w.stuck("o: Its part “Work p” stopped, and nothing else goes on.")
}

func TestAPermissionOfAPartIsTheOperators(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "main")
	w.starts("p", kalfa.RoleWorker, "o")
	w.ends("o", "")
	w.does("p", agentstate.Waiting)
	w.after(time.Hour)
	w.operatorSees("p")
	w.stuck()
}

func TestAPartWithNoOwnerThatCanHearAsksTheOperator(t *testing.T) {
	for name, goes := range map[string]func(*world){
		"it is gone":        func(w *world) { w.sessions = w.sessions[1:] },
		"its work is over":  func(w *world) { w.over["o"] = session.Over{At: w.now} },
		"its program ended": func(w *world) { w.at("o").Stopped = &session.Stop{At: w.now} },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.starts("o", kalfa.RoleOrchestrator, "main")
			w.starts("p", kalfa.RoleWorker, "o")
			w.ends("p", "Which form?")
			w.after(time.Second, "tell o", "drop p")
			goes(w)
			w.after(time.Second, "again p Which form?")
			w.operatorSees("p")
			w.after(time.Hour)
			w.operatorSees("p")
		})
	}
}

func TestAWorkerOfAMainSessionAsksTheOperator(t *testing.T) {
	w := newWorld(t)
	w.starts("m", kalfa.RoleMain, "")
	w.starts("w", kalfa.RoleWorker, "m")
	w.ends("w", "Which form?")
	w.after(time.Hour)
	w.operatorSees("w")
}

func TestTheLastWordsOfAPartThatIsClosedAskNobody(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "main")
	w.starts("p", kalfa.RoleWorker, "o")
	w.over["p"] = session.Over{At: w.now}
	w.ends("p", "Shall I go on?")
	w.after(time.Hour)
	w.operatorSees()
	w.ends("o", "")
	w.after(2 * time.Minute)
	w.stuck("o: " + silent)
}

func TestTheNextCoreTellsAnOwnerNothingTwice(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "main")
	w.starts("p", kalfa.RoleWorker, "o")
	w.ends("p", "Which form?")
	w.after(time.Second, "tell o", "drop p")
	w.nextCore()
	w.does("p", agentstate.Starting)
	w.after(time.Second)
	w.ends("p", "")
	w.does("o", agentstate.Working)
	w.after(time.Hour)
	if o := w.owners.Mark(w.sessions)[1].Owner; o.Question != "Which form?" {
		t.Fatalf("the next core has the question %q", o.Question)
	}
}

func TestAnOwnerThatCannotBeToldIsToldLater(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "main")
	w.starts("p", kalfa.RoleWorker, "o")
	w.ends("p", "Which form?")
	w.refuses = session.ErrNoSession
	w.after(time.Second)
	w.refuses = nil
	w.after(time.Second, "tell o", "drop p")
	w.after(time.Second)
}

func TestARequestWithNoSessionIsStuck(t *testing.T) {
	request := func(status string, of kalfa.HostSession) kalfa.Request {
		r := kalfa.Request{ID: "r", Summary: "Send a mail", To: "infra", Status: status}
		r.From.Agent, r.From.Session = "shop", &of
		r.Last.At = noon
		return r
	}
	here := kalfa.HostSession{Host: kalfa.HostBooster, ID: "gone", Machine: "mac"}
	away := kalfa.HostSession{Host: kalfa.HostBooster, ID: "far", Machine: "den"}
	for name, c := range map[string]struct {
		change func(*world, *kalfa.Request)
		want   []string
	}{
		"no session":         {func(*world, *kalfa.Request) {}, []string{"request r: No session works on the request of shop: Send a mail"}},
		"it is answered":     {func(_ *world, r *kalfa.Request) { r.Status = "answered" }, nil},
		"it waits for a yes": {func(_ *world, r *kalfa.Request) { r.Waits = kalfa.WaitsOperator }, nil},
		"it is on the other": {func(_ *world, r *kalfa.Request) { r.Taker = &away }, nil},
		"the other asks":     {func(_ *world, r *kalfa.Request) { r.From.Session = &away }, nil},
		"it came just now":   {func(w *world, r *kalfa.Request) { r.Last.At = w.now }, nil},
		"a session works on it": {func(w *world, r *kalfa.Request) {
			w.starts("t", kalfa.RoleRequest, "")
			r.Taker = &kalfa.HostSession{ID: "t"}
		}, nil},
		"its owner lives and rests": {func(w *world, r *kalfa.Request) {
			w.starts("o", kalfa.RoleOrchestrator, "")
			w.ends("o", "")
			r.From.Session = &kalfa.HostSession{Host: kalfa.HostBooster, ID: "o"}
		}, []string{"o: No session works on its request to infra: Send a mail"}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			r := request("open", here)
			c.change(w, &r)
			w.requests = []kalfa.Request{r}
			w.after(2 * time.Minute)
			w.stuck(c.want...)
		})
	}
}

func TestAnOwnerWaitsForItsRequestOnTheOtherMachine(t *testing.T) {
	w := newWorld(t)
	w.starts("o", kalfa.RoleOrchestrator, "")
	w.ends("o", "")
	r := kalfa.Request{ID: "r", To: "infra", Status: "taken", Taker: &kalfa.HostSession{ID: "far", Machine: "den"}}
	r.From.Session = &kalfa.HostSession{Host: kalfa.HostBooster, ID: "o", Machine: "mac"}
	w.requests = []kalfa.Request{r}
	w.after(time.Hour)
	w.stuck()
	w.requests[0].Status = "answered"
	w.after(time.Hour)
	w.stuck("o: " + silent)
}

func TestClaudeCodeDoesNotWrapThePrompts(t *testing.T) {
	const wrapsFrom = 800
	part := session.Info{ID: "8dfe7651", ShortID: "k6t9", Name: strings.Repeat("The lamps of the pier ", 10)}
	work := overview.SessionWork{Task: strings.Repeat("feat-lamps-", 6)}
	for name, st := range map[string]stop{"stopped": {}, "asks": {Question: agentstate.Question{Text: strings.Repeat("brass or ", 33) + "?"}}} {
		text := promptOf(part, work, st)
		if n := len([]rune(text)); n >= wrapsFrom || strings.Contains(text, "\n") || !strings.HasPrefix(text, "booster part 8dfe7651 "+name+": ") {
			t.Errorf("%s: %d characters: %q", name, n, text)
		}
	}
}
