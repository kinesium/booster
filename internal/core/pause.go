package core

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/stevetosak/booster/internal/pause"
)

var errPaused = errors.New("the Operator paused all work, and what waits is delivered when they say Go on")

type pauseAllRequest struct {
	Paused bool `json:"paused"`
}

type cutRequest struct {
	Session string `json:"session"`
}

func (s *Server) pauseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pause", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req pauseAllRequest
		if !decode(w, r, &req) {
			return
		}
		if s.pause == nil {
			s.reply(w, fmt.Errorf("this core cannot pause the work"), nil)
			return
		}
		if req.Paused {
			s.reply(w, s.pause.All(), nil)
			return
		}
		s.reply(w, s.pause.GoOn(), nil)
	}))
	mux.HandleFunc("POST /api/pause/cut", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req cutRequest
		if !decode(w, r, &req) {
			return
		}
		if s.pause == nil {
			s.reply(w, pause.ErrNotPaused, nil)
			return
		}
		s.reply(w, s.pause.Cut(req.Session), nil)
	}))
}
