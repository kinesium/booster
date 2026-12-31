// Package takeover lets a process become another build of its program without an
// end: the new image runs in the same process, so its children stay its own, its
// service stays up, and the files that were given to it stay open. booster's core
// uses it, since the programs of the sessions are its children and their terminals
// its files.
package takeover

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// Form is the form in which this build gives, and the newest that it takes. It
// rises only when an older build would read the state wrong; a field that an
// older one can do without needs no new form.
const Form = 1

// variable names the file that the new image finds the state in, by its
// descriptor.
const variable = "BOOSTER_TAKEOVER"

// checkTimeout bounds the question whether a program can take over.
const checkTimeout = 20 * time.Second

// forkWait bounds the wait for a child that starts just when this process becomes
// the next one.
const forkWait = 5 * time.Second

// state is what goes from one image to the next.
type state struct {
	Form  int             `json:"form"`
	Files map[string]int  `json:"files"` // descriptors by name
	Bytes map[string]span `json:"bytes,omitempty"`
	State json.RawMessage `json:"state"`
}

// span is where bytes are in the file with the state, before it.
type span struct {
	At  int64 `json:"at"`
	Len int   `json:"len"`
}

// Takes reports whether this build takes what a build gives in that form.
func Takes(form int) error {
	if form < 1 || form > Form {
		return fmt.Errorf("this booster takes over up to the form %d, and not from one that gives the form %d", Form, form)
	}
	return nil
}

// Check runs the program with arguments that make it say whether it can take
// over from this one; it ends with 0 when it can, and else its first line says
// why. A build from before the takeover does not know them.
func Check(program string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	said, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return fmt.Errorf("%s cannot take over: %s", program, cmp.Or(said, err.Error()))
}

// Next is what takes the place of this process.
type Next struct {
	Program string   // its path
	Args    []string // the arguments after its name
	Env     []string
	// State is written as JSON, and Files stay open for the next image, under
	// their names.
	State any
	Files map[string]*os.File
	// Bytes go as they are: what is large does not fit in JSON well.
	Bytes map[string][]byte
	// Dir is the folder for the file with the state. Nobody else sees that file:
	// it has no name from the moment it is open.
	Dir string
}

// Exec makes this process the next one. It returns only when that failed, and
// then everything is as it was.
func Exec(n Next) error {
	s := state{Form: Form, Files: map[string]int{}}
	var err error
	if s.State, err = json.Marshal(n.State); err != nil {
		return err
	}
	for name, f := range n.Files {
		if s.Files[name], err = descriptor(f); err != nil {
			return fmt.Errorf("the file %s: %w", name, err)
		}
	}
	carrier, err := unnamed(n.Dir, s, n.Bytes)
	if err != nil {
		return err
	}
	defer carrier.Close()
	number, err := descriptor(carrier)
	if err != nil {
		return err
	}

	kept := []int{number}
	for _, fd := range s.Files {
		kept = append(kept, fd)
	}
	// No child may start while these files would stay open in it. One that hangs in
	// its start must not hold the takeover for good.
	if lockWithin(forkWait, &syscall.ForkLock) {
		defer syscall.ForkLock.Unlock()
	}
	defer closeOnExec(kept, true)
	if err := closeOnExec(kept, false); err != nil {
		return err
	}
	env := append(Without(n.Env), variable+"="+strconv.Itoa(number))
	err = Become(n.Program, append([]string{n.Program}, n.Args...), env)
	return fmt.Errorf("start %s in place of this one: %w", n.Program, err)
}

func lockWithin(limit time.Duration, lock *sync.RWMutex) bool {
	for deadline := time.Now().Add(limit); !lock.TryLock(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			return false
		}
	}
	return true
}

// unnamed is an open file that has no name any more, with the bytes and then the
// state in it; it stands at the state.
func unnamed(dir string, s state, parts map[string][]byte) (_ *os.File, err error) {
	f, err := os.CreateTemp(dir, "takeover-") // its mode is 0600
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = f.Close()
		}
	}()
	if err := os.Remove(f.Name()); err != nil {
		return nil, err
	}
	s.Bytes = map[string]span{}
	at := int64(0)
	for name, b := range parts {
		if _, err := f.Write(b); err != nil {
			return nil, err
		}
		s.Bytes[name] = span{at, len(b)}
		at += int64(len(b))
	}
	if err := json.NewEncoder(f).Encode(s); err != nil {
		return nil, err
	}
	_, err = f.Seek(at, io.SeekStart)
	return f, err
}

