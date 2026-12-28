package core

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func dialed(t *testing.T, socket string) net.Conn {
	t.Helper()
	c, err := net.Dial("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func answered(t *testing.T, c net.Conn) string {
	t.Helper()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Errorf("a call has no answer: %v", err)
		return ""
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

// TestNoCallIsLostAtTheGate: calls that came before the gate shut get their answer,
// also one that was not sent whole, and one that comes later waits for the next
// server on the same socket.
func TestNoCallIsLostAtTheGate(t *testing.T) {
	const get = "GET / HTTP/1.1\r\nHost: core\r\n"
	socket := filepath.Join(t.TempDir(), "s")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	uds := l.(*net.UnixListener)
	uds.SetUnlinkOnClose(false)
	kept, err := uds.File()
	if err != nil {
		t.Fatal(err)
	}
	defer kept.Close()
	says := func(what string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, what) })
	}
	g := newGate()
	first := &http.Server{Handler: says("first"), ConnState: g.watch}
	go g.serve(first, uds)

	silent, half := dialed(t, socket), dialed(t, socket)
	_, _ = io.WriteString(half, get)
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		g.mu.Lock()
		n := len(g.busy)
		g.mu.Unlock()
		if n == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the server knows %d connections, want 2", n)
		}
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		g.close(ctx, first, uds)
		_ = first.Shutdown(ctx)
	}()
	<-g.passed
	late := dialed(t, socket)
	_, _ = io.WriteString(late, get+"\r\n")
	select {
	case <-ended:
		t.Fatal("the server ended while two calls had no answer")
	case <-time.After(50 * time.Millisecond):
	}
	_, _ = io.WriteString(half, "\r\n")
	_, _ = io.WriteString(silent, get+"\r\n")
	for _, c := range []net.Conn{half, silent} {
		if got := answered(t, c); got != "first" {
			t.Errorf("a call from before is answered by %q", got)
		}
	}
	<-ended

	next, err := net.FileListener(kept)
	if err != nil {
		t.Fatal(err)
	}
	second := &http.Server{Handler: says("second")}
	defer second.Close()
	go func() { _ = second.Serve(next) }()
	if got := answered(t, late); got != "second" {
		t.Errorf("a later call is answered by %q", got)
	}
}

// TestATakeoverWaitsForOwnWork: it says what it waits for, goes on once nothing is
// left, and does not wait longer than the limit.
func TestATakeoverWaitsForOwnWork(t *testing.T) {
	var work atomic.Pointer[string]
	clone, none := "a clone", ""
	work.Store(&clone)
	s := &Server{stopping: make(chan struct{}), takeover: takeover{ownWork: func() string { return *work.Load() }}}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		s.awaitOwnWork(time.Minute)
	}()
	for deadline := time.Now().Add(5 * time.Second); s.pong().Waits != clone; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("a ping does not say what the takeover waits for")
		}
	}
	work.Store(&none)
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the takeover waits for nothing")
	}
	if w := s.pong().Waits; w != "" {
		t.Errorf("a ping still says that it waits for %q", w)
	}
	work.Store(&clone)
	from := time.Now()
	if s.awaitOwnWork(200 * time.Millisecond); time.Since(from) > 5*time.Second {
		t.Errorf("the limit of 200 ms took %v", time.Since(from))
	}
}
