package proposal

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

const fakeEnv = "PROPOSAL_FAKE_CLAUDE"

func TestMain(m *testing.M) {
	dir := os.Getenv(fakeEnv)
	if dir == "" {
		os.Exit(m.Run())
	}
	asked, _ := io.ReadAll(os.Stdin)
	f, err := os.OpenFile(filepath.Join(dir, "asked"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		os.Exit(3)
	}
	_, _ = f.Write(append(asked, '\n'))
	_ = f.Close()
	says, _ := os.ReadFile(filepath.Join(dir, "says"))
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"type": "result", "subtype": "success", "result": string(says)})
	os.Exit(0)
}

const (
	mail    = "Mail on staging gets lost since yesterday, can you look into why that is and what we can do"
	checks  = "The checks of each pull request take far too long, I want a way of work in which they are faster"
	another = "the mail / the checks\n+ Faster checks"
	same    = "the mail / the mail\n="
)

type world struct {
	*testing.T
	*Offers
	dir string

	mu       sync.Mutex
	sessions []session.Info
	off      bool
	limits   *agentwork.Limits
}

func newWorld(t *testing.T) *world {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	w := &world{T: t, dir: t.TempDir(), sessions: []session.Info{
		{ID: "t", KalfaAgent: "harbor", KalfaRole: kalfa.RoleMain},
		{ID: "w", KalfaAgent: "harbor", KalfaRole: kalfa.RoleWorker},
	}}
	w.Offers = New(Options{
		Sessions: func() []session.Info { w.mu.Lock(); defer w.mu.Unlock(); return w.sessions },
		On:       func() bool { w.mu.Lock(); defer w.mu.Unlock(); return !w.off },
		Limits:   func() *agentwork.Limits { w.mu.Lock(); defer w.mu.Unlock(); return w.limits },
		Program:  exe, Env: append(os.Environ(), fakeEnv+"="+w.dir), Dir: filepath.Join(w.dir, "runs"),
		OnChange: func() {},
	})
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { defer close(ended); w.Offers.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-ended })
	return w
}

func (w *world) says(answer string) {
	w.Helper()
	if err := os.WriteFile(filepath.Join(w.dir, "says"), []byte(answer), 0o600); err != nil {
		w.Fatal(err)
	}
}

func (w *world) asked() []question {
	b, _ := os.ReadFile(filepath.Join(w.dir, "asked"))
	var out []question
	for line := range strings.Lines(string(b)) {
		var q question
		if json.Unmarshal([]byte(line), &q) == nil {
			out = append(out, q)
		}
	}
	return out
}

func (w *world) types(id, words string) {
	w.Heard(id, agentstate.Report{Event: agentstate.Prompted, Prompt: words}, true)
}

func (w *world) answers(id, text string) {
	w.Heard(id, agentstate.Report{Event: agentstate.Finished, Text: text}, false)
}

func (w *world) judges(id, words, answer string) {
	w.Helper()
	w.says(answer)
	w.types(id, words)
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		w.Offers.mu.Lock()
		judged := w.talks[id].judged
		w.Offers.mu.Unlock()
		if judged {
			return
		}
		if time.Now().After(end) {
			w.Fatal("the prompt was not judged in 20 s")
		}
	}
}

func (w *world) offers(id, want string) {
	w.Helper()
	if got := w.Open()[id].Name; got != want {
		w.Fatalf("%s is offered %q, want %q", id, got, want)
	}
}

func (w *world) begins() {
	w.Helper()
	w.judges("t", mail, same)
	w.answers("t", "Nine mails wait in the queue.")
	w.judges("t", checks, another)
	w.offers("t", "Faster checks")
}

func TestAnotherSubjectIsOfferedAThread(t *testing.T) {
	w := newWorld(t)
	w.begins()
	asked := w.asked()
	if len(asked) != 1 {
		t.Fatalf("%d runs: the first prompt of a thread opens nothing", len(asked))
	}
	if q := asked[0]; q.Before[0] != mail || q.Agent != "Nine mails wait in the queue." || q.Prompt != checks {
		t.Errorf("the run got %+v", q)
	}
	if !w.Holds("t") {
		t.Error("the thread is named by words that may leave it")
	}
}

