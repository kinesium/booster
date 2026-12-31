package agentwork

import (
	"slices"
	"time"
)

// Tool is a tool that the session's own agent runs.
type Tool struct {
	Name string `json:"name"` // as the agent names it: Bash, mcp__drive__search
	// Detail says what the tool works on: a command, a file, a question.
	Detail string    `json:"detail,omitempty"`
	Since  time.Time `json:"since"`
	// Oldest is when the first of several that run at once began; none for one.
	Oldest time.Time `json:"oldest,omitzero"`
}

// Began is when the first of the tools that run now began.
func (t Tool) Began() time.Time {
	if t.Oldest.IsZero() {
		return t.Since
	}
	return t.Oldest
}

// ToolReport is the start or the end of a tool. An end with no id ends every
// tool, as the end of the agent's turn does.
type ToolReport struct {
	Event  Event  `json:"event"` // Started or Ended
	ID     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Detail string `json:"detail,omitempty"` // also of an end, where the agent says it again
	// By is the subagent whose tool it is; none for the agent's own.
	By string `json:"by,omitempty"`
}

// tools are the tools that run now. Each report comes from a process of its
// own, so the end of a short tool can arrive before its start.
type tools struct {
	running []runningTool // the first started first
	ended   []string      // the ids whose end came and whose start did not
}

type runningTool struct {
	id string
	Tool
}

// take takes one report, and says whether the running tools changed.
func (t *tools) take(r ToolReport, now time.Time) bool {
	at := slices.IndexFunc(t.running, func(x runningTool) bool { return x.id == r.ID })
	switch {
	case r.ID == "":
		changed := len(t.running) > 0
		*t = tools{}
		return changed
	case r.Event == Ended && at < 0:
		t.ended = append(t.ended, r.ID)
		return false
	case r.Event == Ended:
		t.running = slices.Delete(t.running, at, at+1)
		return true
	case at >= 0:
		return false
	}
	if i := slices.Index(t.ended, r.ID); i >= 0 {
		t.ended = slices.Delete(t.ended, i, i+1)
		return false
	}
	t.running = append(t.running, runningTool{r.ID, Tool{Name: oneLine(r.Name), Detail: oneLine(r.Detail), Since: now}})
	return true
}

// last is the running tool that started last; nil when none runs.
func (t *tools) last() *Tool {
	if len(t.running) == 0 {
		return nil
	}
	tool := t.running[len(t.running)-1].Tool
	if len(t.running) > 1 {
		tool.Oldest = t.running[0].Since
	}
	return &tool
}

// HeldTools are the tools that run now, for the core that takes the place of
// this one while the agent's program runs on.
type HeldTools struct {
	Running []HeldTool `json:"running,omitempty"`
	Ended   []string   `json:"ended,omitempty"` // the ids whose end came and whose start did not
}

// HeldTool is a tool that runs, with the id that its end will name.
type HeldTool struct {
	ID string `json:"id"`
	Tool
}

// Tools gives the tools that run now.
func (l *Log) Tools() HeldTools {
	l.mu.Lock()
	defer l.mu.Unlock()
	held := HeldTools{Ended: slices.Clone(l.tools.ended)}
	for _, t := range l.tools.running {
		held.Running = append(held.Running, HeldTool{t.id, t.Tool})
	}
	return held
}

// GoOn is the Log of a session whose program runs on under another core: what
// ran before still runs.
func GoOn(saved *Saved, held HeldTools) *Log {
	l := newLog(nil, time.Now)
	if saved != nil {
		l.usage, l.subagents, l.files = saved.Usage, slices.Clone(saved.Subagents), slices.Clone(saved.Files)
	}
	l.tools.ended = slices.Clone(held.Ended)
	for _, t := range held.Running {
		l.tools.running = append(l.tools.running, runningTool{t.ID, t.Tool})
	}
	return l
}
