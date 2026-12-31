package pause

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/session"
)

type world struct {
	sessions     []session.Info
	interrupted  []string
	subsStopped  []string
	told         []string
	startsPaused bool
	at           time.Time
}

func agent(id string, state agentstate.State, tool string) session.Info {
	s := session.Info{ID: id, Status: &agentstate.Status{State: state}}
	if tool != "" {
		s.Tool = &agentwork.Tool{Name: tool}
	}
	return s
}

func (w *world) open(t *testing.T, file string) *Pause {
	t.Helper()
	p, err := Open(file, Sources{
		Sessions:      func() []session.Info { return w.sessions },
		Interrupt:     func(id string) error { w.interrupted = append(w.interrupted, id); return nil },
		StopSubagents: func(id string) error { w.subsStopped = append(w.subsStopped, id); return nil },
		Prompt: func(id string, p session.Prompt) (session.Delivery, error) {
			if !slices.ContainsFunc(w.sessions, func(s session.Info) bool { return s.ID == id }) {
				return session.Delivery{}, session.ErrNoSession
			}
			if p.Text != GoOnText || !p.Submit || !p.Operator || p.Key == "" {
				t.Errorf("session %s got the prompt %+v", id, p)
			}
			w.told = append(w.told, id)
			return session.Delivery{Queued: true}, nil
		},
		PauseStarts: func(paused bool) error { w.startsPaused = paused; return nil },
		OnChange:    func() {},
	})
	if err != nil {
		t.Fatal(err)
	}
	p.clock = func() time.Time { return w.at }
	return p
}

