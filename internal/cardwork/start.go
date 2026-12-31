package cardwork

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/session"
)

// StartState is where a card of Ready is on its way to a session.
type StartState string

const (
	StartGiven  StartState = "given"  // the agent of a session has it
	StartQueued StartState = "queued" // it waits in a session for its turn
	StartLine   StartState = "line"   // it goes to the session after the cards before it
	StartWaits  StartState = "waits"  // its work waits for another card
	StartFailed StartState = "failed" // no session could get it
	// StartElsewhere is for a card that got its yes on another machine: that one
	// starts it.
	StartElsewhere StartState = "elsewhere"
	StartTimed     StartState = "timed"
	StartStarting  StartState = "starting"
	StartHeld      StartState = "held"
)

// Start says what became of the Operator's yes to a card of Ready that has no
// Task yet.
type Start struct {
	State StartState `json:"state"`
	// Session got the card At that moment; none when it was not given yet. Ended
	// says that the session lives no more.
	Session *cards.Session `json:"session,omitempty"`
	At      time.Time      `json:"at,omitzero"`
	Ended   bool           `json:"ended,omitempty"`
	// Before is how many cards the Agent gets first.
	Before int `json:"before,omitempty"`
	// For is the card that this one waits for since then, and ForName its name.
	For     string    `json:"for,omitempty"`
	ForName string    `json:"forName,omitempty"`
	Since   time.Time `json:"since,omitzero"`
	// Reason is why it waits, or why no session could get it.
	Reason string `json:"reason,omitempty"`
	// Machine is the name of the other machine that starts it.
	Machine string    `json:"machine,omitempty"`
	Starts  time.Time `json:"starts,omitzero"`
	Owner   bool      `json:"owner,omitempty"`
	Hold    Hold      `json:"hold,omitempty"`
	Until   time.Time `json:"until,omitzero"`
}

// Text is the Start in one line.
func (s Start) Text() string {
	switch s.State {
	case StartStarting:
		return "its owner starts"
	case StartHeld:
		if !s.Until.IsZero() {
			form := "15:04"
			if time.Until(s.Until) >= 20*time.Hour {
				form = "2 Jan 15:04"
			}
			return "held: " + s.Reason + ", until " + s.Until.Local().Format(form)
		}
		return "held: " + s.Reason
	case StartGiven:
		text := fmt.Sprintf("given to session %s", s.Session.ID)
		if s.Ended {
			text += ", which has ended"
		}
		return text
	case StartQueued:
		return fmt.Sprintf("waits for its turn in session %s", s.Session.ID)
	case StartWaits:
		other := s.For
		if s.ForName != "" {
			other += " (" + s.ForName + ")"
		}
		return fmt.Sprintf("waits for %s: %s", other, s.Reason)
	case StartFailed:
		if s.Owner {
			return "not started: " + s.Reason
		}
		return "not given: " + s.Reason
	case StartElsewhere:
		if s.Machine == "" {
			return "no machine starts it: give it again to have this one do so"
		}
		return "starts on the machine " + s.Machine
	case StartTimed:
		if s.Starts.IsZero() {
			return "starts by itself once kalfa has its mark"
		}
		return "starts by itself at " + s.Starts.Local().Format("15:04")
	}
	if s.Owner {
		switch s.Before {
		case 0:
			return "its owner starts now"
		case 1:
			return "its owner starts after the one before it"
		}
		return fmt.Sprintf("its owner starts after the %d before it", s.Before)
	}
	if s.Before == 1 {
		return "goes to its Agent after the card before it"
	}
	if s.Before > 1 {
		return fmt.Sprintf("goes to its Agent after the %d cards before it", s.Before)
	}
	return "goes to its Agent now"
}

// trouble is why no session could get a card. It is for the card's yes and
// Project of then, and it is forgotten with the core: the next one tries anew.
type trouble struct {
	yes     time.Time
	project string
	reason  string
	// agent is the Project's Agent, "" where none is known. Its main session was
	// then session, "" for none, with that many prompts in the line where it was
	// full.
	agent, session string
	full           int
	owner          bool
}

func (t trouble) of(c cards.Card) bool {
	yes, ok := c.Yes()
	return ok && yes.Equal(t.yes) && c.Project == t.project
}

// book is what the Giver knows of the cards of Ready beside what the store keeps.
// Its maps are never changed, only replaced.
type book struct {
	mu       sync.Mutex
	troubles map[string]trouble
	line     map[string]int // how many cards stand before one
	owned    map[string]bool
	held     map[string]holding
	// asked are the cards that the Operator has given again, with what the card
	// waited for, if it did.
	asked map[string]*cards.Wait
}

