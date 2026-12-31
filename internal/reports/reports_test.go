package reports

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

var at = time.Date(2026, 12, 30, 14, 0, 0, 0, time.UTC)

type oneKalfa struct {
	tasks    []kalfa.Task
	of       map[string][]kalfa.Task // by the folder, before tasks
	closes   map[string]kalfa.Close
	requests []kalfa.Request
	answers  map[string]string
}

func (k oneKalfa) Tasks(_ context.Context, dir string) ([]kalfa.Task, error) {
	if own, ok := k.of[dir]; ok {
		return own, nil
	}
	return k.tasks, nil
}
func (k oneKalfa) Closing(_ context.Context, _, id string) (kalfa.Close, error) {
	return k.closes[id], nil
}
func (oneKalfa) Plans(context.Context, string) ([]kalfa.Plan, []string, error) { return nil, nil, nil }
func (oneKalfa) Deferred(context.Context, string, kalfa.Layer) ([]kalfa.Deferred, []string, error) {
	return nil, nil, nil
}
func (oneKalfa) Agents(context.Context, string) ([]kalfa.Agent, []string, error) {
	return []kalfa.Agent{{Name: "shop", Store: "o/shop", Repositories: []string{"o/shop", "o/yard-of-shop"}}}, nil, nil
}
func (k oneKalfa) Requests(context.Context, string) ([]kalfa.Request, []string, error) {
	return k.requests, nil, nil
}
func (k oneKalfa) Answer(_ context.Context, _, id string) (string, error) { return k.answers[id], nil }
func (oneKalfa) Nudge(context.Context, string) (string, error)            { return "", nil }

type world struct {
	kalfa    oneKalfa
	named    string               // the repository that kalfa names with each line
	lines    [][2]string          // the Agent, and the line that kalfa left
	cards    map[string]time.Time // when the card of a Task was closed; the zero time for an open one
	sessions []session.Info
}

var projects = []project.Detail{{Project: project.Project{Name: "shop", Dir: "/src/shop"}, Worktrees: []project.Worktree{{Dir: "/src/shop", Branch: "main", Key: "o/shop"}}}}

func (w world) reports(t *testing.T) []Report {
	t.Helper()
	return w.sources(t).Reports(w.sessions, projects)
}

