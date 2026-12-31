package cardwork

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
)

type Hold string

const (
	HoldPause Hold = "pause"
	HoldCard  Hold = "card"
	HoldLimit Hold = "limit"
	HoldEnds  Hold = "ends"
	HoldTime  Hold = "time"
	HoldWork  Hold = "work"
)

const (
	mostInWork = 2
	mostEnds   = 5
)

type holding struct {
	by    Hold
	until time.Time
}

func (h holding) reason(c cards.Card) string {
	switch h.by {
	case HoldPause:
		return "starts are paused"
	case HoldLimit:
		return "the limit of the plan is nearly used"
	case HoldEnds:
		return "five results wait"
	case HoldWork:
		return "two are in work in " + c.Project
	}
	return ""
}

func (n now) holdOf(c cards.Card, isLimited, isFullOfEnds, isFullOfWork bool) Hold {
	_, waits := n.starts.WaitsOn(c.ID)
	startsNow, isMarked := n.starts.StartsNow(c), c.Mode != nil
	switch {
	case n.starts.Paused != nil && !startsNow:
		return HoldPause
	case waits:
		return HoldCard
	case startsNow || !isMarked:
		return ""
	case isLimited:
		return HoldLimit
	case isFullOfEnds && c.Reply == nil:
		return HoldEnds
	case isEarly(c, dueAt(c, n.after), n.clock):
		return HoldTime
	case isFullOfWork:
		return HoldWork
	}
	return ""
}

func (n now) lastHoldOf(c cards.Card) holding {
	last := n.held[c.ID]
	by := n.holdOf(c, last.by == HoldLimit, last.by == HoldEnds, last.by == HoldWork)
	if by == last.by {
		return last
	}
	return holding{by: by}
}

type holds struct {
	now
	limitedUntil time.Time
	ends         int
	inWork       map[string]map[string]bool
	awaited      map[string]map[string]bool
}

func (n now) holds(limitedUntil time.Time, calling string) holds {
	h := holds{now: n, limitedUntil: limitedUntil, inWork: map[string]map[string]bool{}, awaited: map[string]map[string]bool{}}
	ends := map[cards.Task]bool{}
	for _, c := range n.stored {
		if c.Mode == nil || c.Closed != nil {
			continue
		}
		atWork, isEnd := n.standsAt(c, calling)
		if isEnd {
			ends[*c.Task] = true
		}
		if atWork {
			h.takesPlace(c)
			n.eachAwaited(c.ID, func(id string) { put(h.awaited, c.Project, id) })
		}
	}
	h.ends = len(ends)
	return h
}

func (n now) standsAt(c cards.Card, calling string) (atWork, isEnd bool) {
	if c.HasWork() {
		if work := n.show(c).Work; work != nil && work.Result != nil {
			return false, true
		}
		t, err := n.tasks.Find(c.Task.Project, c.Task.ID)
		isUnread := err != nil && !errors.Is(err, overview.ErrNoTask) || err == nil && t.Status == kalfa.StatusClosed && t.Closing == nil
		return true, isUnread
	}
	given, ok := n.starts.Given[c.ID]
	switch {
	case !ok || !given.For(c) || given.State == cards.Refused:
		return false, false
	case given.Call == nil:
		return n.lives(given.Session.ID), false
	}
	return given.State == cards.Taken || c.ID == calling, false
}

func (n now) eachAwaited(id string, do func(id string)) {
	for range len(n.starts.Waits) {
		w, waits := n.starts.WaitsOn(id)
		if !waits {
			return
		}
		id = n.cardOfTask(w.For)
		do(id)
	}
}

func (h holds) of(c cards.Card) holding {
	by := h.holdOf(c, !h.limitedUntil.IsZero(), h.ends >= mostEnds, h.isFullFor(c))
	if by == HoldLimit {
		return holding{by: by, until: h.limitedUntil}
	}
	return holding{by: by}
}

func (h holds) isFullFor(c cards.Card) bool {
	project := strings.ToLower(c.Project)
	others := len(h.inWork[project])
	if h.inWork[project][c.ID] {
		others--
	}
	return others >= mostInWork && !h.awaited[project][c.ID]
}

func (h holds) takesPlace(c cards.Card) {
	if c.Mode != nil {
		put(h.inWork, c.Project, c.ID)
	}
}

func (h holds) leavesPlace(c cards.Card) { delete(h.inWork[strings.ToLower(c.Project)], c.ID) }

func put(sets map[string]map[string]bool, project, id string) {
	project = strings.ToLower(project)
	if sets[project] == nil {
		sets[project] = map[string]bool{}
	}
	sets[project][id] = true
}

func isMarkedAndOpen(c cards.Card) bool { return c.Mode != nil && c.Closed == nil }

func (g *Giver) boardNow() (now, error) {
	n := g.deck.started(g.src.Sessions())
	if !slices.ContainsFunc(n.stored, isMarkedAndOpen) {
		return n, nil
	}
	return g.deck.now()
}

func (g *Giver) limitedUntil(at time.Time) time.Time {
	if g.src.Limits == nil {
		return time.Time{}
	}
	return g.src.Limits().NearlyUsedUntil(at)
}

func (g *Giver) lookAt(at time.Time) {
	if !at.IsZero() && (g.next.IsZero() || at.Before(g.next)) {
		g.next = at
	}
}

func (g *Giver) makesPlaceFor(answered cards.Card, list []cards.Card, h holds) {
	for _, c := range slices.Backward(list) {
		given, ok := h.starts.Given[c.ID]
		isInLine := ok && given.Call == nil && (given.State == cards.Queued || given.State == cards.Sending)
		if !isInLine || c.Mode == nil || c.Reply != nil || !strings.EqualFold(c.Project, answered.Project) {
			continue
		}
		if g.stepBack(c.ID, given) {
			h.leavesPlace(c)
			delete(h.starts.Given, c.ID)
			return
		}
	}
}

func (d *Deck) Pause(on bool) error { return d.Store.Pause(on) }

func (d *Deck) StartNow(id string) (Card, error) {
	if err := d.own(id); err != nil {
		return Card{}, err
	}
	c, err := d.Get(id)
	switch {
	case err != nil:
		return Card{}, err
	case c.Start == nil:
		return Card{}, cards.ErrNotReady
	case c.Start.Hold == "":
		return Card{}, fmt.Errorf("%w: nothing holds it, %s", cards.ErrInvalid, c.Start.Text())
	}
	return d.shown(d.Store.StartNow(id))
}
