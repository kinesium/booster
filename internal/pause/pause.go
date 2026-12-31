package pause

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/session"
)

const (
	lookEvery   = time.Second
	stopAgain   = 3 * time.Second
	keysAgain   = 5 * time.Second
	escAlone    = time.Second
	mostKeys    = 3
	hearsWithin = 10 * time.Second
	wordWithin  = time.Minute

	GoOnText = "The Operator paused all work, and the pause is over. Go on with your work where it was cut off. A command that was cut off did not end, so look at what it left before you run it again. Subagents in the background that were stopped were stopped by the pause, not because their work is not wanted: start each one again for what it had left."
)

var ErrNotPaused = errors.New("no pause of all work holds now")

type State struct {
	Since   time.Time `json:"since"`
	Stopped []string  `json:"stopped"`
}

type Sources struct {
	Sessions      func() []session.Info
	Interrupt     func(id string) error
	StopSubagents func(id string) error
	Prompt        func(id string, p session.Prompt) (session.Delivery, error)
	PauseStarts   func(paused bool) error
	OnChange      func()
}

type saved struct {
	Since *time.Time      `json:"since,omitempty"`
	Owed  map[string]bool `json:"owed,omitempty"`
	Own   map[string]bool `json:"own,omitempty"`
}

const startsSubagent = "Agent"

type starter int

const (
	unheard starter = iota
	operator
	other
)

type keys struct {
	at    time.Time
	times int
}

type turn struct {
	by    starter
	since time.Time
	seen  bool
}

type words struct {
	mu   sync.Mutex
	sent map[string]time.Time
}

func (w *words) add(id string, at time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.sent == nil {
		w.sent = map[string]time.Time{}
	}
	w.sent[id] = at
}

func (w *words) take(id string, now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	at, sent := w.sent[id]
	delete(w.sent, id)
	return sent && now.Sub(at) <= wordWithin
}

func (w *words) waited(id string, now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, sent := w.sent[id]; sent {
		w.sent[id] = now
	}
}

func (w *words) clear() {
	w.mu.Lock()
	defer w.mu.Unlock()
	clear(w.sent)
}

type Pause struct {
	file  string
	src   Sources
	clock func() time.Time
	wake  chan struct{}
	holds atomic.Bool
	words words

	mu        sync.Mutex
	now       saved
	turns     map[string]turn
	stoppedAt map[string]time.Time
	keysTo    map[string]keys
	cuts      map[string]bool
	fromRest  map[string]bool

	stop    context.CancelFunc
	ctx     context.Context
	running sync.WaitGroup
}

func Open(file string, src Sources) (*Pause, error) {
	p := &Pause{file: file, src: src, clock: time.Now, wake: make(chan struct{}, 1), turns: map[string]turn{}, stoppedAt: map[string]time.Time{}, keysTo: map[string]keys{}, cuts: map[string]bool{}, fromRest: map[string]bool{}}
	if _, err := jsonfile.Read(file, &p.now); err != nil {
		return nil, fmt.Errorf("the pause: %w", err)
	}
	if p.now.Owed == nil {
		p.now.Owed = map[string]bool{}
	}
	for id := range p.now.Own {
		p.turns[id] = turn{by: operator}
	}
	p.holds.Store(p.now.Since != nil)
	p.ctx, p.stop = context.WithCancel(context.Background())
	return p, nil
}

func (p *Pause) Start() {
	p.running.Go(func() {
		tick := time.NewTicker(lookEvery)
		defer tick.Stop()
		for {
			p.look()
			select {
			case <-p.ctx.Done():
				return
			case <-p.wake:
			case <-tick.C:
			}
		}
	})
}

func (p *Pause) Stop() {
	p.stop()
	p.running.Wait()
}

func (p *Pause) Wake() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func (p *Pause) Holds() bool { return p != nil && p.holds.Load() }

func (p *Pause) Passes(id string) {
	if p.Holds() {
		p.words.add(id, p.clock())
	}
}

func (p *Pause) State() *State {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.now.Since == nil {
		return nil
	}
	stopped := slices.AppendSeq([]string{}, maps.Keys(p.now.Owed))
	slices.Sort(stopped)
	return &State{Since: *p.now.Since, Stopped: stopped}
}

func (p *Pause) Heard(id string, r agentstate.Report) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hearRest(id, r)
	if p.now.Since == nil {
		return
	}
	switch r.Event {
	case agentstate.Prompted:
		by := other
		mayBeTyped := r.ByCommand || !r.Woken && !r.Untyped
		if mayBeTyped && p.words.take(id, p.clock()) {
			by = operator
		}
		p.turns[id] = turn{by: by}
		delete(p.cuts, id)
		p.keepOwn()
		p.keysTo[id] = keys{at: p.keysTo[id].at}
		if _, wasStopped := p.stoppedAt[id]; wasStopped {
			p.stoppedAt[id] = time.Time{}
		}
		p.Wake()
	case agentstate.Finished:
		if p.turns[id].by == operator {
			p.words.waited(id, p.clock())
		}
		delete(p.turns, id)
		p.keepOwn()
		if _, wasStopped := p.stoppedAt[id]; !wasStopped && p.now.Owed[id] {
			delete(p.now.Owed, id)
			p.save()
		}
	}
}

func (p *Pause) hearRest(id string, r agentstate.Report) {
	switch r.Event {
	case agentstate.Prompted, agentstate.Finished:
		delete(p.fromRest, id)
		if r.FromRest {
			p.fromRest[id] = true
		}
	}
}

