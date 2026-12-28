package updates

import (
	"context"
	"errors"
	"log"
	"reflect"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/versions"
)

const (
	// Every is how often booster looks for a release.
	Every = time.Hour
	// first is how long after the core's start it looks at the latest. By then a new
	// version is through its trial: one that is still on trial is nothing to go back to.
	first = 2 * versions.TrialTime
	// often is how often it looks whether the Operator's hands rest, while a release
	// waits for them.
	often = 5 * time.Second
)

var (
	// ErrNever says that this booster does not update itself.
	ErrNever = errors.New("this booster is a build of a checkout and does not update itself")
	// ErrNothingNew says that there is no release to take.
	ErrNothingNew = errors.New("no release is out that is newer than this booster")
)

// Options is what an Updater needs.
type Options struct {
	Source Source
	Own    versions.Build
	// Item is the installed booster, and Built is when it was built.
	Item  versions.Item
	Built time.Time
	Store versions.Store
	// File keeps which change of the version a window showed last.
	File string
	// Every is how often it looks for a release; zero for a booster that does not
	// update itself.
	Every time.Duration
	// On says whether a release takes over by itself.
	On func() bool
	// Rest says that the Operator's hands are on no window of booster.
	Rest func() bool
	// Install lets a version take the place of this one, and Back the version before.
	// Each returns an error only when it did not.
	Install func(versions.Item) error
	Back    func() error
}

// Updater looks for a new release and tells the windows of it. The release takes over
// at the Operator's click, or by itself once their hands rest. By itself it never
// replaces a local build, and it leaves a version that was taken back.
type Updater struct {
	opts Options
	wake chan struct{} // something was asked for, or a setting changed

	mu   sync.Mutex
	asks asks
	view View
	subs map[chan View]struct{}

	// The rest is Run's alone.
	due       time.Time       // when the next look comes
	newest    *Release        // newer than this version; nil for none
	takenBack bool            // this machine took newest back
	got       *got            // what waits to take over
	tried     versions.Number // the release that did not take over
}

// asks is what the Operator clicked and Run did not begin yet.
type asks struct {
	look bool
	way  Way
}

type got struct {
	number versions.Number
	item   versions.Item
}

func New(opts Options) *Updater {
	u := &Updater{opts: opts, wake: make(chan struct{}, 1), subs: map[chan View]struct{}{}}
	u.view = View{Number: opts.Own.Number, Commit: opts.Own.Commit, Looks: opts.Every != 0}
	if opts.Own.Number != "" {
		u.view.Page = releasePage + opts.Own.Number
	}
	if u.view.Looks {
		u.view.News = newsFor(opts)
	}
	return u
}

// View is what is known now.
func (u *Updater) View() View {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.view
}

// Subscribe gives the View and then each new one; a subscriber that falls behind gets
// only the newest. stop ends it.
func (u *Updater) Subscribe() (views <-chan View, stop func()) {
	c := make(chan View, 1)
	u.mu.Lock()
	defer u.mu.Unlock()
	c <- u.view
	u.subs[c] = struct{}{}
	return c, func() {
		u.mu.Lock()
		defer u.mu.Unlock()
		delete(u.subs, c)
	}
}

// change changes the View and tells of it. Its parts are never changed in place.
func (u *Updater) change(f func(*View)) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.changeHeld(f)
}

func (u *Updater) changeHeld(f func(*View)) {
	before := u.view
	f(&u.view)
	if reflect.DeepEqual(before, u.view) {
		return
	}
	for c := range u.subs {
		select { // only the newest counts
		case <-c:
		default:
		}
		c <- u.view
	}
}

// Changed says that a setting changed.
func (u *Updater) Changed() {
	select {
	case u.wake <- struct{}{}:
	default: // one is waiting already
	}
}

// Look has it look for a release now. The View says what came of it.
func (u *Updater) Look() error {
	return u.ask(func(v *View) error {
		u.asks.look, v.Looking = true, true
		return nil
	})
}

// Update has the new release take over now. It returns at once, since a takeover waits
// for the answer to each request: the View says that it goes on, and why it did not.
func (u *Updater) Update() error {
	return u.ask(func(v *View) error {
		if v.New == nil {
			return ErrNothingNew
		}
		u.goes(v, ToNew)
		return nil
	})
}

// Back has the version before take over now, and returns at once as Update does.
func (u *Updater) Back() error {
	return u.ask(func(v *View) error {
		if v.Before == nil {
			return versions.ErrNoneBefore
		}
		u.goes(v, ToBefore)
		return nil
	})
}

func (u *Updater) goes(v *View, way Way) {
	if v.Goes == "" { // else one is on its way
		u.asks.way, v.Goes, v.Refused = way, way, nil
	}
}

func (u *Updater) ask(f func(*View) error) (err error) {
	if u.opts.Every == 0 {
		return ErrNever
	}
	u.change(func(v *View) { err = f(v) })
	u.Changed()
	return err
}

// Shown says that a window told the Operator of the change at that time.
func (u *Updater) Shown(at time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if n := u.view.News; n == nil || !n.At.Equal(at) {
		return
	}
	if err := jsonfile.Write(u.opts.File, told{at}); err != nil {
		log.Printf("keep that a window told of the last change of the version: %v", err)
	}
	u.changeHeld(func(v *View) { v.News = nil })
}

