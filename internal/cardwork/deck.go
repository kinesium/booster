package cardwork

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

var (
	// ErrBegun refuses what belongs to a card that nobody works on.
	ErrBegun = errors.New("its work has begun")
	// ErrMade refuses every change of a card that booster made from a Task.
	ErrMade = errors.New("booster made this card from a Task, and it goes away with the Task or its session")
	// ErrPart refuses every change of a card that is a part of another one.
	ErrPart = errors.New("the card is a part of another one now")
	// ErrNoResult refuses the answer to a result where none shows.
	ErrNoResult   = errors.New("the card shows no result")
	ErrPlaceTaken = errors.New("the place is taken")
)

type ProjectsRead = func() (project.Overview, error)

// Sources are what the cards' work is made from.
type Sources struct {
	Sessions func() []session.Info
	Projects ProjectsRead
	// Tasks joins what was read of kalfa's Tasks with the sessions and the
	// Projects (see overview.Board.Tasks).
	Tasks func([]session.Info, []project.Detail) overview.Tasks
	// Spell gives a command of kalfa as the kalfa of this machine knows it (see
	// kalfa.Client.Spell).
	Spell func(command string) string
	// StartAfter is how long a card waits that starts by itself.
	StartAfter time.Duration
	Settle     func(session string, answered time.Time) error
}

const StartAfter = 15 * time.Minute

// Deck is the store of the cards, with the work of each. What of the store
// depends on the work goes through a method of its own here.
type Deck struct {
	*cards.Store
	src     Sources
	sending sync.Mutex // one Send back at a time, so that the words go out once
	waiting sync.Mutex
	book    book
	wake    func() // has the Giver look; see NewGiver
	calling func() string
	clock   func() time.Time
}

func New(store *cards.Store, src Sources) *Deck {
	return &Deck{Store: store, src: src, wake: func() {}, calling: func() string { return "" }, clock: time.Now}
}

// Cards gives the cards of the Board for the sessions and the Projects as the
// caller has them.
func (d *Deck) Cards(sessions []session.Info, projects []project.Detail) []Card {
	return d.at(sessions, projects).list()
}

// at is what the cards are shown by, for the sessions and the Projects as the
// caller has them.
func (d *Deck) at(sessions []session.Info, projects []project.Detail) now {
	n := d.started(sessions)
	n.tasks = d.src.Tasks(sessions, projects)
	return n
}

// started is at without the Tasks, which a card with none does not need.
func (d *Deck) started(sessions []session.Info) now {
	n := now{sessions: sessions, clock: d.clock(), after: d.src.StartAfter}
	n.stored, n.starts = d.Store.Board()
	n.troubles, n.line, n.owned, n.held = d.book.read()
	return n
}

// List gives the cards of the Board.
func (d *Deck) List() ([]Card, error) {
	n, err := d.now()
	if err != nil {
		return nil, err
	}
	return n.list(), nil
}

// Archive gives the cards that have left Done, the last closed first.
func (d *Deck) Archive() []Card {
	list := d.Store.Archive()
	out := make([]Card, len(list)) // in JSON a list is never null
	for i, c := range list {
		out[i] = Card{Card: c, Column: c.Column}
	}
	return out
}

// Get gives one card, also from the archive, one that booster made, and one that
// is a part of another card.
func (d *Deck) Get(id string) (Card, error) { return d.getIn(d.src.Projects, id) }

func (d *Deck) getIn(projects ProjectsRead, id string) (Card, error) {
	if !isMade(id) {
		if part, holder, ok := d.Store.Part(id); ok {
			return Card{Card: part, Column: part.Column, In: holder}, nil
		}
		c, err := d.Store.Get(id)
		return d.shownIn(projects, c, err)
	}
	n, err := d.nowIn(projects)
	if err != nil {
		return Card{}, err
	}
	for _, c := range n.made() {
		if c.ID == id {
			return c, nil
		}
	}
	return Card{}, fmt.Errorf("%w: %q", cards.ErrNotFound, id)
}

