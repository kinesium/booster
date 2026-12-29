package core

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
)

// resultRequest is what kalfa says of work that ended (see package results).
// The text is of a Task, so none of it goes to the log.
type resultRequest struct {
	Agent   string `json:"agent"`             // "" for a conversation
	Session string `json:"session,omitempty"` // the one that started the work; "" for none
	Text    string `json:"text"`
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
		s.overview.ChangedBy(req.Agent)
		s.reply(w, s.results.Add(req.Agent, req.Session, req.Text), nil)
	})
}

func (s *Server) knowsConversation(id string) bool {
	if slices.ContainsFunc(s.backend.List(), func(i session.Info) bool { return i.ID == id && i.IsConversation() }) {
		return true
	}
	ended, ok := s.past.Find(id)
	return ok && ended.KalfaRole == kalfa.RoleConversation
}
