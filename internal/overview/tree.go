package overview

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

// Tree is the Agents tree: kalfa's Agents, each with its sessions by who
// started what, and last the sessions that no Agent owns, in a Project or in
// none. It names a session by its id; the feed has what each one does, and whether
// its work is over (see package over), so that it has a place here and no row.
// Shells are not in it: they are the Operator's own and do no Agent's work.
type Tree struct {
	Agents  []Group `json:"agents"`  // in the Operator's order, and the registry's for those they never placed
	Folders []Node  `json:"folders"` // the first started first, as in every list of nodes
	// Activity is what the sessions that no Agent owns did.
	Activity []Event `json:"activity"`
	Reading
}

// Group is one Agent with its sessions. Each session is in one place only.
type Group struct {
	Name    string   `json:"name"`
	Store   string   `json:"store,omitempty"`
	Systems []string `json:"systems"`
	// Autonomous is as in kalfa.Agent.
	Autonomous *bool    `json:"autonomous,omitempty"`
	Replies    []string `json:"replies,omitempty"`
	// Main is the id of the Agent's first thread; none when none lives.
	Main string `json:"main,omitempty"`
	// Mains are the ids of all its threads, the first started first.
	Mains []string `json:"mains"`
	// Workers are the sessions that a thread started, and the workers whose
	// starter is not in this group.
	Workers []Node `json:"workers"`
	// Orchestrators are the Agent's orchestrators, whoever started them.
	Orchestrators []Orchestrator `json:"orchestrators"`
	// Threads are the live request threads the Agent received, as kalfa lists
	// them.
	Threads []Thread `json:"threads"`
	// Yours are the sessions the Operator started themselves.
	Yours []Node `json:"yours"`
	// Hidden is the Operator's choice, and changes nothing of what its sessions do.
	Hidden       bool         `json:"hidden,omitempty"`
	Repositories []Repository `json:"repositories"` // the Store first
	// Activity is what its sessions did, the newest first.
	Activity []Event `json:"activity"`
	// Past are its last past sessions, when they were asked for; nil when it has
	// none.
	Past *Recent `json:"past,omitempty"`
}

// Node is one session and the sessions it started.
type Node struct {
	ID   string `json:"id"`
	Role string `json:"role,omitempty"`
	// Task is the Task that names the session, else the one of the branch in its
	// checkout: an open one, and for a worker also the one it closed.
	Task *kalfa.Task `json:"task,omitempty"`
	// Thread is the thread of a request session that works for the asking
	// side, since a thread shows only under the Agent that received it.
	Thread  string `json:"thread,omitempty"`
	Started []Node `json:"started"`
}

// Orchestrator is an orchestrator session with the parts of its work: the
// workers it started, and the live request threads it sent, by their ids. Each
// thread stands under the Agent that received it.
type Orchestrator struct {
	Node
	Sent []string `json:"sent"`
}

// Thread is a request thread with the sessions that work on it.
type Thread struct {
	kalfa.Request
	// Session is the id of the live session on the thread: its request
	// session, or the one that took it.
	Session string `json:"session,omitempty"`
	Workers []Node `json:"workers"`
}

// Repository is one repository of an Agent.
type Repository struct {
	Key string `json:"key"`
	// Project and Dir are its Project and main checkout in booster; none for
	// a repository that booster does not have.
	Project string `json:"project,omitempty"`
	Dir     string `json:"dir,omitempty"`
}

// Tree is the Agents tree now; force reads kalfa again, as for View, and recent
// asks for the last past sessions of each Agent too.
func (o *Overview) Tree(ctx context.Context, force, recent bool) (Tree, error) {
	k, err := o.read(ctx, force)
	if err != nil {
		return Tree{}, err
	}
	return o.treeOf(k, recent), nil
}

// KnownTree is the Agents tree with the sessions as they are now and all else as
// kalfa said it last, however long ago. It waits for no kalfa, so a window that
// starts, or that hears of news (see Said), has a tree at once; there is none before
// the first answer.
func (o *Overview) KnownTree(recent bool) *Tree {
	o.mu.Lock()
	if o.last == nil {
		o.mu.Unlock()
		return nil
	}
	k := o.newest(*o.last)
	o.mu.Unlock()
	t := o.treeOf(k, recent)
	return &t
}

