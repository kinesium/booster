package cardwork

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/ownstart"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

// GiverSources are what the Giver reads, and how a session gets a card.
type GiverSources struct {
	// Owner is the Agent that owns one of the Projects; it may run kalfa. KnownOwner
	// is the one by what was read last, and runs nothing.
	Owner      func(ctx context.Context, projects []project.Detail, name string) (string, error)
	KnownOwner func(projects []project.Detail, name string) (string, bool)
	// Open gives the main session of an Agent, which starts when none lives.
	Open func(ctx context.Context, agent string) (session.Info, error)
	// Sessions are the live ones, with the keys of the prompts that wait.
	Sessions   func() []session.Info
	Prompt     func(id string, p session.Prompt) (session.Delivery, error)
	Withdraw   func(id, key string) (bool, error)
	Agents     func() []kalfa.Agent
	StartOwner func(ctx context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error)
	Starts     *ownstart.Starts
	Changed    func(project string)
	OnLooked   func(ProjectsRead)
	// OnChange, when set, runs after what a card of Ready shows may have changed
	// with no change of the store.
	OnChange func()
	Limits   func() *agentwork.Limits
}

// Giver gives each card that the Operator moved to Ready to the main session of
// the Agent that owns its Project, as a prompt of its own.
//
// A session has one card in its line at a time; the next one follows when the
// agent took that. So the cards come in the order of Ready as it is then, what
// else a session gets stands between them and not behind all of them, and no
// number of cards fills the line.
//
// A card that starts by itself is given in the same way once its time has come.
//
// Where kalfa can start the owner of a card itself, the Giver has it do so and types
// nothing in the main session (owner.go). One start runs at a time, beside the looks.
//
// It looks when something changed (Wake) or a card is due, and at no other time. What could not be
// given waits for a sign that it can be: an Agent in the registry, a main session
// that lives, room in its line.
type Giver struct {
	deck     *Deck
	src      GiverSources
	wake     chan struct{}
	gap      time.Duration // the least time between two looks
	next     time.Time     // when the next card starts by itself; the looks alone use it
	projects ProjectsRead  // one read for a whole look; the looks alone use it

	mu    sync.Mutex
	typed map[string]bool // the keys of prompts that a session got since the last look

	calling  string
	outcomes chan outcome
	holds    map[string]hold
	renamed  map[string]int
	tied     map[string]bool
	untied   map[string]time.Time

	stop    context.CancelFunc
	ctx     context.Context
	running sync.WaitGroup
}

func NewGiver(deck *Deck, src GiverSources) *Giver {
	g := &Giver{deck: deck, src: src, projects: deck.src.Projects, wake: make(chan struct{}, 1), gap: 100 * time.Millisecond, typed: map[string]bool{}, outcomes: make(chan outcome, 1), holds: map[string]hold{}, renamed: map[string]int{}, tied: map[string]bool{}, untied: map[string]time.Time{}}
	g.ctx, g.stop = context.WithCancel(context.Background())
	deck.wake, deck.calling = g.Wake, func() string { return g.calling }
	return g
}

// Start begins to look, first at what the last core left.
func (g *Giver) Start() {
	g.running.Go(func() {
		for {
			g.look(g.ctx)
			select {
			case <-g.ctx.Done():
				return
			case <-time.After(g.gap):
			}
			select {
			case <-g.ctx.Done():
				return
			case <-g.wake:
			case <-g.untilNext():
			}
		}
	})
}

const longestSleep = time.Minute

func (g *Giver) untilNext() <-chan time.Time {
	if g.next.IsZero() {
		return nil
	}
	return time.After(min(max(g.next.Sub(g.deck.clock()), 0), longestSleep))
}

// Stop ends the looks, and returns once none runs. It comes before the sessions
// end, whose end the Giver would take for one of their own.
func (g *Giver) Stop() {
	g.stop()
	g.running.Wait()
}

// Wake says that something changed. It does not block.
func (g *Giver) Wake() {
	select {
	case g.wake <- struct{}{}:
	default: // a look is due already
	}
}