func (d *Deck) Finder(sessions []session.Info, projects []project.Detail) func(id string) (Card, bool) {
	n := d.at(sessions, projects)
	return func(id string) (Card, bool) {
		if c, ok := n.cardWith(id); ok {
			return n.show(c), true
		}
		c, err := d.Get(id)
		return c, err == nil
	}
}

func (d *Deck) now() (now, error) { return d.nowIn(d.src.Projects) }

func (d *Deck) nowIn(projects ProjectsRead) (now, error) {
	overview, err := projects()
	if err != nil {
		return now{}, err
	}
	return d.at(d.src.Sessions(), overview.Projects), nil
}

// shown gives the card that a call of the store answers, with its work.
func (d *Deck) shown(c cards.Card, err error) (Card, error) { return d.shownIn(d.src.Projects, c, err) }

func (d *Deck) shownIn(projects ProjectsRead, c cards.Card, err error) (Card, error) {
	if err != nil {
		return Card{}, err
	}
	if c.Task == nil || c.Closed != nil { // it needs no Project
		return d.started(d.src.Sessions()).show(c), nil
	}
	n, err := d.nowIn(projects)
	if err != nil {
		return Card{}, err
	}
	return n.show(c), nil
}

// own refuses a card that booster made, and one that is a part of another.
func (d *Deck) own(id string) error {
	if isMade(id) {
		return ErrMade
	}
	if _, holder, ok := d.Store.Part(id); ok {
		return fmt.Errorf("%w: see %s", ErrPart, holder)
	}
	return nil
}

// free refuses a card whose work has begun, and what own refuses. A card that is
// not there is left to the store to refuse.
func (d *Deck) free(id string) error {
	if err := d.own(id); err != nil {
		return err
	}
	c, err := d.Get(id)
	switch {
	case errors.Is(err, cards.ErrNotFound):
		return nil
	case err != nil:
		return err
	}
	switch {
	case c.Column != InWork && c.Column != ForYou:
		return nil
	case c.Work.Result != nil:
		return fmt.Errorf("%w: accept its result or send it back", ErrBegun)
	case c.Work.Question != nil:
		return fmt.Errorf("%w: its agent waits for an answer, and goes on with it", ErrBegun)
	case c.Reply != nil:
		return fmt.Errorf("%w: you answered it, and it moves with the next result", ErrBegun)
	case c.SentBack != nil:
		return fmt.Errorf("%w: it was sent back, and moves with the next result", ErrBegun)
	case c.Work.Session == "":
		return fmt.Errorf("%w: its Task is open, and the card moves when that is closed", ErrBegun)
	}
	return fmt.Errorf("%w: its session says where it stands, so it moves when the agent asks or ends", ErrBegun)
}

// Place puts a card where the Operator wants it.
func (d *Deck) Place(id string, p cards.Place) (Card, error) {
	if err := d.free(id); err != nil {
		return Card{}, err
	}
	if c, err := d.Store.Get(id); err == nil && c.StartsItself() && (p.Before != nil || p.Column != nil && *p.Column == cards.Ready) {
		return Card{}, fmt.Errorf("%w: it starts by itself, and has no place in the order of Ready", cards.ErrInvalid)
	}
	return d.shown(d.Store.Place(id, p))
}

// Merge makes one card of several that nobody works on. With asPlan its work is
// a Plan. yes is as for Split.
func (d *Deck) Merge(ids []string, asPlan bool, yes string) (Card, error) {
	for _, id := range ids {
		if err := d.free(id); err != nil {
			return Card{}, fmt.Errorf("%s: %w", id, err)
		}
	}
	return d.shown(d.Store.Merge(ids, asPlan, yes))
}

// Split gives the cards back that one was made of, before its work begins. yes is
// the Operator's to what goes to their other machines by it (see cards.Share).
func (d *Deck) Split(id, yes string) ([]Card, error) {
	if err := d.free(id); err != nil {
		return nil, err
	}
	parts, err := d.Store.Split(id, yes)
	if err != nil {
		return nil, err
	}
	n := d.started(d.src.Sessions())
	out := make([]Card, len(parts))
	for i, c := range parts {
		out[i] = n.show(c)
	}
	return out, nil
}

