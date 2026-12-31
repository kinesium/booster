package core

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/stevetosak/booster/internal/session"
)

var (
	errNoWords    = errors.New("a session goes on with words")
	errNoProposal = errors.New("no new thread is offered here any more")
)

type wordsRequest struct {
	Text string `json:"text"`
}

func (s *Server) subjectRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/sessions/{id}/words", s.operatorOnly(s.handleWords))
	mux.HandleFunc("POST /api/sessions/{id}/proposal", s.operatorOnly(s.handleTakeProposal))
	mux.HandleFunc("DELETE /api/sessions/{id}/proposal", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		s.proposals.Leave(r.PathValue("id"))
		s.reply(w, nil, nil)
	}))
}

func (s *Server) handleWords(w http.ResponseWriter, r *http.Request) {
	var req wordsRequest
	if !decode(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		s.reply(w, errNoWords, nil)
		return
	}
	id := r.PathValue("id")
	delivery, err := s.backend.Prompt(id, session.Prompt{Text: req.Text, Submit: true, WhenIdle: true, KeepOpen: true, Operator: true, Words: true})
	s.reply(w, err, delivery)
}

func (s *Server) handleTakeProposal(w http.ResponseWriter, r *http.Request) {
	var req openRequest
	if !decode(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	was, err := s.session(id)
	if err != nil {
		s.reply(w, err, nil)
		return
	}
	taken, ok := s.proposals.Take(id)
	if !ok {
		s.reply(w, errNoProposal, nil)
		return
	}
	s.names.Forget(id)
	info, err := s.keeper.Begin(r.Context(), was.KalfaAgent, session.Spec{Kind: was.Kind, Prompt: taken.Words, Size: req.Size})
	if err != nil {
		s.proposals.Back(id, taken)
		s.reply(w, err, nil)
		return
	}
	if s.proposals.Runs(id, taken) {
		if err := s.backend.Interrupt(id); err != nil {
			log.Printf("session %s: its turn goes on, though session %s has its words: %v", id, info.ID, err)
		}
	}
	s.reply(w, nil, info)
}
