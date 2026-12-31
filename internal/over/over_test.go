package over

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/reports"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

var noon = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

type world struct {
	t        *testing.T
	path     string
	ends     *Ends
	now      time.Time
	sessions []session.Info
	works    map[string]overview.SessionWork
	reports  []reports.Report
	holds    map[string]session.WaitReason
	did      []string
}

func newWorld(t *testing.T, sessions ...session.Info) *world {
	w := &world{t: t, path: filepath.Join(t.TempDir(), "over.json"), now: noon, sessions: sessions, works: map[string]overview.SessionWork{}, holds: map[string]session.WaitReason{}}
	w.nextCore()
	return w
}

func (w *world) nextCore() {
	w.t.Helper()
	ends, err := Open(w.path, Sources{
		Sessions: func() []session.Info { return slices.Clone(w.sessions) },
		Works:    func([]session.Info, []project.Detail) map[string]overview.SessionWork { return maps.Clone(w.works) },
		Reports:  func([]session.Info, []project.Detail) []reports.Report { return slices.Clone(w.reports) },
		End: func(id string, _ session.Over) (session.WaitReason, error) {
			if w.holds[id] != "" {
				return w.holds[id], nil
			}
			w.did = append(w.did, "end "+id)
			w.leaves(id)
			return "", nil
		},
		ReadTasks:    func(dir string) { w.did = append(w.did, "read "+dir) },
		ReadRequests: func() { w.did = append(w.did, "read the requests") },
		Rest: func(id string) error {
			w.did = append(w.did, "sleep "+id)
			w.at(id).Stopped = &session.Stop{At: w.now, Asleep: true}
			return nil
		},
		OnChange: func() {},
	})
	if err != nil {
		w.t.Fatal(err)
	}
	ends.now = func() time.Time { return w.now }
	w.ends = ends
}

func worker(id, by string) session.Info {
	return idle(session.Info{ID: id, Dir: "/src/shop", KalfaAgent: "shop", KalfaRole: kalfa.RoleWorker, StartedBy: by})
}

func idle(s session.Info) session.Info {
	s.Status = &agentstate.Status{State: agentstate.Idle, Since: noon.Add(-time.Minute)}
	s.Shown = &agentstate.Shown{State: agentstate.Idle}
	return s
}

func (w *world) at(id string) *session.Info {
	w.t.Helper()
	i := slices.IndexFunc(w.sessions, func(s session.Info) bool { return s.ID == id })
	if i < 0 {
		w.t.Fatalf("%s does not live", id)
	}
	return &w.sessions[i]
}

func (w *world) leaves(id string) {
	w.sessions = slices.DeleteFunc(w.sessions, func(s session.Info) bool { return s.ID == id })
}

func (w *world) turn(id string, state agentstate.State) {
	s := w.at(id)
	s.Status, s.Shown = &agentstate.Status{State: state, Since: w.now}, &agentstate.Shown{State: state}
}

// kalfaSays is a read of kalfa that begins now.
func (w *world) kalfaSays(id, task string, open bool) {
	was := w.works[id]
	was.Task, was.Open, was.Began, was.Starter = task, open, w.now, w.at(id).StartedBy
	if open {
		was.Ended = time.Time{}
	} else if was.Ended.IsZero() {
		was.Ended = w.now
	}
	w.works[id] = was
}

func (w *world) answered(id, asker string) {
	w.works[id] = overview.SessionWork{Thread: "r-1", Open: true, Answered: noon, Began: w.now, Starter: asker, OthersMove: true}
}

func (w *world) reportOn(task string) {
	w.reports = append(w.reports, reports.Report{ID: "r-" + task, Agent: "shop", At: w.now, Work: results.OfTask, WorkID: task})
}

func (w *world) says(id, task string) {
	w.t.Helper()
	if err := w.ends.Say(id, session.Over{Task: task, Text: "merged"}); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) after(d time.Duration, want ...string) {
	w.t.Helper()
	w.now, w.did = w.now.Add(d), nil
	w.ends.look(nil)
	if !slices.Equal(w.did, want) {
		w.t.Fatalf("at %s it did %q, want %q", w.now.Format(time.TimeOnly), w.did, want)
	}
}