// Typed says that a session got the prompt with that key (see
// ptyhost.Options.OnTyped). It does not block.
func (g *Giver) Typed(_, key string) {
	g.mu.Lock()
	g.typed[key] = true
	g.mu.Unlock()
	g.Wake()
}

func (g *Giver) takeTyped() map[string]bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := g.typed
	g.typed = map[string]bool{}
	return out
}

// keyStart begins the key of a card's prompt.
const keyStart = "card:"

func keyOf(id string, g cards.Given) string {
	return fmt.Sprintf("%s%s:%d", keyStart, id, g.At.UnixNano())
}

// look does what is to do now, in the order in which it makes sense: what became
// of the prompts, the ones whose yes is gone, the waits that are over, and then
// the cards that no session has.
func (g *Giver) look(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	g.projects = sync.OnceValues(g.deck.src.Projects)
	typed := g.takeTyped()
	g.takeOutcome()
	g.withdrawStrays()
	g.untieFinds()
	g.deck.settleAnsweredElsewhere(g.projects)
	list, starts := g.deck.Store.Board()
	for _, id := range slices.Sorted(maps.Keys(starts.Given)) {
		given, ok := g.settle(id, starts.Given[id], typed)
		if !ok {
			continue
		}
		i := slices.IndexFunc(list, func(c cards.Card) bool { return c.ID == id })
		var card *cards.Card
		if i >= 0 {
			card = &list[i]
		}
		if g.isBeingMade(id, given, card) {
			continue
		}
		if i >= 0 && list[i].Mode != nil && list[i].HasWork() && !given.Begun {
			logged(id, g.deck.Store.Began(id, given))
			given.Begun = true
		}
		switch {
		case i < 0 && starts.Unsure && !g.knows(id): // its file cannot be read now
		case i < 0, !given.For(list[i]), !starts.Here(list[i]):
			g.revoke(id, given, g.whyGone(id, given, i, list))
		}
	}
	g.release(typed)
	g.dropTies()
	g.give(ctx)
	if g.src.OnLooked != nil {
		g.src.OnLooked(g.projects)
	}
}

// knows says that a card is there, on the Board, in the archive or in another one.
func (g *Giver) knows(id string) bool {
	_, err := g.deck.getIn(g.projects, id)
	return !errors.Is(err, cards.ErrNotFound)
}

// logged writes a fault of the store to the log; it has no word of a card.
func logged(id string, err error) {
	if err != nil {
		log.Printf("cards: what became of the card %s in Ready is not kept: %v", id, err)
	}
}

// session gives a live session, and whether the prompt with that key waits in
// it.
func (g *Giver) session(id, key string) (lives, waits bool) {
	for _, s := range g.src.Sessions() {
		if s.ID == id {
			return true, s.Waiting != nil && slices.Contains(s.Waiting.Keys, key)
		}
	}
	return false, false
}

// settle finds out how far the prompt of a card came; ok is false when no
// session has it or will have it.
func (g *Giver) settle(id string, given cards.Given, typed map[string]bool) (_ cards.Given, ok bool) {
	if given.State == cards.Taken || given.State == cards.Refused || given.Call != nil {
		return given, true
	}
	key := keyOf(id, given)
	lives, waits := g.session(given.Session.ID, key)
	far := given.State
	switch {
	case typed[key], far == cards.Queued && lives && !waits: // it leaves the line only to the agent
		far = cards.Taken
	case waits:
		far = cards.Queued
	default:
		// The core stopped before the session got it, or the session ended first.
		if far == cards.Queued {
			g.deck.book.fail(id, trouble{yes: given.Yes, project: given.Project, agent: g.agentOf(given.Project), session: given.Session.ID, reason: "its session ended before it took the card"})
		}
		logged(id, g.deck.Store.Ungive(id, given))
		return given, false
	}
	if far != given.State {
		logged(id, g.deck.Store.Came(id, given, far))
		given.State = far
	}
	return given, true
}

