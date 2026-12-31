package ptyhost

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/session"
)

// A core that another build takes the place of gives its sessions on: the
// programs run on, and their PTYs and all that is known of them go to a Host in
// the next image of the same process. Nothing is typed and no output is read in
// between, so a program notices only that its terminal was slow for a moment.

// Handover is all that a Host holds beside the PTYs. A field that is new must
// make sense when an older booster does not give it.
type Handover struct {
	Sessions []heldSession              `json:"sessions"`
	Due      []record                   `json:"due,omitempty"`
	Limits   *agentwork.Limits          `json:"limits,omitempty"`
	Trials   map[session.Kind]heldTrial `json:"trials,omitempty"`
	// NotRestored is that of Host.NotRestored.
	NotRestored string `json:"notRestored,omitempty"`
}

// heldSession is a session with its program: the record, from which any core can
// start it again, and what only a program that runs needs.
type heldSession struct {
	record
	heldAgent
	Screen drawing `json:"screen"`
	Called string  `json:"called,omitempty"`

	DrawnAt   time.Time     `json:"drawnAt,omitzero"`
	Quiet     time.Time     `json:"quiet,omitzero"` // since when a temporary shell runs no command
	Launched  time.Time     `json:"launched,omitzero"`
	Resumed   bool          `json:"resumed,omitempty"`
	Restarted bool          `json:"restarted,omitempty"`
	Talks     bool          `json:"talks,omitempty"`
	Again     bool          `json:"again,omitempty"`
	Stopped   *session.Stop `json:"stopped,omitempty"`
	Restart   *heldRestart  `json:"restart,omitempty"`

	Input heldInput          `json:"input,omitzero"`
	Line  []heldPrompt       `json:"line,omitempty"` // in place of the record's prompts
	Waits session.WaitReason `json:"waits,omitempty"`
	Typed *heldTyped         `json:"typed,omitempty"`
}

type heldAgent struct {
	PID   int                 `json:"pid,omitempty"`        // none when no program runs (see Host.stop)
	State *agentstate.Held    `json:"agentState,omitempty"` // none for a program that is no agent
	Tools agentwork.HeldTools `json:"tools,omitzero"`
	Tasks heldTasks           `json:"tasks,omitzero"`
}

type heldTrial struct {
	Session string `json:"session"`
	Proven  bool   `json:"proven,omitempty"`
}

type heldRestart struct {
	Now   bool               `json:"now,omitempty"`
	Holds session.WaitReason `json:"holds,omitempty"`
}

type heldInput struct {
	BoxSeen  bool      `json:"boxSeen,omitempty"`
	Reported *bool     `json:"reported,omitempty"`
	Left     bool      `json:"left,omitempty"`
	Sent     *uint64   `json:"sent,omitempty"`
	TextAt   time.Time `json:"textAt,omitzero"`
	Aside    *uint64   `json:"aside,omitempty"`
	ExitKey  bool      `json:"exitKey,omitempty"`
}

type heldPrompt struct {
	savedPrompt
	Close bool `json:"close,omitempty"`
	// Finished stands on a close from a booster that ended a session with its work.
	// The session stays until its report was seen now, so that close is dropped.
	Finished json.RawMessage `json:"finished,omitempty"`
}

type heldTyped struct {
	At    time.Time `json:"at"`
	Begun uint64    `json:"begun,omitempty"`
}

type heldTasks struct {
	Count   int   `json:"count,omitempty"`
	Leaders []int `json:"leaders,omitempty"`
}

// holdWait is how long a program may take to accept what is typed into it when
// its session is to be held.
const holdWait = 3 * time.Second

// Beside is what a Handover holds that is no JSON, each by the session's id: the
// PTYs of the programs, which must stay open until the next core has them, and
// the lines above the screens.
type Beside struct {
	PTYs  map[string]*os.File
	Above map[string][]byte
}