func (w *world) over(want ...string) {
	w.t.Helper()
	if got := slices.Sorted(maps.Keys(w.ends.Over())); !slices.Equal(got, want) {
		w.t.Fatalf("over are %q, want %q", got, want)
	}
}

func TestASessionEndsOnceItsReportIsGone(t *testing.T) {
	for name, isOver := range map[string]func(*world){
		"by kalfa's word":   func(w *world) { w.says("w", "cart") },
		"by the report":     func(*world) {},
		"by kalfa's answer": func(w *world) { w.kalfaSays("w", "cart", false) },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, worker("w", "m"))
			w.kalfaSays("w", "cart", true)
			w.after(time.Second)
			w.over()
			w.now = w.now.Add(time.Second)
			w.reportOn("cart")
			isOver(w)
			w.after(time.Second)
			w.over("w")
			w.nextCore()
			w.over("w")
			w.after(2*After, "sleep w")
			w.after(24 * time.Hour)
			w.nextCore()
			w.reports = nil
			w.after(time.Second, "end w")
			w.after(time.Second)
			w.over()
		})
	}
}

func TestAReadFromBeforeTheCloseOpensNothing(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.kalfaSays("w", "cart", true)
	w.now = w.now.Add(time.Second)
	w.reportOn("cart")
	w.says("w", "cart")
	w.after(time.Second)
	w.over("w")
}

func TestWorkThatIsOpenAgain(t *testing.T) {
	for name, task := range map[string]string{"the same Task": "cart", "a newer Task": "shelf"} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, worker("w", "m"))
			w.reportOn("cart")
			w.says("w", "cart")
			w.after(time.Second)
			w.over("w")
			w.now = w.now.Add(time.Minute)
			w.kalfaSays("w", task, true)
			w.after(time.Second)
			w.over()
			w.reports = nil
			w.nextCore()
			w.after(2 * After)
			w.over()
			w.kalfaSays("w", task, false)
			w.reportOn(task)
			w.after(time.Second)
			w.over("w")
			w.reports = nil
			w.after(time.Second, "end w")
		})
	}
}

func TestAResultOfAnotherTaskWithTheSameIDEndsNothing(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.kalfaSays("w", "cart", true)
	works := w.works["w"]
	works.SameID = true
	w.works["w"] = works
	w.now = w.now.Add(time.Second)
	w.reportOn("cart")
	w.after(time.Second)
	w.over()
	w.reports = nil
	w.after(time.Second)
	w.says("w", "cart")
	w.after(time.Second)
	w.over("w")
}

func TestAReportHoldsTheSessionOfItsOwnRepository(t *testing.T) {
	w := newWorld(t, worker("shop", "m"), worker("yard", "m"))
	for _, id := range []string{"shop", "yard"} {
		w.kalfaSays(id, "cart", true)
		works := w.works[id]
		works.SameID, works.Repository = true, "o/"+id
		w.works[id] = works
	}
	w.now = w.now.Add(time.Second)
	w.reportOn("cart")
	w.reports[0].Repository = "o/yard"
	w.after(time.Second)
	w.over("yard")
	w.reports = nil
	w.after(time.Second, "end yard")
}

func TestATurnThatMayHaveOpenedTheTaskIsReadFirst(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.reportOn("cart")
	w.kalfaSays("w", "cart", false)
	w.after(time.Second)
	w.now = w.now.Add(time.Minute)
	w.turn("w", agentstate.Idle)
	w.reports = nil
	w.after(time.Second, "read /src/shop")
	w.after(time.Second)
	w.kalfaSays("w", "cart", true)
	w.after(time.Second)
	w.over()
}

