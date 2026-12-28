package scope

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	service = "org.freedesktop.systemd1"
	path    = dbus.ObjectPath("/org/freedesktop/systemd1")
	manager = service + ".Manager"

	// callTimeout bounds each call to systemd, and the wait until a program is in
	// its scope. A session starts without a limit after it.
	callTimeout = 3 * time.Second
	movePoll    = time.Millisecond
	// stopTimeout is what the programs of a scope have to end by themselves.
	stopTimeout = 5 * time.Second

	// scopesTakeOOMPolicy is the first version of systemd whose scopes have an
	// OOMPolicy. From then on a scope ends whole after the kernel ended one
	// program in it, unless the policy says otherwise.
	scopesTakeOOMPolicy = 253
)

// Scopes makes the scopes of one core's sessions. A nil one makes none.
type Scopes struct {
	prefix string // of the names of this core's scopes
	share  func() int
	dial   func() (*dbus.Conn, error)

	mu      sync.Mutex
	bus     *dbus.Conn // nil before the first call
	version int        // of systemd
	limit   int        // the share that the scopes have
	fault   string     // why the last scope could not be made, as the log has it
}

// New makes the scopes of the core of an application, whose name begins theirs.
// share gives the limit of one session in percent of the machine's memory.
func New(app string, share func() int) *Scopes {
	return &Scopes{
		// The process stays the same when another build takes over, so the next
		// core finds the scopes of this one, and no other core does.
		prefix: fmt.Sprintf("%s-session-%d-", app, os.Getpid()),
		share:  share,
		limit:  share(),
		dial:   dialUser,
	}
}

func dialUser() (*dbus.Conn, error) {
	bus, err := dbus.SessionBusPrivateNoAutoStartup()
	if err != nil {
		return nil, err
	}
	// Neither step has a time limit of its own; both end when the connection does.
	late := time.AfterFunc(callTimeout, func() { _ = bus.Close() })
	if err = bus.Auth(nil); err == nil {
		err = bus.Hello()
	}
	if !late.Stop() && err == nil {
		err = fmt.Errorf("no answer within %v", callTimeout)
	}
	if err != nil {
		_ = bus.Close()
		return nil, err
	}
	return bus, nil
}

// gate is a program that waits until its third file ends, and then becomes the
// one that its arguments name.
const gate = `read -r _ <&3; exec 3<&-; exec "$@"`

// Start starts the program of a session in a scope of its own; start is what
// starts cmd. The program begins only once it is there, so nothing that it starts
// is outside. The process id stays that of cmd, and a program that does not exist
// fails at start as without this. Where no scope can be made the program runs
// without a limit, and the log says why.
func (s *Scopes) Start(session string, cmd *exec.Cmd, start func() error) error {
	if s == nil || cmd.Err != nil {
		return start()
	}
	if _, err := exec.LookPath(cmd.Path); err != nil {
		return start()
	}
	waits, begin, err := os.Pipe()
	if err != nil {
		return err
	}
	defer begin.Close() // the program begins
	defer waits.Close()
	cmd.ExtraFiles = []*os.File{waits}
	cmd.Args = append([]string{"sh", "-c", gate, "sh", cmd.Path}, cmd.Args[1:]...)
	cmd.Path = "/bin/sh"
	if err := start(); err != nil {
		return err
	}
	s.tell(session, s.make(session, []int{cmd.Process.Pid}))
	return nil
}

// Adopt gives a scope to a session whose programs run without one, as those that
// an older booster started. pids gives them, its first program first; one that
// was put into another unit on purpose stays there. What they took until now does
// not count.
func (s *Scopes) Adopt(session string, pids func() []int) {
	if s == nil {
		return
	}
	var err error
	for range 3 { // one that ended since pids looked fails the whole call
		all := pids()
		if len(all) == 0 {
			return
		}
		group := cgroupOf(strconv.Itoa(all[0]))
		if group == "" || strings.HasPrefix(unitIn(group), s.prefix) {
			return // it ended, or has a scope
		}
		if err = s.make(session, together(group, all)); err == nil {
			break
		}
	}
	s.tell(session, err)
}

// together leaves out the processes that are not in the group, which is that of the
// first one. The first one stays in, also when it ended meanwhile: systemd then says so.
func together(group string, pids []int) []int {
	others := slices.DeleteFunc(slices.Clone(pids[1:]), func(pid int) bool { return cgroupOf(strconv.Itoa(pid)) != group })
	return append(pids[:1:1], others...)
}

// End ends all that still runs in the scopes of a session.
func (s *Scopes) End(session string) {
	if s == nil {
		return
	}
	s.each(s.prefix+session+"-*.scope", func(bus *dbus.Conn, name string) error {
		return call(bus, "StopUnit", nil, name, "replace")
	})
}

// Renew gives the limit to the scopes that run, when it is another one than they
// have.
func (s *Scopes) Renew() {
	if s == nil {
		return
	}
	now := s.share()
	s.mu.Lock()
	same := s.limit == now
	s.limit = now
	s.mu.Unlock()
	if same {
		return
	}
	s.each(s.prefix+"*.scope", func(bus *dbus.Conn, name string) error {
		return call(bus, "SetUnitProperties", nil, name, true, limits(now))
	})
}

