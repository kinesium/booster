package attention

import (
	"context"
	"time"

	"github.com/stevetosak/booster/internal/updates"
	"github.com/stevetosak/booster/internal/versions"
)

// Versions says what became of the versions of booster; *updates.Updater is the core's.
type Versions interface {
	Subscribe() (views <-chan updates.View, stop func())
}

// ofVersion is the subject of a version that fell.
var ofVersion = Subject{Version: true}

// lately is how old a fall may be to be news for the desktop: the core that follows it
// tells of it, and not each later one.
const lately = 5 * time.Minute

// TellFall tells the Operator of a version that fell in its trial, until ctx ends. The
// window tells it too, but it may be closed, or nobody looks at it.
func TellFall(ctx context.Context, desktop Teller, of Versions) {
	views, stop := of.Subscribe()
	defer stop()
	var view updates.View
	var at time.Time         // of the fall that it tells
	var due <-chan time.Time // when it is told; nil for never
	var wait time.Duration   // from then until it is told again
	took := make(chan struct{}, 1)
	for {
		select {
		case <-ctx.Done():
			return
		case <-took:
			due = nil
		case view = <-views:
			switch n := view.News; {
			case n == nil || n.Is != versions.Fell:
				due = nil
				if !at.IsZero() {
					desktop.Withdraw(ofVersion)
				}
				at = time.Time{}
			case !n.At.Equal(at) && time.Since(n.At) < lately:
				at, due, wait = n.At, time.After(showIn), tellAgain
			}
		case <-due:
			due, wait = time.After(wait), 2*wait
			desktop.Tell(fallNotice(view), func() {
				select {
				case took <- struct{}{}:
				default:
				}
			})
		}
	}
}

func fallNotice(v updates.View) Notice {
	fell := updates.Name(v.News.Number, v.News.Commit, "The new version")
	return Notice{About: ofVersion, Title: fell + " did not hold", Body: "The version before runs again, with your sessions: " + v.News.Why, Urgent: true}
}
