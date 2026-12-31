package core

import (
	"log"
	"net/http"

	"github.com/stevetosak/booster/internal/session"
)

// openRequest is what a window asks for when the Operator opens an Agent.
type openRequest struct {
	Size session.Size `json:"size"` // of the terminal of a thread that starts
}

type (
	moveAgentRequest struct {
		Before string `json:"before"` // the Agent it stands before then; "" for after all others
	}
	leaveRequest struct {
		Key string `json:"key"` // of a feed.Stuck
	}
	hideAgentRequest struct {
		Hidden bool `json:"hidden"`
	}
)

// The Overview's API. `refresh=1` reads every Project again, whatever the age
// of what the core has.
func (s *Server) overviewRoutes(mux *http.ServeMux) {
	view := func(w http.ResponseWriter, r *http.Request) {
		v, err := s.overview.View(r.Context(), r.URL.Query().Get("refresh") == "1")
		s.reply(w, err, v)
	}
	mux.HandleFunc("GET /api/overview", view)
	// The name from before, which the page of an older booster asks for.
	mux.HandleFunc("GET /api/board", view)
	// The Agents tree, from the same reads of kalfa as the Overview; `past=1`
	// asks for the last past sessions of each Agent too. `known=1` waits for no
	// read: it answers by the last one, and null before the first.
	mux.HandleFunc("GET /api/agents", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		past := q.Get("past") == "1"
		if q.Get("known") == "1" {
			s.reply(w, nil, s.overview.KnownTree(past))
			return
		}
		v, err := s.overview.Tree(r.Context(), q.Get("refresh") == "1", past)
		s.reply(w, err, v)
	})
	// The first thread of an Agent that the Operator opens: the one that lives,
	// else a new one.
	mux.HandleFunc("POST /api/agents/{name}/main", func(w http.ResponseWriter, r *http.Request) {
		var req openRequest
		if decode(w, r, &req) {
			info, err := s.keeper.Open(r.Context(), r.PathValue("name"), req.Size)
			s.reply(w, err, info)
		}
	})
	mux.HandleFunc("POST /api/agents/{name}/threads", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req session.Spec
		if decode(w, r, &req) {
			info, err := s.keeper.Begin(r.Context(), r.PathValue("name"), req)
			s.reply(w, err, info)
		}
	}))
	// The arrangement of the tree is the Operator's alone.
	mux.HandleFunc("POST /api/agents/{name}/move", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req moveAgentRequest
		if decode(w, r, &req) {
			s.arrange(w, r, func(agent string, agents []string) error { return s.arranged.Move(agent, req.Before, agents) })
		}
	}))
	mux.HandleFunc("POST /api/agents/{name}/hidden", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req hideAgentRequest
		if decode(w, r, &req) {
			s.arrange(w, r, func(agent string, agents []string) error { return s.arranged.Hide(agent, req.Hidden, agents) })
		}
	}))
}

func (s *Server) arrange(w http.ResponseWriter, r *http.Request, change func(agent string, agents []string) error) {
	known, err := s.overview.Agents(r.Context(), false)
	if err != nil {
		s.reply(w, err, nil)
		return
	}
	agents := make([]string, 0, len(known))
	for _, a := range known {
		agents = append(agents, a.Name)
	}
	s.reply(w, change(r.PathValue("name"), agents), nil)
}

func (s *Server) forgetPlace(agent string) {
	if err := s.arranged.Forget(agent); err != nil {
		log.Printf("the place of the Agent %s in the tree is not forgotten: %v", agent, err)
	}
}