// Taken is what the image before gave.
type Taken struct {
	state json.RawMessage
	files map[string]*os.File
	bytes map[string][]byte
}

// Take gives what this process took over; nil when it started as any program
// does. It must run before the first child starts: from then on the files are
// closed in each child, and no child sees the variable.
func Take() (*Taken, error) {
	number := os.Getenv(variable)
	if number == "" {
		return nil, nil
	}
	if err := os.Unsetenv(variable); err != nil {
		return nil, err
	}
	fd, err := strconv.Atoi(number)
	if err != nil {
		return nil, fmt.Errorf("%s=%q names no file", variable, number)
	}
	carrier := os.NewFile(uintptr(fd), "takeover")
	if carrier == nil {
		return nil, fmt.Errorf("%s=%q names no file", variable, number)
	}
	defer carrier.Close()
	var s state
	if err := json.NewDecoder(carrier).Decode(&s); err != nil {
		return nil, fmt.Errorf("read what the booster before gave: %w", err)
	}
	if err := Takes(s.Form); err != nil {
		return nil, err
	}
	t := &Taken{state: s.State, files: map[string]*os.File{}, bytes: map[string][]byte{}}
	for name, at := range s.Bytes {
		b := make([]byte, at.Len)
		if _, err := carrier.ReadAt(b, at.At); err != nil {
			return nil, fmt.Errorf("the bytes %s: %w", name, err)
		}
		t.bytes[name] = b
	}
	for name, fd := range s.Files {
		if err := closeOnExec([]int{fd}, true); err != nil {
			return nil, fmt.Errorf("the file %s: %w", name, err)
		}
		t.files[name] = os.NewFile(uintptr(fd), name)
	}
	return t, nil
}

// GiveOn is for an image that could not use what it took: with it, next gets the
// same. It holds as long as no file of it was closed.
func (t *Taken) GiveOn(next Next) Next {
	next.State, next.Files, next.Bytes = t.state, t.files, t.bytes
	return next
}

// Copy is the same with files of its own: they stay open when those of t are closed.
// No child gets them.
func (t *Taken) Copy() (_ *Taken, err error) {
	c := &Taken{state: t.state, bytes: t.bytes, files: map[string]*os.File{}}
	defer func() {
		if err != nil {
			c.Close()
		}
	}()
	for name, f := range t.files {
		fd, err := descriptor(f)
		if err != nil {
			return nil, fmt.Errorf("the file %s: %w", name, err)
		}
		twin, err := unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 3)
		if err != nil {
			return nil, fmt.Errorf("the file %s: %w", name, err)
		}
		c.files[name] = os.NewFile(uintptr(twin), name)
	}
	return c, nil
}

// Close closes the files.
func (t *Taken) Close() {
	for _, f := range t.files {
		_ = f.Close()
	}
}

// State reads the state into v.
func (t *Taken) State(v any) error { return json.Unmarshal(t.state, v) }

// File is the file that was given under that name; nil for none. The caller
// closes it.
func (t *Taken) File(name string) *os.File { return t.files[name] }

// Bytes are those that were given under that name; nil for none.
func (t *Taken) Bytes(name string) []byte { return t.bytes[name] }

// Without is environ without what this package put into it. A process that reads
// its environment before Take must give no child what it read.
func Without(environ []string) []string {
	return slices.DeleteFunc(slices.Clone(environ), func(kv string) bool { return strings.HasPrefix(kv, variable+"=") })
}

func descriptor(f *os.File) (int, error) {
	if f == nil {
		return -1, errors.New("there is none")
	}
	conn, err := f.SyscallConn() // File.Fd would also change how the file is read
	if err != nil {
		return -1, err
	}
	number := -1
	err = conn.Control(func(fd uintptr) { number = int(fd) })
	return number, err
}

func closeOnExec(files []int, on bool) error {
	flag := 0
	if on {
		flag = unix.FD_CLOEXEC
	}
	for _, fd := range files {
		if _, err := unix.FcntlInt(uintptr(fd), unix.F_SETFD, flag); err != nil {
			return err
		}
	}
	return nil
}
