package core

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"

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

type tellerRequest struct {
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
			s.teller.take(req.Voice)
			err = s.walks.Make(string(c), work, s.sayAhead)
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
	mux.HandleFunc("PUT /api/walks/voice", func(w http.ResponseWriter, r *http.Request) {
		var req tellerRequest
		if !decode(w, r, &req) {
			return
		}
		s.teller.take(req.Voice)
		s.reply(w, nil, nil)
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

// teller is the voice that tells the walks now. What it says ahead ends when it is left.
type teller struct {
	mu    sync.Mutex
	voice string
	stays context.Context
	leave context.CancelFunc
}

func (t *teller) take(voice string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.leave != nil && t.voice == voice {
		return
	}
	if t.leave != nil {
		t.leave()
	}
	t.voice = voice
	t.stays, t.leave = context.WithCancel(context.Background())
}

func (t *teller) now() (string, context.Context) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.voice, t.stays
}

// sayAhead has a walk said as soon as it is written, so that it plays at once: its
// first part before it is ready, and the others behind it, until its voice is left.
func (s *Server) sayAhead(ctx context.Context, w walk.Walk) {
	name, stays := s.teller.now()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	defer context.AfterFunc(stays, stop)()
	if _, err := s.voice.Say(ctx, name, linesOf(w, 0)); err != nil {
		return
	}
	go func() {
		for n := 1; n <= len(w.Parts); n++ {
			if _, err := s.voice.Say(stays, name, linesOf(w, n)); err != nil {
				return
			}
		}
	}()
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
