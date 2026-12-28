package core

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/stevetosak/booster/internal/session"
)

// takeover is what the server knows of the core that takes its place: another
// build of booster in the same process (see the package takeover). The server
// ends as at Stop, but the lock and the socket stay open and the programs of the
// sessions run on.
type takeover struct {
	gate               *gate
	can                func(program string) error
	endOwnWork, giveOn func()
	next               *Successor
}

// Successor is the program that takes the core's place, with what stays open.
type Successor struct {
	Program string
	Doors   Doors
}

// pong is the answer to a ping. A core that took the place of another one has
// its process and another image.
type pong struct {
	PID   int    `json:"pid"`
	Image string `json:"image"`
}

type takeoverRequest struct {
	Program string `json:"program"` // the path of a booster
	Ask     bool   `json:"ask"`     // only say whether it can
}

var errNoTakeover = errors.New("this core gives its place to no other one")

// listen gives the socket that programs reach the core by.
func (d Doors) listen(p Paths) (net.Listener, error) {
	if d.Socket != nil {
		defer d.Socket.Close() // the listener has its own
		return net.FileListener(d.Socket)
	}
	_ = os.Remove(p.Socket) // left by a core that did not stop cleanly; the lock proves it is gone
	uds, err := net.Listen("unix", p.Socket)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(p.Socket, 0o600); err != nil {
		_ = uds.Close()
		return nil, err
	}
	return uds, nil
}

// handleTakeover lets another build take the core's place. The answer says that
// it can and that it begins; a ping with another image then says that it did.
func (s *Server) handleTakeover(w http.ResponseWriter, r *http.Request) {
	var req takeoverRequest
	if !decode(w, r, &req) {
		return
	}
	err := s.mayTakeOver(req.Program)
	s.reply(w, err, pong{PID: os.Getpid(), Image: s.image})
	if err == nil && !req.Ask {
		go s.HandOver(req.Program)
	}
}

func (s *Server) mayTakeOver(program string) error {
	switch {
	case s.can == nil || s.giveOn == nil:
		return errNoTakeover
	case s.isStopping():
		return session.ErrStopping
	case !filepath.IsAbs(program):
		return fmt.Errorf("%q is no whole path of a program", program)
	}
	return s.can(program)
}

// HandOver ends the core for the program that takes its place; Successor says
// which one once Serve has returned. What takes long comes first, while the core
// still answers: from the moment it does not, an agent's hook waits for the next
// core, and it does not wait for long.
func (s *Server) HandOver(program string) {
	uds, socket, err := s.socketFile()
	if err != nil {
		log.Printf("no other core can take over: %v", err)
		return
	}
	s.stopOnce.Do(func() {
		log.Printf("%s takes over", program)
		if s.beforeStop != nil {
			s.beforeStop()
		}
		s.newAgent.Close()
		s.offers.Close()
		s.servers.Close()
		s.asker.Close()
		if s.endOwnWork != nil {
			s.endOwnWork()
		}
		close(s.stopping)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		s.gate.close(ctx, s.http, uds)
		_ = s.http.Shutdown(ctx)
		s.giveOn()
		s.next = &Successor{Program: program, Doors: Doors{Lock: s.lock, Socket: socket}}
		close(s.stopped)
	})
}

// socketFile is the listener with its socket for the next core, whose path stays
// when the listener closes.
func (s *Server) socketFile() (*net.UnixListener, *os.File, error) {
	uds, ok := s.uds.(*net.UnixListener)
	if !ok {
		return nil, nil, fmt.Errorf("the listener is a %T", s.uds)
	}
	uds.SetUnlinkOnClose(false)
	f, err := uds.File()
	return uds, f, err
}

// Successor is what takes the core's place; nil when the core just stops. It is
// known once Serve has returned.
func (s *Server) Successor() *Successor { return s.next }
