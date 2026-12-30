package core

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/realpath"
	"github.com/stevetosak/booster/internal/session"
)

const maxDeskFolders = 8

var (
	errFolder = errors.New("this folder cannot be used")
	errOwned  = errors.New("an Agent works there")
)

// deskFolder is a folder that a tab of the Desk may get. With an Agent it gets
// none: that one owns the repository around it.
type deskFolder struct {
	Dir   string `json:"dir"`
	Agent string `json:"agent,omitempty"`
}

func (s *Server) deskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/desk/folders", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		s.reply(w, nil, s.deskFolders(r.Context()))
	}))
	mux.HandleFunc("GET /api/desk/folder", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		found, err := s.deskFolder(r.Context(), r.URL.Query().Get("dir"))
		s.reply(w, err, found)
	}))
}

func (s *Server) openOnDesk(r *http.Request, spec session.Spec) (session.Info, error) {
	if askedBy(r) != cards.Operator {
		return session.Info{}, errOperator
	}
	at, err := s.deskFolder(r.Context(), spec.Dir)
	if err != nil {
		return session.Info{}, err
	}
	if at.Agent != "" {
		return session.Info{}, fmt.Errorf("%w: %s owns the repository around %s", errOwned, at.Agent, at.Dir)
	}
	spec.Dir = at.Dir
	info, err := s.backend.Create(spec)
	if err != nil {
		return info, err
	}
	if err := s.recent.DeskFolder(info.Dir); err != nil {
		log.Printf("recent: %v", err)
	}
	return info, nil
}

func (s *Server) deskFolder(ctx context.Context, dir string) (deskFolder, error) {
	if !filepath.IsAbs(dir) {
		return deskFolder{}, fmt.Errorf("%w: its path starts with / or ~", errFolder)
	}
	st, err := os.Stat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return deskFolder{}, fmt.Errorf("%w: there is no %s", errFolder, dir)
	case err != nil:
		return deskFolder{}, fmt.Errorf("%w: %v", errFolder, err)
	case !st.IsDir():
		return deskFolder{}, fmt.Errorf("%w: %s is a file", errFolder, dir)
	}
	dir = realpath.Or(filepath.Clean(dir))
	owner, err := s.overview.OwnerAround(ctx, dir)
	if err != nil {
		log.Printf("desk: which Agent owns %s: %v", dir, err)
	}
	return deskFolder{Dir: dir, Agent: owner}, nil
}

func (s *Server) deskFolders(ctx context.Context) []deskFolder {
	used := s.recent.List()
	out := []deskFolder{}
	for _, f := range slices.Concat(used.Desk, used.Folders) {
		if len(out) == maxDeskFolders {
			break
		}
		at, err := s.deskFolder(ctx, f.Dir)
		if err == nil && at.Agent == "" && !slices.Contains(out, at) {
			out = append(out, at)
		}
	}
	return out
}
