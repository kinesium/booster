package cardwork

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/ownstart"
)

const (
	mostTries = 3
	mostNames = 20
	longName  = 40
)

type turn struct {
	card  cards.Card
	yes   time.Time
	given cards.Given
}

type outcome struct {
	card    cards.Card
	given   cards.Given
	started kalfa.StartedOwner
	err     error
}

type hold struct {
	yes      time.Time
	reason   string
	passes   bool
	tries    int
	card     string
	registry string
	sessions string
}

func (g *Giver) startsOwner(c cards.Card, starts cards.Starts) bool {
	if g.src.StartOwner == nil || !starts.Notes[c.ID] {
		return false
	}
	kind := kalfa.ModeGuided
	if c.Mode != nil {
		kind = kalfa.ModeAutonomous
	}
	return slices.ContainsFunc(g.src.Agents(), func(a kalfa.Agent) bool { return slices.Contains(a.Starts, kind) })
}

func (g *Giver) heldBack(c cards.Card, yes time.Time) (reason string, isHeld bool) {
	h, ok := g.holds[c.ID]
	switch {
	case !ok:
		return "", false
	case !h.yes.Equal(yes):
		delete(g.holds, c.ID)
		return "", false
	case h.card != printOf(c) || h.registry != g.registryOf(c.Project):
		return "", false
	case h.passes && h.tries < mostTries && h.sessions != g.sessionsNow():
		return "", false
	}
	return h.reason, true
}

func printOf(c cards.Card) string {
	c.Fresh = false
	b, _ := json.Marshal(c)
	return string(b)
}

func (g *Giver) registryOf(project string) string {
	owner := g.agentOf(project)
	for _, a := range g.src.Agents() {
		if a.Name == owner {
			b, _ := json.Marshal(a)
			return string(b) + strings.Join(a.Starts, " ")
		}
	}
	return owner
}

func (g *Giver) sessionsNow() string {
	var ids []string
	for _, s := range g.src.Sessions() {
		ids = append(ids, s.ID)
	}
	slices.Sort(ids)
	return strings.Join(ids, " ")
}

func (g *Giver) startNext(turns []turn, starts cards.Starts) {
	if g.calling != "" || len(turns) == 0 || g.ctx.Err() != nil {
		return
	}
	next := turns[0]
	id, given, text := next.card.ID, next.given, g.deck.ownerText(next.card)
	g.deck.book.tried(id)
	calls := func() (err error) {
		if given.Call == nil {
			given, err = g.deck.Store.GiveToOwner(id, next.yes, g.callFor(next.card, starts))
		}
		if err == nil {
			g.calling = id
		}
		return err
	}
	if err := g.whileFree(next.card, calls); err != nil {
		if !isMoved(err) {
			g.hold(next.card, next.yes, err.Error(), false)
			log.Printf("cards: the card %s is not started: %v", id, err)
		}
		g.Wake()
		return
	}
	start := kalfa.OwnerStart{Note: id, Role: given.Call.Owner, Branch: given.Call.Branch, Name: given.Call.Name, Starter: given.Call.Starter, Text: text}
	log.Printf("cards: the owner of the card %s starts", id)
	g.running.Go(func() {
		key, end := g.src.Starts.Begin(causeOf(next.card))
		defer end()
		start.Key = key
		started, err := g.src.StartOwner(g.ctx, start)
		g.outcomes <- outcome{card: next.card, given: given, started: started, err: err}
		g.Wake()
	})
}

func causeOf(c cards.Card) ownstart.Cause {
	if c.Mode != nil {
		return ownstart.Cause{Act: ownstart.Marked, Card: c.ID}
	}
	return ownstart.Cause{Act: ownstart.Readied, Card: c.ID}
}

func (g *Giver) isBeingMade(id string, given cards.Given, card *cards.Card) bool {
	hasWork := card != nil && given.IsCallToMake() && given.MadeWork(*card)
	if hasWork && !g.tied[id] {
		g.tied[id] = true
		g.src.Changed(card.Project)
	}
	return hasWork || id == g.calling
}

func isMoved(err error) bool {
	return errors.Is(err, cards.ErrNotReady) || errors.Is(err, cards.ErrOnItsWay) || errors.Is(err, cards.ErrClosed) || errors.Is(err, cards.ErrNotFound)
}