func TestATurnThatOpenedNothingHoldsTheEndNoLongerThanTheRead(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.reportOn("cart")
	w.kalfaSays("w", "cart", false)
	w.after(time.Second)
	w.now = w.now.Add(time.Minute)
	w.turn("w", agentstate.Idle)
	w.reports = nil
	w.after(time.Second, "read /src/shop")
	w.kalfaSays("w", "cart", false)
	w.after(time.Second, "end w")
}

func TestThePartsEndWithTheWhole(t *testing.T) {
	whole := worker("o", "m")
	whole.KalfaRole = kalfa.RoleOrchestrator
	request := worker("q", "")
	request.KalfaRole = kalfa.RoleRequest
	w := newWorld(t, whole, worker("w", "o"), request, worker("of-q", "q"), worker("open", "o"))
	w.kalfaSays("o", "shop-window", true)
	w.kalfaSays("open", "later", true)
	w.works["q"] = overview.SessionWork{Thread: "r-1", Open: true, Began: noon, Starter: "o"}
	w.says("w", "cart")
	w.says("of-q", "shelf")
	w.after(time.Second)
	w.over("of-q", "w")
	w.works["q"] = overview.SessionWork{Thread: "r-1", Ended: w.now, Began: w.now, Starter: "o"}
	w.after(2*After, "sleep of-q", "sleep q", "sleep w")
	w.over("of-q", "q", "w")
	w.nextCore()
	w.kalfaSays("o", "shop-window", false)
	w.reportOn("shop-window")
	w.after(time.Second)
	w.over("o", "of-q", "q", "w")
	w.reports = nil
	w.after(time.Second, "end o")
	w.after(time.Second, "end q", "end w")
	w.after(time.Second, "end of-q")
	w.after(time.Second)
	w.over()
	w.at("open")
}

func TestThePartOfALeadingWorkerEndsWithIt(t *testing.T) {
	w := newWorld(t, worker("lead", "m"), worker("part", "lead"))
	w.kalfaSays("lead", "shop-window", true)
	w.says("part", "cart")
	w.after(time.Second)
	w.over("part")
	w.after(2*After, "sleep part")
	w.over("part")
	w.kalfaSays("lead", "shop-window", false)
	w.reportOn("shop-window")
	w.after(time.Second)
	w.reports = nil
	w.after(time.Second, "end lead")
	w.after(time.Second, "end part")
}

func TestAPartOfAWholeThatWasOverBefore(t *testing.T) {
	whole := worker("o", "m")
	whole.KalfaRole = kalfa.RoleOrchestrator
	w := newWorld(t, whole, worker("w", "o"))
	w.reportOn("shop-window")
	w.says("o", "shop-window")
	w.after(time.Second)
	w.now = w.now.Add(time.Minute)
	w.reportOn("cart")
	w.says("w", "cart")
	w.after(time.Second)
	w.reports = w.reports[1:]
	w.after(time.Second, "end o")
	w.after(time.Second)
	w.reports = nil
	w.after(time.Second, "end w")
}

func TestASessionWithNoReportEndsAfterItsRest(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.kalfaSays("w", "cart", false)
	w.after(After - time.Second)
	w.turn("w", agentstate.Working)
	w.after(After)
	w.turn("w", agentstate.Idle)
	w.after(After - time.Second)
	w.nextCore()
	w.ends.Focus("window", "w")
	w.after(After)
	w.ends.Focus("window", "")
	w.after(After - time.Second)
	w.after(time.Second, "end w")
}

func TestADroppedRequestThatNoWordCameOn(t *testing.T) {
	q := idle(session.Info{ID: "q", KalfaAgent: "shop", KalfaRole: kalfa.RoleRequest})
	w := newWorld(t, q, worker("part", "q"))
	w.works["q"] = overview.SessionWork{Thread: "r-1", Open: true, Began: noon}
	w.works["part"] = overview.SessionWork{Task: "cart", Open: true, Began: noon, Starter: "q"}
	w.after(2 * After)
	w.over()
	w.works["q"] = overview.SessionWork{Thread: "r-1", Ended: w.now, Began: w.now}
	w.after(0)
	w.over("q")
	w.after(After - time.Second)
	w.after(time.Second, "end q")
}