func (g *Giver) agentOf(project string) string {
	agent, _ := g.knownOwner(project)
	return agent
}

func (g *Giver) knownOwner(name string) (string, bool) {
	all, err := g.projects()
	if err != nil {
		return "", false
	}
	return g.src.KnownOwner(all.Projects, name)
}

func (g *Giver) owner(ctx context.Context, name string) (string, error) {
	all, err := g.projects()
	if err != nil {
		return "", err
	}
	return g.src.Owner(ctx, all.Projects, name)
}

// revoke takes a card's prompt back: out of the line, or where the agent has it
// by telling it why the yes is gone. Where the work has begun there is nothing
// to take back, and with no why there is nothing to tell.
func (g *Giver) revoke(id string, given cards.Given, why string) {
	if given.Begun || given.State == cards.Refused || given.IsCallToMake() {
		logged(id, g.deck.Store.Ungive(id, given))
		return
	}
	if given.State != cards.Taken {
		found, err := g.src.Withdraw(given.Session.ID, keyOf(id, given))
		if found || err != nil { // the only fault is that the session is gone
			log.Printf("cards: the card %s is taken out of the line of session %s", id, given.Session.ID)
			logged(id, g.deck.Store.Ungive(id, given))
			return
		}
	}
	if lives, _ := g.session(given.Session.ID, ""); lives && why != "" {
		_, err := g.src.Prompt(given.Session.ID, session.Prompt{Text: gonePrompt(id, why), Submit: true, WhenIdle: true, KeepOpen: true})
		if err != nil && !errors.Is(err, session.ErrNoSession) {
			log.Printf("cards: session %s is not told yet that the card %s is not to start: %v", given.Session.ID, id, err)
			return // the next look tells it
		}
		log.Printf("cards: session %s is told that the card %s is not to start", given.Session.ID, id)
	}
	logged(id, g.deck.Store.Ungive(id, given))
}

// whyGone says why the prompt of a card is for nothing; at is the card's place
// in list, or below 0. It is "" where the Operator sent the card by hand to the
// session that has it, whose agent goes on with that.
func (g *Giver) whyGone(id string, given cards.Given, at int, list []cards.Card) string {
	if at < 0 {
		if _, holder, ok := g.deck.Store.Part(id); ok {
			return "the Operator made it a part of the card " + holder
		}
		return "it is not on the Board any more"
	}
	switch c := list[at]; {
	case c.Closed != nil && c.Closed.How == cards.Sent && c.Closed.Session != nil:
		if c.Closed.Session.ID == given.Session.ID {
			return ""
		}
		return "the Operator sent it to the session " + c.Closed.Session.ID + " by hand"
	case c.Closed != nil:
		return "the Operator closed it"
	case c.Mode != nil && !given.For(c):
		return "it changed since, and starts anew by itself"
	case c.Task != nil && c.Mode == nil:
		return "the Operator made it guided, so nothing starts it by itself"
	case c.Column != cards.Ready && c.Mode == nil:
		return "the Operator moved it back to Inbox"
	case given.For(c):
		return "the Operator has the machine " + c.StartsOn() + " start it"
	}
	return "the Operator changed what they said yes to, and it is given anew"
}

// withdrawStrays takes the prompts out of the lines that no card has: their
// record was lost, and the card is given with another one.
func (g *Giver) withdrawStrays() {
	_, starts := g.deck.Store.Board()
	has := map[string]bool{}
	for id, given := range starts.Given {
		has[keyOf(id, given)] = true
	}
	for id, w := range starts.Waits {
		has[wakeKeyOf(id, w)] = w.Told != ""
	}
	for _, s := range g.src.Sessions() {
		if s.Waiting == nil {
			continue
		}
		for _, key := range s.Waiting.Keys {
			if (strings.HasPrefix(key, keyStart) || strings.HasPrefix(key, wakeStart)) && !has[key] {
				if _, err := g.src.Withdraw(s.ID, key); err == nil {
					log.Printf("cards: a prompt of an earlier yes is taken out of the line of session %s", s.ID)
				}
			}
		}
	}
}

