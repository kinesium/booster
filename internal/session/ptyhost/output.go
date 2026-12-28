package ptyhost

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// errStopped ends a read of output that was stopped.
var errStopped = errors.New("the output is read no more")

// output reads what a program writes, until stop. A read that stop ends took no
// byte, so a core that takes over reads on where this one stopped.
type output struct {
	pty *os.File
	// ended and wake are the two ends of a pipe where a read has no deadline: on
	// macOS creack/pty opens a PTY for blocking reads, since kqueue does not work
	// with it. The read then waits for the program and the pipe before it reads.
	ended, wake *os.File
}

func newOutput(pty *os.File) (*output, error) {
	if pty.SetReadDeadline(time.Time{}) == nil {
		return &output{pty: pty}, nil
	}
	return newWaitingOutput(pty)
}

func newWaitingOutput(pty *os.File) (*output, error) {
	ended, wake, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	return &output{pty: pty, ended: ended, wake: wake}, nil
}

func (o *output) stop() {
	if o.wake != nil {
		_ = o.wake.Close()
		return
	}
	_ = o.pty.SetReadDeadline(time.Now())
}

func (o *output) read(buf []byte) (int, error) {
	if o.wake != nil {
		if err := o.wait(); err != nil {
			return 0, err
		}
	}
	n, err := o.pty.Read(buf)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		err = errStopped
	}
	return n, err
}

// wait returns once the program wrote something or its terminal ended, or with
// errStopped.
func (o *output) wait() error {
	pty, ended := numberOf(o.pty), numberOf(o.ended)
	if pty < 0 || max(pty, ended) >= unix.FD_SETSIZE {
		return nil // the read says what is wrong, or waits for the program alone
	}
	for {
		var ready unix.FdSet
		ready.Set(pty)
		ready.Set(ended)
		_, err := unix.Select(max(pty, ended)+1, &ready, nil, nil, nil)
		switch {
		case errors.Is(err, unix.EINTR):
		case err != nil:
			return err
		case ready.IsSet(ended):
			return errStopped
		default:
			return nil
		}
	}
}

// close frees what the reads needed; the PTY is not its own.
func (o *output) close() {
	if o.wake != nil {
		_ = o.wake.Close()
		_ = o.ended.Close()
	}
}

// numberOf is the file's descriptor, -1 when it is closed. File.Fd would also
// change how the file is read.
func numberOf(f *os.File) int {
	number := -1
	if conn, err := f.SyscallConn(); err == nil {
		_ = conn.Control(func(fd uintptr) { number = int(fd) })
	}
	return number
}