func (o *Overview) treeOf(k known, recent bool) Tree {
	live := o.src.Sessions()
	p := placed(k, live)
	t := p.tree(newHistorian(p, live, o.src.Activity).events(o.now()))
	if recent {
		past := o.recent(p)
		for i := range t.Agents {
			t.Agents[i].Past = past[i]
		}
	}
	return o.arranged(t)
}

// arranged has the Agents in the Operator's order. With a fault in it they stand in
// that of the registry, none is hidden, and the tree says why.
func (o *Overview) arranged(t Tree) Tree {
	if o.src.Arranged == nil {
		return t
	}
	a, err := o.src.Arranged()
	if err != nil {
		t.Errors = append(slices.Clone(t.Errors), fmt.Sprintf("the order of the Agents cannot be read: %v", err))
		return t
	}
	for i := range t.Agents {
		t.Agents[i].Hidden = a.Hides(t.Agents[i].Name)
	}
	slices.SortStableFunc(t.Agents, func(x, y Group) int { return cmp.Compare(a.Place(x.Name), a.Place(y.Name)) })
	return t
}

// spot is a list of the tree: one of an Agent's, the Folders, or the sessions
// that another one started.
type spot struct {
	agent int // noAgent for the Folders and for a session's own list
	list  listName
	id    string // the thread's, or the starter's
}

type listName int

const (
	workers listName = iota
	orchestrators
	onThread
	yours
	folders
	startedBy
)

const noAgent = -1

// placed has all the live sessions in their places.
func placed(k known, all []session.Info) *placer {
	p := newPlacer(k, all)
	for _, s := range p.sessions {
		p.place(s)
	}
	return p
}

// tree is the tree of the placed sessions, with what each Agent's did.
func (p *placer) tree(did map[int][]Event) Tree {
	k := p.known
	t := Tree{Agents: make([]Group, 0, len(k.agents.agents)), Folders: p.nodes(spot{noAgent, folders, ""}), Activity: list(did[noAgent]), Reading: k.agents.Reading.lists()}
	// Each read has an age of its own, and the tree is as old as the oldest.
	for _, w := range k.work {
		if w.ReadAt.Before(t.ReadAt) {
			t.ReadAt = w.ReadAt
		}
	}
	for i, a := range k.agents.agents {
		g := Group{
			Name: a.Name, Store: a.Store, Systems: list(a.Systems), Autonomous: a.Autonomous, Replies: a.Replies, Main: p.main(i), Mains: list(p.mains[i]),
			Workers: p.nodes(spot{i, workers, ""}), Orchestrators: []Orchestrator{}, Threads: []Thread{}, Yours: p.nodes(spot{i, yours, ""}), Repositories: []Repository{}, Activity: list(did[i]),
		}
		for _, n := range p.nodes(spot{i, orchestrators, ""}) {
			g.Orchestrators = append(g.Orchestrators, Orchestrator{Node: n, Sent: list(p.sent[n.ID])})
		}
		for _, r := range p.received[i] {
			g.Threads = append(g.Threads, Thread{Request: r, Session: p.onThread[r.ID], Workers: p.nodes(spot{i, onThread, r.ID})})
		}
		for _, key := range a.Repositories {
			r := Repository{Key: key}
			if at, ok := project.WithKey(key, k.projects); ok {
				r.Project, r.Dir = at.Name, at.Worktrees[0].Dir
			}
			g.Repositories = append(g.Repositories, r)
		}
		t.Agents = append(t.Agents, g)
	}
	return t
}

// placer puts each session in one list of the tree.
type placer struct {
	known
	owners   owners
	sessions []session.Info          // the live ones that are no shells, the first started first
	live     map[string]session.Info // the same by id
	mains    map[int][]string        // each Agent's threads
	received map[int][]kalfa.Request // each Agent's threads
	sent     map[string][]string     // the threads that each live session sent
	onThread map[string]string       // the session on each thread
	heads    map[string]string       // the thread of each request session that is one
	agent    map[string]int          // the Agent of each session placed so far
	lists    map[spot][]Node         // with no Started yet
}

