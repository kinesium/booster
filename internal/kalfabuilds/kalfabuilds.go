package kalfabuilds

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/kalfa"
)

const (
	lookEvery     = time.Minute
	askAnewEvery  = 10 * time.Minute
	askBusyEvery  = 3 * time.Second
	endsAtTheStop = 5 * time.Second

	neverAsks = "this booster runs with -kalfa-first 0, as every instance but main does unless it is told otherwise"
)

var ErrNoneBefore = errors.New("this machine keeps no kalfa from before the one that runs")

type Kalfa interface {
	UpdateBuild(ctx context.Context, again bool) (kalfa.Builds, error)
	BuildState(ctx context.Context) (kalfa.Builds, error)
	BackToBuild(ctx context.Context, by string) (kalfa.Builds, error)
	Build() string
	Program() string
}

type Options struct {
	Kalfa    Kalfa
	ByItself bool
	Window   func() bool
	Switched func(ctx context.Context)
	File     string
}

type NewsKind string

const (
	Blocked   NewsKind = "blocked"
	Fell      NewsKind = "fell"
	Installed NewsKind = "installed"
)

type News struct {
	Is  NewsKind `json:"is"`
	Key string   `json:"key"`
}

type View struct {
	Builds *kalfa.Builds `json:"builds,omitempty"`
	Runs   bool          `json:"runs"`
	Fault  string        `json:"fault,omitempty"`
	Idle   string        `json:"idle,omitempty"`
	News   []News        `json:"news"`
}

type kept struct {
	Last *kalfa.Builds       `json:"last,omitempty"`
	Told map[NewsKind]string `json:"told,omitempty"`
}

type run struct {
	again   bool
	offline bool
	err     error
	ended   chan struct{}
}

type Runner struct {
	opts Options
	life context.Context
	end  context.CancelFunc

	clicks sync.Mutex

	mu       sync.Mutex
	run      *run
	backs    int
	kept     kept
	answered bool
	fault    string
	asked    time.Time
	askedOf  string
	view     View
	subs     map[chan View]struct{}
}

func New(opts Options) *Runner {
	life, end := context.WithCancel(context.Background())
	r := &Runner{opts: opts, life: life, end: end, kept: read(opts.File), subs: map[chan View]struct{}{}}
	r.view = r.seen()
	return r
}

func read(file string) (k kept) {
	if file != "" {
		if _, err := jsonfile.Read(file, &k); err != nil {
			log.Printf("the builds of kalfa: %v; what the Operator was told is told again", err)
			k = kept{}
		}
	}
	if k.Told == nil {
		k.Told = map[NewsKind]string{}
	}
	return k
}

func (r *Runner) View() View {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.view
}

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

func (r *Runner) First(ctx context.Context) {
	if !r.opts.ByItself {
		return
	}
	goesOn, isNew := r.begin(false)
	if !goesOn.wait(ctx) || isNew || !goesOn.offline {
		return
	}
	goesOn, _ = r.begin(false)
	goesOn.wait(ctx)
}

func (r *Runner) Run(ctx context.Context) {
	if !r.opts.ByItself {
		log.Printf("kalfa is not brought up to date by itself: %s", neverAsks)
		return
	}
	tick := time.NewTicker(lookEvery)
	defer tick.Stop()
	pace := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		hasWindow := r.opts.Window()
		if now := r.pace(hasWindow); now != pace {
			log.Print(now)
			pace = now
		}
		if r.isDue(hasWindow) {
			r.begin(false)
		}
	}
}

func (r *Runner) pace(hasWindow bool) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.kept.Last == nil:
		return fmt.Sprintf("kalfa: it follows no develop that booster knows of, so it is asked every %v", askAnewEvery)
	case hasWindow:
		return fmt.Sprintf("kalfa: it looks for a new commit of its develop every %v, since a window is open", lookEvery)
	}
	return fmt.Sprintf("kalfa: it looks for a new commit of its develop only every %v, since no window is open", askAnewEvery)
}