func TestAnAnswerForAClosedConversationIsTheEnd(t *testing.T) {
	talk := idle(session.Info{ID: "talk", KalfaRole: kalfa.RoleConversation})
	begins := func(t *testing.T) *world {
		w := newWorld(t, talk, idle(session.Info{ID: "q", KalfaAgent: "shop", KalfaRole: kalfa.RoleRequest}))
		w.answered("q", "talk")
		w.reports = []reports.Report{{ID: "r", At: w.now, Work: results.OfRequest, WorkID: "r-1"}}
		w.after(time.Second)
		w.over()
		return w
	}
	t.Run("closed", func(t *testing.T) {
		w := begins(t)
		w.leaves("talk")
		w.after(time.Second)
		w.over("q")
		w.after(time.Second)
		w.reports = nil
		w.after(time.Second, "end q")
	})
	t.Run("asleep", func(t *testing.T) {
		w := begins(t)
		w.at("talk").Stopped = &session.Stop{At: w.now, Asleep: true}
		w.reports = nil
		w.after(2 * After)
		w.over()
	})
	t.Run("closed after the report was seen", func(t *testing.T) {
		w := begins(t)
		w.reports = nil
		w.leaves("talk")
		w.after(0)
		w.over("q")
		w.after(After, "end q")
	})
	t.Run("brought back", func(t *testing.T) {
		w := begins(t)
		w.leaves("talk")
		w.after(time.Second)
		w.over("q")
		w.sessions = append(w.sessions, talk)
		w.reports = nil
		w.answered("q", "talk")
		w.after(time.Second)
		w.over()
	})
	t.Run("the request was taken again in the last turn", func(t *testing.T) {
		w := begins(t)
		w.leaves("talk")
		w.after(time.Second)
		w.turn("q", agentstate.Idle)
		w.reports = nil
		w.after(time.Second, "read the requests")
		w.works["q"] = overview.SessionWork{Thread: "r-1", Open: true, Began: w.now, Starter: "talk"}
		w.after(time.Second)
		w.over()
	})
}

func TestTheResultAndTheWordOfOneCloseAreOneEnd(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.turn("w", agentstate.Working)
	w.now = w.now.Add(time.Minute)
	w.reportOn("cart")
	w.kalfaSays("w", "cart", false)
	w.after(time.Second)
	at := w.ends.Over()["w"].At
	w.says("w", "cart")
	if got := w.ends.Over()["w"]; !got.At.Equal(at) || got.Text != "merged" {
		t.Errorf("the word on the same close made it %+v, from %v", got, at)
	}
	w.after(time.Minute)
	w.turn("w", agentstate.Working)
	w.after(time.Second)
	w.says("w", "cart")
	if got := w.ends.Over()["w"]; !got.At.Equal(w.now) {
		t.Errorf("a close in a later turn is of %v, want %v", got.At, w.now)
	}
}

func TestATaskThatIsClosedTwice(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.reportOn("cart")
	w.says("w", "cart")
	w.after(time.Minute)
	w.turn("w", agentstate.Working)
	w.kalfaSays("w", "cart", true)
	w.after(0)
	w.over()
	w.reports = nil
	w.after(time.Minute)
	w.reportOn("cart")
	w.says("w", "cart")
	w.says("w", "cart")
	w.turn("w", agentstate.Idle)
	w.after(0)
	w.over("w")
	w.reports = nil
	w.after(2*time.Minute, "end w")
}

func TestWhatHoldsTheEndIsSaid(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.says("w", "cart")
	w.reportOn("cart")
	w.after(time.Second)
	w.reports = nil
	for reason, want := range map[session.WaitReason]session.WaitReason{session.WaitDraft: session.WaitDraft, session.WaitQueue: session.WaitQueue, session.WaitTurn: "", session.WaitBackground: ""} {
		w.holds["w"] = reason
		w.after(time.Second)
		if got := w.ends.Over()["w"].Holds; got != want {
			t.Errorf("%s: it says %q, want %q", reason, got, want)
		}
	}
	delete(w.holds, "w")
	w.after(time.Second, "end w")
}

