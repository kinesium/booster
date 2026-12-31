// Package memsync starts the memory sync of the Operator's machines by itself, so that
// they never have to think of it. kalfa does the sync; this package only says when, and
// keeps what kalfa answered last.
//
// An event asks for a run: the core's start, a wake from sleep, a window that gets the
// focus or shows how the sync stands, the network that came back, or a card that booster
// itself wrote. Beside them a run comes every two minutes while a window is open, and one
// before the machine sleeps. Events that come together share one run, and there is one run
// at a time. The run for the start, a wake and the network waits for what Options.First does
// before it, and a focus or a card meanwhile shares that run. Each run takes unfinished code
// too, which the Operator may have edited with no agent.
package memsync

import (
	"cmp"
	"context"
	"errors"
	"log"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

// Event is a reason for a run.
type Event string

const (
	Start   Event = "the core's start"
	Wake    Event = "a wake from sleep"
	Network Event = "the network"
	Focus   Event = "the focus"
	Opened  Event = "the sync that the Operator opened"
	Card    Event = "a card"
	Update  Event = "an update of kalfa"
	Join    Event = "two texts that an agent joins"

	// What starts a run and is nothing to Say.
	sleeps Event = "a sleep"
	timer  Event = "the timer"
	retry  Event = "the wait after a failed run"
)

// comesAfterFirst says that its run waits for Options.First.
func (e Event) comesAfterFirst() bool { return e == Start || e == Wake || e == Network }

// waitsForFirst says that its run waits while Options.First goes on. What the Operator
// clicked waits for nothing, and the run for an Update is by the new kalfa already.
func (e Event) waitsForFirst() bool { return e.comesAfterFirst() || e == Focus || e == Card }

// isLook says that the Operator looks at booster. They can do it many times in a minute,
// and nothing changed by it here.
func (e Event) isLook() bool { return e == Focus || e == Opened }

const (
	// gather is how long an event waits for others that share its run.
	gather = time.Second
	// every is how often a run comes with no event while a window is open.
	every = 2 * time.Minute
	// fresh is how long after a good run the next one for a look comes at the earliest.
	fresh = 20 * time.Second
	// again is how long after a failed run the next one comes, twice as long after each
	// more, up to againAtMost. While a window is open it is againInWindow at most: an
	// internet that comes back behind the same address is no event, and with a run that
	// takes its whole limit first, the next one still begins in less than a minute.
	again         = 5 * time.Second
	againAtMost   = 5 * time.Minute
	againInWindow = 30 * time.Second
	// limit is how long a run may take. After a wake one from before the sleep may have
	// to end first, and the reason of a block is to be here in less than a minute.
	limit = 20 * time.Second
	// offFor is the least time between two questions whether this machine syncs now, when
	// it did not.
	offFor = time.Minute
)

// Kalfa does the syncs; *kalfa.Client is the one that runs kalfa.
type Kalfa interface {
	RunSync(ctx context.Context, ask kalfa.SyncAsk) (kalfa.SyncAnswer, error)
	SyncState(ctx context.Context) (kalfa.SyncAnswer, error)
	OtherMachines(ctx context.Context) ([]string, error)
}

// Options is what a Runner needs.
type Options struct {
	// Kalfa is nil for a core that starts no sync.
	Kalfa Kalfa
	// Window says that a window is open; nil for never.
	Window func() bool
	// Took runs after a sync brought something here, also one of another process. paths
	// are the changed files of the Shared home; none where kalfa did not name them.
	Took func(paths []string)
	// File keeps which block the Operator was told of; none for a core that forgets it.
	File string
	// Names is the file that keeps the names of the other machines for the next core; none
	// for a core that forgets them.
	Names string
	// Woke runs at each wake and return of the network, once the Runner knows of it, also
	// where nothing syncs; nil for nothing.
	Woke func()
	// First is what comes before the run for the start, a wake and the network, also where
	// nothing syncs; nil for nothing. A focus and a card meanwhile wait for it too. Its context
	// ends after FirstAtMost, and the run comes then, whatever First did.
	First       func(ctx context.Context)
	FirstAtMost time.Duration
}

// Stand says whether there is a sync to tell of.
type Stand string

const (
	Asking  Stand = "asking"  // kalfa did not say yet
	Off     Stand = "off"     // this machine does not sync, or this core starts no sync
	Missing Stand = "missing" // there is no kalfa
	Old     Stand = "old"     // this kalfa has no command for it
	On      Stand = "on"
)

// View is how this machine stands with the Operator's others.
type View struct {
	Stand Stand `json:"stand"`
	// Sync is what kalfa said last; nil unless the stand is On. It is busy also while a
	// run of this core goes on.
	Sync *kalfa.Sync `json:"sync,omitempty"`
	// Block is what a person has to repair; nil for nothing.
	Block *Block `json:"block,omitempty"`
	// Machines are the names of the others; before kalfa says them, those that it said to
	// the core before.
	Machines []string `json:"machines"`
	// Fault is why the last run gave no answer; Sync is then the one before it.
	Fault string `json:"fault,omitempty"`
	// Updating says that kalfa is updated at the Operator's click, up to the end of the
	// first run with the new one: only that shows what the update repaired.
	Updating bool `json:"updating"`
}

// update is how far an update of kalfa is.
type update int

const (
	noUpdate   update = iota
	updateRuns        // it goes on
	updateDone        // and no run with the new kalfa has ended yet
)

// Runner starts the syncs. Run must run for the events to start any.
type Runner struct {
	opts  Options
	clock *clock
	wake  chan struct{} // what is due has changed
	one   chan struct{} // held by the one run that goes on

	mu       sync.Mutex
	due      time.Time     // when the run comes that events asked for; zero for none
	looked   time.Time     // the Operator's first look since the last run began; zero for none
	failedAt time.Time     // when the last run ended, if it is to come again; zero for not
	wait     time.Duration // how long after that, with no window open
	timed    time.Time     // when the next run with no event comes
	asked    time.Time     // when kalfa answered last
	by       []Event       // what the next run is for
	traced   bool          // since a wake or the network no run came to a good end
	others   []string      // the names of the other machines, from the file until kalfa says them
	named    bool          // kalfa said them to this core
	told     told          // the block that the Operator was told of last
	update   update
	syncs    bool   // a sync that this core started goes on
	leaves   bool   // another core takes over, and its first run does what is still due
	first    *first // nil while no run waits for it
	view     View
	subs     map[chan View]struct{}
}

// first is what Options.First does now, and the events whose run waits for it.
type first struct {
	ctx   context.Context
	stop  context.CancelFunc
	calls int
	by    []Event
}

func New(opts Options) *Runner {
	r := &Runner{opts: opts, wake: make(chan struct{}, 1), one: make(chan struct{}, 1), told: readTold(opts.File), others: readNames(opts.Names), view: View{Stand: Asking}, subs: map[chan View]struct{}{}}
	r.clock = newClock(func(e Event) {
		r.Say(e)
		if opts.Woke != nil {
			opts.Woke()
		}
	})
	if opts.Kalfa == nil {
		r.view.Stand = Off
	}
	r.view.Machines = r.machinesAt(r.view.Stand)
	return r
}

// View is what is known now.
func (r *Runner) View() View {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.view
}

// Subscribe gives the View and then each new one; a subscriber that falls behind gets
// only the newest. stop ends it.
func (r *Runner) Subscribe() (views <-chan View, stop func()) {
	c := make(chan View, 1)
	r.mu.Lock()
	defer r.mu.Unlock()
	c <- r.view
	r.subs[c] = struct{}{}
	return c, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.subs, c)
	}
}

