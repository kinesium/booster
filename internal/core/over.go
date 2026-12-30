package core

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/stevetosak/booster/internal/session"
)

// overRequest is kalfa's word that a session's work is over: the Task or the request,
// and what came of it.
type overRequest struct {
	Task   string `json:"task,omitempty"`
	Thread string `json:"thread,omitempty"`
	Text   string `json:"text,omitempty"`
}

// closeRequest is the body of a close from a booster command that is older than the
// core: it said with a close that the work is done.
type closeRequest struct {
	Finished *overRequest `json:"finished,omitempty"`
}

func (s *Server) handleOver(w http.ResponseWriter, r *http.Request) {
	var req overRequest
	if decode(w, r, &req) {
		s.sayOver(w, r.PathValue("id"), req)
	}
}

func (s *Server) handleCloseWhenIdle(w http.ResponseWriter, r *http.Request) {
	var req closeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	id := r.PathValue("id")
	if req.Finished != nil {
		s.sayOver(w, id, *req.Finished)
		return
	}
	delivery, err := s.backend.CloseWhenIdle(id)
	s.reply(w, err, delivery)
}

func (s *Server) sayOver(w http.ResponseWriter, id string, req overRequest) {
	err := s.ends.Say(id, session.Over{Task: req.Task, Thread: req.Thread, Text: req.Text})
	if info, ferr := s.session(id); err == nil && ferr == nil {
		s.overview.ChangedIn(info.Dir)
		if req.Thread != "" {
			s.overview.ThreadsChanged()
		}
	}
	s.reply(w, err, session.Delivery{})
}