func newPlacer(k known, all []session.Info) *placer {
	p := &placer{
		known: k, owners: ownersOf(k.agents.agents), live: map[string]session.Info{}, mains: map[int][]string{},
		received: map[int][]kalfa.Request{}, sent: map[string][]string{}, onThread: map[string]string{}, heads: map[string]string{}, agent: map[string]int{}, lists: map[spot][]Node{},
	}
	for _, s := range byStart(all) {
		if s.Kind == session.KindShell {
			continue
		}
		p.sessions = append(p.sessions, s)
		p.live[s.ID] = s
		if i, ok := p.owners.agentOf(s, k.projects); ok && s.KalfaRole == kalfa.RoleMain {
			p.mains[i] = append(p.mains[i], s.ID)
		}
	}
	for _, r := range k.agents.threads {
		i, ok := p.owners.named[r.To]
		if !ok {
			continue
		}
		p.received[i] = append(p.received[i], r)
		if from := r.From.Session; p.isLive(from) {
			p.sent[from.ID] = append(p.sent[from.ID], r.ID)
		}
		// As kalfa finds the session to nudge: the one that took the thread,
		// else the request session it started.
		refs := []*kalfa.HostSession{r.Taker}
		if r.Sessions != nil {
			refs = append(refs, r.Sessions.Receiver)
		}
		for _, ref := range refs {
			if p.isLive(ref) && p.onThread[r.ID] == "" {
				p.onThread[r.ID] = ref.ID
				if p.live[ref.ID].KalfaRole == kalfa.RoleRequest {
					p.heads[ref.ID] = r.ID
				}
			}
		}
	}
	return p
}

func (p *placer) main(agent int) string {
	if len(p.mains[agent]) == 0 {
		return ""
	}
	return p.mains[agent][0]
}

func (p *placer) isLive(ref *kalfa.HostSession) bool {
	if ref == nil || ref.Host != kalfa.HostBooster {
		return false
	}
	_, ok := p.live[ref.ID]
	return ok
}

// place puts s in its list. The sessions come in the order they started, so
// the one that started s has its place already.
func (p *placer) place(s session.Info) {
	i, ok := p.owners.agentOf(s, p.projects)
	if !ok {
		i = noAgent
	}
	n := Node{ID: s.ID, Role: s.KalfaRole}
	_, n.Task = p.taskOf(s)
	if i == noAgent || !slices.Contains(p.mains[i], s.ID) && p.heads[s.ID] == "" {
		at := p.spotOf(s, i, &n)
		p.lists[at] = append(p.lists[at], n)
	}
	p.agent[s.ID] = i
}

func (p *placer) spotOf(s session.Info, agent int, n *Node) spot {
	if leads(s, n.Task) && agent != noAgent {
		return spot{agent, orchestrators, ""}
	}
	starter := starterOf(s, n.Task)
	// The Task says it also where the session on the request thread was replaced, or
	// is a thread of the Agent, which starts workers for the Operator too.
	if s.KalfaRole == kalfa.RoleWorker && n.Task != nil && p.hasThread(agent, n.Task.Thread) {
		return spot{agent, onThread, n.Task.Thread}
	}
	if s.KalfaRole == kalfa.RoleRequest && agent != noAgent {
		for _, r := range p.agents.threads {
			switch {
			case r.Sessions == nil:
			case r.To == s.KalfaAgent && is(r.Sessions.Receiver, s.ID):
				return spot{agent, onThread, r.ID}
			case r.From.Agent == s.KalfaAgent && is(r.Sessions.Asker, s.ID):
				n.Thread = r.ID
			}
		}
	}
	_, live := p.live[starter]
	from, placed := p.agent[starter]
	switch {
	case placed && from == agent && slices.Contains(p.mains[agent], starter):
		return spot{agent, workers, ""}
	case placed && from == agent && p.heads[starter] != "":
		return spot{agent, onThread, p.heads[starter]}
	case placed && from == agent:
		return spot{noAgent, startedBy, starter}
	case agent == noAgent:
		return spot{noAgent, folders, ""}
	case s.KalfaRole == "" && !live:
		// One that no live agent started: the starter may be a shell of the
		// Operator's.
		return spot{agent, yours, ""}
	}
	return spot{agent, workers, ""}
}

