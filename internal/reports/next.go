package reports

import (
	"log"
	"slices"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

type NextState string

const (
	NextOpen  NextState = "open"
	NextReady NextState = "ready"
	NextBegun NextState = "begun"
	NextGone  NextState = "gone"
)

type NextCard struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Project string          `json:"project,omitempty"`
	State   NextState       `json:"state"`
	Start   *cardwork.Start `json:"start,omitempty"`
}

func nextCardOf(id string, find func(string) (cardwork.Card, bool)) NextCard {
	c, ok := find(id)
	if !ok {
		return NextCard{ID: id, Name: id, State: NextGone}
	}
	out := NextCard{ID: id, Name: c.Name(), Project: c.Project, State: NextOpen, Start: c.Start}
	switch {
	case c.Closed != nil || c.HasWork():
		out.State = NextBegun
	case c.Start != nil:
		out.State = NextReady
	}
	return out
}

func (s Sources) Find(id string, sessions []session.Info, projects []project.Detail) (Report, bool) {
	list := s.Reports(sessions, projects)
	i := slices.IndexFunc(list, func(r Report) bool { return r.ID == id })
	if i < 0 {
		return Report{}, false
	}
	return list[i], true
}

func (s Sources) On(task cards.Task, sessions []session.Info, projects []project.Detail) []Report {
	return slices.DeleteFunc(s.kept(sessions, projects), func(r Report) bool {
		return r.Task != task.ID || !strings.EqualFold(r.Project, task.Project)
	})
}

func (s Sources) PutAwayAnswered(sessions []session.Info, known func() (project.Overview, error), answered func(project, task string) time.Time, putAway func(id string) error) {
	if len(s.Results(sessions)) == 0 {
		return
	}
	all, err := known()
	if err != nil {
		return
	}
	for _, r := range s.kept(sessions, all.Projects) {
		if r.Task == "" || answered(r.Project, r.Task).Before(r.At) {
			continue
		}
		if err := putAway(r.ID); err != nil {
			log.Printf("reports: the one on the work of a card that was answered stays: %v", err)
		}
	}
}

func (r Report) HasNext(card string) bool {
	return slices.ContainsFunc(r.NextCards, func(c NextCard) bool { return c.ID == card })
}

func (s Sources) Started(sessions []session.Info, projects []project.Detail, from map[string]cards.StartedFrom) []Report {
	isNamed := slices.ContainsFunc(s.Results(sessions), func(r results.Report) bool {
		for _, f := range from {
			if f.Report == r.ID {
				return true
			}
		}
		return false
	})
	if !isNamed {
		return nil
	}
	return slices.DeleteFunc(s.Reports(sessions, projects), func(r Report) bool {
		wasUsed := slices.ContainsFunc(r.NextCards, func(c NextCard) bool { return from[c.ID].Report == r.ID })
		isLeft := slices.ContainsFunc(r.NextCards, func(c NextCard) bool { return c.State == NextOpen || c.State == NextReady })
		return !wasUsed || isLeft
	})
}