// release ends the waits whose other card has its result or is closed.
func (g *Giver) release(typed map[string]bool) {
	_, starts := g.deck.Store.Board()
	var n now
	for _, id := range slices.Sorted(maps.Keys(starts.Waits)) {
		w, waits := starts.WaitsOn(id)
		if !waits && w.Task == "" {
			continue
		}
		if n.stored == nil { // the first that waits
			var err error
			if n, err = g.deck.nowIn(g.projects); err != nil {
				return
			}
		}
		switch c, ok := n.cardWith(id); {
		case ok && w.Task != "" && n.hasClosedTask(c):
			_, err := g.deck.Store.Unwait(id)
			logged(id, err)
			continue
		case isMade(id) && !n.isInWork(cards.Task{Project: w.Project, ID: w.Task}):
			logged(w.Card, g.deck.Store.DropWait(id, w))
			continue
		case w.Over && w.Task != "":
			g.wakeOwner(id, w, typed)
			continue
		case starts.Unsure && !g.knows(w.For):
			continue
		}
		if n.isThere(w.For) {
			log.Printf("cards: what the card %s waited for is there", id)
			logged(id, g.deck.Store.WaitIsOver(id, w))
			if w.Task != "" {
				g.Wake()
			}
		}
	}
}

func (g *Giver) dropTies() {
	list, starts := g.deck.Store.Board()
	if !slices.ContainsFunc(starts.Ties, now{stored: list}.isLoose) {
		return
	}
	n, err := g.deck.nowIn(g.projects)
	if err != nil {
		return
	}
	for _, t := range n.starts.Ties {
		if n.isLoose(t) && !n.isInWork(t.Task) {
			logged(t.Card, g.deck.Store.TieIsOver(t))
		}
	}
}