func (r *Runner) isDue(hasWindow bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return time.Since(r.asked) >= askAnewEvery || hasWindow && (r.kept.Last != nil || r.askedOf != r.opts.Kalfa.Build())
}

func (r *Runner) Follows(ctx context.Context) bool {
	now, err := r.opts.Kalfa.BuildState(ctx)
	if err != nil {
		return r.View().Builds != nil
	}
	return now.Follows == kalfa.FollowsDev
}

func (r *Runner) Update(ctx context.Context) error {
	r.clicks.Lock()
	defer r.clicks.Unlock()
	for {
		goesOn, _ := r.begin(true)
		goesOn.wait(context.WithoutCancel(ctx))
		if goesOn.again {
			return cmp.Or(goesOn.err, r.whyNotNewest())
		}
	}
}

func (r *Runner) whyNotNewest() error {
	builds := r.View().Builds
	if builds == nil {
		return errors.New("kalfa follows develop no more")
	}
	why := cmp.Or(builds.Reason, "kalfa says that it is "+builds.State)
	switch {
	case builds.State == kalfa.BuildNewest:
		return nil
	case builds.State == kalfa.BuildHeld && builds.Fell != nil:
		why = "the newest kalfa did not hold, so the one before runs on: " + builds.Fell.Reason
	case builds.State == kalfa.BuildTrying && builds.Live != nil:
		why = fmt.Sprintf("kalfa is a try of %s, which ends once develop has that branch or when you go back", builds.Live.Branch)
	case builds.State == kalfa.BuildBlocked && builds.Block != nil:
		why = sentences(builds.Block.Reason, builds.Block.WayOut)
	}
	return errors.New(why)
}

func sentences(reason, wayOut string) string {
	if wayOut == "" {
		return reason
	}
	return reason + "; " + wayOut
}

func (r *Runner) Back(ctx context.Context) error {
	r.clicks.Lock()
	defer r.clicks.Unlock()
	r.mu.Lock()
	last, isSilent := r.kept.Last, r.fault != ""
	r.mu.Unlock()
	if last == nil || last.Before == nil {
		return ErrNoneBefore
	}
	by := []string{"", last.Before.Program}
	if isSilent {
		slices.Reverse(by)
	}
	ctx = context.WithoutCancel(ctx)
	var errs []error
	for _, program := range by {
		builds, err := r.opts.Kalfa.BackToBuild(ctx, program)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		r.mu.Lock()
		r.backs++
		r.mu.Unlock()
		r.take(ctx, builds, nil)
		if builds.Refused != nil {
			return builds.Refused
		}
		log.Printf("kalfa: the build before is live again")
		return nil
	}
	return errors.Join(errs...)
}

func (r *Runner) Shown(is NewsKind, key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !slices.Contains(r.view.News, News{is, key}) {
		return
	}
	r.kept.Told[is] = key
	r.keep()
	r.publish()
}

func (r *Runner) End() {
	r.mu.Lock()
	goesOn := r.run
	r.mu.Unlock()
	r.end()
	if goesOn != nil {
		ctx, stop := context.WithTimeout(context.Background(), endsAtTheStop)
		defer stop()
		goesOn.wait(ctx)
	}
}

func (g *run) wait(ctx context.Context) (ended bool) {
	select {
	case <-g.ended:
		return true
	case <-ctx.Done():
		return false
	}
}

func (r *Runner) begin(again bool) (_ *run, isNew bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.run != nil {
		return r.run, false
	}
	r.run = &run{again: again, ended: make(chan struct{})}
	r.publish()
	go r.does(r.run)
	return r.run, true
}

func (r *Runner) does(now *run) {
	r.mu.Lock()
	backs := r.backs
	r.mu.Unlock()
	builds, err := r.opts.Kalfa.UpdateBuild(r.life, now.again)
	for (builds.Busy || r.wentBackSince(&backs)) && r.life.Err() == nil {
		if builds.Busy {
			r.pause(askBusyEvery)
		}
		builds, err = r.opts.Kalfa.BuildState(r.life)
	}
	if r.life.Err() == nil {
		r.take(r.life, builds, err)
	}
	now.err, now.offline = err, err == nil && builds.State == kalfa.BuildOffline
	r.mu.Lock()
	r.run = nil
	r.publish()
	r.mu.Unlock()
	close(now.ended)
}

