// Package feed tells what is open now: the Projects, the sessions, each
// session with the Project it is in and the end of its work, the results that wait
// for a session, the cards of the Board, and the repositories of kalfa's Agents that
// are no Project here. The core pushes it to the windows and watches it for what the
// Operator should be told.
//
// A session's state comes from the session host at once. The Projects come
// from git, which takes some 5 ms each, so the feed reads them side by side
// with the pushes and only when something asks for it.
package feed

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/offers"
	"github.com/stevetosak/booster/internal/pause"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/reports"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/sorter"
)

// View is what is open at one moment. Its subscribers share it and must not
// change it.
type View struct {
	Projects []project.Detail `json:"projects"` // in the registry's order
	Sessions []Session        `json:"sessions"` // the first started first
	Cards    []cardwork.Card  `json:"cards"`    // of the Board, in its order, with their work
	Topics   []cards.Topic    `json:"topics"`   // the first made first

	StartsPaused *time.Time   `json:"startsPaused,omitempty"`
	Pause        *pause.State `json:"pause,omitempty"`
	// CardProblems are what the Operator should know of where the cards lie.
	CardProblems []string          `json:"cardProblems"`
	Sort         sorter.State      `json:"sort"`    // of Inbox
	Results      []results.Waiting `json:"results"` // the oldest first
	Reports      []reports.Report  `json:"reports"` // the oldest first
	Stuck        []Stuck           `json:"stuck"`   // see package owners
	// Offers are the repositories of kalfa's Agents that no Project has.
	Offers []offers.Offer `json:"offers"`
	// Limits are the account's usage limits; none until an agent reported
	// them.
	Limits *agentwork.Limits `json:"limits,omitempty"`
	// Notices says what keeps the desktop notifications from the Operator; nil
	// for nothing.
	Notices *NoticeFault `json:"notices,omitempty"`
	// NotRestored says why no session of the last core was started again, and
	// where their list is; "" when they were.
	NotRestored string `json:"notRestored,omitempty"`
	// Conversations is the folder in which each conversation gets its own.
	Conversations string `json:"conversations,omitempty"`
	// TemporaryAfter is how many seconds a temporary shell stays with no command
	// that runs; none where the Operator's shell cannot be temporary.
	TemporaryAfter int `json:"temporaryAfter,omitempty"`
	// KalfaSaid is another number once kalfa said something new for the Agents tree,
	// which is no part of the feed.
	KalfaSaid int `json:"kalfaSaid,omitempty"`
	// Error says why the Projects cannot be read; the list is then the last
	// one that could.
	Error string `json:"error,omitempty"`
}

// NoticeFault is why the Operator gets no desktop notifications.
// Stuck is work that stands still while nothing says what it waits for: that of a
// session, or a request on which no session works.
type Stuck struct {
	Key     string    `json:"key"`
	Session string    `json:"session,omitempty"`
	Agent   string    `json:"agent,omitempty"` // that got the request
	Says    string    `json:"says"`
	Since   time.Time `json:"since"`
}

type NoticeFault struct {
	Why string `json:"why"`
	// Settings is the address of the system's settings that change it.
	Settings string `json:"settings"`
}

// Session is a live session and the worktree it is in.
type Session struct {
	session.Info
	Project  string `json:"project,omitempty"`  // none for a folder in no Project
	Worktree string `json:"worktree,omitempty"` // its checkout
	Branch   string `json:"branch,omitempty"`
}

// Sources is what the feed is made from.
type Sources struct {
	Sessions func() []session.Info
	// Over gives the live sessions whose work is over, by their ids; none without it.
	Over func() map[string]session.Over
	// Proposals are the offers of a new thread that stand, by the ids of their threads.
	Proposals func() map[string]session.Proposal
	// Owned says of each part which session it asks; it changes none without it.
	Owned    func([]session.Info) []session.Info
	Stuck    func() []Stuck // none without it
	Projects func() (project.Overview, error)
	// ShortIDs gives kalfa's short ids of what the sessions work on, by the
	// session's id; none without it.
	ShortIDs func([]session.Info, []project.Detail) map[string]string
	// Cards gives the cards, with the work that the sessions do; none without it.
	Cards        func([]session.Info, []project.Detail) []cardwork.Card
	Topics       func() []cards.Topic // none without it
	StartsPaused func() *time.Time
	Pause        func() *pause.State
	// CardProblems gives what is wrong with the cards' files; none without it.
	CardProblems func() []string
	Sort         func() sorter.State // none without it
	// Results gives the results that wait, for the sessions that live; none
	// without it.
	Results func([]session.Info) []results.Waiting
	// Reports gives what the Operator has not put away of the work that ended;
	// none without it.
	Reports func([]session.Info, []project.Detail) []reports.Report
	// Offers gives the repositories that no Project has; none without it.
	Offers         func([]project.Detail) []offers.Offer
	Limits         func() *agentwork.Limits // none without it
	Notices        func() *NoticeFault      // none without it
	NotRestored    func() string            // "" without it
	Conversations  func() string            // see View.Conversations; "" without it
	TemporaryAfter time.Duration            // see View.TemporaryAfter
	KalfaSaid      func() int               // see View.KalfaSaid; 0 without it
}