// HandOver holds every session and gives them on. The Host does nothing after it.
// The saved list is as at Shutdown, for a core that starts new after all.
func (h *Host) HandOver() (Handover, Beside) {
	h.stopRestarting()
	for !h.allHeld() {
		var all sync.WaitGroup
		for _, s := range h.all() {
			all.Go(s.hold)
		}
		all.Wait()
	}
	h.save()

	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopping = true
	given := Handover{Due: slices.Collect(maps.Values(h.due)), Limits: h.limits.At(time.Now()), Trials: map[session.Kind]heldTrial{}, NotRestored: h.notRestored}
	for kind, t := range h.trials {
		given.Trials[kind] = heldTrial{Session: t.session, Proven: t.proven}
	}
	beside := Beside{PTYs: map[string]*os.File{}, Above: map[string][]byte{}}
	given.Sessions = make([]heldSession, len(h.sessions))
	var all sync.WaitGroup
	for i, s := range slices.Collect(maps.Values(h.sessions)) {
		all.Go(func() { given.Sessions[i] = s.given() })
		if !s.down.Load() {
			beside.PTYs[s.info.ID] = s.pty
		}
	}
	all.Wait()
	for _, s := range given.Sessions {
		beside.Above[s.ID] = s.Screen.above
	}
	return given, beside
}

// allHeld says that no program is left which this Host still serves, and from
// then on no other one starts. A program that ended just then may have made the
// Host start one in its place.
func (h *Host) allHeld() bool {
	h.starts.Lock()
	defer h.starts.Unlock()
	h.given = !slices.ContainsFunc(h.all(), func(s *ptySession) bool { return !s.held.Load() })
	return h.given
}

// hold ends all that this core does with the program: what is being typed is
// typed whole, and the output is read up to one byte. A session whose program has
// just ended goes its usual way first.
func (s *ptySession) hold() {
	if s.held.Load() {
		return
	}
	if !within(holdWait, s.delivery.halt) {
		log.Printf("session %s: its program takes no input, so what is being typed into it is cut off", s.info.ID)
		_ = s.pty.SetWriteDeadline(time.Now()) // where there is none the write ends with this core
	}
	if s.down.Load() {
		s.held.Store(true)
		return
	}
	s.out.stop()
	if !within(holdWait, func() { <-s.quiet }) {
		log.Printf("session %s: its program reads no answer of its terminal, so the answers are left out", s.info.ID)
		s.endAnswers()
		<-s.quiet
	}
	s.mu.Lock()
	leaving := s.leaving
	s.held.Store(!leaving)
	s.mu.Unlock()
	if leaving {
		<-s.left
		return
	}
	within(holdWait, func() {
		_, _ = s.scr.emu.InputPipe().Write([]byte(lastAnswer))
		<-s.answered
		s.writes.Lock() // for good
	})
}

// leaves says that the session's end goes on here; it does not when the session
// is held, since the next core sees the end again.
func (s *ptySession) leaves() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.leaving = !s.held.Load()
	return s.leaving
}

func within(limit time.Duration, do func()) bool {
	done := make(chan struct{})
	go func() {
		defer close(done)
		do()
	}()
	select {
	case <-done:
		return true
	case <-time.After(limit):
		return false
	}
}

// given is the held session for the next core.
func (s *ptySession) given() heldSession {
	g := heldSession{
		record: s.record(), heldAgent: s.agentNow(), Launched: s.launched, Resumed: s.resumed, Restarted: s.restarted,
		Talks: s.talks.Load(), Again: s.again.Load(), Stopped: s.stopped.Load(),
	}
	g.Prompts = nil
	if w := s.wanted.Load(); w != nil {
		g.Restart = &heldRestart{Now: w.now, Holds: w.holds}
	}
	g.Input = s.input.given()
	g.Line, g.Waits, g.Typed = s.delivery.given()
	s.mu.Lock()
	defer s.mu.Unlock()
	g.Called, g.DrawnAt, g.Screen = s.called, s.drawnAt, s.scr.carry()
	if s.expiry != nil {
		g.Quiet = s.expiry.give()
	}
	return g
}

