package updates

import (
	"cmp"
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
	Number  string `json:"number,omitempty"`
	Commit  string `json:"commit,omitempty"`
	Changed bool   `json:"changed,omitempty"`
	// InDevelop says whether develop has the commit of a local build; nil where no look
	// said it.
	InDevelop *bool `json:"inDevelop,omitempty"`
	// Page is what is new in it, on the web; "" for a local build.
	Page string `json:"page,omitempty"`
	// Is says where a build with no number came from, and Branch is that of a try.
	Is     versions.Kind `json:"is,omitempty"`
	Branch string        `json:"branch,omitempty"`
	// Looks says that this booster looks for other versions; a build of a checkout does
	// not, and Idle says why.
	Looks bool   `json:"looks"`
	Idle  string `json:"idle,omitempty"`
	// Follows says which versions come to this machine.
	Follows Follows `json:"follows"`
	// New is one that is newer than this version, and that it can take; nil for none that
	// is known.
	New *Newer `json:"new,omitempty"`
	// Waits is a newer commit of develop that it cannot take yet; nil for none.
	Waits *Waiting `json:"waits,omitempty"`
	// Looked is when it looked for another version last; zero for never.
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

// Newer is a version that is not installed: a release with its number, or a commit of
// develop.
type Newer struct {
	Number string `json:"number,omitempty"`
	Commit string `json:"commit,omitempty"`
	Title  string `json:"title,omitempty"` // what the commit does
	Page   string `json:"page,omitempty"`  // what is new in it, on the web
	// Left says that this machine took it back, or that it did not take over: it does
	// not come by itself, and no window tells of it on its own.
	Left bool `json:"left"`
	// ByItself says that it takes over once the Operator's hands rest.
	ByItself bool `json:"byItself"`
}

func (n Newer) name() string { return Name(n.Number, n.Commit, "the new version") }

// Name is that of a version for a person: by its number, else by its commit, and none for
// one that says neither.
func Name(number, commit, none string) string {
	if short := cmp.Or(number, commit[:min(len(commit), 7)]); short != "" {
		return "booster " + short
	}
	return none
}

// What a commit of develop waits for, beside the states of its CI.
const (
	builds  = "builds"  // this machine builds it now
	unbuilt = "unbuilt" // it does not build on this machine
)

// Waiting is a commit of develop that this machine cannot take yet.
type Waiting struct {
	Commit string `json:"commit"`
	Title  string `json:"title,omitempty"`
	Page   string `json:"page,omitempty"` // what is new in it, on the web
	Is     string `json:"is"`
	Why    string `json:"why,omitempty"` // it does not build
}

// Before is the version to go back to.
type Before struct {
	Number string `json:"number,omitempty"` // "" when it does not say one
	Commit string `json:"commit,omitempty"` // of a build that this machine made
	// Left says that this machine left it for the version that runs.
	Left bool `json:"left,omitempty"`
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
func newsFor(o Options, origin versions.Origin) *versions.News {
	n, err := o.Store.News()
	if err != nil {
		log.Printf("the last change of the version: %v", err)
	}
	if n == nil || n.Is == versions.Came && o.Own.Number == "" && origin.Is == versions.Local { // who installs a local build sees it in the terminal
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

// beforeOf is the version before, which is asked for its number.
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
	before := &Before{Number: number}
	commit := versions.Commit(item.Program())
	if number == "" && o.Store.OriginOf(commit).Is != versions.Local {
		before.Commit = commit
	}
	if before.Left, err = o.Store.TakenBack(commit); err != nil {
		log.Printf("whether the version before was left: %v", err)
	}
	return before
}