// Say tells of an event. It does not block.
func (r *Runner) Say(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.opts.First != nil && e.comesAfterFirst():
		r.doFirst(e)
	case r.first != nil && e.waitsForFirst():
		r.first.keep(e)
	default:
		r.say(e)
	}
}

// doFirst has the run of an event wait for Options.First. The lock is held.
func (r *Runner) doFirst(e Event) {
	if r.first == nil {
		ctx, stop := context.WithTimeout(context.Background(), r.opts.FirstAtMost)
		r.first = &first{ctx: ctx, stop: stop}
		r.holdBack()
	}
	f := r.first
	f.calls++
	f.keep(e)
	go func() {
		r.opts.First(f.ctx)
		r.mu.Lock()
		defer r.mu.Unlock()
		if f.calls--; f.calls > 0 {
			return
		}
		f.stop()
		r.first = nil
		for _, e := range f.by {
			r.say(e)
		}
		r.poke()
	}()
}

func (f *first) keep(e Event) {
	if !slices.Contains(f.by, e) {
		f.by = append(f.by, e)
	}
}

// holdBack has the events that came just before Options.First began wait for it too: a
// focus can be here before the clock sees the wake. The lock is held.
func (r *Runner) holdBack() {
	var goes []Event
	for _, e := range r.by {
		if e.waitsForFirst() {
			r.first.keep(e)
		} else {
			goes = append(goes, e)
		}
	}
	r.by = goes
	if !slices.ContainsFunc(goes, Event.isLook) {
		r.looked = time.Time{}
	}
	if !slices.ContainsFunc(goes, func(e Event) bool { return !e.isLook() }) {
		r.due = time.Time{}
	}
}