func (s *ptySession) agentNow() (a heldAgent) {
	s.tasks.mu.Lock()
	defer s.tasks.mu.Unlock()
	if s.agent != nil {
		state := s.agent.Held()
		a.State, a.Tools = &state, s.work.Tools()
	}
	if !s.down.Load() {
		a.PID, a.Tasks = s.proc.Pid, heldTasks{Count: s.tasks.count, Leaders: slices.Clone(s.tasks.leaders)}
	}
	return a
}

func (i *input) given() heldInput {
	i.mu.Lock()
	defer i.mu.Unlock()
	return heldInput{BoxSeen: i.boxSeen, Reported: i.reported, Left: i.left, Sent: i.sent, TextAt: i.textAt, Aside: i.aside, ExitKey: i.exitKey}
}

func (i *input) goOn(g heldInput) {
	i.boxSeen, i.reported, i.left, i.sent, i.textAt, i.aside, i.exitKey = g.BoxSeen, g.Reported, g.Left, g.Sent, g.TextAt, g.Aside, g.ExitKey
}

func (d *delivery) given() (line []heldPrompt, waits session.WaitReason, typed *heldTyped) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.waiting {
		line = append(line, heldPrompt{savedPrompt: p.saved(), Close: p.close})
	}
	if d.typed != nil {
		typed = &heldTyped{At: d.typed.at, Begun: d.typed.begun}
	}
	return line, d.reason, typed
}

func (d *delivery) goOn(line []heldPrompt, waits session.WaitReason, typed *heldTyped) {
	for _, p := range line {
		if p.Close && p.Finished != nil {
			continue
		}
		again := p.waiting()
		again.close = p.Close
		d.waiting = append(d.waiting, again)
	}
	d.reason = waits
	if typed != nil {
		d.typed = &typedPrompt{at: typed.At, begun: typed.Begun}
	}
}

// TakeOver goes on with the sessions that another Host gave from this process.
// The core calls it in place of Restore. It gives why a session could not go on:
// its program is left alone then, and ends with its terminal. A session that only the
// saved list has starts again, as at Restore.
func (h *Host) TakeOver(g Handover, beside Beside) ([]session.Info, []error) {
	alone := h.savedAlone(g) // before the first save
	h.mu.Lock()
	h.notRestored = g.NotRestored
	if g.Limits != nil {
		h.limits = h.limits.Join(*g.Limits)
	}
	for _, r := range g.Due {
		h.due[r.ID] = r
	}
	for kind, t := range g.Trials {
		h.trials[kind] = &trial{session: t.Session, proven: t.Proven}
	}
	h.mu.Unlock()

	taken, errs := make([]*ptySession, len(g.Sessions)), make([]error, len(g.Sessions))
	var all sync.WaitGroup
	for i, held := range g.Sessions {
		all.Go(func() {
			held.Screen.above = beside.Above[held.ID]
			if taken[i], errs[i] = h.goOn(held, beside.PTYs[held.ID]); errs[i] != nil {
				errs[i] = fmt.Errorf("session %s (%s in %s): %w", held.ID, held.Kind, held.Dir, errs[i])
			}
		})
	}
	all.Wait()

	var infos []session.Info
	restart := false
	for _, s := range taken {
		if s == nil {
			continue
		}
		h.serve(s)
		infos = append(infos, s.snapshotInfo())
		restart = restart || s.wanted.Load() != nil
	}
	again, faults := h.startAll(alone)
	h.save()
	if restart {
		h.startRestarting()
	}
	go h.adopt(infos)
	errs = append(errs, faults...)
	return slices.Concat(infos, again), slices.DeleteFunc(errs, func(err error) bool { return err == nil })
}

// savedAlone are the sessions of the saved list that nobody gave: those that a new
// version started before it fell in its trial, since the version before gets again what
// it had given.
func (h *Host) savedAlone(g Handover) []record {
	var f stateFile
	if ok, err := jsonfile.Read(h.opts.StateFile, &f); !ok || err != nil || stateForm.Check(h.opts.StateFile, f.Version) != nil {
		return nil
	}
	given := map[string]bool{}
	for _, s := range g.Sessions {
		given[s.ID] = true
	}
	for _, r := range g.Due {
		given[r.ID] = true
	}
	return slices.DeleteFunc(f.Sessions, func(r record) bool { return given[r.ID] })
}

