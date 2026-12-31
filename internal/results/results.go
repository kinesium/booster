// Package results keeps what kalfa says of an Agent's work that ended (a
// worker's or an orchestrator's Task, a request), for a session that the
// Operator talks to. It starts no turn there: kalfa keeps the result and gives
// it with the Operator's next prompt (kalfa's ADR 0005), and booster keeps one
// line of it. That line is in two lists. A result waits until a prompt brings
// it to the agent. A report lies beside the session until the Operator has seen
// it. Neither ends the other.
//
// A result is for the session that started the work. When that one does not
// live, or no session started it, it is the Agent's: it waits for the next prompt
// in any of its threads, also one that is yet to start, and its report lies beside
// each of them. Who gets it is worked out from the live sessions each time, as
// kalfa does it, so a session that ends in the meantime loses none.
//
// The result of a request that a conversation sent is for that conversation
// alone; in place of an Agent's name it has kalfa's word for one, "conversation".
package results

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/oneline"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
)

// ErrInvalid means a result with no text, or with no Agent's name.
var ErrInvalid = errors.New("invalid result")

const (
	// keep is how long a result waits; kalfa forgets its own after as long.
	keep = 30 * 24 * time.Hour
	// maxText is how many characters a result's line may have.
	maxText = 300
)

// Result is one that waits, as kalfa left it.
type Result struct {
	ID    string `json:"id"`
	Agent string `json:"agent"`
	// Session is the one that started the work; none when that was outside
	// booster.
	Session string `json:"session,omitempty"`
	// Repository is the kalfa project key of the Task's repository, since two of an
	// Agent's can have a Task with the same id; none for a request, and from a kalfa
	// that does not name it.
	Repository string    `json:"repository,omitempty"`
	Text       string    `json:"text"` // one line
	At         time.Time `json:"at"`
	// SeenIn is the session in which the Operator saw that it waits. When that
	// one does not get it any more, they did not see it where it waits now.
	SeenIn string `json:"seenIn,omitempty"`
}

// Waiting is a result with the one that it waits for now.
type Waiting struct {
	ID    string `json:"id"`
	Agent string `json:"agent"`
	// Session is the live session whose next prompt brings it, for one of the
	// Agent the first thread; none while no thread lives, and for a conversation
	// that is closed.
	Session string `json:"session,omitempty"`
	// OfAgent says that it is the Agent's: no live session started the work, and
	// the next prompt in any thread brings it.
	OfAgent bool   `json:"ofAgent,omitempty"`
	Text    string `json:"text"`
	// Seen says that the Operator opened a session that gets it since it waits.
	Seen bool `json:"seen"`
}

// IsFor says that the next prompt in s brings the result.
func (w Waiting) IsFor(s session.Info) bool {
	return w.Session != "" && s.ID == w.Session || w.OfAgent && s.IsThreadOf(w.Agent)
}

func (w Waiting) isForOne(id string, live []session.Info) bool {
	return slices.ContainsFunc(live, func(s session.Info) bool { return s.ID == id && w.IsFor(s) })
}

// For finds the live session that gets a result of an Agent's work, as kalfa
// does: the one that started the work, else the first thread of the Agent; "" while
// none lives. ofAgent says that it is the Agent's. No agent listens in a shell.
func For(agent, starter string, live []session.Info) (id string, ofAgent bool) {
	if starter != "" && slices.ContainsFunc(live, func(s session.Info) bool { return s.ID == starter && s.Kind != session.KindShell }) {
		return starter, false
	}
	if i := slices.IndexFunc(live, func(s session.Info) bool { return s.IsThreadOf(agent) }); i >= 0 {
		id = live[i].ID
	}
	return id, agent != kalfa.RoleConversation
}

// waiting is r with the one that gets it.
func (r Result) waiting(live []session.Info) Waiting {
	w := Waiting{ID: r.ID, Agent: r.Agent, Text: r.Text}
	w.Session, w.OfAgent = For(r.Agent, r.Session, live)
	w.Seen = w.isForOne(r.SeenIn, live)
	return w
}

// Report is a result as the Operator reads it, also once its agent has it.
type Report struct {
	Waiting
	Repository string // as in Result
	At         time.Time
	// Waits says that the next prompt still brings it to the agent.
	Waits bool
}

// Work is what a result is of.
type Work string

const (
	OfTask    Work = "Task"
	OfRequest Work = "Request"
)

// Names gives the work that a line of kalfa's names, as "Task fix-cart closed";
// ok is false for any other line. Whether kalfa has such work is not known here.
func Names(line string) (work Work, id string, ok bool) {
	words := strings.Fields(line)
	if len(words) < 2 {
		return "", "", false
	}
	switch work = Work(words[0]); work {
	case OfTask, OfRequest:
		return work, words[1], true
	}
	return "", "", false
}

type file struct {
	Results []Result `json:"results"`
	// Reports is nil in the file of a booster from before the reports.
	Reports []Result `json:"reports"`
}

func (f file) clone() file {
	return file{Results: slices.Clone(f.Results), Reports: slices.Clone(f.Reports)}
}

func (f file) equal(g file) bool {
	return slices.Equal(f.Results, g.Results) && slices.Equal(f.Reports, g.Reports)
}

