// Package proposal notices that the Operator's words in a thread open another subject,
// and offers a new thread for them (session.Info.Proposes). It moves nobody: the words
// are with the agent already, and the Operator takes the offer or goes on.
//
// The prompts are the Operator's private text, so neither they nor the name that is made
// from them goes to the log, to an error or to a run's arguments.
package proposal

import (
	"cmp"
	"context"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/headless"
	"github.com/stevetosak/booster/internal/oneline"
	"github.com/stevetosak/booster/internal/session"
)

const (
	// minWords is how many words open a subject; of the real prompts with fewer none did.
	minWords = 12
	// maxWhole is how many bytes of a prompt reach the core uncut (agents.maxPromptText
	// at each end). A thread that began with cut words would do other work.
	maxWhole  = 4000
	maxBefore = 6
	startText = 250
	endText   = 150
	maxAnswer = 600
	timeout   = 45 * time.Second
)

type Options struct {
	Sessions func() []session.Info
	On       func() bool
	Limits   func() *agentwork.Limits
	Program  string
	Env      []string
	Dir      string
	Timeout  time.Duration
	OnChange func()
}

// Taken is what a new thread begins with, and whether the turn that the same words began
// in the old one still runs.
type Taken struct {
	Words string
	Turn  bool
	offer session.Proposal
}

type Offers struct {
	opts  Options
	asked chan asking

	mu    sync.Mutex
	talks map[string]*talk
}

type talk struct {
	conversation string
	before       []string
	answer       string
	words        string
	number       int // of the Operator's prompts
	judged       bool
	turn         bool
	offer        *session.Proposal
}

type asking struct {
	id     string
	number int
	q      question
}

func New(opts Options) *Offers {
	if opts.Program == "" {
		opts.Program = headless.Program
	}
	if opts.Timeout == 0 {
		opts.Timeout = timeout
	}
	opts.Env = headless.Env(opts.Env)
	return &Offers{opts: opts, asked: make(chan asking, 32), talks: map[string]*talk{}}
}

// Heard takes what the agent of a session reported; own says that a prompt which the
// Operator typed began its turn. It does not block.
func (o *Offers) Heard(id string, r agentstate.Report, own bool) {
	o.mu.Lock()
	changed := false
	switch r.Event {
	case agentstate.Started:
		if t := o.talks[id]; t != nil && r.Agent != "" && t.conversation != r.Agent {
			changed = t.offer != nil
			delete(o.talks, id)
		}
		if r.Agent != "" {
			o.talk(id).conversation = r.Agent
		}
	case agentstate.Prompted:
		if own {
			changed = o.prompted(id, strings.TrimSpace(r.Prompt))
		} else {
			o.talk(id).turn = false
		}
	case agentstate.Finished:
		t := o.talk(id)
		t.turn = false
		if text := strings.Join(strings.Fields(r.Text), " "); text != "" {
			t.answer = tail(text, maxAnswer)
		}
	}
	o.mu.Unlock()
	if changed {
		o.opts.OnChange()
	}
}

func (o *Offers) prompted(id, words string) (changed bool) {
	t := o.talk(id)
	changed = t.offer != nil
	t.offer, t.words, t.turn, t.judged = nil, words, true, true
	t.number++
	line := oneline.Ends(strings.Join(strings.Fields(words), " "), startText, endText)
	if line == "" {
		return changed
	}
	before := slices.Clone(t.before)
	t.before = append(t.before, line)
	t.before = t.before[max(0, len(t.before)-maxBefore):]
	if !mayOpen(words) || slices.Contains(before, line) {
		return changed
	}
	select {
	case o.asked <- asking{id: id, number: t.number, q: question{Before: before, Agent: t.answer, Prompt: line}}:
		t.judged = false
	default:
	}
	return changed
}

// mayOpen says that a new thread could begin with the words. A picture stays behind in
// the old conversation.
func mayOpen(words string) bool {
	return len(words) <= maxWhole && len(strings.Fields(words)) >= minWords && !strings.Contains(words, "[Image #")
}

