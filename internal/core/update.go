package core

import (
	"net/http"
	"time"
)

// shownUpdateRequest names the change of the version that a window told of.
type shownUpdateRequest struct {
	At time.Time `json:"at"`
}

// updateRoutes let the Operator's window change the version of booster. Each one answers
// at once, and the events say the rest: a takeover waits for the answer to each request,
// so one that waited for the takeover would wait for itself.
func (s *Server) updateRoutes(mux *http.ServeMux) {
	asks := map[string]func() error{"": s.updates.Update, "/look": s.updates.Look, "/back": s.updates.Back}
	for path, ask := range asks {
		mux.HandleFunc("POST /api/update"+path, s.operatorOnly(func(w http.ResponseWriter, _ *http.Request) { s.reply(w, ask(), nil) }))
	}
	// The command that sets what this machine follows asks for it.
	mux.HandleFunc("POST /api/update/follows", func(w http.ResponseWriter, _ *http.Request) {
		s.updates.Changed()
		s.reply(w, nil, nil)
	})
	mux.HandleFunc("POST /api/update/shown", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req shownUpdateRequest
		if decode(w, r, &req) {
			s.updates.Shown(req.At)
			s.reply(w, nil, nil)
		}
	}))
}