const (
	// settle gathers changes that come together into one view.
	settle = 50 * time.Millisecond
	// startTick is how often the feed looks at sessions while one starts: an
	// agent that reports nothing changes its state by the time alone.
	startTick = time.Second
	// firstWait is how long the first view waits for the first read of the
	// Projects. Before it ends, every session would be in no Project, and a
	// window would take the Projects for gone; a git that hangs must not keep
	// the sessions from the window.
	firstWait = 3 * time.Second
)

// Feed makes the views. Run must run for it to make any.
type Feed struct {
	src       Sources
	sessions  chan struct{} // the sessions may have changed
	projects  chan struct{} // the Projects should be read again
	firstWait time.Duration

	mu   sync.Mutex
	last *View
	subs map[chan View]struct{}
}

func New(src Sources) *Feed {
	return &Feed{src: src, sessions: make(chan struct{}, 1), projects: make(chan struct{}, 1), firstWait: firstWait, subs: map[chan View]struct{}{}}
}

// Changed says that the sessions, the end of their work, the results, the cards, their
// sort or the offers may have changed, or what keeps the notifications away. It
// does not block.
func (f *Feed) Changed() { poke(f.sessions) }

// Refresh asks for the Projects to be read again. It does not block.
func (f *Feed) Refresh() { poke(f.projects) }

func poke(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default: // one is waiting already
	}
}

// Subscribe gives the last view and then each new one; a subscriber that
// falls behind gets only the newest. stop ends it.
func (f *Feed) Subscribe() (views <-chan View, stop func()) {
	c := make(chan View, 1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.last != nil {
		c <- *f.last
	}
	f.subs[c] = struct{}{}
	return c, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.subs, c)
	}
}

// Run makes views until ctx ends.
func (f *Feed) Run(ctx context.Context) {
	type reading struct {
		overview project.Overview
		err      error
	}
	var (
		read     = make(chan reading, 1)
		running  bool // a read of the Projects runs
		again    bool // another one was asked for meanwhile
		projects = []project.Detail{}
		fault    string
		known    []string // the sessions at the last look
		// The first view waits for the first read, or until this fires.
		first = time.After(f.firstWait)
	)
	start := func() {
		if running {
			again = true
			return
		}
		running = true
		go func() {
			o, err := f.src.Projects()
			read <- reading{o, err}
		}()
	}
	start()
	for {
		sessions := f.withMore(f.src.Sessions())
		// A new session may be in a worktree the last read did not have.
		if ids := idsOf(sessions); !slices.Equal(ids, known) {
			known = ids
			start()
		}
		if first == nil {
			f.publish(f.withShortIDs(View{Projects: projects, Sessions: place(sessions, projects), Cards: f.cards(sessions, projects), Topics: listOf(f.src.Topics), StartsPaused: f.startsPaused(), Pause: f.pause(), CardProblems: listOf(f.src.CardProblems), Sort: f.sort(), Results: f.results(sessions), Reports: f.reports(sessions, projects), Stuck: listOf(f.src.Stuck), Offers: f.offers(projects), Limits: f.limits(), Notices: f.notices(), NotRestored: f.notRestored(), Conversations: f.conversations(), TemporaryAfter: int(f.src.TemporaryAfter.Seconds()), KalfaSaid: f.kalfaSaid(), Error: fault}))
		}

		var tick <-chan time.Time
		if slices.ContainsFunc(sessions, starting) {
			tick = time.After(startTick)
		}
		select {
		case <-ctx.Done():
			return
		case <-f.sessions:
			select {
			case <-ctx.Done():
				return
			case <-time.After(settle):
			}
		case <-tick:
		case <-first:
			first = nil
		case <-f.projects:
			start()
		case r := <-read:
			running, first = false, nil
			if r.err != nil {
				fault = r.err.Error()
			} else {
				projects, fault = append([]project.Detail{}, r.overview.Projects...), "" // in JSON a list is never null
			}
			if again {
				again = false
				start()
			}
		}
	}
}

// listOf reads a source that may be absent; in JSON a list is never null.
func listOf[T any](source func() []T) []T {
	if source == nil {
		return []T{}
	}
	return append([]T{}, source()...)
}

func (f *Feed) sort() sorter.State {
	if f.src.Sort == nil {
		return sorter.State{}
	}
	return f.src.Sort()
}