// say keeps an event. The lock is held.
func (r *Runner) say(e Event) {
	if !r.wants(e) {
		return
	}
	r.isFor(e)
	if e.isLook() {
		if r.looked.IsZero() {
			r.looked = time.Now()
		}
	} else {
		if r.due.IsZero() {
			r.due = time.Now().Add(gather)
		}
		if e != Card { // what made the last runs fail can be over
			r.failedAt, r.wait = time.Time{}, 0
		}
	}
	r.poke()
}

// isFor keeps what the next run is for. The lock is held.
func (r *Runner) isFor(e Event) {
	if !slices.Contains(r.by, e) {
		r.by = append(r.by, e)
	}
}

// lookDue is when the run comes that a look asked for; zero for none. No look is lost: the
// other machine may have sent something right after the last run, or during it. One that
// comes too early waits. The lock is held.
func (r *Runner) lookDue() time.Time {
	if r.looked.IsZero() {
		return time.Time{}
	}
	if s := r.view.Sync; s != nil && s.State == kalfa.SyncInStep && !s.Busy && r.view.Fault == "" {
		return later(r.looked.Add(gather), r.asked.Add(fresh))
	}
	return later(r.looked, r.asked).Add(gather)
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// retryDue is when a failed run comes again; zero for never. The lock is held.
func (r *Runner) retryDue(window bool) time.Time {
	if r.failedAt.IsZero() {
		return time.Time{}
	}
	if window {
		return r.failedAt.Add(min(r.wait, againInWindow))
	}
	return r.failedAt.Add(r.wait)
}

func (r *Runner) window() bool { return r.opts.Window != nil && r.opts.Window() }

// Updating says that an update of kalfa begins. done says whether it came to a good end:
// then a run starts at once.
func (r *Runner) Updating() (done func(updated bool)) {
	if r.opts.Kalfa == nil {
		return func(bool) {}
	}
	r.isAt(updateRuns)
	return func(updated bool) {
		if !updated {
			r.isAt(noUpdate)
			return
		}
		r.isAt(updateDone)
		r.Say(Update)
	}
}

func (r *Runner) isAt(u update) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.update = u
	r.publish(r.view)
}

func (r *Runner) newKalfaRan() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.update == updateDone { // and no other one began meanwhile
		r.update = noUpdate
		r.publish(r.view)
	}
}

// wants says that an event is a reason for a run. The lock is held.
func (r *Runner) wants(e Event) bool {
	switch {
	case r.opts.Kalfa == nil:
		return false
	case r.view.Stand == Asking, r.view.Sync != nil, e == Update:
		return true
	}
	return e != Card && e != Network && time.Since(r.asked) >= offFor // only whether it syncs now is a question
}

func (r *Runner) poke() {
	select {
	case r.wake <- struct{}{}:
	default: // one is waiting already
	}
}

// Settled returns once no run goes on and no event waits for one or for Options.First, or
// when ctx ends. A wake that the clock did not see yet is an event too.
func (r *Runner) Settled(ctx context.Context) {
	r.clock.look()
	for r.stirs() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(gather / 4):
		}
	}
}

func (r *Runner) stirs() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.one) > 0 || !r.due.IsZero() || r.first != nil
}

// Run starts the syncs until ctx ends.
func (r *Runner) Run(ctx context.Context) {
	if r.opts.Kalfa == nil {
		if r.opts.Woke != nil || r.opts.First != nil {
			r.Say(Start)
			r.clock.run(ctx)
		}
		return
	}
	r.mu.Lock()
	r.timed = time.Now().Add(every)
	r.mu.Unlock()
	go r.clock.run(ctx)
	r.Say(Start)
	for {
		next := time.NewTimer(time.Until(r.next()))
		select {
		case <-ctx.Done():
			next.Stop()
			return
		case <-r.wake:
			next.Stop()
		case <-next.C:
			r.turn(ctx)
		}
	}
}

// next is when the loop has to look again. A window that opens in a long wait is no event,
// so with none the loop looks for one meanwhile.
func (r *Runner) next() time.Time {
	window := r.window()
	r.mu.Lock()
	defer r.mu.Unlock()
	at := r.timed
	if !window && !r.failedAt.IsZero() && r.first == nil {
		at = earliest(at, time.Now().Add(againInWindow))
	}
	return earliest(at, r.comes(window))
}

