// Package closings keeps how the Tasks of the cards were closed. kalfa archives
// the record of a closed Task after some days and names the Task no more, and a
// card waits with its result until the Operator answers, however long that takes.
//
// It is this machine's alone. In the card's file two machines would write the
// same result, and one card that both change stops the sync.
package closings

import (
	"cmp"
	"errors"
	"io/fs"
	"log"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/kalfa"
)

// spare is how many Tasks of a Project stay that no open card is tied to: one that
// was closed by a slip comes back with its result, and a card that cannot be read
// for a moment loses nothing.
const spare = 100

var form = jsonfile.Form{Reads: 1, Writes: 1}

// Closed is a closed Task as kalfa listed it last, with its closing parts.
type Closed struct {
	Task  kalfa.Task   `json:"task"`
	Parts []kalfa.Part `json:"parts"`
	Brief *kalfa.Brief `json:"brief,omitempty"`

	Before []kalfa.Earlier `json:"before,omitempty"`
}

// Store keeps them by the Project's name in lower case and the Task's id. The zero
// value keeps them in no file.
type Store struct {
	path string

	mu       sync.Mutex
	projects map[string]map[string]Closed // the inner maps are never changed, only replaced
	unsaved  bool                         // the last write failed
}

type file struct {
	Version  int                          `json:"version"`
	Projects map[string]map[string]Closed `json:"projects"`
}

// Open reads the file at path. One that cannot be read is kept beside it.
func Open(path string) (*Store, error) {
	var f file
	err := form.CanRead(path, &f, &f.Version)
	var on *fs.PathError
	if errors.As(err, &on) {
		return nil, err
	}
	if err != nil {
		aside, err := jsonfile.SetAside(path)
		if err != nil {
			return nil, err
		}
		log.Printf("closings: %s cannot be read; it is kept as %s and starts empty", path, aside)
		f = file{}
	}
	return &Store{path: path, projects: f.Projects}, nil
}

// Of gives what is kept of a Project, by the Tasks' ids; it is not to be changed.
func (s *Store) Of(project string) map[string]Closed {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.projects[strings.ToLower(project)]
}

// Keep adds closed Tasks of a Project; linked are the ids that an open card is tied
// to. What the disk refuses is written with the next call.
func (s *Store) Keep(project string, closed []Closed, linked []string) error {
	project = strings.ToLower(project)
	s.mu.Lock()
	defer s.mu.Unlock()
	had := s.projects[project]
	next := maps.Clone(had)
	if next == nil {
		next = map[string]Closed{}
	}
	for _, c := range closed {
		next[c.Task.ID] = c
	}
	dropSpare(next, linked)
	same := maps.EqualFunc(had, next, func(a, b Closed) bool { return reflect.DeepEqual(a, b) })
	if same && !s.unsaved {
		return nil
	}
	if s.projects == nil {
		s.projects = map[string]map[string]Closed{}
	}
	s.projects[project] = next
	if s.path == "" {
		return nil
	}
	err := jsonfile.WriteDurable(s.path, file{Version: form.Writes, Projects: s.projects})
	s.unsaved = err != nil
	return err
}

func dropSpare(of map[string]Closed, linked []string) {
	var free []Closed
	for id, c := range of {
		if !slices.Contains(linked, id) {
			free = append(free, c)
		}
	}
	slices.SortFunc(free, func(a, b Closed) int {
		return cmp.Or(b.Task.ClosedMoment().Compare(a.Task.ClosedMoment()), strings.Compare(a.Task.ID, b.Task.ID))
	})
	for _, c := range free[min(spare, len(free)):] {
		delete(of, c.Task.ID)
	}
}