// adopt gives a memory limit to the programs that an older booster started
// without one.
func (h *Host) adopt(infos []session.Info) {
	for _, i := range infos {
		if s, err := h.get(i.ID); err == nil {
			h.opts.Scopes.Adopt(i.ID, s.running)
		}
	}
}

// running are the session's program and all that runs below it, the program
// first; none once it ended.
func (s *ptySession) running() []int {
	if s.hasEnded() {
		return nil
	}
	all, err := processes()
	if err != nil {
		log.Printf("session %s: its programs: %v", s.info.ID, err)
	}
	pids := []int{s.proc.Pid}
	for i := 0; i < len(pids); i++ {
		for _, p := range all {
			if p.parent == pids[i] && !p.ended() {
				pids = append(pids, p.pid)
			}
		}
	}
	return pids
}

// goOn makes the session whose program runs on.
func (h *Host) goOn(g heldSession, pty *os.File) (*ptySession, error) {
	if g.PID != 0 && pty == nil {
		return nil, errors.New("its terminal did not come with it")
	}
	s := h.newSession(g.record, h.opts.Programs[g.Kind], g.State != nil)
	s.launched, s.resumed, s.restarted, s.called, s.drawnAt = g.Launched, g.Resumed, g.Restarted, g.Called, g.DrawnAt
	s.talks.Store(g.Talks)
	s.again.Store(g.Again)
	s.stopped.Store(g.Stopped)
	if g.Restart != nil {
		s.wanted.Store(&wantedRestart{now: g.Restart.Now, holds: g.Restart.Holds})
	}
	if g.State != nil {
		s.agent.GoOn(*g.State)
		s.work = agentwork.GoOn(g.Work, g.Tools)
	}
	s.input.goOn(g.Input)
	s.delivery.goOn(g.Line, g.Waits, g.Typed)
	s.tasks.count, s.tasks.leaders = g.Tasks.Count, g.Tasks.Leaders
	s.scr.take(g.Screen)
	if g.PID == 0 {
		s.ended = true
		s.down.Store(true)
		close(s.done)
		close(s.left)
		return s, nil
	}
	proc, err := os.FindProcess(g.PID)
	if err != nil {
		return nil, err
	}
	if err := s.runs(proc, pty); err != nil {
		return nil, err
	}
	if s.expiry != nil {
		s.expiry.goOn(g.Quiet)
	}
	return s, nil
}

// runs gives the session its program.
func (s *ptySession) runs(proc *os.Process, pty *os.File) (err error) {
	s.proc, s.pty = proc, pty
	s.out, err = newOutput(pty)
	return err
}

// exit waits for the end of the program and gives why it ended as exec.Cmd does.
func (s *ptySession) exit() error {
	state, err := s.proc.Wait()
	if err != nil || state.Success() {
		return err
	}
	return &exec.ExitError{ProcessState: state}
}

// Children are the processes that this one started and nobody waited for, also
// those of the image before it.
func Children() []int {
	all, err := processes()
	if err != nil {
		log.Printf("the children of the core: %v", err)
	}
	var out []int
	for _, p := range all {
		if p.parent == os.Getpid() {
			out = append(out, p.pid)
		}
	}
	return out
}

// WaitForOthers waits for the children that are no program of the Host's, so
// that none stays as a dead process: the image that started them is gone.
func (h *Host) WaitForOthers(children []int) {
	own := map[int]bool{}
	for _, s := range h.all() {
		if !s.down.Load() {
			own[s.proc.Pid] = true
		}
	}
	for _, pid := range children {
		if own[pid] {
			continue
		}
		go func() {
			if p, err := os.FindProcess(pid); err == nil {
				_, _ = p.Wait()
			}
		}()
	}
}
