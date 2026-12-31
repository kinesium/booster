package updates

import (
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/devbuild"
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
	// everyDev is how often a machine that follows develop looks while a window is open,
	// aloneDev with none, and buildAgain when it tries a build again that failed.
	everyDev   = time.Minute
	aloneDev   = 10 * time.Minute
	buildAgain = 30 * time.Minute

	neverLooks = "it runs with -updates-every 0, as every instance but main does unless it is told otherwise"
)

var (
	// ErrNever says that this booster does not update itself.
	ErrNever = errors.New("this booster is a build of a checkout and does not update itself")
	// ErrNothingNew says that there is no release to take.
	ErrNothingNew = errors.New("no version is here that is newer than this booster")
)

// Develop finds and makes the builds of a machine that follows develop;
// *devbuild.Source is the one that does.
type Develop interface {
	Newest(ctx context.Context, own devbuild.Own) (devbuild.Found, error)
	Build(ctx context.Context, commit, dir string) (versions.Item, error)
}

// Options is what an Updater needs.
type Options struct {
	Source Source
	// Develop is for a machine whose Follows says so; nil Follows is one of releases.
	Develop Develop
	Follows func() Follows
	// Window says that a window is open, and Before does what comes before a look that nobody
	// clicked for.
	Window func() bool
	Before func(context.Context)
	// OnTrial says that the version that runs came just now.
	OnTrial bool
	Own     versions.Build
	// Item is the installed booster, and Built is when it was built.
	Item  versions.Item
	Built time.Time
	Store versions.Store
	// File keeps which change of the version a window showed last.
	File string
	// Every is how often it looks for a release, and at the longest for a commit of
	// develop; zero for a booster that does not update itself.
	Every time.Duration
	// On says whether another version takes over by itself.
	On func() bool
	// Rest says that the Operator's hands are on no window of booster.
	Rest func() bool
	// Install lets a version take the place of this one, and Back the version before.
	// Each returns an error only when it did not.
	Install func(versions.Item) error
	Back    func() error
}

// Updater looks for a new version, a release or a commit of develop, and tells the
// windows of it. It takes over at the Operator's click, or by itself once their hands
// rest. By itself a release never replaces a local build, a commit of develop never
// replaces the try of a branch that it does not have, and none comes that was taken back.
type Updater struct {
	opts Options
	wake chan struct{} // something was asked for, or a setting changed

	mu   sync.Mutex
	asks asks
	stop context.CancelFunc // ends the look or the build that goes on; nil for none
	skip context.CancelFunc // ends what goes on before a look; nil for nothing
	view View
	subs map[chan View]struct{}

	// The rest is Run's alone.
	origin    versions.Origin // of the version that runs
	follows   Follows
	due       time.Time  // when the next look comes
	fault     string     // of the last look
	newest    *candidate // newer than this version; nil for none
	takenBack bool       // this machine took newest back
	waits     *Waiting   // newer than newest, and not to be had
	got       *got       // what waits to take over
	tried     string     // the one that did not take over
	unbuilt   *Waiting   // the one that could not be built, until again; nil for none
	again     time.Time
	pace      string // how often it looks, as the log has it
}

// asks is what the Operator clicked, or what happened, and Run did not begin yet.
type asks struct {
	look, soon bool
	way        Way
}

// candidate is a version that is newer than this one.
type candidate struct {
	Newer
	id     string
	commit string
	get    func(ctx context.Context, dir string) (versions.Item, error)
}

type got struct {
	id   string
	item versions.Item
}

func New(opts Options) *Updater {
	if opts.Follows == nil || opts.Develop == nil {
		opts.Follows = func() Follows { return Releases }
	}
	u := &Updater{opts: opts, wake: make(chan struct{}, 1), subs: map[chan View]struct{}{}, follows: opts.Follows()}
	u.view = View{Number: opts.Own.Number, Commit: opts.Own.Commit, Changed: opts.Own.Changed, Looks: opts.Every != 0, Follows: u.follows}
	if opts.Own.Number != "" {
		u.view.Page = releasePage + opts.Own.Number
	}
	if !u.view.Looks {
		u.view.Idle = neverLooks
	} else {
		u.origin = opts.Store.OriginOf(opts.Own.Commit)
		if opts.Own.Changed {
			u.origin = versions.Origin{Is: versions.Local} // no commit has what it does
		}
		u.view.News = newsFor(opts, u.origin)
		u.tellOrigin()
	}
	return u
}