// property is one of a unit, as systemd takes it.
type property struct {
	Name  string
	Value dbus.Variant
}

func set(name string, value any) property { return property{name, dbus.MakeVariant(value)} }

func limits(percent int) []property {
	if percent >= NoLimit {
		return []property{set("MemoryMax", uint64(math.MaxUint64)), set("MemorySwapMax", uint64(math.MaxUint64))}
	}
	scale := scaleOf(percent)
	return []property{set("MemoryMaxScale", scale), set("MemorySwapMaxScale", scale/swapPart)}
}

// make makes a scope with these processes in it.
func (s *Scopes) make(session string, pids []int) error {
	bus, version, err := s.connect()
	if err != nil {
		return err
	}
	all := make([]uint32, len(pids))
	for i, pid := range pids {
		all[i] = uint32(pid)
	}
	s.mu.Lock()
	limit := s.limit
	s.mu.Unlock()
	properties := append(limits(limit),
		set("Description", "booster session "+session),
		set("PIDs", all),
		set("CollectMode", "inactive-or-failed"), // leaves nothing behind
		set("TimeoutStopUSec", uint64(stopTimeout.Microseconds())),
		set("SendSIGHUP", true), // a shell does not end at SIGTERM
	)
	if version >= scopesTakeOOMPolicy {
		properties = append(properties, set("OOMPolicy", "continue"))
	}
	if unit := unitIn(cgroupOf("self")); unit != "" {
		// What ends the core ends the sessions, also a crash. In an ordered stop, as
		// at a logout, the core goes first: it ends the sessions itself then, and
		// they stay on its list for the next core.
		properties = append(properties, set("BindsTo", []string{unit}), set("Before", []string{unit}))
	}
	type auxiliary struct {
		Name       string
		Properties []property
	}
	name := s.prefix + session + "-" + strconv.Itoa(pids[0]) + ".scope"
	if err := call(bus, "StartTransientUnit", nil, name, "fail", properties, []auxiliary{}); err != nil {
		return err
	}
	// The answer comes before the scope does.
	for until := time.Now().Add(callTimeout); unitOf(pids[0]) != name; time.Sleep(movePoll) {
		if time.Now().After(until) {
			return fmt.Errorf("systemd did not move its program within %v", callTimeout)
		}
	}
	return nil
}

// each runs do for the scopes whose names match the pattern.
func (s *Scopes) each(pattern string, do func(bus *dbus.Conn, name string) error) {
	var units []struct {
		Name, Description, Load, Active, Sub, Following string
		Path                                            dbus.ObjectPath
		Job                                             uint32
		JobType                                         string
		JobPath                                         dbus.ObjectPath
	}
	bus, _, err := s.connect()
	if err != nil {
		return // there is none, and the log has why
	}
	err = call(bus, "ListUnitsByPatterns", []any{&units}, []string{}, []string{pattern})
	for _, u := range units {
		err = errors.Join(err, do(bus, u.Name))
	}
	if err != nil {
		log.Printf("the scopes %s: %v", pattern, err)
	}
}

// call runs a method of systemd and stores what it answers, unless answer is nil.
func call(bus *dbus.Conn, method string, answer []any, args ...any) error {
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	done := bus.Object(service, path).CallWithContext(ctx, manager+"."+method, 0, args...)
	if done.Err != nil {
		return fmt.Errorf("systemd: %s: %w", method, done.Err)
	}
	if answer == nil {
		return nil
	}
	return done.Store(answer...)
}

// connect gives the connection to the user's systemd and the version of that.
func (s *Scopes) connect() (*dbus.Conn, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bus != nil && s.bus.Connected() {
		return s.bus, s.version, nil
	}
	bus, err := s.dial()
	if err != nil {
		return nil, 0, fmt.Errorf("no bus of the user: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	var version string
	err = bus.Object(service, path).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, manager, "Version").Store(&version)
	if err == nil {
		_, err = fmt.Sscan(version, &s.version) // such as 249.11-0ubuntu3.23
	}
	if err != nil {
		_ = bus.Close()
		return nil, 0, fmt.Errorf("no systemd of the user: %w", err)
	}
	s.bus = bus
	return bus, s.version, nil
}

// tell writes to the log why a session has no limit, once for each reason.
func (s *Scopes) tell(session string, err error) {
	fault := ""
	if err != nil {
		fault = err.Error()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if fault != "" && fault != s.fault {
		log.Printf("session %s has no memory limit: %s", session, fault)
	}
	s.fault = fault
}

// unitOf is the unit that a process is in, "" for none.
func unitOf(pid int) string { return unitIn(cgroupOf(strconv.Itoa(pid))) }

func cgroupOf(process string) string {
	b, _ := os.ReadFile("/proc/" + process + "/cgroup")
	return string(b)
}

// unitIn finds the unit of the user's systemd in what /proc says of a process's
// cgroup, such as 0::/user.slice/user-1000.slice/user@1000.service/app.slice/x.scope.
func unitIn(cgroup string) string {
	_, below, _ := strings.Cut(cgroup, "/user@")
	_, below, _ = strings.Cut(strings.TrimSpace(below), "/")
	for part := range strings.SplitSeq(below, "/") {
		if strings.HasSuffix(part, ".service") || strings.HasSuffix(part, ".scope") {
			return part
		}
	}
	return ""
}