func TestATalkAfterTheReportIsNotCutOff(t *testing.T) {
	w := newWorld(t, worker("w", "m"))
	w.says("w", "cart")
	w.reportOn("cart")
	w.after(time.Second)
	w.ends.Focus("window", "w")
	w.reports, w.holds["w"] = nil, session.WaitTurn
	w.after(time.Second)
	delete(w.holds, "w")
	w.turn("w", agentstate.Idle)
	w.at("w").Status.Since = w.now.Add(time.Second)
	w.after(time.Minute)
	w.ends.Focus("window", "m")
	w.after(time.Second, "end w")
}

func TestOnlyASessionWithWorkOfItsOwnHasAnEnd(t *testing.T) {
	main := worker("m", "")
	main.KalfaRole = kalfa.RoleMain
	w := newWorld(t, main, worker("w", "m"))
	for id, want := range map[string]error{"m": session.ErrBadOver, "gone": session.ErrNoSession} {
		if err := w.ends.Say(id, session.Over{Task: "cart", Text: "merged"}); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", id, err, want)
		}
	}
	for _, bad := range []session.Over{{}, {Task: "cart"}, {Text: "merged"}, {Task: "cart", Thread: "r-1", Text: "merged"}, {Task: "\x1b\n", Text: "merged"}} {
		if err := w.ends.Say("w", bad); !errors.Is(err, session.ErrBadOver) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	w.over()
}

func TestNoResultGoesToASessionWhoseWorkIsOver(t *testing.T) {
	w := newWorld(t, worker("w", "m"), worker("x", "m"))
	w.says("w", "cart")
	if got := w.ends.Hearing(w.sessions); len(got) != 1 || got[0].ID != "x" || len(w.sessions) != 2 {
		t.Errorf("a result can go to %+v", got)
	}
}

func TestAFileThatCannotBeReadIsKeptAside(t *testing.T) {
	path := filepath.Join(t.TempDir(), "over.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	ends, err := Open(path, Sources{OnChange: func() {}})
	if err != nil || len(ends.Over()) != 0 {
		t.Fatalf("%v, %v", ends, err)
	}
	if files, _ := filepath.Glob(path + "*"); len(files) != 1 || files[0] == path {
		t.Errorf("the files: %s", fmt.Sprint(files))
	}
}

func thread(id string) session.Info {
	s := worker(id, "")
	s.KalfaRole = kalfa.RoleMain
	return s
}

func TestAThreadSleepsAfterItsRest(t *testing.T) {
	w := newWorld(t, thread("a"), thread("b"), worker("w", "a"))
	w.at("a").Shown = &agentstate.Shown{State: agentstate.Waiting, Question: "Shall I send it?"}
	w.turn("b", agentstate.Working)
	w.after(After - 2*time.Minute)
	w.after(time.Minute, "sleep a")
	w.after(After)
	w.turn("b", agentstate.Idle)
	w.after(After - time.Second)
	w.after(time.Second, "sleep b")
	w.after(After)
	w.over()
}

func TestWhatKeepsAThreadAwake(t *testing.T) {
	for name, holds := range map[string]func(*session.Info){
		"a question of its program": func(s *session.Info) { s.Status.State = agentstate.Waiting },
		"a background task":         func(s *session.Info) { s.Shown.Background = 1 },
		"a prompt that waits":       func(s *session.Info) { s.Waiting = &session.Waiting{} },
		"an end by itself":          func(s *session.Info) { s.Stopped = &session.Stop{At: noon} },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, thread("a"))
			holds(w.at("a"))
			w.after(3 * After)
		})
	}
}

func TestTheThreadOnTheScreenStaysAwake(t *testing.T) {
	w := newWorld(t, thread("a"))
	w.ends.Focus("window", "a")
	w.after(3 * After)
	w.ends.Focus("window", "")
	w.after(After - time.Second)
	w.after(time.Second, "sleep a")
}
