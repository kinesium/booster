package window

import (
	"log"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/stevetosak/booster/internal/core"
)

// The window tells the page that the core is of another build now (newBuildEvent).
// The page waits until the Operator's hands rest, and asks for the window of that
// build (openAgainEvent) with the session to show; it asks again while nothing
// happens (frontend/src/hands.ts).
const (
	newBuildEvent  = "booster:new-build"
	openAgainEvent = "booster:open-again"
)

// Stands is how a window stands, for the one that comes in its place.
type Stands struct {
	// X and Y are the corner of the page; nil where a window knows no place.
	At            *point `json:"at,omitempty"`
	Width, Height int
	Maximized     bool
	// Behind says that another window had the keys, so the new one must not take
	// them.
	Behind bool
	// Desktop is the workspace, counted from 1; 0 where it is not known.
	Desktop int
}

// again opens the window of another build in the place of this one.
type again struct {
	// open starts it; it waits for the end of this process.
	open func(program, session string, stands Stands) error
	// stands says how the window stands, and false while nobody can see it: the new
	// one would come up.
	stands func() (Stands, bool)
	close  func()

	core    atomic.Pointer[core.Info]
	started sync.Mutex // held for good once the new one has started
}

// ask is the page's wish. A window that cannot start changes nothing.
func (a *again) ask(session string) {
	info := a.core.Load()
	if info == nil {
		return
	}
	stands, seen := a.stands()
	if !seen || !a.started.TryLock() {
		return
	}
	if err := a.open(info.Program, session, stands); err != nil {
		log.Printf("the window of the new build: %v", err)
		a.started.Unlock()
		return
	}
	a.close()
}

// standAt puts win at its place once it shows, where the system draws its frame;
// nil leaves the place to the system.
func standAt(win *application.WebviewWindow, at *point) {
	if at != nil {
		win.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) { win.SetPosition(at.X, at.Y) })
	}
}

// standing is how win stands, where the system draws its frame and it knows its
// place.
func standing(win *application.WebviewWindow) (Stands, bool) {
	at := win.Bounds()
	s := Stands{At: &point{X: at.X, Y: at.Y}, Width: at.Width, Height: at.Height, Maximized: win.IsMaximised(), Behind: !win.IsFocused()}
	return s, !win.IsMinimised()
}
