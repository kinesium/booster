package attention

import (
	"maps"

	"github.com/stevetosak/booster/internal/agentstate"
)

// Told is what a Watcher has told, for the core that takes the place of this one:
// nothing is to sound a second time because booster became another build.
type Told struct {
	Agents  map[string]ToldAgent `json:"agents,omitempty"` // by session
	Results []ToldResult         `json:"results,omitempty"`
	Seen    map[string]string    `json:"seen,omitempty"` // by result, the session where it was seen
}

type ToldAgent struct {
	State    agentstate.State `json:"state"`
	Question string           `json:"question,omitempty"`
	Asks     bool             `json:"asks,omitempty"` // its question was told and stands
}

type ToldResult struct {
	About Subject  `json:"about"`
	IDs   []string `json:"ids"`
}

// Told gives what the Watcher has told. What was not due yet is not in it, so the
// next one tells it.
func (w *Watcher) Told() Told {
	w.mu.Lock()
	defer w.mu.Unlock()
	t := Told{Agents: map[string]ToldAgent{}, Seen: maps.Clone(w.results.seen)}
	for id, a := range w.agents {
		if _, waits := w.pending[Subject{Session: id}]; waits {
			t.Agents[id] = ToldAgent{State: agentstate.Working}
			continue
		}
		t.Agents[id] = ToldAgent{State: a.state, Question: a.question, Asks: w.asks[id]}
	}
	for about, ids := range w.results.told {
		if _, waits := w.pending[about]; !waits {
			t.Results = append(t.Results, ToldResult{about, ids})
		}
	}
	return t
}

// GoOn makes a new Watcher know what the one before it told. It must run before
// Run.
func (w *Watcher) GoOn(t Told) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for id, a := range t.Agents {
		w.agents[id] = agent{state: a.State, question: a.Question}
		if a.Asks {
			w.asks[id] = true
		}
	}
	for _, r := range t.Results {
		w.results.told[r.About] = r.IDs
	}
	maps.Copy(w.results.seen, t.Seen)
}