// give gives each Agent its next card, and says of the others how many stand
// before them.
func (g *Giver) give(ctx context.Context) {
	n, err := g.deck.boardNow(g.projects)
	if err != nil {
		log.Printf("cards: nothing starts by itself now: %v", err)
		return
	}
	list, starts := n.stored, n.starts
	slices.SortStableFunc(list, compareTurns)
	g.next = time.Time{}
	h := n.holds(g.limitedUntil(n.clock), g.calling)
	troubles, asked := g.deck.book.toTry()
	line, left := map[string]int{}, map[string]trouble{}
	held := map[string]holding{}
	before := map[string]int{} // the cards of each Agent so far
	answers := map[string]bool{}
	broken := map[string]trouble{} // by the Agent, so that each is tried once in a look
	sessions := g.src.Sessions()
	var cutOff, turns []turn
	for _, c := range list {
		given := starts.Given[c.ID]
		if !given.IsCallToMake() || c.ID == g.calling || c.Closed != nil {
			continue
		}
		if asked[c.ID] {
			delete(g.holds, c.ID)
		}
		if reason, isHeld := g.heldBack(c, given.Yes); isHeld {
			left[c.ID] = trouble{yes: given.Yes, project: c.Project, reason: reason, owner: true}
		} else if by := h.of(c); by.by != "" && !given.MadeWork(c) {
			held[c.ID] = by
			g.lookAt(by.until)
		} else {
			h.takesPlace(c)
			cutOff = append(cutOff, turn{card: c, yes: given.Yes, given: given})
		}
	}
	for _, c := range list {
		yes, ok := c.Yes()
		given, isGiven := starts.Given[c.ID]
		if isGiven && given.IsCallToMake() && c.ID != g.calling {
			continue
		}
		if !ok || c.HasWork() || !starts.Here(c) || starts.Waiting[c.ID] {
			continue
		}
		by := h.of(c)
		if by.by == HoldWork && c.Reply != nil && !isGiven {
			g.makesPlaceFor(c, list, h)
			by = h.of(c)
		}
		switch by.by {
		case HoldCard:
			continue
		case HoldTime:
			g.lookAt(dueAt(c, g.deck.src.StartAfter))
			continue
		case HoldLimit:
			g.lookAt(by.until)
		}
		agent, known := g.knownOwner(c.Project)
		if isGiven {
			switch {
			case given.State == cards.Taken || given.State == cards.Refused || given.Call != nil:
			case by.by != "" && g.stepBack(c.ID, given):
				h.leavesPlace(c)
				held[c.ID] = by
			case c.Reply == nil && answers[agent] && g.stepBack(c.ID, given):
				line[c.ID] = before[agent]
				before[agent]++
			default:
				before[agent]++
				answers[agent] = answers[agent] || c.Reply != nil
			}
			continue
		}
		if t, ok := troubles[c.ID]; ok && !asked[c.ID] && t.of(c) && !g.mayGoOn(t, sessions) {
			left[c.ID] = t
			continue
		}
		if c.Project == "" { // choosing one makes it another card to try
			left[c.ID] = trouble{yes: yes, reason: "it has no Project: choose one on the card"}
			g.deck.book.tried(c.ID)
			continue
		}
		if !known {
			var err error
			if agent, err = g.owner(ctx, c.Project); ctx.Err() != nil {
				return
			} else if err != nil {
				left[c.ID] = trouble{yes: yes, project: c.Project, reason: err.Error()}
				g.deck.book.tried(c.ID)
				continue
			}
		}
		startsOwner := g.startsOwner(c, starts)
		if startsOwner {
			if asked[c.ID] {
				delete(g.holds, c.ID)
			}
			if reason, isHeld := g.heldBack(c, yes); isHeld {
				left[c.ID] = trouble{yes: yes, project: c.Project, reason: reason, owner: true}
				continue
			}
		}
		if by.by != "" {
			held[c.ID] = by
			continue
		}
		if startsOwner {
			h.takesPlace(c)
			turns = append(turns, turn{card: c, yes: yes})
			continue
		}
		if t, ok := broken[agent]; ok {
			t.yes, t.project = yes, c.Project
			left[c.ID] = t
			g.deck.book.tried(c.ID)
			continue
		}
		if before[agent] == 0 {
			t, err := g.giveTo(ctx, agent, c, yes)
			g.deck.book.tried(c.ID)
			switch {
			case ctx.Err() != nil:
				return
			case errors.Is(err, errMoved):
				continue
			case err != nil:
				broken[agent], left[c.ID] = t, t
				continue
			}
		} else {
			line[c.ID] = before[agent]
		}
		h.takesPlace(c)
		before[agent]++
		answers[agent] = answers[agent] || c.Reply != nil
	}
	turns = append(cutOff, turns...)
	owned := map[string]bool{}
	for i, t := range turns {
		owned[t.card.ID], line[t.card.ID] = true, i
		if g.calling != "" {
			line[t.card.ID]++
		}
	}
	g.startNext(turns, starts)
	if g.deck.book.set(left, line, owned, held) && g.src.OnChange != nil {
		g.src.OnChange()
	}
}

func (g *Giver) stepBack(id string, given cards.Given) bool {
	found, err := g.src.Withdraw(given.Session.ID, keyOf(id, given))
	if err != nil || !found {
		return false
	}
	log.Printf("cards: the card %s steps back out of the line of session %s", id, given.Session.ID)
	logged(id, g.deck.Store.Ungive(id, given))
	return true
}

// mayGoOn says that what kept a card from a session is gone.
func (g *Giver) mayGoOn(t trouble, sessions []session.Info) bool {
	if t.agent == "" {
		_, known := g.knownOwner(t.project)
		return known
	}
	main, lives := mainOf(t.agent, sessions)
	return lives && (main.ID != t.session || t.full > 0 && waitingIn(main) < t.full)
}

func waitingIn(s session.Info) int {
	if s.Waiting == nil {
		return 0
	}
	return s.Waiting.Count
}

// errMoved says that the card changed while it was given, so that the next look
// begins anew with it.
var errMoved = errors.New("the card moved")