func TestAnOfferEnds(t *testing.T) {
	for name, ends := range map[string]func(*world){
		"with the next words":         func(w *world) { w.types("t", "yes, do that") },
		"when the Operator leaves it": func(w *world) { w.Leave("t") },
		"with another conversation":   func(w *world) { w.Heard("t", agentstate.Report{Event: agentstate.Started, Agent: "b"}, false) },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.Heard("t", agentstate.Report{Event: agentstate.Started, Agent: "a"}, false)
			w.begins()
			ends(w)
			w.offers("t", "")
			if w.Holds("t") {
				t.Error("the name of the thread still waits")
			}
		})
	}
}

func TestAnOfferStandsWhileTheAgentGoesOn(t *testing.T) {
	w := newWorld(t)
	w.Heard("t", agentstate.Report{Event: agentstate.Started, Agent: "a"}, false)
	w.begins()
	w.answers("t", "The checks run one after the other.")
	w.Heard("t", agentstate.Report{Event: agentstate.Prompted, Prompt: "a result"}, false)
	w.Heard("t", agentstate.Report{Event: agentstate.Started, Agent: "a"}, false)
	w.offers("t", "Faster checks")
}

func TestATakenOfferSaysWhetherItsTurnRuns(t *testing.T) {
	w := newWorld(t)
	w.begins()
	taken, ok := w.Take("t")
	if !ok || taken.Words != checks || !w.Runs("t", taken) {
		t.Fatalf("taken %+v, %v", taken, ok)
	}
	if _, twice := w.Take("t"); twice {
		t.Error("one offer was taken twice")
	}
	w.Back("t", taken)
	w.offers("t", "Faster checks")
	taken, _ = w.Take("t")
	w.answers("t", "Done.")
	if w.Runs("t", taken) {
		t.Error("a turn that ended still runs")
	}
}

func TestWhatIsNotJudged(t *testing.T) {
	for name, c := range map[string]struct {
		id, words string
		first     func(*world)
	}{
		"a few words":          {id: "t", words: "yes, start the worker"},
		"a worker":             {id: "w", words: checks},
		"the same words again": {id: "t", words: mail},
		"a picture":            {id: "t", words: checks + " [Image #1]"},
		"words that were cut":  {id: "t", words: strings.Repeat(checks+" ", 60)},
		"while it is off":      {id: "t", words: checks, first: func(w *world) { w.off = true }},
		"near a limit":         {id: "t", words: checks, first: func(w *world) { w.limits = &agentwork.Limits{FiveHour: &agentwork.Window{Percent: 96}} }},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.judges(c.id, mail, same)
			if c.first != nil {
				w.mu.Lock()
				c.first(w)
				w.mu.Unlock()
			}
			w.judges(c.id, c.words, another)
			w.offers(c.id, "")
			if n := len(w.asked()); n != 0 {
				t.Errorf("%d runs", n)
			}
		})
	}
}

func TestAThreadWithANameHasASubject(t *testing.T) {
	w := newWorld(t)
	w.sessions[0].WorkName = "Lost mail"
	w.judges("t", checks, another)
	w.offers("t", "Faster checks")
	if got := w.asked()[0].Subject; got != "Lost mail" {
		t.Errorf("the subject was %q", got)
	}
}

func TestNameIn(t *testing.T) {
	for answer, want := range map[string]struct {
		name string
		ok   bool
	}{
		"mail / mail\n=":                     {"", true},
		"mail / checks\n+ Faster checks\n":   {"Faster checks", true},
		"mail / checks\n+ \"Faster checks\"": {"Faster checks", true},
		"The prompt is about the checks.":    {"", false},
		"mail / checks\n+":                   {"", false},
		"+ " + strings.Repeat("long ", 20):   {"", false},
	} {
		if name, ok := nameIn(answer); name != want.name || ok != want.ok {
			t.Errorf("%q: %q, %v", answer, name, ok)
		}
	}
}