// comes is when the next run comes as far as it is known; zero for one that needs an
// event. While a run waits for Options.First, none comes by its time alone: it would be the
// first one after the wake. The lock is held.
func (r *Runner) comes(window bool) time.Time {
	at := earliest(r.due, r.lookDue())
	if r.first != nil {
		return at
	}
	at = earliest(at, r.retryDue(window))
	if window && r.view.Sync != nil {
		return earliest(at, r.timed)
	}
	return at
}

// earliest leaves out the times that are zero.
func earliest(times ...time.Time) (at time.Time) {
	for _, t := range times {
		if !t.IsZero() && (at.IsZero() || t.Before(at)) {
			at = t
		}
	}
	return at
}

// turn does the run that is due now, if there is one.
func (r *Runner) turn(ctx context.Context) {
	r.one <- struct{}{}
	defer func() { <-r.one }()
	if r.opts.First != nil {
		r.clock.look() // the run that is due would be the first one after a wake
	}
	if r.isDue(r.window()) {
		r.do(ctx, kalfa.SyncAsk{Code: true, Limit: limit})
	}
}

func (r *Runner) isDue(window bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	came := func(t time.Time) bool { return !t.IsZero() && !now.Before(t) }
	if r.first == nil && came(r.retryDue(window)) {
		r.isFor(retry)
		return true
	}
	if came(r.due) || came(r.lookDue()) {
		return true
	}
	if !came(r.timed) { // another run came before this one
		return false
	}
	r.timed = now.Add(every)
	if !window || r.view.Sync == nil || r.first != nil {
		return false
	}
	r.isFor(timer)
	return true
}

// Now does a run and waits for it, with a Limit of 0 as long as for any other one. It
// comes after one that goes on, which may have begun before the last change; that wait
// is in the limit too, and when nothing is left of it there is no run.
func (r *Runner) Now(ctx context.Context, ask kalfa.SyncAsk) View {
	if r.opts.Kalfa == nil {
		return r.View()
	}
	end := time.Now().Add(cmp.Or(ask.Limit, limit))
	waits, cancel := context.WithDeadline(ctx, end)
	defer cancel()
	select {
	case r.one <- struct{}{}:
	case <-waits.Done():
		return r.View()
	}
	defer func() { <-r.one }()
	ask.Limit = time.Until(end).Round(time.Second) // kalfa counts whole ones, and the way here took a moment
	r.mu.Lock()
	r.isFor(sleeps)
	r.mu.Unlock()
	r.do(ctx, ask)
	return r.View()
}

// do has kalfa do one sync. Where it is not known that this machine syncs, that is the
// first question. The one run is held.
//
// A run ends by itself at its limit, so nothing stops it before: a sync that is cut off
// can leave a lock behind.
func (r *Runner) do(ctx context.Context, ask kalfa.SyncAsk) {
	ctx = context.WithoutCancel(ctx)
	r.mu.Lock()
	defer r.plan(time.Now(), r.by)
	r.traced = r.traced || slices.Contains(r.by, Wake) || slices.Contains(r.by, Network)
	r.due, r.failedAt, r.looked, r.by = time.Time{}, time.Time{}, time.Time{}, nil
	syncs := r.view.Sync != nil
	if r.update == updateDone { // one that begins now is with the new kalfa
		defer r.newKalfaRan()
	}
	r.mu.Unlock()
	if !syncs {
		if on, _ := r.take(r.opts.Kalfa.SyncState(ctx)); !on {
			r.meet(ctx, true) // the machine of an old kalfa may share its memory all the same
			return
		}
	}
	if !r.begins() {
		return
	}
	_, took := r.take(r.opts.Kalfa.RunSync(ctx, ask))
	r.ended()
	r.meet(ctx, took) // a machine says its name with the first thing that it sends
}

// Leave has no sync begin any more, since another core takes over. One that goes on comes
// to its end.
func (r *Runner) Leave() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.leaves = true
}

// Syncs says that a sync of this core goes on. The Busy of the View is also for one of
// another process, and stays until kalfa's next answer.
func (r *Runner) Syncs() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.syncs
}

// meet learns the names of the other machines, where they are not known or new.
func (r *Runner) meet(ctx context.Context, anew bool) {
	v := r.View()
	if v.Stand != On && v.Stand != Old || !anew && r.knows() {
		return
	}
	names, err := r.opts.Kalfa.OtherMachines(ctx)
	if err != nil { // those from before stay, also where kalfa does not know the command
		if !errors.Is(err, kalfa.ErrOld) {
			log.Printf("memory sync: the names of the other machines: %v", err)
		}
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.named = true
	r.keepNames(names)
	r.publish(r.view)
}

func (r *Runner) knows() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.named
}