// Run works until ctx ends. Only the core that has the instance's lock runs it.
func (u *Updater) Run(ctx context.Context) {
	if u.opts.Every == 0 {
		return
	}
	u.due = time.Now().Add(min(first, u.opts.Every))
	before := beforeOf(ctx, u.opts)
	u.change(func(v *View) { v.Before = before })
	for {
		select {
		case <-ctx.Done():
			return
		case <-u.wake:
		case <-time.After(u.wait()):
		}
		u.step(ctx)
	}
}

// wait is how long nothing is due.
func (u *Updater) wait() time.Duration {
	wait := time.Until(u.due)
	if u.got != nil && u.byItself() {
		wait = min(wait, often)
	}
	return wait
}

// step does what is asked for and what is due.
func (u *Updater) step(ctx context.Context) {
	u.mu.Lock()
	asked := u.asks
	u.asks = asks{}
	u.mu.Unlock()
	if asked.look || !time.Now().Before(u.due) {
		u.look(ctx)
	}
	u.tellNew()
	switch {
	case ctx.Err() != nil:
	case asked.way == ToBefore:
		u.ends(ToBefore, u.opts.Back())
	case asked.way == ToNew:
		u.ends(ToNew, u.take(ctx))
	case u.byItself():
		u.takeOnceTheyRest(ctx)
	}
}

// byItself says whether the newest release takes over with no click.
func (u *Updater) byItself() bool {
	return u.newest != nil && !u.isLeft() && u.opts.Own.Number != "" && u.opts.On()
}

func (u *Updater) isLeft() bool { return u.takenBack || u.newest.Number == u.tried }

// tellNew has the View say what is known of the newest release.
func (u *Updater) tellNew() {
	var n *Newer
	if u.newest != nil {
		n = &Newer{Number: u.newest.Number.String(), Page: u.newest.page, Left: u.isLeft(), ByItself: u.byItself()}
	}
	u.change(func(v *View) { v.New = n })
}

// look asks for the newest release.
func (u *Updater) look(ctx context.Context) {
	u.change(func(v *View) { v.Looking = true })
	err := u.findNewest(ctx)
	if ctx.Err() != nil {
		return
	}
	fault := ""
	if err != nil {
		log.Printf("look for a new release: %v", err)
		fault = err.Error()
	}
	now := time.Now().Round(0)
	u.due = now.Add(u.opts.Every)
	u.change(func(v *View) { v.Looking, v.Looked, v.Fault = false, now, fault })
}

func (u *Updater) findNewest(ctx context.Context) error {
	newest, err := u.opts.Source.Newest(ctx)
	if err != nil && !errors.Is(err, ErrNone) {
		return err
	}
	if err != nil || !u.isNews(newest) {
		u.newest = nil
		return nil
	}
	back, err := u.opts.Store.TakenBack(newest.commit)
	if err != nil {
		return err
	}
	u.newest, u.takenBack = &newest, back
	return nil
}

// isNews says whether a release is newer than this version. A local build has no number,
// so what came out after it was built is newer, unless it is the same commit.
func (u *Updater) isNews(r Release) bool {
	if u.opts.Own.Number == "" {
		return r.commit != u.opts.Own.Commit && r.out.After(u.opts.Built)
	}
	return u.opts.Own.Before(r.Number)
}

// takeOnceTheyRest gets the newest release, and lets it take over when the Operator's
// hands rest.
func (u *Updater) takeOnceTheyRest(ctx context.Context) {
	if err := u.get(ctx); err != nil {
		if ctx.Err() == nil {
			log.Printf("the update by itself: %v", err)
		}
		return // the next look tries it again
	}
	if u.asked() || !u.opts.Rest() {
		return
	}
	log.Printf("booster %v takes over by itself", u.newest.Number)
	u.change(func(v *View) { v.Goes, v.Refused = ToNew, nil })
	u.ends(ToNew, u.take(ctx))
}

// asked says whether the Operator clicked meanwhile.
func (u *Updater) asked() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.asks != asks{}
}

// get brings the newest release to this machine, unless it is there.
func (u *Updater) get(ctx context.Context) error {
	if u.got != nil && u.got.number == u.newest.Number {
		return nil
	}
	u.got = nil // the folder holds one version
	room, err := u.opts.Store.Next()
	if err != nil {
		return err
	}
	item, err := u.newest.Get(ctx, room)
	if err != nil {
		return err
	}
	log.Printf("booster %v is here", u.newest.Number)
	u.got = &got{u.newest.Number, item}
	return nil
}

// take lets the newest release take over. One that did not is left until the next start.
func (u *Updater) take(ctx context.Context) error {
	if u.newest == nil {
		return ErrNothingNew // it was withdrawn since the click
	}
	if err := u.get(ctx); err != nil {
		return err
	}
	item := u.got.item
	u.tried, u.got = u.got.number, nil
	return u.opts.Install(item)
}

// ends says why another version did not take over. With no error this core is about to
// give its place, and the windows have the next word from the other one.
func (u *Updater) ends(way Way, err error) {
	if err == nil {
		return
	}
	log.Printf("%s does not take over: %v", map[Way]string{ToNew: "the new version", ToBefore: "the version before"}[way], err)
	refusal := &Refusal{Way: way, Why: err.Error(), At: time.Now().Round(0)}
	u.change(func(v *View) { v.Goes, v.Refused = "", refusal })
	u.tellNew()
}