// TopicToReady says the Operator's yes to a whole topic, as one Plan; yes is the one
// to what goes to their other machines by it, as for Split.
func (d *Deck) TopicToReady(id, before, yes string) (Card, error) {
	return d.shown(d.Store.TopicToReady(id, before, yes))
}

// Edit changes the words of a card as the Operator asks.
func (d *Deck) Edit(id string, e cards.Edit) (Card, error) {
	if err := d.free(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.Edit(id, e))
}

// Close closes a card by the Operator's hand. cards.Accepted takes the result
// that shows with it.
func (d *Deck) Close(id string, how cards.Closing) (Card, error) {
	if how.How != cards.Accepted {
		if err := d.free(id); err != nil {
			return Card{}, err
		}
		return d.shown(d.Store.Close(id, how))
	}
	c, err := d.withResult(id)
	if err != nil {
		return Card{}, err
	}
	return d.settled(c, func() (cards.Card, error) { return d.Store.Accept(id, c.Work.Result.Result) })
}

func (d *Deck) settled(c Card, answer func() (cards.Card, error)) (Card, error) {
	now, err := answer()
	if err == nil {
		d.settle(c.Work.Session, d.clock())
	}
	return d.shown(now, err)
}

func (d *Deck) settle(id string, answered time.Time) {
	if d.src.Settle == nil || !slices.ContainsFunc(d.src.Sessions(), func(s session.Info) bool { return s.ID == id && s.HasOwnWork() }) {
		return
	}
	if err := d.src.Settle(id, answered); err != nil && !errors.Is(err, session.ErrNoSession) {
		log.Printf("cards: session %s asks on, though the Operator answered its card: %v", id, err)
	}
}

func (d *Deck) settleAnsweredElsewhere(projects ProjectsRead) {
	sessions := d.src.Sessions()
	mayAsk := func(s session.Info) bool {
		return s.HasOwnWork() && (s.Shown != nil && s.Shown.Question != "" || s.Status != nil && s.Status.State != agentstate.Idle)
	}
	if !slices.ContainsFunc(sessions, mayAsk) {
		return
	}
	all, err := projects()
	if err != nil {
		return
	}
	tasks := d.src.Tasks(sessions, all.Projects)
	for _, s := range sessions {
		if !mayAsk(s) {
			continue
		}
		if w, ok := tasks.WorkOf(s); ok && w.Task != "" && !w.Open {
			if answered := d.Store.Answered(w.Project, w.Task); !answered.IsZero() {
				d.settle(s.ID, answered)
			}
		}
	}
}

// withResult gives a card that shows a result.
func (d *Deck) withResult(id string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	c, err := d.Get(id)
	if err == nil && (c.Work == nil || c.Work.Result == nil) {
		err = ErrNoResult
	}
	return c, err
}

// SendBack has deliver give a session the Operator's answer to the result that
// shows, as a prompt, and keeps the words on the card once it did.
func (d *Deck) SendBack(id, words string, deliver func(c Card, prompt string) (cards.Session, error)) (Card, error) {
	if words = strings.TrimSpace(words); words == "" {
		return Card{}, fmt.Errorf("%w: it does not say what is missing", cards.ErrInvalid)
	}
	d.sending.Lock()
	defer d.sending.Unlock()
	c, err := d.withResult(id)
	if err != nil {
		return Card{}, err
	}
	to, err := deliver(c, d.backPrompt(c, words))
	if err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.SendBack(id, words, to, *c.Task))
}