// Store holds the results that wait and the reports, and writes each change to
// its file at once, so that the next core has them.
type Store struct {
	path     string
	onChange func()
	now      func() time.Time

	mu   sync.Mutex
	kept file // the oldest first
}

// Open reads the results at path; there is no file before the first one. A
// file that cannot be read is kept beside it and the list starts empty, so
// that the core still starts. onChange runs after each change; it must not
// block.
func Open(path string, onChange func()) (*Store, error) {
	if onChange == nil {
		onChange = func() {}
	}
	s := &Store{path: path, onChange: onChange, now: time.Now}
	var f file
	if _, err := jsonfile.Read(path, &f); err != nil {
		aside, rerr := jsonfile.SetAside(path)
		if rerr != nil {
			return nil, errors.Join(err, rerr)
		}
		log.Printf("results: %v; the file is kept as %s and the list starts empty", err, aside)
	}
	if f.Reports == nil {
		f.Reports = slices.Clone(f.Results)
	}
	s.kept = f
	return s, nil
}

// Add keeps a new result for the session, or with none for the Agent. A session that
// does not live is no fault. repository is the one of a Task, by its kalfa project key;
// "" where kalfa names none.
func (s *Store) Add(agent, session, repository, text string) error {
	if agent == "" {
		return fmt.Errorf("%w: it names no Agent", ErrInvalid)
	}
	if err := kalfa.CheckAgent(agent, ""); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if repository != "" && !project.IsKey(repository) {
		return fmt.Errorf("%w: %q is not the key of a repository", ErrInvalid, repository)
	}
	r := Result{ID: newID(), Agent: agent, Session: session, Repository: repository, Text: oneline.Of(text, maxText), At: s.now()}
	if r.Text == "" {
		return fmt.Errorf("%w: it has no text", ErrInvalid)
	}
	return s.change(func(f *file) {
		f.Results = append(f.Results, r)
		f.Reports = append(slices.DeleteFunc(f.Reports, func(old Result) bool { return isOfSameWork(old, r) }), r)
	})
}

// isOfSameWork says that r tells of the same work as the older one: a Task that
// was opened again, or a request that asked and is answered now.
func isOfSameWork(old, r Result) bool {
	work, id, ok := Names(old.Text)
	newWork, newID, isNamed := Names(r.Text)
	return ok && isNamed && work == newWork && id == newID && old.Repository == r.Repository && old.Agent == r.Agent && old.Session == r.Session
}

// Waiting gives the results that wait, the oldest first, each with the one of
// the live sessions that it waits for.
func (s *Store) Waiting(live []session.Info) []Waiting {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Waiting, 0, len(s.kept.Results))
	for _, r := range s.young(s.kept.Results) {
		out = append(out, r.waiting(live))
	}
	return out
}

// Reports gives the reports that the Operator has not put away, the oldest
// first, each with the one of the live sessions that it lies beside.
func (s *Store) Reports(live []session.Info) []Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Report, 0, len(s.kept.Reports))
	for _, r := range s.young(s.kept.Reports) {
		waits := slices.ContainsFunc(s.kept.Results, func(w Result) bool { return w.ID == r.ID })
		out = append(out, Report{Waiting: r.waiting(live), Repository: r.Repository, At: r.At, Waits: waits})
	}
	return out
}

// Reported are the ids of the work of that kind that the reports name.
func (s *Store) Reported(of Work) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, r := range s.kept.Reports {
		if work, id, ok := Names(r.Text); ok && work == of {
			out = append(out, id)
		}
	}
	return out
}

// PutAway takes a report away: the Operator has seen it. The result itself goes
// on waiting for the agent. One that is gone already is no fault.
func (s *Store) PutAway(id string) error {
	return s.change(func(f *file) {
		f.Reports = slices.DeleteFunc(f.Reports, func(r Result) bool { return r.ID == id })
	})
}

// Saw marks the results that wait for the session id as seen: the Operator opened
// it.
func (s *Store) Saw(id string, live []session.Info) error {
	return s.change(func(f *file) {
		for i, r := range f.Results {
			if r.waiting(live).isForOne(id, live) {
				f.Results[i].SeenIn = id
			}
		}
	})
}

// Given takes away the results that wait for the session id: its agent got a
// prompt, and kalfa gives them with it.
func (s *Store) Given(id string, live []session.Info) error {
	return s.change(func(f *file) {
		f.Results = slices.DeleteFunc(f.Results, func(r Result) bool { return r.waiting(live).isForOne(id, live) })
	})
}

// change applies edit to a copy of both lists, writes the outcome and only then
// keeps it, so that the lists and the file agree. Nothing is written when
// nothing changed.
func (s *Store) change(edit func(*file)) error {
	s.mu.Lock()
	next := s.kept.clone()
	edit(&next)
	next.Results, next.Reports = s.young(next.Results), s.young(next.Reports)
	same := next.equal(s.kept)
	var err error
	if !same {
		if err = jsonfile.Write(s.path, next); err == nil {
			s.kept = next
		}
	}
	s.mu.Unlock()
	if err == nil && !same {
		s.onChange()
	}
	return err
}

func (s *Store) young(all []Result) []Result {
	since := s.now().Add(-keep)
	out := make([]Result, 0, len(all))
	for _, r := range all {
		if r.At.After(since) {
			out = append(out, r)
		}
	}
	return out
}

func newID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
