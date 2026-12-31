// Package arrangement keeps how the Operator arranged the Agents tree: the order of
// the Agents, and which of them are hidden.
package arrangement

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/kalfa"
)

var (
	ErrNoAgent = errors.New("no such Agent")
	ErrInvalid = errors.New("invalid place")
)

var form = jsonfile.Form{Reads: 1, Writes: 1}

type file struct {
	Version int      `json:"version"`
	Order   []string `json:"order"`
	Hidden  []string `json:"hidden"`
}

type Arrangement struct{ order, hidden []string }

func (a Arrangement) Hides(agent string) bool { return slices.Contains(a.hidden, agent) }

// Place is where an Agent stands among the others. Those that were never placed
// share the last one, so a stable sort leaves them in the order of the registry.
func (a Arrangement) Place(agent string) int {
	if i := slices.Index(a.order, agent); i >= 0 {
		return i
	}
	return len(a.order)
}

type Store struct {
	path string
	mu   sync.Mutex
}

func New(path string) *Store { return &Store{path: path} }

// Read gives the arrangement as the file has it now, so an edit by hand counts at
// once. What is no name of an Agent, or stands there twice, is left out.
func (s *Store) Read() (Arrangement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

func (s *Store) read() (Arrangement, error) {
	f := file{Version: form.Writes}
	if _, err := jsonfile.Read(s.path, &f); err != nil {
		return Arrangement{}, err
	}
	if err := form.Check(s.path, f.Version); err != nil {
		return Arrangement{}, err
	}
	return Arrangement{order: names(f.Order), hidden: names(f.Hidden)}, nil
}

func names(list []string) []string {
	out := []string{}
	for _, name := range list {
		if kalfa.IsAgentName(name) && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// Move puts an Agent before another one, or after all with before "". agents are
// those of the registry, in its order. A name in the file that is not among them
// keeps its place, since a registry that cannot be read whole names fewer.
func (s *Store) Move(agent, before string, agents []string) error {
	return s.change(agent, agents, func(a *Arrangement) error {
		if before == agent {
			return fmt.Errorf("%w: %s cannot stand before itself", ErrInvalid, agent)
		}
		if before != "" && !slices.Contains(agents, before) {
			return fmt.Errorf("%w: %q", ErrNoAgent, before)
		}
		for _, name := range agents {
			if !slices.Contains(a.order, name) {
				a.order = append(a.order, name)
			}
		}
		a.order = without(a.order, agent)
		at := len(a.order)
		if before != "" {
			at = slices.Index(a.order, before)
		}
		a.order = slices.Insert(a.order, at, agent)
		return nil
	})
}

func (s *Store) Hide(agent string, hidden bool, agents []string) error {
	return s.change(agent, agents, func(a *Arrangement) error {
		a.hidden = without(a.hidden, agent)
		if hidden {
			a.hidden = append(a.hidden, agent)
		}
		return nil
	})
}

// Forget has a removed Agent come as a new one when it comes again.
func (s *Store) Forget(agent string) error {
	return s.change(agent, []string{agent}, func(a *Arrangement) error {
		a.order, a.hidden = without(a.order, agent), without(a.hidden, agent)
		return nil
	})
}

// change leaves a file that cannot be read as it is.
func (s *Store) change(agent string, agents []string, edit func(*Arrangement) error) error {
	if !slices.Contains(agents, agent) {
		return fmt.Errorf("%w: %q", ErrNoAgent, agent)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	was, err := s.read()
	if err != nil {
		return err
	}
	next := Arrangement{order: slices.Clone(was.order), hidden: slices.Clone(was.hidden)}
	if err := edit(&next); err != nil {
		return err
	}
	if slices.Equal(was.order, next.order) && slices.Equal(was.hidden, next.hidden) {
		return nil
	}
	return jsonfile.Write(s.path, file{Version: form.Writes, Order: next.order, Hidden: next.hidden})
}

func without(list []string, name string) []string {
	return slices.DeleteFunc(list, func(n string) bool { return n == name })
}

// CanRead says whether this booster can read the arrangement that another one keeps
// at path.
func CanRead(path string) error {
	var f file
	return form.CanRead(path, &f, &f.Version)
}