// giveTo puts a card in the line of an Agent's main session. What is to be given
// is written down first, so that the next core finds out what became of it.
func (g *Giver) giveTo(ctx context.Context, agent string, c cards.Card, yes time.Time) (trouble, error) {
	t := trouble{yes: yes, project: c.Project, agent: agent}
	fail := func(err error) (trouble, error) {
		t.reason = err.Error()
		if ctx.Err() == nil {
			log.Printf("cards: the card %s is not given: %v", c.ID, err)
		}
		return t, err
	}
	info, err := g.src.Open(ctx, agent)
	if err != nil {
		return fail(err)
	}
	t.session = info.ID
	var given cards.Given
	err = g.whileFree(c, func() (err error) {
		given, err = g.deck.Store.Give(c.ID, yes, cards.Session{ID: info.ID, Title: info.Label()})
		return err
	})
	switch {
	case errors.Is(err, cards.ErrNotReady), errors.Is(err, cards.ErrOnItsWay), errors.Is(err, cards.ErrClosed), errors.Is(err, cards.ErrNotFound):
		return t, errMoved
	case err != nil:
		return fail(err)
	}
	text := g.deck.startPrompt(c)
	if _, err = g.src.Prompt(info.ID, session.Prompt{Text: text, Submit: true, KeepOpen: true, Key: keyOf(c.ID, given)}); err != nil {
		logged(c.ID, g.deck.Store.Ungive(c.ID, given))
		if errors.Is(err, session.ErrQueueFull) {
			t.full = waitingIn(g.infoOf(info.ID))
			err = fmt.Errorf("the line of session %s is full, with %d prompts", info.ID, t.full)
		}
		return fail(err)
	}
	log.Printf("cards: the card %s goes to session %s of %s", c.ID, info.ID, agent)
	logged(c.ID, g.deck.Store.Came(c.ID, given, cards.Queued))
	return t, nil
}

func (g *Giver) infoOf(id string) session.Info {
	for _, s := range g.src.Sessions() {
		if s.ID == id {
			return s
		}
	}
	return session.Info{}
}

func (g *Giver) Tell(list []kalfa.Tell) {
	for _, t := range list {
		s, err := g.deck.SessionOn(t.Task, t.Projects...)
		if err == nil {
			p := session.Prompt{Text: t.Text, Submit: true, WhenIdle: s.Status == nil || s.Status.State != agentstate.Working}
			if _, err = g.src.Prompt(s.ID, p); err != nil && !p.WhenIdle {
				p.WhenIdle = true
				_, err = g.src.Prompt(s.ID, p)
			}
		}
		if err != nil {
			log.Printf("cards: the session of the Task %s is not told of its mode: %v", t.Task, err)
			continue
		}
		log.Printf("cards: session %s is told of the mode of its Task", s.ID)
	}
}

// fail keeps why a card reached no session.
func (b *book) fail(id string, t trouble) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.troubles = with(b.troubles, id, t)
}

// toTry are the cards that no session could get, and those that the Operator has
// given again, which are tried whatever kept them before.
func (b *book) toTry() (troubles map[string]trouble, asked map[string]bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	asked = map[string]bool{}
	for id := range b.asked {
		asked[id] = true
	}
	return b.troubles, asked
}

// tried forgets that the Operator asked for a card again: it was tried.
func (b *book) tried(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.asked = without(b.asked, id)
}

// set replaces what is known of all cards, and says whether that is another
// thing than before.
func (b *book) set(troubles map[string]trouble, line map[string]int, owned map[string]bool, held map[string]holding) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	same := maps.Equal(b.troubles, troubles) && maps.Equal(b.line, line) && maps.Equal(b.owned, owned) && maps.Equal(b.held, held)
	b.troubles, b.line, b.owned, b.held = troubles, line, owned, held
	return !same
}

func with[V any](m map[string]V, id string, v V) map[string]V {
	out := maps.Clone(m)
	if out == nil {
		out = map[string]V{}
	}
	out[id] = v
	return out
}

func without[V any](m map[string]V, id string) map[string]V {
	out := maps.Clone(m)
	delete(out, id)
	return out
}