// begins shows that a sync goes on, unless this core leaves.
func (r *Runner) begins() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.leaves {
		return false
	}
	r.syncs = true
	next := *r.view.Sync
	next.Busy = true
	r.publish(View{Stand: On, Sync: &next, Fault: r.view.Fault})
	return true
}

func (r *Runner) ended() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.syncs = false
}

// take keeps an answer of kalfa's. It says whether this machine syncs, and whether the
// sync brought something here.
func (r *Runner) take(answer kalfa.SyncAnswer, err error) (syncs, took bool) {
	r.mu.Lock()
	was := r.view.Sync
	next := View{Stand: On, Sync: &answer.Sync}
	switch {
	case errors.Is(err, kalfa.ErrOld):
		next = View{Stand: Old}
	case errors.Is(err, kalfa.ErrNotInstalled):
		next = View{Stand: Missing}
	case err != nil && was == nil && r.view.Stand != Asking: // there was no sync to tell of
		next = r.view
	case err != nil:
		next = View{Stand: r.view.Stand, Fault: err.Error()}
		if was != nil {
			before := *was
			before.Busy = false
			next.Sync = &before
		}
	case !answer.Syncs:
		next = View{Stand: Off}
		r.named = false
		r.keepNames(nil)
	}
	r.asked = time.Now()
	r.publish(next)
	r.mu.Unlock()
	took = len(answer.Changed) > 0 || was != nil && next.Sync != nil && !same(was.Taken, next.Sync.Taken)
	if took && r.opts.Took != nil {
		r.opts.Took(answer.Changed)
	}
	return next.Sync != nil, took
}

func same(a, b *time.Time) bool { return a == b || a != nil && b != nil && a.Equal(*b) }

// plan says when the next run comes after one that began then and has ended. What blocks a
// sync is still there in a moment, since a person has to take it away: such a run did not
// fail.
func (r *Runner) plan(began time.Time, by []Event) {
	window := r.window()
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	r.timed = now.Add(every)
	s := r.view.Sync
	failed := r.view.Fault != "" || s != nil && (s.Busy || s.State == kalfa.SyncWaiting || s.State == kalfa.SyncOffline)
	if failed {
		r.failedAt, r.wait = now, min(max(again, 2*r.wait), againAtMost)
		r.poke()
	} else {
		r.failedAt, r.wait = time.Time{}, 0
	}
	if r.traced && (failed || s != nil) {
		r.trace(by, r.asked.Sub(began), r.comes(window))
	}
	r.traced = r.traced && failed
}

// trace writes the line of a run. From a wake or the network to the first run that did not
// fail each has one, also where the state stays the same: the log then says why it was not
// in step sooner. The lock is held.
func (r *Runner) trace(by []Event, took time.Duration, next time.Time) {
	result, comes := says(r.view), "with an event"
	if s := r.view.Sync; s != nil && s.Busy {
		result += ", while another process syncs"
	}
	if !next.IsZero() {
		comes = "in " + max(0, time.Until(next)).Round(time.Second).String()
	}
	log.Printf("memory sync: a run started by %s took %v: %s; the next one comes %s", joined(by), took.Round(10*time.Millisecond), result, comes)
}

func joined(events []Event) string {
	var names []string
	for _, e := range events {
		names = append(names, string(e))
	}
	return strings.Join(names, " and ")
}

// publish completes the View with the other machines and the block, and hands it to the
// subscribers when it differs from the last one. The lock is held.
func (r *Runner) publish(next View) {
	next.Machines = r.machinesAt(next.Stand)
	next.Block = r.blockIn(next)
	next.Updating = r.update != noUpdate
	was := r.view
	if reflect.DeepEqual(was, next) {
		return
	}
	if says(was) != says(next) {
		log.Printf("memory sync: %s", says(next))
	}
	r.view = next
	for c := range r.subs {
		select { // only the newest View counts
		case <-c:
		default:
		}
		c <- next
	}
}

// says is a View for the log. The reason of a block can name what the Operator wrote.
func says(v View) string {
	switch s := v.Sync; {
	case v.Fault != "":
		return "no answer: " + v.Fault
	case s == nil:
		return string(v.Stand)
	case v.Block != nil:
		return s.State + " (" + v.Block.Kind + ")"
	default:
		return s.State
	}
}
