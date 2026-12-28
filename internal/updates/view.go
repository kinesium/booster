package updates

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/versions"
)

// View is what the windows know of the versions of booster.
type View struct {
	// Number is that of the version that runs; "" for a local build.
	Number string `json:"number,omitempty"`
	Commit string `json:"commit,omitempty"`
	// Page is what is new in it, on the web; "" for a local build.
	Page string `json:"page,omitempty"`
	// Looks says that this booster looks for releases; a build of a checkout does not.
	Looks bool `json:"looks"`
	// New is a release that is newer than this version; nil for none that is known.
	New *Newer `json:"new,omitempty"`
	// Looked is when it looked for a release last; zero for never.
	Looked  time.Time `json:"looked,omitzero"`
	Looking bool      `json:"looking"`
	// Fault is why the last look found nothing out; New is then what was known before.
	Fault string `json:"fault,omitempty"`
	// Goes says that another version takes over now; "" for none.
	Goes Way `json:"goes,omitempty"`
	// Refused is the last try that did not come to its end; nil for none.
	Refused *Refusal `json:"refused,omitempty"`
	// Before is the version before, which this machine keeps; nil for none.
	Before *Before `json:"before,omitempty"`
	// News is the last change of the version, until a window has shown it.
	News *versions.News `json:"news,omitempty"`
}

// Newer is a release that is not installed.
type Newer struct {
	Number string `json:"number"`
	Page   string `json:"page,omitempty"` // what is new in it, on the web
	// Left says that this machine took it back, or that it did not take over: it does
	// not come by itself, and no window tells of it on its own.
	Left bool `json:"left"`
	// ByItself says that it takes over once the Operator's hands rest.
	ByItself bool `json:"byItself"`
}

// Before is the version to go back to.
type Before struct {
	Number string `json:"number,omitempty"` // "" when it does not say one
}

// Way is where a change of the version goes.
type Way string

const (
	ToNew    Way = "new"
	ToBefore Way = "back"
)

// Refusal is a change of the version that did not come to its end.
type Refusal struct {
	Way Way       `json:"way"`
	Why string    `json:"why"`
	At  time.Time `json:"at"`
}

// told is the change of the version that a window showed last. It has a file of its
// own, since the versions' has other writers: the process of an install, for one.
type told struct {
	At time.Time `json:"at"`
}

// newsFor is what the windows have to tell when a core starts.
func newsFor(o Options) *versions.News {
	n, err := o.Store.News()
	if err != nil {
		log.Printf("the last change of the version: %v", err)
	}
	if n == nil || n.Is == versions.Came && o.Own.Number == "" { // who installs a local build sees it in the terminal
		return nil
	}
	var t told
	if _, err := jsonfile.Read(o.File, &t); err != nil {
		log.Printf("the last change of the version that a window showed: %v; it is told again", err)
	}
	if t.At.Equal(n.At) {
		return nil
	}
	return n
}

// beforeOf asks the version before for its number.
func beforeOf(ctx context.Context, o Options) *Before {
	item, err := o.Store.Before(o.Item)
	if err != nil {
		return nil
	}
	said, _ := versionOf(ctx, item) // one from before the command says nothing of use
	number, _, _ := strings.Cut(strings.TrimPrefix(said, "booster "), " ")
	if _, err := versions.ParseNumber(number); err != nil {
		number = ""
	}
	return &Before{Number: number}
}