// leads says that a session holds work with several parts together: an orchestrator,
// or a worker that found a second part.
func leads(s session.Info, t *kalfa.Task) bool {
	return s.KalfaRole == kalfa.RoleOrchestrator || s.KalfaRole == kalfa.RoleWorker && t != nil && len(t.Parts) > 0
}

// starterOf is the session that started s; a worker's Task says it for one that
// an older core started.
func starterOf(s session.Info, t *kalfa.Task) string {
	if s.StartedBy == "" && s.KalfaRole == kalfa.RoleWorker && t != nil && t.Starter != nil && t.Starter.Host == kalfa.HostBooster {
		return t.Starter.ID
	}
	return s.StartedBy
}

func is(ref *kalfa.HostSession, id string) bool {
	return ref != nil && ref.Host == kalfa.HostBooster && ref.ID == id
}

func (p *placer) hasThread(agent int, id string) bool {
	for _, r := range p.received[agent] {
		if r.ID == id {
			return true
		}
	}
	return false
}

// taskOf is the Task of a session, with the place of its Project: the one that
// names the session, else the one of the branch in its checkout, where that says
// something of its work. The Tasks come open first, the last written first.
func (k known) taskOf(s session.Info) (int, *kalfa.Task) {
	return k.taskAmong(s, func(w work) []kalfa.Task { return w.tasks })
}

// oldTaskOf is taskOf among the Tasks that the Overview shows no more.
func (k known) oldTaskOf(s session.Info) (int, *kalfa.Task) {
	return k.taskAmong(s, func(w work) []kalfa.Task { return w.old })
}

func (k known) taskAmong(s session.Info, among func(work) []kalfa.Task) (int, *kalfa.Task) {
	i, j := project.Locate(s.ProjectDir(), k.projects)
	if i < 0 {
		return i, nil
	}
	tasks := among(k.work[i])
	at := -1
	for n, t := range tasks {
		if is(t.Session, s.ID) && (at < 0 || isAfter(t, tasks[at])) {
			at = n
		}
	}
	if at < 0 {
		at = slices.IndexFunc(tasks, func(t kalfa.Task) bool { return movedFrom(t, s) })
	}
	if branch := k.projects[i].Worktrees[j].Branch; at < 0 && branch != "" && worksOnBranch(s.KalfaRole, j) {
		at = slices.IndexFunc(tasks, func(t kalfa.Task) bool {
			return t.Branch == branch && (t.Status == kalfa.StatusOpen || s.KalfaRole == kalfa.RoleWorker)
		})
	}
	if at < 0 {
		return i, nil
	}
	t := tasks[at]
	return i, &t
}

// isAfter says that a session went on from one of its Tasks to the other: to the open
// one, else to the one that was closed last.
func isAfter(t, before kalfa.Task) bool {
	if isOpen := t.Status == kalfa.StatusOpen; isOpen != (before.Status == kalfa.StatusOpen) {
		return isOpen
	}
	return t.ClosedMoment().After(before.ClosedMoment())
}

// movedFrom says that s had the Task before it went on on another machine. It still shows
// the Task, and does not work on it any more.
func movedFrom(t kalfa.Task, s session.Info) bool {
	return t.Moved != nil && is(&t.Moved.Session, s.ID)
}

// worksOnBranch says that a session with a role may work on the branch of its
// checkout, which is the one at a place in its Project's list, the main one
// first. An orchestrator does not, nor does a worker in the main checkout: one
// with a branch has a worktree of its own, and any number with none share the
// main checkout, so only the Task that names such a session is its own.
func worksOnBranch(role string, worktree int) bool {
	return role != kalfa.RoleOrchestrator && (role != kalfa.RoleWorker || worktree > 0)
}

// nodes are the sessions of a list, each with the ones it started.
func (p *placer) nodes(at spot) []Node {
	out := list(p.lists[at])
	for i := range out {
		out[i].Started = p.nodes(spot{noAgent, startedBy, out[i].ID})
	}
	return out
}