func (b *book) read() (map[string]trouble, map[string]int, map[string]bool, map[string]holding) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.troubles, b.line, b.owned, b.held
}

// startOf gives the Start of a card; nil for one that stands elsewhere than in
// Ready, or whose work has begun.
func (n now) startOf(c cards.Card) *Start {
	if _, ok := c.Yes(); !ok || c.HasWork() {
		return nil
	}
	if !n.starts.Here(c) {
		return &Start{State: StartElsewhere, Machine: c.StartsOn()}
	}
	s := &Start{State: StartLine}
	if g, ok := n.starts.Given[c.ID]; ok && g.IsCallToMake() && g.For(c) {
		s.State, s.Owner = StartStarting, true
		if t, ok := n.troubles[c.ID]; ok && t.of(c) {
			s.State, s.Reason = StartFailed, t.reason
		} else if h, ok := n.held[c.ID]; ok {
			return n.heldStart(c, h)
		}
		return s
	}
	if g, ok := n.starts.Given[c.ID]; ok && g.For(c) {
		s.Owner = g.Call != nil
		s.State, s.Session, s.At, s.Ended = StartQueued, &g.Session, g.At, !n.lives(g.Session.ID)
		switch g.State {
		case cards.Taken:
			s.State = StartGiven
		case cards.Refused:
			s.State, s.Reason = StartFailed, g.Reason
		}
	}
	if _, waits := n.starts.WaitsOn(c.ID); s.Session != nil && !waits {
		return s
	}
	h := n.lastHoldOf(c)
	if t, ok := n.troubles[c.ID]; ok && t.of(c) && h.by != HoldCard && h.by != HoldTime {
		s.State, s.Reason, s.Owner = StartFailed, t.reason, t.owner
		return s
	}
	switch h.by {
	case "":
	case HoldCard:
		w, _ := n.starts.WaitsOn(c.ID)
		s.State, s.Hold, s.For, s.ForName, s.Since, s.Reason = StartWaits, h.by, w.For, n.nameOf(w.For), w.Since, w.Reason
		return s
	case HoldTime:
		s.State, s.Hold, s.Starts = StartTimed, h.by, dueAt(c, n.after)
		return s
	default:
		return n.heldStart(c, h)
	}
	s.Before, s.Owner = n.line[c.ID], n.owned[c.ID]
	return s
}

func (n now) heldStart(c cards.Card, h holding) *Start {
	s := &Start{State: StartHeld, Hold: h.by, Reason: h.reason(c), Until: h.until}
	if h.by == HoldPause && n.starts.Paused != nil {
		s.Since = *n.starts.Paused
	}
	return s
}

func dueAt(c cards.Card, after time.Duration) time.Time {
	if c.Mode == nil || c.Mode.Changed.IsZero() {
		return time.Time{}
	}
	return c.Mode.Changed.Add(after)
}

func isEarly(c cards.Card, at, now time.Time) bool {
	return c.Mode != nil && c.Reply == nil && (at.IsZero() || now.Before(at))
}

func compareTurns(a, b cards.Card) int {
	switch {
	case a.Reply != nil && b.Reply != nil:
		return a.Reply.Written.Compare(b.Reply.Written)
	case a.Reply != nil:
		return -1
	case b.Reply != nil:
		return 1
	case a.Mode != nil && b.Mode != nil:
		return a.Mode.Changed.Compare(b.Mode.Changed)
	case a.Mode != nil:
		return -1
	case b.Mode != nil:
		return 1
	}
	return 0
}

// nameOf names a card of the Board, also one that booster made.
func (n now) nameOf(id string) string {
	for _, c := range n.stored {
		if c.ID == id {
			return c.Name()
		}
	}
	if project, task, ok := TaskOf(id); ok {
		if t, err := n.tasks.Find(project, task); err == nil {
			return t.Name()
		}
		return kalfa.Task{ID: task}.Name()
	}
	return ""
}

// isThere says that the card that another one waits for has its result, or that
// there is none to come any more.
func (n now) isThere(id string) bool {
	if project, task, ok := TaskOf(id); ok {
		for _, c := range n.stored { // a card may be tied to the Task since
			if c.Closed == nil && c.Task != nil && c.Task.ID == task && strings.EqualFold(c.Task.Project, project) {
				return n.hasResult(c)
			}
		}
		t, err := n.tasks.Find(project, task)
		return errors.Is(err, overview.ErrNoTask) || err == nil && t.Status == kalfa.StatusClosed && !(Result{End: t.HowItEnded()}).goesOn()
	}
	for _, c := range n.stored {
		if c.ID == id {
			return n.hasResult(c)
		}
	}
	return true // it is in the archive, deleted, or taken apart
}

