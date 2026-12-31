package core

import (
	"net/http"

	"github.com/stevetosak/booster/internal/kalfabuilds"
)

func (s *Server) buildRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/kalfa/builds", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.builds.View()) })
	mux.HandleFunc("POST /api/kalfa/builds/back", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		s.reply(w, s.builds.Back(r.Context()), nil)
	}))
	mux.HandleFunc("POST /api/kalfa/builds/shown", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var told kalfabuilds.News
		if decode(w, r, &told) {
			s.builds.Shown(told.Is, told.Key)
			s.reply(w, nil, nil)
		}
	}))
}
