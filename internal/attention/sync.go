package attention

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/memsync"
)

// Syncs says how this machine stands with the Operator's others, and keeps that the
// desktop told of a block; *memsync.Runner is the core's.
type Syncs interface {
	Subscribe() (views <-chan memsync.View, stop func())
	Notified(kind string, since time.Time)
}

// Teller shows a notice whose sender has to know that it arrived. Its methods must not
// block.
type Teller interface {
	// Tell asks for a notice. took runs once the desktop has it, and never for one that
	// the desktop did not take.
	Tell(n Notice, took func())
	Withdraw(Subject)
}

const (
	// showIn is how long a window has to show a block before the desktop tells of it.
	showIn = 3 * time.Second
	// tellAgain is when a word that the desktop did not take comes again: the core can be
	// up before the desktop, and macOS takes none before the Operator allows it. Each one
	// after that waits twice as long as the one before.
	tellAgain = time.Minute
)

// ofSync is the subject of what blocks the memory sync.
var ofSync = Subject{Sync: true}

// TellSync tells the Operator of what blocks the memory sync, until ctx ends: once for
// each block, and only when no window showed it to them. What a later run repairs by
// itself is no news.
func TellSync(ctx context.Context, desktop Teller, syncs Syncs) {
	views, stop := syncs.Subscribe()
	defer stop()
	var view memsync.View
	var due <-chan time.Time // when the block of the view is told; nil for never
	var wait time.Duration   // from then until it is told again
	asked := false           // a notice of this core can stand
	for {
		select {
		case <-ctx.Done():
			return
		case next := <-views:
			was := view.Block
			view = next
			switch b := view.Block; {
			case b == nil || b.Shown:
				due = nil
				if asked {
					desktop.Withdraw(ofSync)
				}
				asked = false
			case b.Notified:
				due = nil
			case !was.Same(b.Kind, b.Since):
				due, wait = time.After(showIn), tellAgain
			}
		case <-due:
			due, wait, asked = time.After(wait), 2*wait, true
			b := view.Block
			desktop.Tell(syncNotice(view), func() { syncs.Notified(b.Kind, b.Since) })
		}
	}
}

// syncNotice says why the sync stands still, in kalfa's words where booster has none.
func syncNotice(v memsync.View) Notice {
	n := Notice{About: ofSync, Title: "The memory sync stands still", Urgent: true}
	if len(v.Machines) > 0 {
		n.Title = "The sync with " + strings.Join(v.Machines, " and ") + " stands still"
	}
	switch v.Block.Kind {
	case kalfa.BlockOldKalfa:
		n.Body = "kalfa on this machine is too old. One click in booster updates it."
	case kalfa.BlockMerge:
		texts := "One text was"
		if more := len(v.Block.Files); more > 1 {
			texts = fmt.Sprintf("%d texts were", more)
		}
		n.Body = texts + " changed on two machines. One click in booster starts an agent that joins them with you."
	default:
		n.Body = sentence(v.Block.Reason)
	}
	return n
}

// firstWord is that of a line, where it begins with one: a path or an address is none.
var firstWord = regexp.MustCompile(`^[a-z]+[ ,]`)

// sentence is a line of kalfa's as a sentence of its own. The name of a program stays as
// it is.
func sentence(line string) string {
	switch firstWord.FindString(line) {
	case "", "kalfa ", "booster ":
		return line
	}
	return strings.ToUpper(line[:1]) + line[1:]
}
