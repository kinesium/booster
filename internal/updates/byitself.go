package updates

import (
	"context"
	"errors"
	"log"
	"time"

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

// Options is what an Updater needs.
type Options struct {
	Source Source
	Own    versions.Build
	Store  versions.Store
	// Every is how often it looks for a release; zero for never.
	Every time.Duration
	// On says whether the Operator wants it.
	On func() bool
	// Rest says that the Operator's hands are on no window of booster.
	Rest func() bool
	// Install lets a version take the place of this one. It returns only when it
	// did not.
	Install func(versions.Item) error
}

// Updater has booster update itself: it gets a new release and lets it take over once
// the Operator's hands rest. It never replaces a local build, and it leaves a version
// that was taken back.
type Updater struct {
	opts   Options
	looked time.Time
	got    *got            // what waits to take over
	left   versions.Number // the release that did not take over
}

type got struct {
	number versions.Number
	item   versions.Item
}

func New(opts Options) *Updater { return &Updater{opts: opts} }

// Run works until ctx ends. Only the core that has the instance's lock runs it.
func (u *Updater) Run(ctx context.Context) {
	if u.opts.Every == 0 || u.opts.Own.Number == "" {
		return
	}
	for wait := min(first, u.opts.Every); ; wait = u.step(ctx) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// step does what is due, and says how long the next one waits.
func (u *Updater) step(ctx context.Context) time.Duration {
	if !u.opts.On() {
		return u.opts.Every
	}
	if u.got == nil || time.Since(u.looked) >= u.opts.Every {
		u.looked = time.Now()
		if err := u.look(ctx); err != nil && ctx.Err() == nil {
			log.Printf("the update by itself: %v", err)
		}
	}
	if u.got == nil {
		return u.opts.Every
	}
	if !u.opts.Rest() {
		return min(often, u.opts.Every)
	}
	log.Printf("booster %v takes over by itself", u.got.number)
	if err := u.opts.Install(u.got.item); err != nil {
		log.Printf("booster %v does not take over, and is left until the next start: %v", u.got.number, err)
	}
	u.left, u.got = u.got.number, nil
	return u.opts.Every
}

// look gets the newest release when it is one to take.
func (u *Updater) look(ctx context.Context) error {
	newest, err := u.opts.Source.Newest(ctx)
	if errors.Is(err, ErrNone) {
		return nil
	}
	if err != nil {
		return err
	}
	if !u.opts.Own.Before(newest.Number) || newest.Number == u.left || u.got != nil && newest.Number == u.got.number {
		return nil
	}
	if back, err := u.opts.Store.TakenBack(newest.commit); err != nil || back {
		return err
	}
	u.got = nil // the folder holds one version
	room, err := u.opts.Store.Next()
	if err != nil {
		return err
	}
	item, err := newest.Get(ctx, room)
	if err != nil {
		return err
	}
	log.Printf("booster %v is here, and takes over once nobody touches booster", newest.Number)
	u.got = &got{newest.Number, item}
	return nil
}
