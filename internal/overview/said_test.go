package overview

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

// TestNewsOfKalfaIsCountedAndInTheKnownTree: a sign has one part read, and the known
// tree has it at once, with no other run of kalfa.
func TestNewsOfKalfaIsCountedAndInTheKnownTree(t *testing.T) {
	w := treeWorld(of("w", kalfa.RoleWorker, ""))
	w.settle, w.gap = time.Millisecond, time.Millisecond
	w.viewUntilTheTasksAreKept(t)
	readAgents, readTasks := make(chan struct{}, 8), make(chan struct{}, 8)
	w.src.OnAgents, w.src.OnTasks = func() { readAgents <- struct{}{} }, func() { readTasks <- struct{}{} }
	wait := func(read <-chan struct{}) {
		t.Helper()
		select {
		case <-read:
		case <-time.After(5 * time.Second):
			t.Fatal("no read")
		}
	}
	threads := func() (out []string) {
		for _, g := range w.KnownTree(false).Agents {
			for _, r := range g.Threads {
				out = append(out, r.ID)
			}
		}
		return out
	}
	said, had := w.Said(), threads()

	w.now = w.now.Add(time.Second)
	w.ThreadsChanged()
	wait(readAgents)
	if n := w.Said(); n != said {
		t.Errorf("the same answer moved the count from %d to %d", said, n)
	}

	w.now = w.now.Add(time.Second)
	w.kalfa.requests = append(slices.Clone(w.kalfa.requests), kalfa.Request{ID: "new", To: w.kalfa.agents[0].Name, Status: "open"})
	w.ThreadsChanged()
	wait(readAgents)
	if got := threads(); w.Said() == said || len(got) != len(had)+1 || !slices.Contains(got, "new") {
		t.Errorf("after a request: count %d of %d, threads %q", w.Said(), said, got)
	}

	said = w.Said()
	w.now = w.now.Add(time.Second)
	w.kalfa.errs = map[string]error{"requests /home/op": errors.New("locked"), "agents /home/op": errors.New("locked")}
	w.ThreadsChanged()
	wait(readAgents)
	if got := threads(); w.Said() != said || !slices.Contains(got, "new") {
		t.Errorf("a kalfa that does not answer: count %d of %d, threads %q", w.Said(), said, got)
	}

	w.now = w.now.Add(time.Second)
	p := w.projects[0]
	w.kalfa.tasks = map[string][]kalfa.Task{p.Dir: {{ID: "fresh", Status: "open"}}}
	w.Changed(p.Name)
	wait(readTasks)
	if w.Said() == said {
		t.Error("a new Task did not move the count")
	}
	w.mu.Lock()
	tasks := w.newest(*w.last).work[0].tasks
	w.mu.Unlock()
	if len(tasks) != 1 || tasks[0].ID != "fresh" {
		t.Errorf("the known Tasks: %+v", tasks)
	}
}