// tellOrigin has the View say where a build with no number came from.
func (u *Updater) tellOrigin() {
	if u.opts.Own.Number != "" {
		return
	}
	page := ""
	if u.isBuiltHere() {
		page = commitPage + u.opts.Own.Commit
	}
	u.change(func(v *View) { v.Is, v.Branch, v.Page = u.origin.Is, u.origin.Branch, page })
}

// isBuiltHere says whether this machine built the version that runs from a commit that
// GitHub has.
func (u *Updater) isBuiltHere() bool {
	return u.origin.Is == versions.Dev || u.origin.Is == versions.Try
}

// pageOf is what is new in a commit of develop, on the web. GitHub may not know the commit
// of a local build, and then it is the page of that commit alone.
func (u *Updater) pageOf(commit string) string {
	if u.opts.Own.Commit != "" && (u.opts.Own.Number != "" || u.isBuiltHere()) {
		return comparePage + u.opts.Own.Commit + "..." + commit
	}
	return commitPage + commit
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

// Soon has it look once what comes before a look is done: the machine is awake again, or
// has its network again.
func (u *Updater) Soon() {
	u.mu.Lock()
	u.asks.soon = true
	u.mu.Unlock()
	u.Changed()
}

// Look has it look for another version now. The View says what came of it.
func (u *Updater) Look() error {
	return u.ask(func(v *View) error {
		u.asks.look, v.Looking = true, true
		if u.skip != nil {
			u.skip()
		}
		return nil
	})
}

// Update has the new version take over now. It returns at once, since a takeover waits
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
	if v.Goes != "" {
		return // one is on its way
	}
	u.asks.way, v.Goes, v.Refused = way, way, nil
	if u.stop != nil {
		u.stop()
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
		log.Printf("booster does not look for new versions: %s", neverLooks)
		return
	}
	u.due = time.Now().Add(min(first, u.opts.Every))
	if u.follows == Dev && !u.opts.OnTrial {
		u.due = time.Now().Add(min(often, u.opts.Every))
	}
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

func (u *Updater) every() time.Duration {
	if u.follows == Dev {
		return min(everyDev, u.opts.Every)
	}
	return u.opts.Every
}

// step does what is asked for and what is due.
func (u *Updater) step(ctx context.Context) {
	u.mu.Lock()
	asked := u.asks
	u.asks = asks{}
	u.mu.Unlock()
	if asked.way == "" {
		u.untilAsked(ctx, func(ctx context.Context) { u.finds(ctx, asked) })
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

// untilAsked does work that ends once the Operator asks for another version, since a
// build takes minutes on a busy machine.
func (u *Updater) untilAsked(ctx context.Context, work func(context.Context)) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	u.mu.Lock()
	if u.asks.way != "" {
		stop()
	}
	u.stop = stop
	u.mu.Unlock()
	work(ctx)
	u.mu.Lock()
	u.stop = nil
	u.mu.Unlock()
}

// finds looks for another version when that is asked for or due, and has the newest of
// develop here.
func (u *Updater) finds(ctx context.Context, asked asks) {
	if asked.look {
		u.unbuilt = nil // the Operator may have repaired what a build needs
	}
	isNew := u.follow()
	u.tellPace()
	switch {
	case isNew, asked.look:
		u.look(ctx)
	case asked.soon, !time.Now().Before(u.due) && u.isWatched():
		u.before(ctx)
		u.look(ctx)
	case !time.Now().Before(u.due):
		u.due = time.Now().Add(u.every())
	}
	u.build(ctx)
}

// before does what comes before a look, until the Operator asks for one.
func (u *Updater) before(ctx context.Context) {
	if u.opts.Before == nil {
		return
	}
	ctx, skip := context.WithCancel(ctx)
	defer skip()
	u.mu.Lock()
	if u.asks.look {
		skip()
	}
	u.skip = skip
	u.mu.Unlock()
	u.opts.Before(ctx)
	u.mu.Lock()
	u.skip = nil
	u.mu.Unlock()
}

// follow takes in what the machine follows now, and says whether that is new.
func (u *Updater) follow() bool {
	now := u.opts.Follows()
	if now == u.follows {
		return false
	}
	u.follows, u.newest, u.waits, u.got = now, nil, nil, nil
	u.change(func(v *View) { v.Follows, v.Fault, v.InDevelop = now, "", nil })
	return true
}

// isWatched says whether the look that is due comes: with no window open one of develop
// waits until the last is old.
func (u *Updater) isWatched() bool {
	return u.follows != Dev || u.hasWindow() || time.Since(u.View().Looked) >= u.alone()
}

func (u *Updater) hasWindow() bool { return u.opts.Window == nil || u.opts.Window() }

func (u *Updater) alone() time.Duration { return min(aloneDev, u.opts.Every) }

// tellPace has the log say how often it looks, at each change of that.
func (u *Updater) tellPace() {
	pace := fmt.Sprintf("booster looks for a new release every %v", u.every())
	switch {
	case u.follows == Dev && u.hasWindow():
		pace = fmt.Sprintf("booster looks for a new commit of develop every %v, since a window is open", u.every())
	case u.follows == Dev:
		pace = fmt.Sprintf("booster looks for a new commit of develop only every %v, since no window is open", u.alone())
	}
	if pace != u.pace {
		log.Print(pace)
	}
	u.pace = pace
}

// byItself says whether the newest version takes over with no click.
func (u *Updater) byItself() bool {
	return u.newest != nil && !u.isLeft() && (u.follows == Dev || u.opts.Own.Number != "") && u.opts.On()
}

func (u *Updater) isLeft() bool { return u.takenBack || u.newest.id == u.tried }

// tellNew has the View say what is known of the newest version. A build of develop is
// told of once it is here, or as one that was left.
func (u *Updater) tellNew() {
	var n *Newer
	if u.newest != nil && (u.follows != Dev || u.isHere() || u.isLeft()) {
		of := u.newest.Newer
		of.Left, of.ByItself = u.isLeft(), u.byItself()
		n = &of
	}
	waits := u.waits
	u.change(func(v *View) { v.New, v.Waits = n, waits })
}

func (u *Updater) isHere() bool { return u.got != nil && u.newest != nil && u.got.id == u.newest.id }

// look asks for the newest version.
func (u *Updater) look(ctx context.Context) {
	u.change(func(v *View) { v.Looking = true })
	err := u.findNewest(ctx)
	if ctx.Err() != nil {
		u.due = time.Now()
		u.change(func(v *View) { v.Looking = false })
		return
	}
	fault := ""
	if err != nil {
		fault = err.Error()
	}
	if fault != "" && fault != u.fault { // once, and not each minute
		log.Printf("look for a new version: %v", err)
	}
	u.fault = fault
	now := time.Now().Round(0)
	u.due = now.Add(u.every())
	u.change(func(v *View) { v.Looking, v.Looked, v.Fault = false, now, fault })
}

func (u *Updater) findNewest(ctx context.Context) error {
	find := u.findRelease
	if u.follows == Dev {
		find = u.findOnDevelop
	}
	newest, err := find(ctx)
	if err != nil {
		return err
	}
	if newest == nil {
		u.newest = nil
		return nil
	}
	back, err := u.opts.Store.TakenBack(newest.commit)
	if err != nil {
		return err
	}
	u.newest, u.takenBack = newest, back
	return nil
}

func (u *Updater) findRelease(ctx context.Context) (*candidate, error) {
	r, err := u.opts.Source.Newest(ctx)
	if errors.Is(err, ErrNone) || err == nil && !u.isNews(r) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	number := r.Number.String()
	return &candidate{Newer: Newer{Number: number, Page: r.page}, id: number, commit: r.commit, get: r.Get}, nil
}

// isNews says whether a release is newer than this version. A local build has no number,
// so what came out after it was built is newer, unless it is the same commit. To a build
// of develop or of a branch each release is: the machine follows the releases again.
func (u *Updater) isNews(r Release) bool {
	if u.opts.Own.Number == "" {
		return r.commit != u.opts.Own.Commit && (r.out.After(u.opts.Built) || u.isBuiltHere())
	}
	return u.opts.Own.Before(r.Number)
}

func (u *Updater) findOnDevelop(ctx context.Context) (*candidate, error) {
	own := devbuild.Own{Commit: u.opts.Own.Commit, Built: u.opts.Built, Try: u.origin.Is == versions.Try}
	found, err := u.opts.Develop.Newest(ctx, own)
	if err != nil {
		return nil, err
	}
	if own.Try && found.InDevelop {
		u.origin = versions.Origin{Is: versions.Dev, Commit: own.Commit}
		if err := u.opts.Store.Comes(u.origin); err != nil {
			log.Printf("the end of the try: %v", err)
		}
		log.Print("develop has the branch of this try, so the next good commit takes its place")
		u.tellOrigin()
	}
	if own.Commit != "" && u.opts.Own.Number == "" && u.origin.Is == versions.Local {
		u.change(func(v *View) { v.InDevelop = &found.InDevelop })
	}
	u.waits = nil
	if w := found.Waits; w != nil {
		u.waits = &Waiting{Commit: w.Hash, Title: w.Title, Page: u.pageOf(w.Hash), Is: string(found.Is)}
	}
	if found.New == nil {
		return nil, nil
	}
	hash := found.New.Hash
	return &candidate{
		Newer: Newer{Commit: hash, Title: found.New.Title, Page: u.pageOf(hash)}, id: hash, commit: hash,
		get: func(ctx context.Context, dir string) (versions.Item, error) {
			item, err := u.opts.Develop.Build(ctx, hash, dir)
			if err != nil {
				return "", err
			}
			if said, err := versionOf(ctx, item); err != nil {
				return "", fmt.Errorf("the build does not run on this system: %w: %s", err, said)
			}
			return item, nil
		},
	}, nil
}

// build makes the newest build of develop, so that it is here before anybody is told of
// it. One that fails is tried again later, or when the Operator has it look.
func (u *Updater) build(ctx context.Context) {
	if ctx.Err() != nil || u.follows != Dev || u.newest == nil || u.isHere() || u.isLeft() {
		return
	}
	if u.unbuilt != nil && u.unbuilt.Commit == u.newest.commit && time.Now().Before(u.again) {
		u.waits = u.unbuilt
		return
	}
	waits := func(is, why string) *Waiting {
		return &Waiting{Commit: u.newest.commit, Title: u.newest.Title, Page: u.newest.Page, Is: is, Why: why}
	}
	now := waits(builds, "")
	u.change(func(v *View) { v.Waits = now })
	err := u.get(ctx)
	if err == nil || ctx.Err() != nil {
		return
	}
	log.Printf("the build of develop: %v", err)
	u.unbuilt, u.again = waits(unbuilt, err.Error()), time.Now().Add(buildAgain)
	u.waits = u.unbuilt
}

// takeOnceTheyRest gets the newest version, and lets it take over when the Operator's
// hands rest.
func (u *Updater) takeOnceTheyRest(ctx context.Context) {
	if u.follows == Dev && !u.isHere() {
		return // it could not be built
	}
	if err := u.get(ctx); err != nil {
		if ctx.Err() == nil {
			log.Printf("the update by itself: %v", err)
		}
		return // the next look tries it again
	}
	if u.asked() || !u.opts.Rest() {
		return
	}
	log.Printf("%s takes over by itself", u.newest.name())
	u.change(func(v *View) { v.Goes, v.Refused = ToNew, nil })
	u.ends(ToNew, u.take(ctx))
}

// asked says whether the Operator clicked meanwhile.
func (u *Updater) asked() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.asks != asks{}
}

// get brings the newest version to this machine, unless it is there.
func (u *Updater) get(ctx context.Context) error {
	if u.isHere() {
		return nil
	}
	u.got = nil // the folder holds one version
	room, err := u.opts.Store.Next()
	if err != nil {
		return err
	}
	item, err := u.newest.get(ctx, room)
	if err != nil {
		return err
	}
	log.Printf("%s is here", u.newest.name())
	u.got = &got{u.newest.id, item}
	return nil
}

// take lets the newest version take over. One that did not is left until the next start.
func (u *Updater) take(ctx context.Context) error {
	if u.newest == nil {
		return ErrNothingNew // it was withdrawn since the click
	}
	if err := u.get(ctx); err != nil {
		return err
	}
	if u.follows == Dev {
		if err := u.opts.Store.Comes(versions.Origin{Is: versions.Dev, Commit: u.newest.commit}); err != nil {
			return err
		}
	}
	item := u.got.item
	u.tried, u.got = u.got.id, nil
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
