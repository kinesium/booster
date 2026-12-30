package core

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/stevetosak/booster/internal/voice"
	"github.com/stevetosak/booster/internal/walk"
)

// The walkthrough. The page asks where the walk of the last merged work stands, has it
// written, and plays it or one that was written before: a walk by the commit of its
// merge, and the sound of each of its parts.

type walkView struct {
	// Work is the last merged work with code in it; nil for a repository without.
	Work *walk.Merge `json:"work"`
	walk.State
	// Voices can say it on this machine, the best first.
	Voices []string `json:"voices"`
}

type walkRequest struct {
	Commit string `json:"commit"`
	// Voice will tell it, "" for none.
	Voice string `json:"voice"`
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
			err = s.walks.Make(string(c), work, s.sayAhead(req.Voice))
		}
		s.replyWalk(w, err, nil)
	})
	mux.HandleFunc("GET /api/projects/{name}/walks", func(w http.ResponseWriter, r *http.Request) {
		c, err := s.checkout(r)
		var kept []walk.Kept
		if err == nil {
			kept, err = s.walks.Kept(string(c))
		}
		s.replyFiles(w, err, kept)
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

// sayAhead has a walk said as soon as it is written, so that it plays at once: its
// first part before it is ready, and the others behind it.
func (s *Server) sayAhead(name string) func(context.Context, walk.Walk) {
	if !slices.Contains(s.voice.Names(), name) {
		return nil
	}
	return func(ctx context.Context, w walk.Walk) {
		if _, err := s.voice.Say(ctx, name, linesOf(w, 0)); err != nil {
			return
		}
		go func() {
			for n := 1; n <= len(w.Parts); n++ {
				if _, err := s.voice.Say(context.Background(), name, linesOf(w, n)); err != nil {
					return
				}
			}
		}()
	}
}

// linesOf is what is said in a part; the one after the last is the walk's last line.
func linesOf(w walk.Walk, part int) []string {
	if part == len(w.Parts) {
		return []string{w.End}
	}
	return w.Parts[part].Lines()
}

func (s *Server) sayPart(r *http.Request) (voice.Said, error) {
	got, err := s.walks.Walk(r.PathValue("commit"))
	if err != nil {
		return voice.Said{}, err
	}
	n, err := strconv.Atoi(r.PathValue("part"))
	if err != nil || n < 0 || n > len(got.Parts) {
		return voice.Said{}, walk.ErrNone
	}
	return s.voice.Say(r.Context(), r.URL.Query().Get("voice"), linesOf(got, n))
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