func (f *Feed) withMore(sessions []session.Info) []session.Info {
	if f.src.Owned != nil {
		sessions = f.src.Owned(sessions)
	}
	var over map[string]session.Over
	var proposes map[string]session.Proposal
	if f.src.Over != nil {
		over = f.src.Over()
	}
	if f.src.Proposals != nil {
		proposes = f.src.Proposals()
	}
	if len(over) == 0 && len(proposes) == 0 {
		return sessions
	}
	out := slices.Clone(sessions)
	for i := range out {
		if o, ok := over[out[i].ID]; ok {
			out[i].Over = &o
		}
		if p, ok := proposes[out[i].ID]; ok {
			out[i].Proposes = &p
		}
	}
	return out
}

// withShortIDs adds the short ids to the sessions of a view that no subscriber
// has yet.
func (f *Feed) withShortIDs(v View) View {
	if f.src.ShortIDs == nil {
		return v
	}
	var all []*session.Info
	for i := range v.Sessions {
		all = append(all, &v.Sessions[i].Info)
	}
	infos := make([]session.Info, len(all))
	for i, s := range all {
		infos[i] = *s
	}
	ids := f.src.ShortIDs(infos, v.Projects)
	for _, s := range all {
		s.ShortID = ids[s.ID]
	}
	return v
}

// Named are the sessions with the short ids that the last view gave them, and with
// the end of their work, so that a list of them says the same as the windows.
func (f *Feed) Named(sessions []session.Info) []session.Info {
	sessions = f.withMore(sessions)
	f.mu.Lock()
	last := f.last
	f.mu.Unlock()
	if last == nil {
		return sessions
	}
	ids := map[string]string{}
	for _, s := range last.Sessions {
		ids[s.ID] = s.ShortID
	}
	out := slices.Clone(sessions)
	for i := range out {
		out[i].ShortID = ids[out[i].ID]
	}
	return out
}

func (f *Feed) cards(sessions []session.Info, projects []project.Detail) []cardwork.Card {
	if f.src.Cards == nil {
		return []cardwork.Card{}
	}
	return append([]cardwork.Card{}, f.src.Cards(sessions, projects)...) // in JSON a list is never null
}

func (f *Feed) results(sessions []session.Info) []results.Waiting {
	if f.src.Results == nil {
		return []results.Waiting{}
	}
	return append([]results.Waiting{}, f.src.Results(sessions)...) // in JSON a list is never null
}

func (f *Feed) reports(sessions []session.Info, projects []project.Detail) []reports.Report {
	if f.src.Reports == nil {
		return []reports.Report{}
	}
	return f.src.Reports(sessions, projects)
}

func (f *Feed) offers(projects []project.Detail) []offers.Offer {
	if f.src.Offers == nil {
		return []offers.Offer{}
	}
	return append([]offers.Offer{}, f.src.Offers(projects)...) // in JSON a list is never null
}

func (f *Feed) pause() *pause.State {
	if f.src.Pause == nil {
		return nil
	}
	return f.src.Pause()
}

func (f *Feed) startsPaused() *time.Time {
	if f.src.StartsPaused == nil {
		return nil
	}
	return f.src.StartsPaused()
}

func (f *Feed) limits() *agentwork.Limits {
	if f.src.Limits == nil {
		return nil
	}
	return f.src.Limits()
}

func (f *Feed) notices() *NoticeFault {
	if f.src.Notices == nil {
		return nil
	}
	return f.src.Notices()
}

func (f *Feed) notRestored() string {
	if f.src.NotRestored == nil {
		return ""
	}
	return f.src.NotRestored()
}

func (f *Feed) conversations() string {
	if f.src.Conversations == nil {
		return ""
	}
	return f.src.Conversations()
}

func (f *Feed) kalfaSaid() int {
	if f.src.KalfaSaid == nil {
		return 0
	}
	return f.src.KalfaSaid()
}

// publish hands v to the subscribers when it differs from the last view.
func (f *Feed) publish(v View) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.last != nil && reflect.DeepEqual(*f.last, v) {
		return
	}
	f.last = &v
	for c := range f.subs {
		select { // only the newest view counts
		case <-c:
		default:
		}
		c <- v
	}
}

func place(sessions []session.Info, projects []project.Detail) []Session {
	out := make([]Session, 0, len(sessions))
	for _, info := range sessions {
		out = append(out, placeOne(info, projects))
	}
	return out
}

func placeOne(info session.Info, projects []project.Detail) Session {
	s := Session{Info: info}
	if i, j := project.Locate(info.ProjectDir(), projects); i >= 0 {
		w := projects[i].Worktrees[j]
		s.Project, s.Worktree, s.Branch = projects[i].Name, w.Dir, w.Branch
	}
	return s
}

func idsOf(sessions []session.Info) []string {
	ids := make([]string, 0, len(sessions))
	for _, s := range sessions {
		ids = append(ids, s.ID)
	}
	return ids
}

func starting(s session.Info) bool {
	return s.Status != nil && s.Status.State == agentstate.Starting
}
