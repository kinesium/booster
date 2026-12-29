package core

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"
)

// gate lets a server end with no call lost. http.Server.Shutdown alone drops a
// call that it reads after it began: the caller gets no answer, and an agent's
// hook does not ask twice. So the gate shuts first, what came through it is
// answered, and who comes later waits in the socket for the next core.
type gate struct {
	mu   sync.Mutex
	shut bool
	busy map[net.Conn]bool // those with a call, or with none yet
	// passed closes once the server accepts no more and knows each connection
	// that it accepted.
	passed chan struct{}
}

func newGate() *gate { return &gate{busy: map[net.Conn]bool{}, passed: make(chan struct{})} }

// watch is the server's ConnState.
func (g *gate) watch(c net.Conn, state http.ConnState) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if state == http.StateNew || state == http.StateActive {
		g.busy[c] = true
	} else {
		delete(g.busy, c)
	}
}

// serve runs the server on the socket until the gate shuts or the server ends.
func (g *gate) serve(s *http.Server, uds net.Listener) {
	defer close(g.passed)
	_ = s.Serve(gated{uds, g})
}

// close shuts the gate, and returns when each call that came through it has its
// answer or ctx ends.
func (g *gate) close(ctx context.Context, s *http.Server, uds *net.UnixListener) {
	g.mu.Lock()
	g.shut = true
	g.mu.Unlock()
	_ = uds.SetDeadline(time.Now()) // ends an Accept that waits, and closes nothing
	select {
	case <-g.passed:
	case <-ctx.Done():
		return
	}
	s.SetKeepAlivesEnabled(false) // a connection ends with its answer
	poll := time.NewTicker(time.Millisecond)
	defer poll.Stop()
	for !g.quiet() {
		select {
		case <-poll.C:
		case <-ctx.Done():
			return
		}
	}
}

func (g *gate) quiet() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.busy) == 0
}

type gated struct {
	net.Listener
	gate *gate
}

// Accept ends the server's loop at a shut gate: the server would try again after a
// deadline.
func (l gated) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		l.gate.mu.Lock()
		defer l.gate.mu.Unlock()
		if l.gate.shut {
			return nil, net.ErrClosed
		}
	}
	return c, err
}
