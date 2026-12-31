package cardwork

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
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
	inWork       map[string]map[string]string
	awaited      map[string]map[string]bool
}

func (n now) holds(limitedUntil time.Time, calling string) holds {
	h := holds{now: n, limitedUntil: limitedUntil, inWork: map[string]map[string]string{}, awaited: map[string]map[string]bool{}}
	ends := map[cards.Task]bool{}
	for _, c := range n.stored {
		if !n.keepsPlace(c) {
			continue
		}
		atWork, isEnd := n.standsAt(c, calling)
		if isEnd {
			ends[*c.Task] = true
		}
		if atWork {
			h.takesPlace(c)
			n.eachAwaited(c.ID, func(id string) { put(h.awaited, c.Project, id, true) })
		}
	}
	for _, t := range n.starts.Ties {
		if place := t.Task.Key(); n.isInWork(t.Task) && h.inWork[strings.ToLower(t.Project)][place] == "" {
			put(h.inWork, t.Project, place, place)
			n.eachAwaited(place, func(id string) { put(h.awaited, t.Project, id, true) })
		}
	}
	h.ends = len(ends)
	return h
}

func (n now) isInWork(t cards.Task) bool {
	task, err := n.tasks.Find(t.Project, t.ID)
	return err != nil && !errors.Is(err, overview.ErrNoTask) || err == nil && task.Status == kalfa.StatusOpen
}

func (n now) isLoose(t cards.Tie) bool {
	c, ok := n.cardWith(t.Card)
	return !ok || c.Closed != nil || c.Task == nil || *c.Task != t.Task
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
		w, waits := n.waitsOn(id)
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
	project, others, atWork := strings.ToLower(c.Project), 0, 0
	for place, id := range h.inWork[project] {
		if place == placeOf(c) {
			continue
		}
		others++
		if _, waits := h.starts.WaitsOn(id); !waits {
			atWork++
		}
	}
	if h.awaited[project][c.ID] {
		return atWork >= mostInWork
	}
	return others >= mostInWork
}

func placeOf(c cards.Card) string {
	if c.HasWork() {
		return c.Task.Key()
	}
	return c.ID
}

func (h holds) takesPlace(c cards.Card) {
	if !h.keepsPlace(c) {
		return
	}
	project, place := strings.ToLower(c.Project), placeOf(c)
	_, waits := h.starts.WaitsOn(c.ID)
	if _, isTaken := h.inWork[project][place]; !isTaken || waits {
		put(h.inWork, project, place, c.ID)
	}
}

func (h holds) leavesPlace(c cards.Card) {
	delete(h.inWork[strings.ToLower(c.Project)], placeOf(c))
}

func put[V any](sets map[string]map[string]V, project, key string, v V) {
	project = strings.ToLower(project)
	if sets[project] == nil {
		sets[project] = map[string]V{}
	}
	sets[project][key] = v
}

func (n now) checkWait(id, other, calling string) error {
	was, waits := n.starts.WaitsOn(id)
	c, ok := n.cardWith(id)
	if !waits || !ok || !n.keepsPlace(c) {
		return nil
	}
	n.starts.Waits = maps.Clone(n.starts.Waits)
	maps.DeleteFunc(n.starts.Waits, func(id string, _ cards.Wait) bool {
		twin, ok := n.cardWith(id)
		return ok && placeOf(twin) == placeOf(c)
	})
	if other != "" {
		n.starts.Waits[id] = cards.Wait{For: other}
	}
	h, project := n.holds(time.Time{}, calling), strings.ToLower(c.Project)
	if _, isInWork := h.inWork[project][placeOf(c)]; !isInWork {
		return nil
	}
	most := h.mostAtOnce(project)
	if len(most) <= mostInWork {
		return nil
	}
	var by []string
	for _, place := range most {
		if place != placeOf(c) {
			by = append(by, n.named(h.inWork[project][place]))
		}
	}
	return fmt.Errorf("%w by %s, so this card still waits for %s: leave your Task open and end your turn. booster wakes you with a prompt when %[4]s has its result or is closed", ErrPlaceTaken, strings.Join(by, " and "), n.named(was.For), was.For)
}