func (n now) hasClosedTask(c cards.Card) bool {
	if !c.HasWork() {
		return false
	}
	t, err := n.tasks.Find(c.Task.Project, c.Task.ID)
	return err == nil && t.Status == kalfa.StatusClosed
}

func (n now) hasResult(c cards.Card) bool {
	shown := n.show(c)
	return c.Closed != nil || shown.Work != nil && shown.Work.Result != nil && !shown.Work.Result.goesOn()
}

// Wait says that the work of a card of Ready waits for another card, and why.
// The Giver gives it again when that one has its result or is closed.
func (d *Deck) Wait(id, other, reason string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	d.waiting.Lock()
	defer d.waiting.Unlock()
	n, err := d.now()
	if err != nil {
		return Card{}, err
	}
	other = n.cardOfTask(other)
	if _, err := d.Get(other); err != nil {
		return Card{}, fmt.Errorf("the card that it waits for: %w", err)
	}
	if c, ok := n.cardWith(id); ok && n.hasClosedTask(c) {
		return Card{}, fmt.Errorf("%w: its Task is closed, so nothing of it waits", cards.ErrInvalid)
	}
	if n.waitsFor(other, id) {
		return Card{}, fmt.Errorf("%w: %q waits for this card already, so neither would go on", cards.ErrInvalid, other)
	}
	if _, holder, ok := d.Store.Part(other); ok {
		other = holder
	}
	if n.isThere(other) {
		return Card{}, fmt.Errorf("%w: %s has its result or is closed, so there is nothing to wait for", cards.ErrInvalid, other)
	}
	if err := n.checkWait(id, other, d.calling()); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.Wait(id, other, reason))
}

func (n now) cardWith(id string) (cards.Card, bool) {
	i := slices.IndexFunc(n.stored, func(c cards.Card) bool { return c.ID == id })
	if i < 0 {
		return cards.Card{}, false
	}
	return n.stored[i], true
}

func (n now) cardOfTask(id string) string {
	project, task, ok := TaskOf(id)
	if !ok {
		return id
	}
	for _, c := range n.stored {
		if c.Closed == nil && c.Task != nil && c.Task.ID == task && strings.EqualFold(c.Task.Project, project) {
			return c.ID
		}
	}
	return id
}

func (n now) waitsFor(id, end string) bool {
	for range len(n.starts.Waits) + 1 {
		w, waits := n.starts.WaitsOn(id)
		if !waits {
			return false
		}
		if id = n.cardOfTask(w.For); id == end {
			return true
		}
	}
	return false
}

// Unwait takes back that a card waits for another one.
func (d *Deck) Unwait(id string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	d.waiting.Lock()
	defer d.waiting.Unlock()
	n, err := d.boardNow(d.src.Projects)
	if err == nil {
		err = n.checkWait(id, "", d.calling())
	}
	if err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.Unwait(id))
}

// GiveAgain has a card of Ready given once more, as the Operator asks: one whose
// session does nothing with it, one that waits, one that no session could get, one
// whose owner did not start, also when it has its Task already, and one that another
// machine would start.
func (d *Deck) GiveAgain(id string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	c, err := d.Get(id)
	switch {
	case err != nil:
		return Card{}, err
	case c.Work != nil && c.Work.Starting:
		return Card{}, fmt.Errorf("%w: %s", cards.ErrOnItsWay, Start{State: StartStarting}.Text())
	case c.Start == nil && (c.Work == nil || !c.Work.LacksOwner):
		return Card{}, cards.ErrNotReady
	case c.Start != nil && (c.Start.State == StartLine || c.Start.State == StartStarting):
		return Card{}, fmt.Errorf("%w: %s", cards.ErrOnItsWay, c.Start.Text())
	}
	stored, ended, err := d.Store.GiveAgain(id)
	if err != nil {
		return Card{}, err
	}
	d.book.again(id, ended)
	d.wake()
	return d.shown(stored, nil)
}

func (b *book) again(id string, ended *cards.Wait) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.asked = with(b.asked, id, ended)
}

// mainOf is the first thread of an Agent that lives: a prompt for the Agent and for no
// certain session goes there.
func mainOf(agent string, sessions []session.Info) (session.Info, bool) {
	for _, s := range sessions {
		if s.IsThreadOf(agent) {
			return s, true
		}
	}
	return session.Info{}, false
}
