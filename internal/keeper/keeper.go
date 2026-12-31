// Package keeper starts the threads of a kalfa Agent (kalfa's ADR 0005, where one is a
// main session): the sessions in which the Operator talks with the Agent, in the main
// checkout of its store. Open starts the first one when none lives and the Operator
// opens the Agent or says yes to a card of its Projects; an Agent that had neither has
// none. Begin starts one more beside those that live. From then on a thread is kept
// until the Operator closes it: one whose program ends by itself comes back in its
// conversation (see ptyhost), one that had none yet starts again as a new one, and the
// next core brings back the ones that were open.
//
// Which ones are open stands in the session host's saved list alone (see
// ptyhost.Host.DueThreads); the keeper has no list of its own.
package keeper

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

// Sources are what the keeper reads, and how it starts a session.
type Sources struct {
	// Agents is kalfa's Agent registry.
	Agents func(context.Context) ([]kalfa.Agent, error)
	// Projects is the Project list; a store's main checkout is the Project
	// whose main checkout has the store's kalfa project key.
	Projects func() (project.Overview, error)
	Sessions func() []session.Info
	// Due are the threads that are to start again, the first started first.
	Due func() []session.Info
	// Again starts a due thread again as the same session, in its Dir.
	Again func(due session.Info) (session.Info, error)
	// Drop gives up a due thread.
	Drop  func(id string)
	Start func(session.Spec) (session.Info, error)
}

// Options tune the keeper; a zero field takes its default.
type Options struct {
	// Every is how often the keeper tries the due threads again: 5 minutes.
	Every time.Duration
	// Retry is the least time between two starts of one thread, so that one
	// that ends at once is not started again and again: 1 minute. One that
	// ended sooner waits for the next round. An Agent that the Operator opens
	// does not wait.
	Retry time.Duration
}

// Keeper keeps the threads. Its methods may run side by side.
type Keeper struct {
	src  Sources
	opts Options
	now  func() time.Time
	wake chan struct{}

	// mu is held from the look for a live thread to the start of one, so that
	// an Agent opened twice at once gets one.
	mu      sync.Mutex
	started map[string]time.Time // the last start of each thread
}

func New(src Sources, opts Options) *Keeper {
	if opts.Every <= 0 {
		opts.Every = 5 * time.Minute
	}
	if opts.Retry <= 0 {
		opts.Retry = time.Minute
	}
	return &Keeper{src: src, opts: opts, now: time.Now, wake: make(chan struct{}, 1), started: map[string]time.Time{}}
}

// Run starts the due threads again until ctx ends: at once, after one
// ended by itself, and every opts.Every.
func (k *Keeper) Run(ctx context.Context) {
	tick := time.NewTicker(k.opts.Every)
	defer tick.Stop()
	for {
		k.Keep(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-k.wake:
		}
	}
}

// Ended takes a session whose program ended; closed says the Operator closed
// it. It must not block (see ptyhost.Options.OnEnd).
func (k *Keeper) Ended(info session.Info, closed bool) {
	if !info.IsThread() {
		return
	}
	if closed {
		log.Printf("keeper: the Operator closed %s's thread %s; it does not start again by itself", info.KalfaAgent, info.ID)
		return
	}
	log.Printf("keeper: %s's thread %s ended by itself", info.KalfaAgent, info.ID)
	select {
	case k.wake <- struct{}{}:
	default: // a round is due already
	}
}

// Open gives the first thread of an Agent that the Operator opened: of those that
// live the one that began first, else one that is due, else a new Claude Code session
// with a terminal of that size. An error says why there is none, for the Operator to
// read.
func (k *Keeper) Open(ctx context.Context, agent string, size session.Size) (session.Info, error) {
	return k.OpenFor(ctx, agent, size, "the Operator opened the Agent")
}

// OpenFor is Open for another thing that the Operator did; why says which, for
// the log.
func (k *Keeper) OpenFor(ctx context.Context, agent string, size session.Size, why string) (session.Info, error) {
	return k.open(ctx, agent, session.Spec{Size: size}, why)
}

// OpenNew is Open for an Agent that the Operator just made: a session that
// starts gets the first prompt, and one that lives does not.
func (k *Keeper) OpenNew(ctx context.Context, agent string, size session.Size, prompt string) (session.Info, error) {
	return k.open(ctx, agent, session.Spec{Size: size, Prompt: prompt}, "the Operator made the Agent")
}

