package overview

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/past"
	"github.com/stevetosak/booster/internal/project"
)

// The work of a past session: its Agent, its Project, its Task and its thread,
// by what was kept at its end and by what kalfa says.

// worktreesEnd ends the folder in which kalfa makes the worktrees of a
// repository, beside its main checkout: "<main checkout>.worktrees/<name>".
const worktreesEnd = ".worktrees"

// past joins a session that ended with its Agent, its Task, with the place of
// that one's Project, and its thread.
func (k known) past(one past.Session) (PastSession, int, *kalfa.Task) {
	s := PastSession{
		ID: one.ID, Kind: one.Kind, Dir: one.Dir, Role: one.KalfaRole, StartedBy: one.StartedBy, Started: one.Started, Ended: one.Ended,
		Project: one.Project, Branch: one.Branch, Brief: one.Brief, Verdict: one.Verdict, Result: one.Result, Agent: one.KalfaAgent,
	}
	i := k.pastProject(one)
	if i >= 0 {
		s.Project = k.projects[i].Name // it may have another name by now
		if a, ok := ownerOf(k.projects[i], k.agents.agents); ok && s.Agent == "" {
			s.Agent = a.Name
		}
	}
	at, task := k.pastTask(one)
	if task != nil {
		s.Task = &PastTask{ID: task.ID, Goal: task.Goal, Status: task.Status, thread: task.Thread}
		s.Branch = cmp.Or(s.Branch, task.Branch)
	}
	if r := k.threadOf(one); r != nil {
		s.Thread = &PastThread{ID: r.ID, Summary: r.Summary, From: r.From.Agent, To: r.To, Status: r.Status}
	}
	switch {
	case one.Name != "" || one.WorkName != "":
		s.Label = cmp.Or(one.Name, one.WorkName)
	case task != nil && one.KalfaRole != "":
		s.Label = task.Name()
	case s.Thread != nil:
		s.Label = s.Thread.Summary
	case one.Title != "":
		s.Label = one.Title
	default:
		s.Label = one.Dir[strings.LastIndexByte(one.Dir, '/')+1:]
	}
	return s, at, task
}

// pastProject is the place of the Project that a past session worked in; -1 for
// none. The worktree of a session that says nothing of it may be gone.
func (k known) pastProject(one past.Session) int {
	if one.Desk {
		return -1
	}
	if i := projectNamed(one.Project, k.projects); one.Project != "" && i >= 0 {
		return i
	}
	if i, _ := project.Locate(one.Dir, k.projects); i >= 0 {
		return i
	}
	if i, _ := k.madeWorktree(one.Dir); i >= 0 {
		return i
	}
	return slices.IndexFunc(k.projects, func(p project.Detail) bool { return one.Repository != "" && repositoryOf(p) == one.Repository })
}

// madeWorktree finds the Project of a worktree that kalfa made beside its main
// checkout, by the folder's path alone, and the worktree's name.
func (k known) madeWorktree(dir string) (int, string) {
	for i, p := range k.projects {
		if rest, ok := strings.CutPrefix(dir, p.Dir+worktreesEnd+"/"); ok {
			name, _, _ := strings.Cut(rest, "/")
			return i, name
		}
	}
	return -1, ""
}

// pastTask is the Task of a past session, with the place of its Project: the one
// whose id was kept, else the one that names the session, else a worker's by its
// branch.
func (k known) pastTask(one past.Session) (int, *kalfa.Task) {
	if one.Task != "" {
		return k.lastTask(one, func(t kalfa.Task) bool { return t.ID == one.Task })
	}
	if i, t := k.lastTask(one, func(t kalfa.Task) bool { return is(t.Session, one.ID) }); t != nil {
		return i, t
	}
	if isOwn := k.onBranchOf(one); isOwn != nil {
		return k.lastTask(one, isOwn)
	}
	return -1, nil
}

// onBranchOf tells the Tasks of the branch that a worker had, by its name or by
// the folder that kalfa named after it; nil where the branch says nothing of the
// session's work, as that of the main checkout does not.
func (k known) onBranchOf(one past.Session) func(kalfa.Task) bool {
	if one.KalfaRole != kalfa.RoleWorker {
		return nil
	}
	if i, j := project.Locate(one.Dir, k.projects); i >= 0 && !worksOnBranch(one.KalfaRole, j) {
		return nil
	}
	if one.Branch != "" {
		return func(t kalfa.Task) bool { return t.Branch == one.Branch }
	}
	if _, name := k.madeWorktree(one.Dir); name != "" {
		return func(t kalfa.Task) bool { return t.Branch != "" && strings.ReplaceAll(t.Branch, "/", "-") == name }
	}
	return nil
}

// lastTask is the last Task of a kind that began before a past session ended,
// since the name of a branch or of a Task can come again. Where the
// session's repository is not known or is no Project, it looks in those of its Agent. Two
// of them can have a Task with the same id, and then it is the one that names the session
// or has its branch, else none.
func (k known) lastTask(one past.Session, isOwn func(kalfa.Task) bool) (int, *kalfa.Task) {
	if at := k.pastProject(one); at >= 0 {
		if t := lastBefore(one.Ended, k.work[at].all, isOwn); t != nil {
			return at, t
		}
		return -1, nil
	}
	found := map[int]*kalfa.Task{}
	for i, w := range k.work {
		if a, ok := ownerOf(k.projects[i], k.agents.agents); !ok || a.Name != one.KalfaAgent {
			continue
		}
		if t := lastBefore(one.Ended, w.all, isOwn); t != nil {
			found[i] = t
		}
	}
	namesIt := func(t kalfa.Task) bool { return is(t.Session, one.ID) }
	signs := []func(kalfa.Task) bool{
		func(kalfa.Task) bool { return true },
		namesIt,
		func(t kalfa.Task) bool { return one.Branch != "" && t.Branch == one.Branch },
	}
	if one.Repository != "" {
		signs = []func(kalfa.Task) bool{namesIt} // any other Task here is of another repository
	}
	for _, isCertain := range signs {
		if i, ok := onlyOne(found, isCertain); ok {
			return i, found[i]
		}
	}
	return -1, nil
}

func lastBefore(end time.Time, tasks []kalfa.Task, isOwn func(kalfa.Task) bool) *kalfa.Task {
	var last *kalfa.Task
	for _, t := range tasks {
		if isOwn(t) && !t.StartedMoment().After(end) && (last == nil || t.StartedMoment().After(last.StartedMoment())) {
			last = &t
		}
	}
	return last
}

// onlyOne is the place of the one Task that is certain; ok is false for none and for
// several.
func onlyOne(tasks map[int]*kalfa.Task, isCertain func(kalfa.Task) bool) (at int, ok bool) {
	for i, t := range tasks {
		if !isCertain(*t) {
			continue
		}
		if ok {
			return -1, false
		}
		at, ok = i, true
	}
	return at, ok
}

// threadOf is the thread that kalfa started a request session for.
func (k known) threadOf(one past.Session) *kalfa.Request {
	if one.KalfaRole != kalfa.RoleRequest {
		return nil
	}
	for _, r := range slices.Concat(k.agents.threads, k.agents.finished) {
		if is(r.Taker, one.ID) || r.Sessions != nil && (is(r.Sessions.Receiver, one.ID) || is(r.Sessions.Asker, one.ID)) {
			return &r
		}
	}
	return nil
}