// backPrompt is what the agent gets when a card is sent back. A closed Task
// takes no more work, so it is told how the card gets its next one.
func (d *Deck) backPrompt(c Card, words string) string {
	name, elsewhere := c.ID, ""
	if c.Title != "" {
		name += " “" + c.Title + "”"
	}
	if c.Task.Project != c.Project {
		elsewhere = " -task-project '" + strings.ReplaceAll(c.Task.Project, "'", `'\''`) + "'"
	}
	record := d.command("planner task show --handoff --task "+c.Task.ID) + ", in that repository"
	if c.Work.Record == "" {
		record = "kalfa has archived its Task Record"
	}
	return fmt.Sprintf(`The Operator sends a card of booster's Board back. What is missing, in their words:

%[1]s

The card is %[2]s, of the Project %[3]s (booster card show %[4]s). Its work was the Task %[5]s of the Project %[6]s, whose close says of its Done when: %[7]s — %[8]s (%[10]s).

That Task is closed, so start a new one for what is missing and tie the card to it: booster card link -task <the new Task>%[9]s %[4]s. The card is in work, with these words on it, until its Task gives a newer result.`,
		words, name, c.Project, c.ID, c.Task.ID, c.Task.Project, c.Work.Result.Verdict, c.Work.Result.Proof, elsewhere, record)
}

type Answer struct {
	Is   string `json:"is"`
	Text string `json:"text"`
}

func (d *Deck) Reply(id string, a Answer) (Card, error) {
	d.sending.Lock()
	defer d.sending.Unlock()
	c, err := d.withResult(id)
	switch {
	case err != nil:
		return Card{}, err
	case c.Mode == nil || c.Work.Result.End == nil:
		return Card{}, fmt.Errorf("%w: it is guided, so it is accepted or sent back", cards.ErrInvalid)
	case c.Work.Result.End.Is == kalfa.EndDesign:
		return Card{}, fmt.Errorf("%w: a design is accepted or sent back", cards.ErrInvalid)
	}
	return d.settled(c, func() (cards.Card, error) { return d.Store.Reply(id, a.Is, a.Text, *c.Task) })
}

func (d *Deck) MakeAutonomous(id string) (Card, error) {
	if err := d.free(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.MakeAutonomous(id))
}

func (d *Deck) AnswerAsk(id, text string) (Card, error) {
	if err := d.free(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.AnswerAsk(id, text))
}

func (d *Deck) Guide(id string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.Guide(id))
}

func (d *Deck) Leave(id string) (now Card, left cards.Task, err error) {
	c, err := d.withResult(id)
	if err != nil {
		return Card{}, cards.Task{}, err
	}
	now, err = d.settled(c, func() (cards.Card, error) { return d.Store.Leave(id) })
	return now, *c.Task, err
}

// Shape changes a card as an agent asks. A card whose work has begun takes no
// mark and is not for later.
func (d *Deck) Shape(id string, sh cards.Shape) (Card, error) {
	check := d.own
	if sh.Mark != nil || sh.Later != nil && *sh.Later {
		check = d.free
	}
	if err := check(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.Shape(id, sh))
}

// Link ties a card to the work that it became.
func (d *Deck) Link(id string, l cards.Links) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	if l.Task != nil {
		if err := d.checkTie(id, *l.Task); err != nil {
			return Card{}, err
		}
	}
	return d.shown(d.Store.Link(id, l))
}

func (d *Deck) Refused(id, reason string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.Refused(id, reason))
}

// PutBack takes a closed card out of Done or the archive.
func (d *Deck) PutBack(id string, b cards.Back) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.PutBack(id, b))
}

// RefuseMark takes an agent's mark away.
func (d *Deck) RefuseMark(id string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	return d.shown(d.Store.RefuseMark(id))
}

// Delete removes a card for good.
func (d *Deck) Delete(id string) error {
	if err := d.own(id); err != nil {
		return err
	}
	return d.Store.Delete(id)
}

// Send gives cards that nobody works on to deliver (see cards.Store.Send).
func (d *Deck) Send(ids []string, deliver func([]cards.Card) (cards.Session, error)) ([]Card, error) {
	for _, id := range ids {
		if err := d.free(id); err != nil {
			return nil, err
		}
	}
	sent, err := d.Store.Send(ids, deliver)
	if err != nil {
		return nil, err
	}
	out := make([]Card, len(sent))
	for i, c := range sent {
		out[i] = now{}.show(c) // a closed card needs none of the sources
	}
	return out, nil
}