func (w world) sources(t *testing.T) Sources {
	t.Helper()
	left := func([]session.Info) []results.Report {
		var out []results.Report
		for _, l := range w.lines {
			out = append(out, results.Report{Waiting: results.Waiting{ID: l[1], Agent: l[0], Session: "m", Text: l[1]}, Repository: w.named, At: at, Waits: true})
		}
		return out
	}
	reported := func(of results.Work) (ids []string) {
		for _, l := range w.lines {
			if work, id, ok := results.Names(l[1]); ok && work == of {
				ids = append(ids, id)
			}
		}
		return ids
	}
	read := make(chan struct{}, 4)
	o := overview.New(overview.Sources{
		Kalfa: w.kalfa, Projects: func() (project.Overview, error) { return project.Overview{Projects: projects}, nil }, Sessions: func() []session.Info { return nil },
		Linked: func(string) []string { return reported(results.OfTask) }, Reported: func() []string { return reported(results.OfRequest) },
		OnTasks: func() { read <- struct{}{} }, OnAgents: func() { read <- struct{}{} },
	})
	if _, err := o.View(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	for range len(projects) + 1 {
		select {
		case <-read:
		case <-time.After(5 * time.Second):
			t.Fatal("kalfa was not read")
		}
	}
	card := func(_, task string) (string, time.Time) {
		closed, ok := w.cards[task]
		if !ok {
			return "", time.Time{}
		}
		return "The card of " + task, closed
	}
	return Sources{Results: left, Tasks: o.Tasks, Agents: o.KnownAgents, Card: card}
}

func closed(id string, parts ...string) (kalfa.Task, kalfa.Close) {
	var c kalfa.Close
	for i := 0; i+1 < len(parts); i += 2 {
		c.Parts = append(c.Parts, kalfa.Part{Name: parts[i], Text: parts[i+1]})
	}
	return kalfa.Task{ID: id, ShortID: "r5t8", Status: kalfa.StatusClosed, Closed: time.Now().Format(time.DateOnly), ClosedAt: &at}, c
}

func one(t *testing.T, w world) Report {
	t.Helper()
	got := w.reports(t)
	if len(got) != 1 {
		t.Fatalf("%d reports, want 1: %+v", len(got), got)
	}
	return got[0]
}

func expect(t *testing.T, got, want Report) {
	t.Helper()
	want.Session, want.At, want.Waits = "m", at, true
	want.ID, want.Work, want.WorkID = got.ID, got.Work, got.WorkID
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestAReportOfATask(t *testing.T) {
	line := "Task fix-cart closed, Done when holds: make the cart add up"
	for _, c := range []struct {
		name  string
		parts []string
		cards map[string]time.Time
		want  Report
	}{
		{"done", []string{"Done when", "holds — PR #12 is merged", "Done", "The cart adds up.", "Next", "The label in German"}, nil,
			Report{End: Done, Name: "Cart", Says: "The cart adds up.", Proof: "PR #12 is merged", Next: "The label in German"}},
		{"not done, with no next step", []string{"Done when", "not met — the shop is closed", "Next", "None."}, nil,
			Report{End: NotDone, Name: "Cart", Proof: "the shop is closed"}},
		{"of a card that is open", []string{"Done when", "holds — yes"}, map[string]time.Time{"fix-cart": {}},
			Report{End: Done, Name: "The card of fix-cart", Proof: "yes"}},
		{"with no answer to its finish line", []string{"Done", "Something."}, nil, Report{Name: "Cart", Says: "Something."}},
	} {
		t.Run(c.name, func(t *testing.T) {
			task, how := closed("fix-cart", c.parts...)
			c.want.Agent, c.want.Task, c.want.Project, c.want.ShortID = "shop", "fix-cart", "shop", "r5t8"
			expect(t, one(t, world{kalfa: oneKalfa{tasks: []kalfa.Task{task}, closes: map[string]kalfa.Close{"fix-cart": how}}, lines: [][2]string{{"shop", line}}, cards: c.cards}), c.want)
		})
	}
}

func TestAnAutonomousTaskThatStoppedIsNotDone(t *testing.T) {
	task, how := closed("fix-cart")
	task.Mode, task.End = kalfa.ModeAutonomous, &kalfa.End{Is: kalfa.EndStopped, For: "payment"}
	how.Brief = &kalfa.Brief{Changed: "Nothing yet.", Why: "The label costs money."}
	got := one(t, world{kalfa: oneKalfa{tasks: []kalfa.Task{task}, closes: map[string]kalfa.Close{"fix-cart": how}}, lines: [][2]string{{"shop", "Task fix-cart closed, not met, stopped: payment: x"}}})
	expect(t, got, Report{Agent: "shop", Task: "fix-cart", Project: "shop", ShortID: "r5t8", End: NotDone, Name: "Cart", Says: "Nothing yet.", Proof: "The label costs money."})
}

func TestOnlyAResultThatCameAfterItsCardWasClosedHasAReport(t *testing.T) {
	task, how := closed("fix-cart", "Done when", "not met — the label is missing")
	w := world{kalfa: oneKalfa{tasks: []kalfa.Task{task}, closes: map[string]kalfa.Close{"fix-cart": how}}, lines: [][2]string{{"shop", "Task fix-cart closed"}}}
	for _, since := range []time.Duration{0, time.Second, 48 * time.Hour} {
		w.cards = map[string]time.Time{"fix-cart": at.Add(since)}
		if got := w.reports(t); len(got) != 0 {
			t.Errorf("the card was closed %v after the result: got %+v, want none", since, got)
		}
	}
	w.cards = map[string]time.Time{"fix-cart": at.Add(-time.Second)}
	expect(t, one(t, w), Report{Agent: "shop", Task: "fix-cart", Project: "shop", ShortID: "r5t8", End: NotDone, Name: "The card of fix-cart", Proof: "the label is missing"})
}

func yard(key string) project.Detail {
	return project.Detail{Project: project.Project{Name: "yard", Dir: "/src/yard"}, Worktrees: []project.Worktree{{Dir: "/src/yard", Branch: "main", Key: key}}}
}

func TestAReportIsOfTheTaskInTheRepositoryThatKalfaNamed(t *testing.T) {
	before := projects
	defer func() { projects = before }()
	inShop, end := closed("fix-cart", kalfa.PartDoneWhen, "holds — yes")
	inYard := inShop
	inShop.ShortID, inShop.Session = "s1s1", &kalfa.HostSession{Host: kalfa.HostBooster, ID: "of shop"}
	inYard.ShortID, inYard.Session = "y1y1", &kalfa.HostSession{Host: kalfa.HostBooster, ID: "of yard"}
	w := world{
		kalfa: oneKalfa{of: map[string][]kalfa.Task{"/src/shop": {inShop}, "/src/yard": {inYard}}, closes: map[string]kalfa.Close{"fix-cart": end}},
		lines: [][2]string{{"shop", "Task fix-cart closed"}},
		sessions: []session.Info{
			{ID: "of shop", Dir: "/src/shop", KalfaAgent: "shop", KalfaRole: kalfa.RoleWorker},
			{ID: "of yard", Dir: "/src/yard", KalfaAgent: "shop", KalfaRole: kalfa.RoleWorker},
		},
	}
	for _, order := range [][]project.Detail{{before[0], yard("o/yard-of-shop")}, {yard("o/yard-of-shop"), before[0]}} {
		projects = order
		for repository, want := range map[string][3]string{"o/shop": {"shop", "s1s1", "of shop"}, "o/yard-of-shop": {"yard", "y1y1", "of yard"}, "o/no-project": {}} {
			w.named = repository
			if r := one(t, w); r.Project != want[0] || r.ShortID != want[1] || r.By != want[2] || r.Repository != repository {
				t.Errorf("%s: %+v, want %q", repository, r, want)
			}
		}
	}
}

func TestAResultOfTwoTasksWithTheSameIDHasItsLine(t *testing.T) {
	before := projects
	defer func() { projects = before }()
	task, end := closed("fix-cart", kalfa.PartDoneWhen, "holds — PR #4", kalfa.PartDone, "The cart counts.")
	task.NextCards = []string{"c1"}
	w := world{kalfa: oneKalfa{tasks: []kalfa.Task{task}, closes: map[string]kalfa.Close{"fix-cart": end}}, lines: [][2]string{{"shop", "Task fix-cart closed"}}, cards: map[string]time.Time{"fix-cart": at.Add(time.Minute)}}
	for _, order := range [][]project.Detail{{before[0], yard("o/yard-of-shop")}, {yard("o/yard-of-shop"), before[0]}} {
		projects = order
		if r := one(t, w); r.Task != "" || r.Name != "Task fix-cart closed" || len(r.NextCards) != 0 {
			t.Errorf("two repositories of the Agent have the Task, and the report says %+v", r)
		}
	}
	for _, order := range [][]project.Detail{{before[0], yard("o/other")}, {yard("o/other"), before[0]}} {
		projects = order
		if got := w.reports(t); len(got) != 0 {
			t.Errorf("the result was accepted, and the Task of another Agent keeps its report: %+v", got)
		}
	}
}

func TestAReportOfARequest(t *testing.T) {
	thread := func(status string) kalfa.Request {
		r := kalfa.Request{ID: "new-label", Summary: "Print the label in German too", To: "post", Status: status}
		r.Last.At = at
		return r
	}
	for _, c := range []struct {
		agent, status string
		want          Report
	}{
		{"shop", "done", Report{Agent: "shop", End: Done, Proof: "It prints."}},
		{"shop", "dropped", Report{Agent: "shop", End: NotDone, Proof: "It prints."}},
		{kalfa.RoleConversation, "answered", Report{End: Done, Proof: "It prints."}},
		{kalfa.RoleConversation, "question", Report{End: Asks, Proof: "It prints."}},
	} {
		c.want.Name, c.want.To = "Print the label in German too", "post"
		w := world{kalfa: oneKalfa{requests: []kalfa.Request{thread(c.status)}, answers: map[string]string{"new-label": "It prints.\n"}}, lines: [][2]string{{c.agent, "Request new-label to Agent post is done"}}}
		expect(t, one(t, w), c.want)
	}
}

func TestAReportOfWhichKalfaSaysNoMoreHasItsLine(t *testing.T) {
	for _, line := range []string{"Task gone closed, Done when holds: a", "Request gone to Agent post is done", "some words"} {
		expect(t, one(t, world{lines: [][2]string{{"shop", line}}}), Report{Agent: "shop", Name: line})
	}
}

func TestTheNameOfARequestIsItsFirstWords(t *testing.T) {
	long := "A report starts no turn: the result of a worker, an orchestrator or a request waits"
	if got, want := nameOf(long), "A report starts no turn: the result of a worker, an…"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := nameOf("Short"); got != "Short" {
		t.Errorf("a short one became %q", got)
	}
}

func TestAReportNamesTheLiveSessionOfItsWork(t *testing.T) {
	booster := func(id string) *kalfa.HostSession { return &kalfa.HostSession{Host: kalfa.HostBooster, ID: id} }
	task, how := closed("fix-cart")
	task.Session = booster("w")
	thread := kalfa.Request{ID: "new-label", Summary: "The label", To: "post", Status: "done", Taker: booster("q")}
	thread.Last.At = at
	w := world{
		kalfa: oneKalfa{tasks: []kalfa.Task{task}, closes: map[string]kalfa.Close{"fix-cart": how}, requests: []kalfa.Request{thread}},
		lines: [][2]string{{"shop", "Task fix-cart closed"}, {"shop", "Request new-label to Agent post is done"}},
		sessions: []session.Info{
			{ID: "m", Dir: "/src/shop", KalfaAgent: "shop", KalfaRole: kalfa.RoleMain},
			{ID: "w", Dir: "/src/shop", KalfaAgent: "shop", KalfaRole: kalfa.RoleWorker},
			{ID: "q", Dir: "/src/post", KalfaAgent: "post", KalfaRole: kalfa.RoleRequest},
		},
	}
	for _, want := range [][2]string{{"w", "q"}, {}} {
		got := w.reports(t)
		if len(got) != 2 || got[0].By != want[0] || got[1].By != want[1] {
			t.Errorf("%+v, want the sessions %q", got, want)
		}
		w.sessions = w.sessions[:1]
	}
}

func TestAReportOfTheAgentHasNoStarter(t *testing.T) {
	ofAgent := func(is bool) Report {
		s := Sources{
			Results: func([]session.Info) []results.Report {
				return []results.Report{{Waiting: results.Waiting{ID: "r", Agent: "shop", Session: "m", OfAgent: is, Text: "it says no name"}, At: at}}
			},
			Tasks:  func([]session.Info, []project.Detail) overview.Tasks { return overview.Tasks{} },
			Agents: func() []kalfa.Agent { return nil },
		}
		return s.Reports(nil, nil)[0]
	}
	if r := ofAgent(true); !r.OfAgent || r.Session != "m" || r.Starter() != "" {
		t.Errorf("one of the Agent: %+v, its starter %q", r, r.Starter())
	}
	if r := ofAgent(false); r.OfAgent || r.Starter() != "m" {
		t.Errorf("one of a session: %+v, its starter %q", r, r.Starter())
	}
}

func TestTheReportsOnATask(t *testing.T) {
	undone, how := closed("feat-map", kalfa.PartDoneWhen, "holds — seen")
	other, _ := closed("feat-search")
	w := world{
		kalfa: oneKalfa{tasks: []kalfa.Task{undone, other}, closes: map[string]kalfa.Close{"feat-map": how, "feat-search": how}},
		lines: [][2]string{{"shop", "Task feat-map closed, Done when holds: the map"}, {"shop", "Task feat-search closed, Done when holds: the search"}, {"shop", "Task feat-gone closed"}, {"shop", "Request feat-map to Agent post is done"}},
	}
	for _, c := range []struct {
		task cards.Task
		want []string
	}{
		{cards.Task{Project: "Shop", ID: "feat-map"}, []string{w.lines[0][1]}},
		{cards.Task{Project: "yard", ID: "feat-map"}, nil},
		{cards.Task{Project: "shop", ID: "feat-gone"}, nil},
	} {
		for name, closed := range map[string]map[string]time.Time{"open": nil, "closed": {"feat-map": at.Add(time.Minute)}} {
			w.cards = closed
			got := w.sources(t).On(c.task, nil, projects)
			if len(got) != len(c.want) || len(got) == 1 && got[0].ID != c.want[0] {
				t.Errorf("%+v, its card %s: %+v, want %q", c.task, name, got, c.want)
			}
		}
	}
}