// Begin starts one more thread of an Agent with the kind, the first prompt and the size
// of spec, beside those that live.
func (k *Keeper) Begin(ctx context.Context, agent string, spec session.Spec) (session.Info, error) {
	if strings.TrimSpace(spec.Prompt) == "" {
		return session.Info{}, fmt.Errorf("%w: it begins with a first prompt", session.ErrBadThread)
	}
	dir, err := k.place(ctx, agent)
	if err != nil {
		return session.Info{}, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	info, err := k.start(session.Spec{Kind: spec.Kind, Dir: dir, Size: spec.Size, Prompt: spec.Prompt, Words: true, KalfaAgent: agent}, "the Operator began a new one")
	if err != nil {
		return session.Info{}, notStarted(agent, err)
	}
	return info, nil
}

// Lives tells whether a thread of the Agent runs.
func (k *Keeper) Lives(agent string) bool {
	_, ok := k.live(agent)
	return ok
}

func (k *Keeper) open(ctx context.Context, agent string, spec session.Spec, why string) (session.Info, error) {
	if s, ok := k.live(agent); ok {
		return s, nil
	}
	dir, err := k.place(ctx, agent)
	if err != nil {
		return session.Info{}, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if s, ok := k.live(agent); ok { // another window opened it meanwhile
		return s, nil
	}
	var info session.Info
	if d, ok := threadOf(agent, k.src.Due()); ok && spec.Prompt == "" {
		d.Dir, d.Size = dir, spec.Size
		info, err = k.restart(d, why)
	} else {
		spec.Kind, spec.Dir, spec.KalfaAgent = session.KindClaude, dir, agent
		info, err = k.start(spec, why)
	}
	if err != nil {
		return session.Info{}, notStarted(agent, err)
	}
	return info, nil
}

// place is the folder in which the threads of an Agent start.
func (k *Keeper) place(ctx context.Context, agent string) (string, error) {
	agents, err := k.src.Agents(ctx)
	if err != nil {
		return "", notStarted(agent, err)
	}
	a, ok := named(agents, agent)
	if !ok {
		return "", fmt.Errorf("kalfa's registry has no Agent %s", agent)
	}
	dir, err := k.checkout(a)
	if err != nil {
		return "", notStarted(agent, err)
	}
	return dir, nil
}

func notStarted(agent string, err error) error {
	return fmt.Errorf("a thread of %s cannot start: %w", agent, err)
}

// Keep starts each due thread again that may start now, and returns those. With none
// due it reads nothing.
func (k *Keeper) Keep(ctx context.Context) []session.Info {
	due := k.src.Due()
	if len(due) == 0 {
		return nil
	}
	agents, err := k.src.Agents(ctx)
	if err == nil && len(agents) == 0 { // a registry file that is away for a moment reads so too
		err = errors.New("kalfa's registry has no Agents")
	}
	if err != nil {
		log.Printf("keeper: %d thread(s) do not start again yet: %v", len(due), err)
		return nil
	}
	var started []session.Info
	for _, d := range due {
		a, ok := named(agents, d.KalfaAgent)
		if !ok || a.Store == "" {
			log.Printf("keeper: %s's thread %s does not start again: kalfa's registry has no such Agent with a store", d.KalfaAgent, d.ID)
			k.src.Drop(d.ID)
			continue
		}
		dir, err := k.checkout(a)
		if err != nil {
			log.Printf("keeper: %s's thread %s does not start again: %v", a.Name, d.ID, err)
			continue
		}
		d.Dir = dir
		if info, ok := k.again(d); ok {
			started = append(started, info)
		}
	}
	return started
}

// again starts a due thread again, unless it is not due any more or its last start was
// within opts.Retry.
func (k *Keeper) again(d session.Info) (session.Info, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	still := slices.ContainsFunc(k.src.Due(), func(s session.Info) bool { return s.ID == d.ID })
	if !still || k.now().Sub(k.started[d.ID]) < k.opts.Retry {
		return session.Info{}, false
	}
	info, err := k.restart(d, "it was down and the Operator did not close it")
	if err != nil {
		log.Printf("keeper: %s's thread %s in %s: %v", d.KalfaAgent, d.ID, d.Dir, err)
		return session.Info{}, false
	}
	return info, true
}

// restart starts a due thread again and logs why; k.mu is held.
func (k *Keeper) restart(d session.Info, why string) (session.Info, error) {
	k.started[d.ID] = k.now()
	info, err := k.src.Again(d)
	if err == nil {
		log.Printf("keeper: started %s's thread %s again in %s: %s", d.KalfaAgent, d.ID, d.Dir, why)
	}
	return info, err
}

// start starts a new thread and logs why; k.mu is held.
func (k *Keeper) start(spec session.Spec, why string) (session.Info, error) {
	spec.KalfaRole = kalfa.RoleMain
	info, err := k.src.Start(spec)
	if err == nil {
		k.started[info.ID] = k.now()
		log.Printf("keeper: started %s's thread %s in %s: %s", spec.KalfaAgent, info.ID, spec.Dir, why)
	}
	return info, err
}

// live is the first thread of an Agent that lives.
func (k *Keeper) live(agent string) (session.Info, bool) { return threadOf(agent, k.src.Sessions()) }

// threadOf is the first thread of an Agent among sessions, the first started first.
func threadOf(agent string, sessions []session.Info) (session.Info, bool) {
	i := slices.IndexFunc(sessions, func(s session.Info) bool { return s.IsThreadOf(agent) })
	if i < 0 {
		return session.Info{}, false
	}
	return sessions[i], true
}

// checkout is the main checkout of the Agent's store.
func (k *Keeper) checkout(a kalfa.Agent) (string, error) {
	if a.Store == "" {
		return "", errors.New("it has no store in kalfa's registry")
	}
	o, err := k.src.Projects()
	if err != nil {
		return "", fmt.Errorf("the Project list: %w", err)
	}
	store, ok := project.WithKey(a.Store, o.Projects)
	if !ok {
		return "", fmt.Errorf("booster's Project list has no checkout of its store %s", a.Store)
	}
	return store.Worktrees[0].Dir, nil
}

func named(agents []kalfa.Agent, name string) (kalfa.Agent, bool) {
	i := slices.IndexFunc(agents, func(a kalfa.Agent) bool { return a.Name == name })
	if i < 0 {
		return kalfa.Agent{}, false
	}
	return agents[i], true
}
