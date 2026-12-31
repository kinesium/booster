// Package naming gives each agent's session the name of the work that it does
// now (session.Info.WorkName). Claude Code makes its own title once, from the
// first prompt, so a session that lives for days keeps the subject of its first
// hour.
//
// The name comes from what kalfa says of the work, where it says something: a
// card, a Task or a request thread. A main session, and one of the Operator's
// with no Task, is named by what the Operator asked it last: a short run of a
// small model (package headless) gets their last prompts and says whether the
// name still fits. A prompt that a program typed starts no run. The name that the
// Operator gave a session stands before both, and while it stands no run starts.
//
// The prompts are the Operator's private text and the names are made from them,
// so neither goes to the log, to an error or to a run's arguments.
package naming

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/feed"
	"github.com/stevetosak/booster/internal/headless"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/oneline"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

const (
	// minWords is how many words a prompt has that can say what the work is; one
	// with fewer ("yes", "continue") starts no run and is not kept.
	minWords = 4
	// maxPrompts is how many of the last prompts a run gets.
	maxPrompts = 3
	// maxPrompt is how many characters of a prompt are kept, and maxAnswer how
	// many of the end of the agent's last text, where its question stands.
	maxPrompt = 400
	promptEnd = 150 // of them, from the end of a long one
	maxAnswer = 600
	// maxGiven is how many characters of a card's title, or of what a thread
	// asks, name a session until it has a short form; the thread's is a whole
	// sentence.
	maxGiven = 60
	maxTitle = 300
	tryAgain = 10 * time.Minute
	// timeout ends a run that hangs; one takes some 3 s.
	timeout = 45 * time.Second
)

// Options are what a Namer works with.
type Options struct {
	Sessions func() []session.Info
	// WorkNames gives the names that come from kalfa (cardwork.Deck.WorkNames).
	WorkNames func([]session.Info, []project.Detail) map[string]string
	// Holds says that the last prompt of a session may be for another one, so the name
	// waits; nil for never.
	Holds func(id string) bool
	// Set gives a session another name of its work, "" to take it away; title is
	// the whole title that the name shortens, "" where it shortens none.
	Set func(id, name, title string)
	// On says whether sessions are named by the Operator's prompts; nil for yes.
	On func() bool
	// Limits are the account's usage limits; nil, or a nil one, for none known.
	Limits func() *agentwork.Limits
	// Program is Claude Code's program; "" for claude on the core's PATH.
	Program string
	// Env is the runs' environment, the login shell's; headless.Env says what is
	// removed from it.
	Env []string
	// Dir is an empty folder of the core's, where the runs stand.
	Dir string
	// Timeout ends a run that hangs, and TryAgain is the time from a run that
	// gave no short form to the next one; 0 for the defaults.
	Timeout, TryAgain time.Duration
}

// Namer names the sessions while Run runs, with one run of the model at a time.
type Namer struct {
	opts Options
	wake chan struct{}

	mu      sync.Mutex
	talks   map[string]*talk   // by the session's id
	failed  map[string]failure // by the title that got no short form
	running bool
}

type failure struct {
	again time.Time
	wait  time.Duration
}

type job struct {
	session string
	asked   question
	long    longTitle
}

// talk is what the Operator and an agent said last in one conversation.
type talk struct {
	prompts []string // the Operator's own, the newest last
	answer  string   // the end of the agent's last text
	fresh   bool     // no run has seen the newest prompt
}

// New returns a Namer.
func New(opts Options) *Namer {
	if opts.On == nil {
		opts.On = func() bool { return true }
	}
	if opts.Holds == nil {
		opts.Holds = func(string) bool { return false }
	}
	if opts.Limits == nil {
		opts.Limits = func() *agentwork.Limits { return nil }
	}
	if opts.Program == "" {
		opts.Program = headless.Program
	}
	if opts.Timeout == 0 {
		opts.Timeout = timeout
	}
	if opts.TryAgain == 0 {
		opts.TryAgain = tryAgain
	}
	opts.Env = headless.Env(opts.Env)
	return &Namer{opts: opts, wake: make(chan struct{}, 1), talks: map[string]*talk{}, failed: map[string]failure{}}
}

// Changed says that the settings or what kalfa says may have changed; not each
// such change makes another view. It does not block.
func (n *Namer) Changed() {
	select {
	case n.wake <- struct{}{}:
	default: // one is waiting already
	}
}

// Heard takes what the agent of a session reported; own says that a prompt which
// the Operator typed began its turn. It does not block.
func (n *Namer) Heard(id string, r agentstate.Report, own bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	switch r.Event {
	case agentstate.Started:
		// Another conversation, as after /clear. The name stays until a prompt in
		// it says something else, since the work often goes on.
		delete(n.talks, id)
	case agentstate.Prompted:
		words := wordsOf(r.Prompt)
		if !own || len(strings.Fields(words)) < minWords {
			return
		}
		t := n.talk(id)
		t.prompts = append(t.prompts, oneline.Ends(words, maxPrompt-promptEnd, promptEnd))
		t.prompts = t.prompts[max(0, len(t.prompts)-maxPrompts):]
		t.fresh = true
		n.Changed()
	case agentstate.Finished:
		if text := strings.Join(strings.Fields(r.Text), " "); text != "" {
			n.talk(id).answer = endOf(text, maxAnswer)
		}
	}
}

// Forget drops the last prompt of a session: another one goes on with it.
func (n *Namer) Forget(id string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if t := n.talks[id]; t != nil && len(t.prompts) > 0 {
		t.prompts, t.fresh = t.prompts[:len(t.prompts)-1], false
	}
}