func (r *Runner) wentBackSince(backs *int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	was := *backs
	*backs = r.backs
	return was != r.backs
}

func (r *Runner) pause(d time.Duration) {
	select {
	case <-r.life.Done():
	case <-time.After(d):
	}
}

func (r *Runner) take(ctx context.Context, builds kalfa.Builds, err error) {
	program := r.opts.Kalfa.Build()
	r.mu.Lock()
	r.answered, r.asked, r.askedOf = true, time.Now(), program
	was, fault := r.kept.Last, ""
	next := was
	switch {
	case errors.Is(err, kalfa.ErrOld) && !r.runsStill(was):
		next = nil
	case err != nil:
		if was != nil {
			fault = err.Error()
		}
	case builds.Follows != kalfa.FollowsDev:
		next = nil
	default:
		builds.Busy, builds.Refused = false, nil
		next = &builds
	}
	if fault != "" && fault != r.fault {
		log.Printf("kalfa: its update gave no answer: %s", fault)
	}
	if !reflect.DeepEqual(was, next) {
		r.kept.Last = next
		r.keep()
	}
	isAnother := next != nil && next.Live != nil && (was == nil || !was.Live.IsSame(next.Live))
	r.fault = fault
	r.mu.Unlock()
	if isAnother {
		log.Printf("kalfa: %s is live since %s", nameOf(next.Live), next.Live.Since.Local().Format(time.DateTime))
		r.opts.Switched(ctx)
	}
	r.mu.Lock()
	r.publish()
	r.mu.Unlock()
}

func (r *Runner) runsStill(last *kalfa.Builds) bool {
	if last == nil || last.Live == nil {
		return false
	}
	path, err := filepath.EvalSymlinks(last.Live.Program)
	return err == nil && path == r.opts.Kalfa.Program()
}

func (r *Runner) keep() {
	if r.opts.File == "" {
		return
	}
	if err := jsonfile.Write(r.opts.File, r.kept); err != nil {
		log.Printf("keep what is known of the builds of kalfa: %v", err)
	}
}

func (r *Runner) publish() {
	next := r.seen()
	if reflect.DeepEqual(r.view, next) {
		return
	}
	r.view = next
	for c := range r.subs {
		select {
		case <-c:
		default:
		}
		c <- next
	}
}

func (r *Runner) seen() View {
	v := View{Builds: r.kept.Last, Fault: r.fault, News: []News{}}
	if !r.opts.ByItself {
		v.Idle = neverAsks
	}
	if v.Builds == nil {
		return v
	}
	v.Runs = r.run != nil
	if !r.answered {
		return v
	}
	for _, n := range newsOf(*v.Builds) {
		if r.kept.Told[n.Is] != n.Key {
			v.News = append(v.News, n)
		}
	}
	return v
}

func newsOf(b kalfa.Builds) (news []News) {
	if b.Block != nil {
		news = append(news, News{Blocked, b.Block.Kind + " " + stamp(b.Block.Since)})
	}
	if b.Fell != nil && b.Fell.Step != kalfa.TakenBack {
		news = append(news, News{Fell, stamp(b.Fell.At)})
	}
	if b.Live != nil && len(b.Live.Installed) > 0 {
		news = append(news, News{Installed, stamp(b.Live.Since)})
	}
	return news
}

func stamp(at time.Time) string { return at.UTC().Format(time.RFC3339Nano) }

func nameOf(live *kalfa.LiveBuild) string {
	if live == nil {
		return "a kalfa outside its folder of versions"
	}
	if live.Commit == "" {
		return "the release " + live.Version
	}
	return live.Kind + " " + live.Commit[:min(len(live.Commit), 12)]
}
