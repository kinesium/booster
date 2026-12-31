package cardwork

import (
	"log"
	"slices"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/overview"
)

const untieAgainAfter = time.Minute

func mayBeFind(c cards.Card) bool {
	_, hasWords := c.Newest()
	return c.Task != nil && c.Closed == nil && c.Mode == nil && !hasWords
}

func (n now) isFind(c cards.Card) bool {
	if !mayBeFind(c) {
		return false
	}
	t, err := n.tasks.Find(c.Task.Project, c.Task.ID)
	return err == nil && isMadeDuring(c, t) && (t.IsAutonomous() || n.hasCardFromBefore(t))
}

func isMadeDuring(c cards.Card, t overview.WorkedTask) bool {
	return t.StartedAt != nil && c.Added.After(*t.StartedAt)
}

func (n now) hasCardFromBefore(t overview.WorkedTask) bool {
	return slices.ContainsFunc(n.stored, func(c cards.Card) bool { return isTask(c.Task, t) && !isMadeDuring(c, t) })
}

func (g *Giver) untieFinds() {
	list, starts := g.deck.Store.Board()
	mayUntie := func(c cards.Card) bool { return c.Machine == starts.Machine && mayBeFind(c) }
	if !slices.ContainsFunc(list, mayUntie) {
		return
	}
	n, err := g.deck.nowIn(g.projects)
	if err != nil {
		return
	}
	for _, c := range n.stored {
		if !mayUntie(c) || !n.isFind(c) || n.clock.Before(g.untied[c.ID].Add(untieAgainAfter)) {
			continue
		}
		g.untied[c.ID] = n.clock
		if _, err := g.deck.Store.Link(c.ID, cards.Links{Task: &cards.Task{}}); err != nil {
			log.Printf("cards: the card %s stays tied to the Task %s, which found it and does not work on it: %v", c.ID, c.Task.ID, err)
			continue
		}
		log.Printf("cards: the card %s is a find of the Task %s, so it is not tied to it any more", c.ID, c.Task.ID)
	}
}