func (o *Offers) talk(id string) *talk {
	if o.talks[id] == nil {
		o.talks[id] = &talk{judged: true}
	}
	return o.talks[id]
}

// subjectOf is what a thread is called by its work; ok is false where a prompt is not
// judged: in a session that is no thread, and in a thread with no subject yet.
func (o *Offers) subjectOf(a asking) (subject string, ok bool) {
	if !o.opts.On() || o.opts.Limits().NearlyUsed() {
		return "", false
	}
	all := o.opts.Sessions()
	i := slices.IndexFunc(all, func(s session.Info) bool { return s.ID == a.id && s.IsThread() })
	if i < 0 {
		return "", false
	}
	subject = cmp.Or(all[i].Name, all[i].WorkName)
	return subject, subject != "" || len(a.q.Before) > 0
}

// Run judges the prompts one after the other until ctx ends.
func (o *Offers) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case a := <-o.asked:
			o.judge(ctx, a)
		}
	}
}

func (o *Offers) judge(ctx context.Context, a asking) {
	subject, ok := o.subjectOf(a)
	if !ok || !o.isLast(a) {
		o.judged(a, "")
		return
	}
	a.q.Subject = subject
	began := time.Now()
	answer, why := o.ask(ctx, a.q)
	if ctx.Err() != nil {
		return
	}
	name := ""
	if why == "" {
		var ok bool
		if name, ok = nameIn(answer.Text); !ok {
			why = "its answer has another form"
		}
	}
	says := "goes on with its subject"
	switch {
	case why != "":
		says = "gets no offer: " + why
	case name != "":
		says = "is offered a new thread"
	}
	log.Printf("proposals: session %s %s (%.1f s, %d tokens in, %d out)", a.id, says, time.Since(began).Seconds(), answer.Usage.In, answer.Usage.Out)
	o.judged(a, name)
}

func (o *Offers) judged(a asking, name string) {
	o.mu.Lock()
	if t := o.talks[a.id]; t != nil && t.number == a.number {
		t.judged = true
		if name != "" {
			t.offer = &session.Proposal{Name: name, At: time.Now().Round(0)}
		}
	}
	o.mu.Unlock()
	o.opts.OnChange()
}

func (o *Offers) isLast(a asking) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	t := o.talks[a.id]
	return t != nil && t.number == a.number
}

// Open are the offers that stand, by the ids of their threads.
func (o *Offers) Open() map[string]session.Proposal {
	live := map[string]bool{}
	for _, s := range o.opts.Sessions() {
		live[s.ID] = true
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	out := map[string]session.Proposal{}
	for id, t := range o.talks {
		switch {
		case !live[id]:
			delete(o.talks, id)
		case t.offer != nil:
			out[id] = *t.offer
		}
	}
	return out
}

// Holds says that the last prompt of a session may belong to another thread, so the
// session is not named by it yet.
func (o *Offers) Holds(id string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	t := o.talks[id]
	return t != nil && (!t.judged || t.offer != nil)
}

// Take takes the offer of a thread for its new one; Back gives it back.
func (o *Offers) Take(id string) (Taken, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	t := o.talks[id]
	if t == nil || t.offer == nil {
		return Taken{}, false
	}
	taken := Taken{Words: t.words, Turn: t.turn, offer: *t.offer}
	t.offer = nil
	return taken, true
}

func (o *Offers) Back(id string, taken Taken) {
	o.mu.Lock()
	if t := o.talks[id]; t != nil && t.offer == nil && t.words == taken.Words {
		t.offer = &taken.offer
	}
	o.mu.Unlock()
	o.opts.OnChange()
}

// Leave ends the offer of a thread, which goes on with the words.
func (o *Offers) Leave(id string) {
	if _, ok := o.Take(id); ok {
		o.opts.OnChange()
	}
}

// Runs says that the turn which the words began in the old thread still runs.
func (o *Offers) Runs(id string, taken Taken) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	t := o.talks[id]
	return taken.Turn && t != nil && t.turn && t.words == taken.Words
}

func tail(text string, most int) string {
	r := []rune(text)
	return string(r[max(0, len(r)-most):])
}
