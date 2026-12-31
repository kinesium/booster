package overview

import (
	"reflect"
	"slices"
	"time"

	"github.com/stevetosak/booster/internal/project"
)

// A sign has one part of what kalfa says read again (see Changed and ThreadsChanged),
// and the tree of a window holds all of it. So the Overview counts the news, the feed
// carries the count, and a window that sees another one asks for the KnownTree, which
// takes the newest read of each part and runs no kalfa.

// Said counts the reads in which kalfa said something else than before of the Agents,
// their threads or the Tasks.
func (o *Overview) Said() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.said
}

// hear keeps a read of the registry that kalfa answered. The lock is held.
func (o *Overview) hear(r registry) {
	isAnswer := len(r.Errors) == 0 || len(r.agents) > 0 && len(r.threads)+len(r.finished) > 0
	if !isAnswer {
		return
	}
	if o.heard == nil || !r.saysTheSameAs(*o.heard) {
		o.said++
	}
	o.heard = &r
}

func (r registry) saysTheSameAs(before registry) bool {
	return reflect.DeepEqual(r.agents, before.agents) && reflect.DeepEqual(r.threads, before.threads) && reflect.DeepEqual(r.finished, before.finished)
}

// newest is k with the later reads of the registry and of the Tasks. The lock is held.
func (o *Overview) newest(k known) known {
	k.agents = o.newestAgents(k.agents)
	k.work = slices.Clone(k.work)
	for i, p := range k.projects {
		if last := o.newestTasks(p, k.work[i].ReadAt); last != nil {
			k.work[i].tasks, k.work[i].all = last.shown, last.all
		}
	}
	return k
}

func (o *Overview) newestAgents(r registry) registry {
	if o.heard != nil && o.heard.ReadAt.After(r.ReadAt) {
		return *o.heard
	}
	return r
}

// newestTasks is the last read of a Project's Tasks that kalfa answered, when it is
// later than that moment.
func (o *Overview) newestTasks(p project.Detail, than time.Time) *taskList {
	if r := o.projects[p.Dir]; r != nil && r.last.list != nil && r.last.list.ReadAt.After(than) {
		return r.last.list
	}
	return nil
}
