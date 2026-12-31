package cardwork

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/session"
)

type Waiting struct {
	For     string    `json:"for"`
	ForName string    `json:"forName,omitempty"`
	Reason  string    `json:"reason"`
	Since   time.Time `json:"since"`
	Over    bool      `json:"over,omitempty"`
}

func (w Waiting) Text() string {
	other := w.For
	if w.ForName != "" {
		other += " (" + w.ForName + ")"
	}
	if w.Over {
		return fmt.Sprintf("%s has its result, and the owner is told", other)
	}
	return fmt.Sprintf("waits for %s: %s", other, w.Reason)
}

func (n now) waitingOf(c cards.Card) *Waiting {
	w, ok := n.starts.Waits[keyOfWait(c.ID)]
	if !ok || c.Task == nil || w.Task != c.Task.ID {
		return nil
	}
	return &Waiting{For: w.For, ForName: n.nameOf(w.For), Reason: w.Reason, Since: w.Since, Over: w.Over}
}

func keyOfWait(id string) string {
	if project, task, ok := TaskOf(id); ok {
		return cards.Task{Project: project, ID: task}.Key()
	}
	return id
}

func (n now) waitsOn(id string) (cards.Wait, bool) { return n.starts.WaitsOn(keyOfWait(id)) }

const wakeStart = "wake:"

func wakeKeyOf(id string, w cards.Wait) string {
	return fmt.Sprintf("%s%s:%d", wakeStart, cmp.Or(w.Card, id), w.Since.UnixNano())
}

func (g *Giver) wakeOwner(id string, w cards.Wait, typed map[string]bool) {
	key := wakeKeyOf(id, w)
	if w.Told != "" {
		lives, waits := g.session(w.Session, key)
		switch {
		case typed[key], w.Told == cards.Queued && lives && !waits:
			logged(id, g.deck.Store.DropWait(id, w))
			return
		case waits:
			if w.Told != cards.Queued {
				_, err := g.deck.Store.Telling(id, w, w.Session, cards.Queued)
				logged(id, err)
			}
			return
		}
	}
	owner, err := g.deck.sessionOn(g.projects, w.Task, w.Project)
	if err != nil {
		return
	}
	told, err := g.deck.Store.Telling(id, w, owner.ID, cards.Sending)
	if err != nil {
		logged(id, err)
		return
	}
	if _, err := g.src.Prompt(owner.ID, session.Prompt{Text: wakePrompt(id, w), Submit: true, KeepOpen: true, Key: key}); err != nil {
		if !errors.Is(err, session.ErrNoSession) {
			log.Printf("cards: session %s is not told yet that the card %s waits no more: %v", owner.ID, id, err)
		}
		return
	}
	log.Printf("cards: session %s is told that the card %s waits no more", owner.ID, id)
	_, err = g.deck.Store.Telling(id, told, owner.ID, cards.Queued)
	logged(id, err)
}

func wakePrompt(id string, w cards.Wait) string {
	yours := "Your card is " + id
	if isMade(id) {
		yours = "Your Task is tied to no card of the Board any more; its card was " + w.Card
	}
	return fmt.Sprintf(`Go on with your Task: the card of booster's Board that it waited for has its result, is closed or was taken apart.

%[1]s. It waited for %[2]s: %[3]s. See first what came of that one: booster card show %[4]s. Take what it merged into your branch, then go on.`, yours, w.For, w.Reason, quoted(w.For))
}
