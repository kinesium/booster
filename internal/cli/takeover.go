package cli

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/arrangement"
	"github.com/stevetosak/booster/internal/attention"
	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/offers"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/session/ptyhost"
	"github.com/stevetosak/booster/internal/setup"
	"github.com/stevetosak/booster/internal/shellenv"
	"github.com/stevetosak/booster/internal/takeover"
	"github.com/stevetosak/booster/internal/versions"
)

// The flags of `booster core` that ask a build whether it can take over; it says
// so and ends.
const (
	takesFlag = "takes"
	fromFlag  = "takes-from"
)

// The files that booster keeps in a form with a number.
const (
	projectsFile = "projects.json" // in the config folder; the others in the state folder
	sessionsFile = "sessions.json"
	offersFile   = "offers.json"
	setupFile    = "setup.json"
	arrangedFile = "agents-tree.json"
)

// The names of the files that go from one core to the next.
const (
	lockFile   = "lock"
	socketFile = "socket"
	ptyFile    = "pty/"   // and the session's id
	aboveBytes = "above/" // and the session's id
)

// handover is what a core gives the next one beside the files.
type handover struct {
	Host ptyhost.Handover `json:"host"`
	// Environ is the Operator's environment. The login shell that gives it can
	// take seconds, and the agents' hooks do not wait that long.
	Environ []string `json:"environ"`
	// Told is what the Operator was told of the sessions.
	Told attention.Told `json:"told,omitzero"`
	// Silent is when the core stopped to answer.
	Silent time.Time `json:"silent"`
	// Stayed is why another version did not take over, for the one that runs on.
	Stayed string `json:"stayed,omitempty"`
}

func runTakeover(e env, args []string) error {
	if len(args) != 0 {
		return usageError("usage: booster takeover")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if err := e.client().TakeOver(self, sayWait); err != nil {
		return err
	}
	fmt.Println("this build of booster runs now, and the programs of all sessions run on")
	return nil
}

func sayWait(what string) { fmt.Printf("waits for %s, for a minute at most\n", what) }

// canTakeOver asks the booster at that path whether it can take the place of
// this instance's core, which runs with args.
func canTakeOver(program string, inst instance.Instance, args []string) error {
	return takeover.Check(program, slices.Concat([]string{"core"}, args, []string{"-" + takesFlag, strconv.Itoa(takeover.Form), "-" + fromFlag, inst.Name})...)
}

// canTake is the answer of the build that is asked. It reads what it would get, so
// that no core begins with files that it does not know.
func canTake(inst instance.Instance, form int, from string) error {
	if from != inst.Name {
		return fmt.Errorf("it is a build of the instance %s, and the core that runs is of the instance %s", inst.Name, from)
	}
	config, err := inst.ConfigDir()
	if err != nil {
		return err
	}
	state, err := inst.StateDir()
	if err != nil {
		return err
	}
	return errors.Join(
		takeover.Takes(form),
		project.CanRead(filepath.Join(config, projectsFile)),
		ptyhost.CanRead(filepath.Join(state, sessionsFile)),
		offers.CanRead(filepath.Join(state, offersFile)),
		setup.CanRead(filepath.Join(state, setupFile)),
		arrangement.CanRead(filepath.Join(state, arrangedFile)),
		versions.In(state).CanRead(),
	)
}

// takenCore is what this core got from the one whose place it takes; nil for a
// core that starts by itself.
type takenCore struct {
	handover
	files    *takeover.Taken
	children []int // of the image before, and perhaps no program of a session
}

func takeCore() (*takenCore, error) {
	files, err := takeover.Take()
	if err != nil || files == nil {
		return nil, err
	}
	t := &takenCore{files: files, children: ptyhost.Children()}
	return t, files.State(&t.handover)
}

func (t *takenCore) environ(own []string) []string {
	if t == nil {
		return operatorEnviron(own)
	}
	_ = os.Setenv("PATH", shellenv.Get(t.Environ, "PATH"))
	return t.Environ
}

// doors are what makes this core the one of its instance. A core that starts by
// itself takes the lock here: only the one that has it may begin a trial.
func (t *takenCore) doors(p core.Paths) (core.Doors, error) {
	if t == nil {
		lock, err := p.TakeLock()
		return core.Doors{Lock: lock}, err
	}
	return core.Doors{Lock: t.files.File(lockFile), Socket: t.files.File(socketFile)}, nil
}

// sessions are those that go on: their programs run, or the last core left them
// to start again.
func (t *takenCore) sessions(host *ptyhost.Host, watcher *attention.Watcher) ([]session.Info, []error) {
	if t == nil {
		return host.Restore()
	}
	beside := ptyhost.Beside{PTYs: map[string]*os.File{}, Above: map[string][]byte{}}
	for _, s := range t.Host.Sessions {
		beside.PTYs[s.ID], beside.Above[s.ID] = t.files.File(ptyFile+s.ID), t.files.Bytes(aboveBytes+s.ID)
	}
	started, errs := host.TakeOver(t.Host, beside)
	host.WaitForOthers(t.children)
	watcher.GoOn(t.Told)
	log.Printf("core %d took over %d sessions; it answers %v after the one before", os.Getpid(), len(started), time.Since(t.Silent).Round(time.Millisecond))
	return started, errs
}

func (t *takenCore) stayed() string {
	if t == nil {
		return ""
	}
	return t.Stayed
}

// successor is the core that takes this one's place.
type successor struct {
	*core.Successor
	args   []string // those of this core
	given  handover
	beside ptyhost.Beside
	dir    string // for the file with what it is given
	store  versions.Store
	self   string // the path that this core started from
}

// exec makes this process the next core; it returns only when nothing could.
func (s *successor) exec() error {
	files := map[string]*os.File{lockFile: s.Doors.Lock, socketFile: s.Doors.Socket}
	for id, pty := range s.beside.PTYs {
		files[ptyFile+id] = pty
	}
	above := map[string][]byte{}
	for id, b := range s.beside.Above {
		above[aboveBytes+id] = b
	}
	next := takeover.Next{Program: s.Program, Args: append([]string{"core"}, s.args...), Env: originalEnviron(), State: s.given, Files: files, Bytes: above, Dir: s.dir}
	err := takeover.Exec(next)
	log.Printf("%v; the version before goes on", err)
	s.given.Stayed = err.Error()
	next.State, next.Program = s.given, s.before(err)
	return errors.Join(err, takeover.Exec(next))
}

// before is the program of the version that runs now. An install or the way back
// put the other one in its place, so the two change places again.
func (s *successor) before(why error) string {
	item := itemOf(s.self)
	if itemOf(s.Program) != item {
		return ownProgram()
	}
	if err := s.store.Fall(item, "", why); err != nil {
		log.Printf("put the version before in its place: %v", err)
		return ownProgram()
	}
	return item.Program()
}

// ownProgram is the program of this process, also where another one took its path.
func ownProgram() string {
	if runtime.GOOS == "linux" {
		return "/proc/self/exe"
	}
	self, _ := os.Executable()
	return cmp.Or(self, strings.TrimSpace(os.Args[0]))
}