func (d *Deck) checkTie(id string, to cards.Task) error {
	c, err := d.Store.Get(id)
	if err != nil || !c.HasWork() || !d.started(d.src.Sessions()).keepsPlace(c) {
		return nil
	}
	n, err := d.now()
	if err != nil {
		return err
	}
	return n.checkTie(c, to)
}

func (n now) checkTie(c cards.Card, to cards.Task) error {
	isSame := to.ID == c.Task.ID && strings.EqualFold(cmp.Or(to.Project, c.Project), c.Task.Project)
	if isSame || n.isTiedToNothing(c) {
		return nil
	}
	if atWork, _ := n.standsAt(c, ""); !atWork {
		return fmt.Errorf("%w: the result of its Task %s waits in For you, so the card keeps that one until the Operator answers it", ErrBegun, c.Task.ID)
	}
	isSentBack := c.SentBack != nil && c.SentBack.Task == *c.Task
	if to.ID != "" && isSentBack && n.hasClosedTask(c) {
		return nil
	}
	return fmt.Errorf("%w: its owner works on the Task %s, so the card keeps that one until it has a result", ErrBegun, c.Task.ID)
}

func (n now) isTiedToNothing(c cards.Card) bool {
	_, err := n.tasks.Find(c.Task.Project, c.Task.ID)
	return errors.Is(err, overview.ErrNoTask) && !n.starts.Given[c.ID].MadeWork(c) && !n.starts.Elsewhere(c)
}

func (n now) named(id string) string {
	if name := n.nameOf(id); name != "" {
		return id + " (" + name + ")"
	}
	return id
}

func (h holds) mostAtOnce(project string) []string {
	behind := map[string][]string{}
	for _, c := range h.stored {
		place := placeOf(c)
		if strings.EqualFold(c.Project, project) && h.inWork[project][place] == c.ID {
			ahead := h.aheadOf(project, c.ID, place)
			behind[ahead] = append(behind[ahead], place)
		}
	}
	for _, place := range slices.Sorted(maps.Keys(h.inWork[project])) {
		if h.inWork[project][place] == place && isMade(place) {
			ahead := h.aheadOf(project, place, place)
			behind[ahead] = append(behind[ahead], place)
		}
	}
	return mostBehind("", behind)
}

func mostBehind(place string, behind map[string][]string) (most []string) {
	for _, next := range behind[place] {
		if waiting := mostBehind(next, behind); len(waiting) > 1 {
			most = append(most, waiting...)
		} else {
			most = append(most, next)
		}
	}
	return most
}

func (h holds) aheadOf(project, id, place string) (ahead string) {
	h.eachAwaited(id, func(id string) {
		other, ok := h.cardWith(id)
		if _, isInWork := h.inWork[project][placeOf(other)]; ok && isInWork && ahead == "" && placeOf(other) != place {
			ahead = placeOf(other)
		}
	})
	return ahead
}

func (n now) keepsPlace(c cards.Card) bool {
	return c.Closed == nil && (c.Mode != nil || n.starts.Counted[c.ID])
}

func (d *Deck) boardNow(projects ProjectsRead) (now, error) {
	n := d.started(d.src.Sessions())
	if len(n.starts.Ties) == 0 && !slices.ContainsFunc(n.stored, n.keepsPlace) {
		return n, nil
	}
	return d.nowIn(projects)
}

func (g *Giver) whileFree(c cards.Card, start func() error) error {
	g.deck.waiting.Lock()
	defer g.deck.waiting.Unlock()
	n, err := g.deck.boardNow(g.projects)
	if err != nil || !n.starts.Given[c.ID].MadeWork(c) && n.holds(g.limitedUntil(n.clock), g.calling).of(c).by != "" {
		return cards.ErrNotReady
	}
	return start()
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