func (g *Giver) takeOutcome() {
	select {
	case o := <-g.outcomes:
		if g.ctx.Err() == nil || o.err == nil {
			g.finish(o)
		}
		g.deck.waiting.Lock()
		g.calling = ""
		g.deck.waiting.Unlock()
	default:
	}
}

func (g *Giver) finish(o outcome) {
	id := o.card.ID
	if o.err == nil {
		log.Printf("cards: session %s is the owner of the card %s", o.started.Session.ID, id)
		delete(g.holds, id)
		delete(g.renamed, id)
		delete(g.tied, id)
		by := cards.Session{ID: o.started.Session.ID, Title: g.infoOf(o.started.Session.ID).Label()}
		logged(id, g.deck.Store.OwnerStarted(id, o.given, by, g.isStillWanted(o)))
		g.src.Changed(o.card.Project)
		g.deck.Store.Look()
		return
	}
	log.Printf("cards: the owner of the card %s did not start: %v", id, o.err)
	var refused *kalfa.Refusal
	if !errors.As(o.err, &refused) || refused.Passes() {
		g.hold(o.card, o.given.Yes, o.err.Error(), true)
		return
	}
	if refused.Reason == kalfa.RefusedNameTaken && g.renamed[id] < mostNames {
		g.renamed[id]++
		logged(id, g.deck.Store.Ungive(id, o.given))
		return
	}
	if refused.Reason == kalfa.RefusedHasTask {
		g.deck.Store.Look()
	}
	if o.card.Mode != nil {
		if _, err := g.deck.Store.Refused(id, refused.Message); err == nil {
			return
		}
	}
	g.hold(o.card, o.given.Yes, refused.Message, false)
	logged(id, g.deck.Store.Ungive(id, o.given))
}

func (g *Giver) isStillWanted(o outcome) bool {
	list, _ := g.deck.Store.Board()
	return slices.ContainsFunc(list, func(c cards.Card) bool {
		return c.ID == o.card.ID && c.Closed == nil && (o.given.For(c) || o.given.MadeWork(c))
	})
}

func (g *Giver) hold(c cards.Card, yes time.Time, reason string, passes bool) {
	tries := 1
	if before, ok := g.holds[c.ID]; ok && before.yes.Equal(yes) {
		tries += before.tries
	}
	g.holds[c.ID] = hold{yes: yes, reason: reason, passes: passes, tries: tries, card: printOf(c), registry: g.registryOf(c.Project), sessions: g.sessionsNow()}
}

func (g *Giver) callFor(c cards.Card, starts cards.Starts) cards.Call {
	call := cards.Call{Owner: c.OwnerRole(), Starter: starts.From[c.ID].Session}
	if c.Task != nil {
		call.After = c.Task.ID
	}
	for n := g.renamed[c.ID] + 1; ; n++ {
		name := workNameOf(c)
		if n > 1 {
			name = fmt.Sprintf("%s-%d", name, n)
		}
		if call.Owner == kalfa.RoleOrchestrator || c.Kind == kindResearch {
			call.Name = name
		} else {
			call.Branch = cmp.Or(branchKinds[c.Kind], "feat") + "/" + name
		}
		if call.After == "" || taskNamed(call) != call.After {
			g.renamed[c.ID] = n - 1
			return call
		}
	}
}

func taskNamed(call cards.Call) string {
	return cmp.Or(call.Name, strings.ReplaceAll(call.Branch, "/", "-"))
}

const kindResearch = "research"

var (
	branchKinds = map[string]string{"small": "fix"}
	notInNames  = regexp.MustCompile(`[^a-z0-9]+`)
)

func workNameOf(c cards.Card) string {
	plain := "card-" + c.ID
	if c.Title == "" || slices.Contains(c.Yours, cards.PartTitle) {
		return plain
	}
	name := ""
	for _, word := range strings.Split(strings.Trim(notInNames.ReplaceAllString(strings.ToLower(c.Title), "-"), "-"), "-") {
		if len(name)+1+len(word) > longName {
			break
		}
		name = strings.TrimPrefix(name+"-"+word, "-")
	}
	if len(name) < 3 || name[0] < 'a' || name[0] > 'z' {
		return plain
	}
	return name
}
