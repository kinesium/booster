package core

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

// resultRequest is what kalfa says of work that ended (see package results).
// The text is of a Task, so none of it goes to the log.
type resultRequest struct {
	Agent   string `json:"agent"`             // "" for a conversation
	Session string `json:"session,omitempty"` // the one that started the work; "" for none
	// Repository is the kalfa project key of the Task's repository; "" for a request.
	Repository string `json:"repository,omitempty"`
	Text       string `json:"text"`
}

func (s *Server) resultRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/results", func(w http.ResponseWriter, r *http.Request) {
		var req resultRequest
		if !decode(w, r, &req) {
			return
		}
		if req.Agent == "" {
			if !s.knowsConversation(req.Session) {
				s.reply(w, fmt.Errorf("%w: it names no Agent, and no conversation has the id %q", results.ErrInvalid, req.Session), nil)
				return
			}
			req.Agent = kalfa.RoleConversation
		}
		err := s.results.Add(req.Agent, req.Session, req.Repository, req.Text)
		if work, _, _ := results.Names(req.Text); work == results.OfRequest {
			s.overview.ThreadsChanged()
		} else {
			s.overview.ChangedBy(req.Agent)
		}
		s.reply(w, err, nil)
	})
	mux.HandleFunc("POST /api/reports/{id}/start", private(s.operatorOnly(s.handleStartNext)))
	mux.HandleFunc("DELETE /api/reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.reply(w, s.results.PutAway(r.PathValue("id")), nil) // also when it went a moment before
	})
}

type startNextRequest struct {
	Card  string `json:"card"`
	Share string `json:"share"`
}

func (s *Server) handleStartNext(w http.ResponseWriter, r *http.Request) {
	changeCard(s, w, r, func(id string, req startNextRequest) (cardwork.Card, error) {
		all, err := s.projects.Overview()
		if err != nil {
			return cardwork.Card{}, err
		}
		report, ok := s.reports.Find(id, s.backend.List(), all.Projects)
		if !ok || !report.HasNext(req.Card) {
			return cardwork.Card{}, fmt.Errorf("%w: no report here has it as a next step", cards.ErrNotFound)
		}
		return s.cards.Place(req.Card, cards.Place{Column: new(cards.Ready), Share: req.Share, From: &cards.StartedFrom{Report: report.ID, Session: report.Starter()}})
	})
}

func (s *Server) putAwayReportsOn(task cards.Task) {
	all, err := s.projects.Overview()
	if err == nil {
		for _, report := range s.reports.On(task, s.backend.List(), all.Projects) {
			err = errors.Join(err, s.results.PutAway(report.ID))
		}
	}
	if err != nil {
		log.Printf("reports: the one on the work of an answered card stays: %v", err)
	}
}

func (s *Server) knowsConversation(id string) bool {
	if slices.ContainsFunc(s.backend.List(), func(i session.Info) bool { return i.ID == id && i.IsConversation() }) {
		return true
	}
	ended, ok := s.past.Find(id)
	return ok && ended.KalfaRole == kalfa.RoleConversation
}