func do(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func same(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func TestAPauseStopsWhatThinksAndLeavesTheRest(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("thinks", agentstate.Working, ""), agent("runs", agentstate.Working, "Bash"), agent("asks", agentstate.Waiting, "Bash"), agent("rests", agentstate.Idle, ""), {ID: "shell"}}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	p.look()
	same(t, "interrupted with no pause", w.interrupted)
	do(t, p.All())
	p.look()
	same(t, "interrupted", w.interrupted, "thinks")
	if !w.startsPaused {
		t.Error("the starts of cards go on")
	}
	w.sessions[1].Tool = nil
	p.look()
	same(t, "interrupted once the command ended", w.interrupted, "thinks", "runs")
	same(t, "stopped", p.State().Stopped, "runs", "thinks")
	do(t, p.GoOn())
	same(t, "told to go on", w.told, "runs", "thinks")
	if w.startsPaused || p.State() != nil {
		t.Error("the pause stands after Go on")
	}
}

func TestAPauseThatStoppedNobodySaysSoWithAList(t *testing.T) {
	w := &world{at: time.Unix(1000, 0)}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	if said, err := json.Marshal(p.State()); err != nil || !strings.Contains(string(said), `"stopped":[]`) {
		t.Errorf("the window gets %s, %v", said, err)
	}
}

func TestATurnThatBeginsByItselfIsStopped(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("woken", agentstate.Idle, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.Heard("woken", agentstate.Report{Event: agentstate.Prompted, Woken: true})
	w.sessions[0].Status.State = agentstate.Working
	p.look()
	same(t, "interrupted", w.interrupted, "woken")
	do(t, p.GoOn())
	same(t, "told to go on", w.told, "woken")
}

func TestTheOperatorsOwnWordPassesForOneTurn(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("asked", agentstate.Idle, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.Passes("asked")
	p.Heard("asked", agentstate.Report{Event: agentstate.Prompted})
	w.sessions[0].Status.State = agentstate.Working
	p.look()
	same(t, "interrupted in the Operator's turn", w.interrupted)
	p.Heard("asked", agentstate.Report{Event: agentstate.Finished})
	p.Heard("asked", agentstate.Report{Event: agentstate.Prompted, Woken: true})
	p.look()
	same(t, "interrupted in the next turn", w.interrupted, "asked")
}

func TestTheOperatorsOwnWordPassesWhenTheTitleComesBeforeTheReport(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("asked", agentstate.Working, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.look()
	same(t, "stopped by the pause", w.interrupted, "asked")
	w.sessions[0].Status.State = agentstate.Idle
	p.look()
	w.at = w.at.Add(time.Minute)
	w.sessions[0].Status.State = agentstate.Working
	p.look()
	w.at = w.at.Add(hearsWithin - time.Second)
	p.look()
	p.Passes("asked")
	p.Heard("asked", agentstate.Report{Event: agentstate.Prompted})
	w.at = w.at.Add(time.Hour)
	p.look()
	same(t, "still only stopped once", w.interrupted, "asked")
}

func TestAPromptFromTheWindowPassesForOneTurn(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("asked", agentstate.Working, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	p.Passes("asked")
	do(t, p.All())
	if !p.Holds() {
		t.Error("the pause does not hold")
	}
	p.Passes("asked")
	p.Heard("asked", agentstate.Report{Event: agentstate.Prompted, Woken: true})
	p.look()
	same(t, "the woken turn is stopped", w.interrupted, "asked")
	w.at = w.at.Add(time.Minute)
	p.Heard("asked", agentstate.Report{Event: agentstate.Prompted})
	p.look()
	same(t, "the Operator's turn goes on", w.interrupted, "asked")
	p.Heard("asked", agentstate.Report{Event: agentstate.Finished})
	p.Heard("asked", agentstate.Report{Event: agentstate.Prompted})
	p.look()
	same(t, "the turn after it is stopped", w.interrupted, "asked", "asked")
	do(t, p.GoOn())
	if p.Holds() {
		t.Error("the pause holds after Go on")
	}
}

func TestACommandOfTheOperatorsPassesAndTheSessionStaysPaused(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("moves", agentstate.Working, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.look()
	p.Heard("moves", agentstate.Report{Event: agentstate.Finished})
	handsOff := func() {
		w.at = w.at.Add(time.Minute)
		w.sessions[0].Status.State = agentstate.Working
		p.Heard("moves", agentstate.Report{Event: agentstate.Prompted, Woken: true, ByCommand: true})
		p.look()
	}
	p.Passes("moves")
	handsOff()
	same(t, "the handoff that the Operator typed goes on", w.interrupted, "moves")
	p.Heard("moves", agentstate.Report{Event: agentstate.Finished})
	p.Heard("moves", agentstate.Report{Event: agentstate.Renewed, Agent: "next"})
	w.sessions[0].Status.State = agentstate.Idle
	p.look()
	same(t, "it stays paused", p.State().Stopped, "moves")
	handsOff()
	same(t, "a handoff without the Operator's word is stopped", w.interrupted, "moves", "moves")
	do(t, p.GoOn())
	same(t, "told to go on", w.told, "moves")
}

func TestAHandoffFromRestIsStoppedAndNotToldToGoOn(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("handsOff", agentstate.Working, ""), agent("rested", agentstate.Idle, ""), agent("worked", agentstate.Working, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	handoff := agentstate.Report{Event: agentstate.Prompted, Woken: true, FromRest: true}
	p.Heard("handsOff", handoff)
	do(t, p.All())
	p.look()
	same(t, "stopped as the pause began", w.interrupted, "handsOff", "worked")
	for i := range w.sessions {
		p.Heard(w.sessions[i].ID, agentstate.Report{Event: agentstate.Finished})
		w.sessions[i].Status.State = agentstate.Idle
	}
	p.look()

	w.at = w.at.Add(time.Hour)
	for _, i := range []int{1, 2} {
		p.Heard(w.sessions[i].ID, handoff)
		w.sessions[i].Status.State = agentstate.Working
	}
	p.look()
	same(t, "stopped later", w.interrupted, "handsOff", "worked", "rested", "worked")
	same(t, "paused", p.State().Stopped, "worked")
	do(t, p.GoOn())
	same(t, "told to go on", w.told, "worked")
}

func TestWorkAfterAHandoffFromRestIsToldToGoOn(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("before", agentstate.Working, ""), agent("within", agentstate.Idle, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	handoff := agentstate.Report{Event: agentstate.Prompted, Woken: true, FromRest: true}
	p.Heard("before", handoff)
	p.Heard("before", agentstate.Report{Event: agentstate.Finished})
	do(t, p.All())
	p.Heard("within", handoff)
	w.sessions[1].Status.State = agentstate.Working
	p.look()
	p.Heard("within", agentstate.Report{Event: agentstate.Finished})
	p.Heard("within", agentstate.Report{Event: agentstate.Prompted, Woken: true})
	p.look()
	same(t, "interrupted", w.interrupted, "before", "within", "within")
	do(t, p.GoOn())
	same(t, "told to go on", w.told, "before", "within")
}

func TestAPromptThatTheProgramPlannedIsNotTheOperators(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("a", agentstate.Idle, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	planned := agentstate.Report{Event: agentstate.Prompted, Prompt: "look at the build"}
	begins := func() {
		w.sessions[0].Status.State = agentstate.Working
		p.Heard("a", planned)
		p.look()
	}
	begins()
	same(t, "a wakeup", w.interrupted, "a")
	p.Passes("a")
	w.at = w.at.Add(wordWithin + time.Second)
	begins()
	same(t, "a wakeup long after an Enter that sent nothing", w.interrupted, "a", "a")
	p.Passes("a")
	begins()
	p.Passes("a")
	w.at = w.at.Add(time.Hour)
	p.Heard("a", agentstate.Report{Event: agentstate.Finished})
	begins()
	same(t, "the Operator's prompt, and one that waited for its end", w.interrupted, "a", "a")
}

func TestSubagentsAreStoppedOnceNoneRunsACommand(t *testing.T) {
	rests := agent("rests", agentstate.Working, "")
	rests.Status.Rests = true
	rests.Subagents = []agentwork.Subagent{{ID: "old", Ended: time.Unix(1, 0), Tool: &agentwork.Tool{Name: "Bash"}}, {ID: "a", Tool: &agentwork.Tool{Name: "Bash"}}, {ID: "b"}}
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{rests}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.look()
	same(t, "stopped while one runs a command", w.subsStopped)
	w.sessions[0].Subagents[1].Tool = &agentwork.Tool{Name: "Bash", Since: w.at.Add(time.Second)}
	p.look()
	p.look()
	same(t, "stopped after it", w.subsStopped, "rests")
	same(t, "an Esc into a session whose turn is over", w.interrupted)
	for range 2 * mostKeys {
		w.at = w.at.Add(keysAgain)
		p.look()
	}
	same(t, "tried again, and not for ever", w.subsStopped, "rests", "rests", "rests")
	p.Heard("rests", agentstate.Report{Event: agentstate.Prompted, Woken: true})
	w.sessions[0].Status.Rests = false
	p.look()
	p.look()
	same(t, "the turn that their end woke", w.interrupted, "rests")
	same(t, "the keys again before their end was heard", w.subsStopped, "rests", "rests", "rests")
	do(t, p.GoOn())
	same(t, "told to go on", w.told, "rests")
}

func TestOnlyACommandFromBeforeThePauseMayEnd(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("runs", agentstate.Working, "Bash")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	w.at = w.at.Add(time.Minute)
	tool := w.sessions[0].Tool
	tool.Oldest, tool.Since = time.Unix(1000, 0), w.at
	p.look()
	same(t, "while one from before runs beside a new one", w.interrupted)
	tool.Oldest = w.at
	p.look()
	same(t, "once the one from before ended", w.interrupted, "runs")
}

func TestCutOffNowEndsACommandAtOnce(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("runs", agentstate.Working, "Bash"), agent("other", agentstate.Working, "Bash")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	if err := p.Cut("runs"); !errors.Is(err, ErrNotPaused) {
		t.Errorf("a cut with no pause: %v", err)
	}
	do(t, p.All())
	p.look()
	same(t, "before the cut", w.interrupted)
	if err := p.Cut("none"); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("a cut of a session that is not there: %v", err)
	}
	do(t, p.Cut("runs"))
	p.look()
	same(t, "the cut", w.interrupted, "runs")

	p.Passes("runs")
	p.Heard("runs", agentstate.Report{Event: agentstate.Prompted})
	w.at = w.at.Add(time.Minute)
	p.look()
	same(t, "the Operator's own word after the cut", w.interrupted, "runs")
	do(t, p.Cut("runs"))
	p.look()
	same(t, "a cut of the Operator's own turn", w.interrupted, "runs", "runs")
}

func TestCutOffNowEndsTheCommandOfASubagent(t *testing.T) {
	rests := agent("rests", agentstate.Working, "")
	rests.Status.Rests = true
	rests.Subagents = []agentwork.Subagent{{ID: "a", Tool: &agentwork.Tool{Name: "Bash"}}}
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{rests}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.look()
	same(t, "before the cut", w.subsStopped)
	do(t, p.Cut("rests"))
	p.look()
	same(t, "the cut", w.subsStopped, "rests")
	same(t, "an Esc into a session at rest", w.interrupted)
}

func TestAnAgentThatWaitsForItsSubagentIsStoppedWithIt(t *testing.T) {
	waits := agent("waits", agentstate.Working, startsSubagent)
	waits.Subagents = []agentwork.Subagent{{ID: "a", Tool: &agentwork.Tool{Name: "Bash"}}}
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{waits}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.look()
	same(t, "an Esc while the subagent runs a command", w.interrupted)
	w.sessions[0].Subagents[0].Tool = nil
	p.look()
	same(t, "an Esc after it", w.interrupted, "waits")
	p.look()
	same(t, "keys right behind the Esc, which would make one key of both", w.subsStopped)
	w.at = w.at.Add(escAlone)
	p.look()
	same(t, "the keys for a subagent that runs on", w.subsStopped, "waits")
	w.at = w.at.Add(stopAgain)
	p.look()
	same(t, "one Esc is enough while subagents run", w.interrupted, "waits")
}

func TestATurnThatNoReportTellsOfIsStoppedLater(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("a", agentstate.Idle, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	w.sessions[0].Status.State = agentstate.Working
	p.look()
	same(t, "interrupted at once", w.interrupted)
	w.at = w.at.Add(hearsWithin)
	p.look()
	same(t, "interrupted later", w.interrupted, "a")
}

func TestATurnThatEndsByItselfIsNotToldToGoOn(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("ends", agentstate.Working, "Bash")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.Heard("ends", agentstate.Report{Event: agentstate.Finished})
	w.sessions[0] = agent("ends", agentstate.Idle, "")
	do(t, p.GoOn())
	same(t, "told to go on", w.told)
}

func TestAnAgentThatDoesNotStopIsStoppedAgain(t *testing.T) {
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("a", agentstate.Working, "")}}
	p := w.open(t, filepath.Join(t.TempDir(), "pause.json"))
	do(t, p.All())
	p.look()
	p.look()
	same(t, "interrupted at once", w.interrupted, "a")
	w.at = w.at.Add(stopAgain)
	p.look()
	same(t, "interrupted again", w.interrupted, "a", "a")
}

func TestTheOperatorsTurnStaysTheirsForTheNextCore(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pause.json")
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("asked", agentstate.Idle, "")}}
	p := w.open(t, file)
	do(t, p.All())
	p.Passes("asked")
	p.Heard("asked", agentstate.Report{Event: agentstate.Prompted})
	w.sessions[0].Status.State = agentstate.Working
	next := w.open(t, file)
	next.look()
	w.at = w.at.Add(time.Hour)
	next.look()
	same(t, "interrupted by the next core", w.interrupted)
	next.Heard("asked", agentstate.Report{Event: agentstate.Finished})
	third := w.open(t, file)
	third.look()
	w.at = w.at.Add(hearsWithin)
	third.look()
	same(t, "a turn after it", w.interrupted, "asked")
}

func TestThePauseOutlivesTheCore(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pause.json")
	w := &world{at: time.Unix(1000, 0), sessions: []session.Info{agent("runs", agentstate.Working, "Bash"), agent("gone", agentstate.Working, "")}}
	do(t, w.open(t, file).All())
	w.sessions = []session.Info{agent("runs", agentstate.Idle, "")}
	next := w.open(t, file)
	s := next.State()
	if s == nil || !s.Since.Equal(w.at) {
		t.Fatalf("the next core has the pause %+v", s)
	}
	same(t, "stopped before the restart", s.Stopped, "gone", "runs")
	do(t, next.GoOn())
	same(t, "told to go on", w.told, "runs")
	if w.open(t, file).State() != nil {
		t.Error("a third core still has the pause")
	}
}
