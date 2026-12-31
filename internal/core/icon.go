package core

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/icon"
	"github.com/stevetosak/booster/internal/project"
)

type IconView struct {
	Icon    *icon.Icon `json:"icon,omitempty"`
	SVG     string     `json:"svg,omitempty"`
	Before  *icon.Icon `json:"before,omitempty"`
	Letters bool       `json:"letters"`
	project.History
	Established bool `json:"established"`
	icon.State
}

type (
	iconOrder  struct{ Words string }
	handedIcon struct {
		SVG string `json:"svg"`
	}
	iconLook struct{ Look project.Look }
)

var (
	errNew         = errors.New("the Project is new, and it keeps its letters")
	errLettersStay = errors.New("the Operator gave the Project its letters back: only they can ask for an icon, with Icon… in the menu of its Agent in booster's window")
)

const maxIconBody = 64 << 10

func (s *Server) iconRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/projects/{name}/icon", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.iconOf(r.PathValue("name"))
		s.replyIcon(w, err, v)
	})
	mux.HandleFunc("POST /api/projects/{name}/icon", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req iconOrder
		if decode(w, r, &req) {
			s.replyIcon(w, s.DrawIcon(r.PathValue("name"), req.Words), nil)
		}
	}))
	mux.HandleFunc("PUT /api/projects/{name}/icon", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxIconBody)
		var req handedIcon
		if decode(w, r, &req) {
			s.replyIcon(w, s.takeIcon(r.PathValue("name"), req.SVG, askedBy(r)), nil)
		}
	})
	mux.HandleFunc("POST /api/projects/{name}/icon/look", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req iconLook
		if decode(w, r, &req) {
			err := s.projects.ShowIcon(r.PathValue("name"), req.Look)
			s.feed.Refresh()
			s.replyIcon(w, err, nil)
		}
	}))
}

func (s *Server) iconOf(name string) (IconView, error) {
	d, err := s.projects.Get(name)
	if err != nil {
		return IconView{}, err
	}
	kept, _, err := s.projects.IconOf(d.Name)
	if err != nil {
		return IconView{}, err
	}
	history, _ := project.HistoryOf(d.Dir)
	v := IconView{Icon: kept.Icon, Before: kept.Before, Letters: kept.Letters || kept.Icon == nil, History: history, Established: history.Established(), State: s.icons.Of(d.Name)}
	if kept.Icon != nil {
		v.SVG = kept.Icon.SVG()
	}
	return v, nil
}

func (s *Server) established(name string) (project.Detail, error) {
	d, err := s.projects.Get(name)
	if err != nil {
		return d, err
	}
	h, _ := project.HistoryOf(d.Dir)
	if !h.Established() {
		return d, fmt.Errorf("%w: an icon needs %d commits on %d days, and it has %d on %d", errNew, project.EstablishedCommits, project.EstablishedDays, h.Commits, h.Days)
	}
	return d, nil
}

// DrawIcon has an agent draw the icon of a Project, in a run of its own.
func (s *Server) DrawIcon(name, words string) error {
	d, err := s.established(name)
	if err != nil {
		return err
	}
	kept, others, err := s.projects.IconOf(d.Name)
	if err != nil {
		return err
	}
	return s.icons.Draw(icon.Order{Project: d.Name, Dir: d.Dir, Words: words, Before: kept.Icon, Others: others, Keep: func(i icon.Icon) error {
		err := s.projects.KeepIcon(d.Name, i)
		s.feed.Refresh()
		return err
	}})
}

func (s *Server) takeIcon(name, svg string, by cards.By) error {
	i, err := icon.Parse([]byte(svg))
	if err != nil {
		return err
	}
	d, err := s.established(name)
	if err != nil {
		return err
	}
	kept, others, err := s.projects.IconOf(d.Name)
	if err != nil {
		return err
	}
	if kept.Letters && by != cards.Operator {
		return errLettersStay
	}
	if err := icon.Apart(i, others); err != nil {
		return err
	}
	err = s.projects.KeepIcon(d.Name, i)
	s.icons.Forget(d.Name)
	s.feed.Refresh()
	return err
}

func (s *Server) replyIcon(w http.ResponseWriter, err error, v any) {
	var faults icon.Faults
	switch {
	case errors.As(err, &faults):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, errLettersStay):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, errNew), errors.Is(err, icon.ErrBusy), errors.Is(err, project.ErrNoIcon):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, icon.ErrClosed):
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
	default:
		s.reply(w, err, v)
	}
}