func (p *Pause) All() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.now.Since != nil {
		return nil
	}
	if err := p.src.PauseStarts(true); err != nil {
		return err
	}
	since := p.clock()
	next := saved{Since: &since, Owed: map[string]bool{}}
	working := map[string]turn{}
	for _, s := range p.src.Sessions() {
		if !works(s) {
			continue
		}
		working[s.ID] = turn{by: other}
		if !p.fromRest[s.ID] {
			next.Owed[s.ID] = true
		}
	}
	if err := jsonfile.WriteDurable(p.file, next); err != nil {
		return err
	}
	p.now = next
	p.holds.Store(true)
	p.words.clear()
	p.turns = working
	clear(p.stoppedAt)
	clear(p.keysTo)
	clear(p.cuts)
	p.Wake()
	p.src.OnChange()
	return nil
}

func (p *Pause) Cut(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.now.Since == nil {
		return ErrNotPaused
	}
	if !slices.ContainsFunc(p.src.Sessions(), func(s session.Info) bool { return s.ID == id }) {
		return fmt.Errorf("%w: %q", session.ErrNoSession, id)
	}
	p.cuts[id] = true
	p.Wake()
	return nil
}

func (p *Pause) GoOn() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.now.Since == nil {
		return p.src.PauseStarts(false)
	}
	var faults []error
	for _, id := range slices.Sorted(maps.Keys(p.now.Owed)) {
		key := fmt.Sprintf("pause:%d", p.now.Since.UnixNano())
		_, err := p.src.Prompt(id, session.Prompt{Text: GoOnText, Submit: true, Key: key, Operator: true})
		if err != nil && !errors.Is(err, session.ErrNoSession) {
			faults = append(faults, fmt.Errorf("session %s was not told to go on: %w", id, err))
		}
	}
	next := saved{Owed: map[string]bool{}}
	if err := jsonfile.WriteDurable(p.file, next); err != nil {
		return errors.Join(append(faults, err)...)
	}
	p.now = next
	p.holds.Store(false)
	clear(p.turns)
	clear(p.stoppedAt)
	clear(p.keysTo)
	clear(p.cuts)
	faults = append(faults, p.src.PauseStarts(false))
	p.src.OnChange()
	return errors.Join(faults...)
}

func (p *Pause) look() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.now.Since == nil {
		return
	}
	changed := false
	for _, s := range p.src.Sessions() {
		var err error
		cutsWork := true
		switch subagents := agentwork.Running(s.Subagents); {
		case p.mayStop(s) && p.escapes(s.ID, len(subagents) > 0):
			if err = p.src.Interrupt(s.ID); err == nil {
				p.stoppedAt[s.ID] = p.clock()
				cutsWork = !p.fromRest[s.ID]
				log.Printf("session %s: the pause stopped its turn", s.ID)
			}
		case p.mayStopSubagents(s, subagents):
			if err = p.src.StopSubagents(s.ID); err == nil {
				p.keysTo[s.ID] = keys{at: p.clock(), times: p.keysTo[s.ID].times + 1}
				log.Printf("session %s: the pause stopped its background subagents", s.ID)
			}
		default:
			continue
		}
		if err != nil {
			log.Printf("session %s: the pause did not stop it: %v", s.ID, err)
			continue
		}
		if cutsWork && !p.now.Owed[s.ID] {
			p.now.Owed[s.ID] = true
			p.save()
		}
		changed = true
	}
	if changed {
		p.src.OnChange()
	}
}

func (p *Pause) escapes(id string, hasSubagents bool) bool {
	at, wasStopped := p.stoppedAt[id]
	if !wasStopped || at.IsZero() {
		return true
	}
	return !hasSubagents && p.clock().Sub(at) >= stopAgain
}

func (p *Pause) mayStopSubagents(s session.Info, running []agentwork.Subagent) bool {
	if len(running) == 0 || s.Status == nil || s.Stopped != nil || s.Status.State == agentstate.Waiting || p.endsCommand(s) {
		return false
	}
	escaped := p.stoppedAt[s.ID]
	if works(s) && escaped.IsZero() || p.clock().Sub(escaped) < escAlone {
		return false
	}
	sent := p.keysTo[s.ID]
	return sent.times < mostKeys && p.clock().Sub(sent.at) >= keysAgain
}

func (p *Pause) keepOwn() {
	own := map[string]bool{}
	for id, t := range p.turns {
		if t.by == operator {
			own[id] = true
		}
	}
	if !maps.Equal(own, p.now.Own) {
		p.now.Own = own
		p.save()
	}
}

func (p *Pause) mayStop(s session.Info) bool {
	t, known := p.turns[s.ID]
	if !works(s) {
		if t.seen && s.Status != nil && s.Status.State == agentstate.Idle {
			delete(p.turns, s.ID)
		}
		return false
	}
	if !known {
		t.since = p.clock()
	}
	t.seen = true
	p.turns[s.ID] = t
	waitsForWord := t.by == unheard && p.clock().Sub(t.since) < hearsWithin
	return p.cuts[s.ID] || !p.endsCommand(s) && t.by != operator && !waitsForWord
}

func (p *Pause) save() {
	if err := jsonfile.WriteDurable(p.file, p.now); err != nil {
		log.Printf("the pause could not be saved: %v", err)
	}
}

func works(s session.Info) bool {
	return s.Status != nil && s.Stopped == nil && s.Status.State == agentstate.Working && !s.Status.Rests
}

func (p *Pause) endsCommand(s session.Info) bool {
	if p.cuts[s.ID] {
		return false
	}
	isFromBefore := func(t *agentwork.Tool) bool {
		return t != nil && t.Name != startsSubagent && !t.Began().After(*p.now.Since)
	}
	return isFromBefore(s.Tool) || slices.ContainsFunc(agentwork.Running(s.Subagents), func(a agentwork.Subagent) bool { return isFromBefore(a.Tool) })
}
