package realpath

import (
	"sync"
	"time"
)

const mostKept = 1000

type Kept struct {
	For time.Duration

	mu    sync.Mutex
	paths map[string]keptPath
}

type keptPath struct {
	real string
	at   time.Time
}

func (k *Kept) Or(path string) string {
	now := time.Now()
	k.mu.Lock()
	last, isKept := k.paths[path]
	k.mu.Unlock()
	if isKept && now.Sub(last.at) < k.For {
		return last.real
	}
	real, err := Of(path)
	if err != nil {
		return path
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.paths == nil || len(k.paths) >= mostKept {
		k.paths = map[string]keptPath{}
	}
	k.paths[path] = keptPath{real: real, at: now}
	return real
}
