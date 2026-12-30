package core

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/stevetosak/booster/internal/voice"
	"github.com/stevetosak/booster/internal/walk"
)

// The walkthrough. The page asks where the walk of the last merged work stands, has it
// written, and plays it: a walk by the commit of its merge, and the sound of each of
// its parts.

type walkView struct {
	// Work is the last merged work with code in it; nil for a repository without.
	Work *walk.Merge `json:"work"`
	walk.State
	// Voices can say it on this machine, the best first.
	Voices []string `json:"voices"`
}

type walkRequest struct {
	Commit string `json:"commit"`
}

type partSound struct {
	Begins []int `json:"begins"`
}

var errOldWork = errors.New("newer work was merged since")

func (s *Server) walkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/projects/{name}/walk", func(w http.ResponseWriter, r *http.Request) {
		c, err := s.checkout(r)
		if err != nil {
			s.replyFiles(w, err, nil)
			return
		}
		view := walkView{State: walk.State{State: "none"}, Voices: s.voice.Names()}
		work, err := walk.Last(string(c))
		if err == nil {
			view.Work, view.State = &work, s.walks.Of(work.Commit)
		} else if errors.Is(err, walk.ErrNoWork) {
			err = nil
		}
		s.replyFiles(w, err, view)
	})
	mux.HandleFunc("POST /api/projects/{name}/walk", func(w http.ResponseWriter, r *http.Request) {
		var req walkRequest
		if !decode(w, r, &req) {
			return
		}
		c, err := s.checkout(r)
		if err != nil {
			s.replyFiles(w, err, nil)
			return
		}
		work, err := walk.Last(string(c))
		if err == nil && work.Commit != req.Commit {
			err = errOldWork
		}
		if err == nil {
			err = s.walks.Make(string(c), work)
		}
		s.replyWalk(w, err, nil)
	})
	mux.HandleFunc("POST /api/walks/{commit}/stop", func(w http.ResponseWriter, r *http.Request) {
		s.walks.Stop(r.PathValue("commit"))
		s.reply(w, nil, nil)
	})
	mux.HandleFunc("GET /api/walks/{commit}", func(w http.ResponseWriter, r *http.Request) {
		got, err := s.walks.Walk(r.PathValue("commit"))
		s.replyWalk(w, err, got)
	})
	mux.HandleFunc("GET /api/walks/{commit}/parts/{part}", func(w http.ResponseWriter, r *http.Request) {
		said, err := s.sayPart(r)
		s.replyWalk(w, err, partSound{said.Begins})
	})
	mux.HandleFunc("GET /api/walks/{commit}/parts/{part}/sound", func(w http.ResponseWriter, r *http.Request) {
		said, err := s.sayPart(r)
		if err != nil {
			s.replyWalk(w, err, nil)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		http.ServeFile(w, r, said.File)
	})
}

// sayPart has a part of a walk said; the one after the last is the walk's last line.
func (s *Server) sayPart(r *http.Request) (voice.Said, error) {
	got, err := s.walks.Walk(r.PathValue("commit"))
	if err != nil {
		return voice.Said{}, err
	}
	n, err := strconv.Atoi(r.PathValue("part"))
	if err != nil || n < 0 || n > len(got.Parts) {
		return voice.Said{}, walk.ErrNone
	}
	lines := []string{got.End}
	if n < len(got.Parts) {
		lines = got.Parts[n].Lines()
	}
	return s.voice.Say(r.Context(), r.URL.Query().Get("voice"), lines)
}

func (s *Server) replyWalk(w http.ResponseWriter, err error, v any) {
	switch {
	case errors.Is(err, walk.ErrNone), errors.Is(err, walk.ErrNoWork), errors.Is(err, voice.ErrNone):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, walk.ErrBusy), errors.Is(err, errOldWork):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, walk.ErrClosed):
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
	default:
		s.reply(w, err, v)
	}
}