// talk is the one of a session; the lock is held.
func (n *Namer) talk(id string) *talk {
	if n.talks[id] == nil {
		n.talks[id] = &talk{}
	}
	return n.talks[id]
}

// Run names the sessions as the views and the Operator's prompts come, until ctx
// ends. It returns once a run that it started has ended too.
func (n *Namer) Run(ctx context.Context, views <-chan feed.View) {
	var runs sync.WaitGroup
	defer runs.Wait()
	var projects []project.Detail
	for {
		select {
		case <-ctx.Done():
			return
		case v := <-views:
			projects = v.Projects
		case <-n.wake:
		}
		sessions := n.opts.Sessions()
		names := n.opts.WorkNames(sessions, projects)
		n.give(sessions, names)
		if j, ok := n.next(sessions, names, projects); ok {
			runs.Go(func() {
				if j.long.Title != "" {
					n.shorten(ctx, j)
				} else {
					n.name(ctx, j.session, j.asked)
				}
				n.mu.Lock()
				n.running = false
				n.mu.Unlock()
				n.Changed() // another session may wait for its run
			})
		}
	}
}

// give gives the sessions the names that need no run.
func (n *Namer) give(sessions []session.Info, names map[string]string) {
	on := n.opts.On()
	for _, s := range sessions {
		given, hasWork := names[s.ID]
		name := oneline.Of(given, maxGiven)
		switch {
		case hasWork && on && s.WorkTitle == oneline.Of(given, maxTitle):
		case hasWork && (name != s.WorkName || s.WorkTitle != ""):
			n.opts.Set(s.ID, name, "")
		case !on && byPrompts(s) && s.WorkName != "":
			n.opts.Set(s.ID, "", "") // it would stay as it is now for good
		}
	}
}

func unshortened(s session.Info, names map[string]string) (title string, ok bool) {
	title = s.WorkName
	if given := names[s.ID]; given != "" {
		title = oneline.Of(given, maxTitle)
	} else if s.WorkTitle != "" || !byPrompts(s) {
		return "", false
	}
	return title, !isShort(title, maxShort) && title != s.WorkTitle
}

// next is the run that starts now; ok is false for none. A session that waits is
// looked at again with the next view.
func (n *Namer) next(sessions []session.Info, names map[string]string, projects []project.Detail) (j job, ok bool) {
	mayRun := n.opts.On() && !n.opts.Limits().NearlyUsed()
	n.mu.Lock()
	defer n.mu.Unlock()
	live, long := map[string]bool{}, map[string]bool{}
	for _, s := range sessions {
		live[s.ID] = true
		title, isLong := unshortened(s, names)
		if isLong {
			long[title] = true
		}
		if ok || n.running || !mayRun || s.Name != "" {
			continue
		}
		t := n.talks[s.ID]
		switch {
		case t != nil && t.fresh && names[s.ID] == "" && byPrompts(s) && !n.opts.Holds(s.ID):
			t.fresh = false
			j, ok = job{session: s.ID, asked: questionOf(s, t, projects)}, true
		case isLong && !time.Now().Before(n.failed[title].again):
			j, ok = job{session: s.ID, long: longTitle{Title: title, Repository: project.NameAt(s.Dir, projects)}}, true
		}
		n.running = ok
	}
	for gone := range n.talks {
		if !live[gone] {
			delete(n.talks, gone)
		}
	}
	for title := range n.failed {
		if !long[title] {
			delete(n.failed, title)
		}
	}
	return j, ok
}

// byPrompts says that a session is one that the Operator leads, so that their
// prompts say what it works on.
func byPrompts(s session.Info) bool {
	return s.Kind != session.KindShell && (s.KalfaRole == "" || s.KalfaRole == kalfa.RoleMain || s.IsConversation())
}

// name runs the model for a session and gives it the name that it found. A run
// that fails changes nothing: the next prompt brings the next run.
func (n *Namer) name(ctx context.Context, id string, q question) {
	began := time.Now()
	a, why := n.ask(ctx, instruction, q)
	if ctx.Err() != nil {
		return // the core stops
	}
	name, ok := "", false
	if why == "" {
		if name, ok = nameIn(a.Text); !ok {
			why = "its answer is no name"
		}
	}
	if why != "" {
		log.Printf("names: session %s keeps its name: %s", id, why)
		return
	}
	says := "keeps its name"
	if name != "" && name != q.Present {
		says = "has another name"
		if n.opts.On() {
			n.opts.Set(id, name, "")
		}
	}
	log.Printf("names: session %s %s (%.1f s, %d tokens in, %d out)", id, says, time.Since(began).Seconds(), a.Usage.In, a.Usage.Out)
}

func (n *Namer) shorten(ctx context.Context, j job) {
	began := time.Now()
	a, why := n.ask(ctx, shortenInstruction, j.long)
	if ctx.Err() != nil {
		return
	}
	name, ok := shortIn(a.Text)
	if why == "" && !ok {
		why = "no name in its answer is short enough"
	}
	if why != "" {
		wait := n.failsAgainAfter(j.long.Title)
		log.Printf("names: session %s keeps its long name, and the next try is in %s: %s", j.session, wait, why)
		return
	}
	if n.opts.On() {
		n.opts.Set(j.session, name, j.long.Title)
	}
	log.Printf("names: session %s has a short name (%.1f s, %d tokens in, %d out)", j.session, time.Since(began).Seconds(), a.Usage.In, a.Usage.Out)
}

func (n *Namer) failsAgainAfter(title string) time.Duration {
	n.mu.Lock()
	defer n.mu.Unlock()
	wait := max(n.opts.TryAgain, 2*n.failed[title].wait)
	n.failed[title] = failure{again: time.Now().Add(wait), wait: wait}
	return wait
}
