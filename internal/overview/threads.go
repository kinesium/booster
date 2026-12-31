package overview

import (
	"context"
	"log"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

// The answers of the request threads that a report tells of. A thread has some
// kilobytes of text, so only those are read, each once per move on it.

type answer struct {
	at   time.Time // of the thread's last move
	text string
}

// Requests are the live request threads as they were read last.
func (o *Overview) Requests() []kalfa.Request {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.threads
}

// ThreadsChanged says that a request thread moved: the threads are read again,
// by a read that begins after this call. It does not block.
func (o *Overview) ThreadsChanged() {
	o.mu.Lock()
	before := o.agents
	o.mu.Unlock()
	go func() {
		if before != nil {
			<-before.done
		}
		o.mu.Lock()
		defer o.mu.Unlock()
		if o.agents == before {
			o.beginAgents()
		}
	}()
}

// answersOf reads the answers of the threads that Sources.Reported names, and
// takes those of had that did not move since.
func (o *Overview) answersOf(threads []kalfa.Request, had map[string]answer) map[string]answer {
	out := map[string]answer{}
	if o.src.Reported == nil {
		return out
	}
	reported := o.src.Reported()
	var mu sync.Mutex // of out
	var reads []func()
	for _, r := range threads {
		if !slices.Contains(reported, r.ID) {
			continue
		}
		if a, ok := had[r.ID]; ok && a.at.Equal(r.Last.At) {
			out[r.ID] = a
			continue
		}
		reads = append(reads, func() {
			text, err := o.src.Kalfa.Answer(context.Background(), o.src.Home, r.ID)
			if err != nil {
				log.Printf("overview: the answer of a request cannot be read: %v", err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			out[r.ID] = answer{at: r.Last.At, text: text}
		})
	}
	o.side(reads...)
	return out
}

// Thread gives a request thread, live or ended, with its last answer, as far as
// that was read.
func (t Tasks) Thread(id string) (thread kalfa.Request, answer string, ok bool) {
	for _, r := range slices.Concat(t.threads, t.ended) {
		if r.ID == id {
			return r, t.answers[id].text, true
		}
	}
	return kalfa.Request{}, "", false
}

func (o *Overview) hadAnswers() map[string]answer {
	o.mu.Lock()
	defer o.mu.Unlock()
	return maps.Clone(o.answers)
}
