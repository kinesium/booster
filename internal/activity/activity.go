// Package activity keeps the part of the Activity feed that nothing else
// keeps: the sessions that ended, since the session host forgets them, the
// moves of kalfa's request threads, since kalfa lists only the last one of
// each, and whether the Done when of a closed Task holds, since kalfa's list of
// the Tasks does not say it. The core keeps the log per instance in a file, so it
// outlives a restart of the core.
package activity

import (
	"errors"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

// Kept is how long the log, and so the feed, goes back.
const Kept = 14 * 24 * time.Hour

// The most of each kind that the log keeps.
const (
	maxSessions = 200
	maxMoves    = 500
)

// Session is a session that ended.
type Session struct {
	ID         string       `json:"id"`
	Kind       session.Kind `json:"kind"`
	Dir        string       `json:"dir"`
	Name       string       `json:"name,omitempty"`     // what the Operator named it
	Title      string       `json:"title,omitempty"`    // what its program called itself last
	WorkName   string       `json:"workName,omitempty"` // the last name of its work
	KalfaAgent string       `json:"kalfaAgent,omitempty"`
	KalfaRole  string       `json:"kalfaRole,omitempty"`
	StartedBy  string       `json:"startedBy,omitempty"`
	Started    time.Time    `json:"started"`
	Ended      time.Time    `json:"ended"`
}

// Info is the session as it was while it lived, without what its agent did.
func (s Session) Info() session.Info {
	return session.Info{ID: s.ID, Kind: s.Kind, Dir: s.Dir, Name: s.Name, Title: s.Title, WorkName: s.WorkName, KalfaAgent: s.KalfaAgent, KalfaRole: s.KalfaRole, StartedBy: s.StartedBy, Started: s.Started}
}

// Move is one move of a request thread.
type Move struct {
	Thread string    `json:"thread"`
	Verb   string    `json:"verb"` // as kalfa.Request's Last
	By     string    `json:"by"`
	At     time.Time `json:"at"`
}

// Close is how a Task answered its Done when at its close.
type Close struct {
	Project string        `json:"project"` // by its name in booster
	Task    string        `json:"task"`
	At      time.Time     `json:"at"` // a Task that was closed again has another one
	Verdict kalfa.Verdict `json:"verdict"`
}

type kept struct {
	Sessions []Session `json:"sessions"` // the last ended last
	Moves    []Move    `json:"moves"`    // the last one last
	Closes   []Close   `json:"closes,omitempty"`
}

// Log keeps them in a file and writes it whole at each change. The zero Log
// has no file.
type Log struct {
	Now func() time.Time // the clock; time.Now when nil

	mu   sync.Mutex
	path string
	kept kept
}

// Open reads the log at path; with no file it starts empty. A file that cannot
// be read is kept beside it, and the log starts empty.
func Open(path string) (*Log, error) {
	l := &Log{path: path}
	if _, err := jsonfile.Read(path, &l.kept); err != nil {
		aside, rerr := jsonfile.SetAside(path)
		if rerr != nil {
			return nil, errors.Join(err, rerr)
		}
		log.Printf("activity: %v; the file is kept as %s and the log starts empty", err, aside)
		l.kept = kept{}
	}
	return l, nil
}

// Ended keeps a session whose program ended, and returns it as it is kept.
func (l *Log) Ended(s session.Info) Session {
	l.mu.Lock()
	defer l.mu.Unlock()
	at := l.time()
	if s.Stopped != nil {
		at = s.Stopped.At
	}
	one := Session{
		ID: s.ID, Kind: s.Kind, Dir: s.Dir, Name: s.Name, Title: s.Title, WorkName: s.WorkName, KalfaAgent: s.KalfaAgent, KalfaRole: s.KalfaRole, StartedBy: s.StartedBy, Started: s.Started, Ended: at,
	}
	l.kept.Sessions = append(l.kept.Sessions, one)
	l.save()
	return one
}

// Saw keeps the moves that the threads, as kalfa lists them, show and that the
// log does not have: the request itself and the last one. A move that comes and
// goes between two reads of kalfa is missed.
func (l *Log) Saw(threads []kalfa.Request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	changed := false
	for _, t := range threads {
		for _, m := range []Move{{Thread: t.ID, Verb: "request", By: t.From.Agent, At: t.Created}, {Thread: t.ID, Verb: t.Last.Verb, By: t.Last.By, At: t.Last.At}} {
			same := func(k Move) bool { return k.Thread == m.Thread && k.Verb == m.Verb && k.At.Equal(m.At) }
			// The request is the last move of a thread that is open, and kalfa
			// may write the two times a moment apart.
			if m.At.IsZero() || l.time().Sub(m.At) > Kept || slices.ContainsFunc(l.kept.Moves, same) ||
				m.Verb == "request" && slices.ContainsFunc(l.kept.Moves, func(k Move) bool { return k.Thread == m.Thread && k.Verb == "request" }) {
				continue
			}
			l.kept.Moves = append(l.kept.Moves, m)
			changed = true
		}
	}
	if changed {
		slices.SortStableFunc(l.kept.Moves, func(x, y Move) int { return x.At.Compare(y.At) })
		l.save()
	}
}

// Closed keeps how Tasks were closed: the last close of each.
func (l *Log) Closed(closes []Close) {
	l.mu.Lock()
	defer l.mu.Unlock()
	changed := false
	for _, c := range closes {
		if l.time().Sub(c.At) > Kept {
			continue
		}
		i := slices.IndexFunc(l.kept.Closes, func(k Close) bool { return k.Project == c.Project && k.Task == c.Task })
		switch {
		case i < 0:
			l.kept.Closes = append(l.kept.Closes, c)
		case c.At.After(l.kept.Closes[i].At):
			l.kept.Closes[i] = c
		default:
			continue
		}
		changed = true
	}
	if changed {
		l.save()
	}
}

// Sessions are the sessions that ended, the last one last.
func (l *Log) Sessions() []Session {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.kept.Sessions)
}

// Moves are the threads' moves, the last one last.
func (l *Log) Moves() []Move {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.kept.Moves)
}

// Closes are how the Tasks were closed, in no order.
func (l *Log) Closes() []Close {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.kept.Closes)
}

func (l *Log) time() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

// save drops what is too old or too much and writes the file. The lock is
// held. A log that cannot be written goes on in memory.
func (l *Log) save() {
	since := l.time().Add(-Kept)
	l.kept.Sessions = last(l.kept.Sessions, maxSessions, func(s Session) bool { return s.Ended.Before(since) })
	l.kept.Moves = last(l.kept.Moves, maxMoves, func(m Move) bool { return m.At.Before(since) })
	l.kept.Closes = slices.DeleteFunc(l.kept.Closes, func(c Close) bool { return c.At.Before(since) })
	if l.path == "" {
		return
	}
	if err := jsonfile.Write(l.path, l.kept); err != nil {
		log.Printf("activity: %v", err)
	}
}

// last is the last max entries of list that are not old.
func last[T any](list []T, max int, old func(T) bool) []T {
	list = slices.DeleteFunc(list, old)
	return list[len(list)-min(len(list), max):]
}
