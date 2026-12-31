// Package ptyhost is a session.Backend on PTYs: each session is a program on
// its own PTY whose output also feeds a terminal emulator (charmbracelet/x/vt),
// so a client that attaches later gets the screen as it is. The programs end
// with the core, so the host keeps the session list in a file and the next
// core starts each session again, its agent resumed. A thread of a kalfa Agent
// stays in that list until the Operator closes it, also while its program is
// down (see DueThreads).
package ptyhost

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/creack/pty"

	"github.com/stevetosak/booster/internal/agents"
	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/priority"
	"github.com/stevetosak/booster/internal/realpath"
	"github.com/stevetosak/booster/internal/scope"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/shellenv"
)

const hangup = syscall.SIGHUP

// Options configure a Host.
type Options struct {
	// Programs maps each kind to the program it starts.
	Programs map[session.Kind]Program
	// Env is the base environment of every program; identity variables are
	// removed from it (see childEnv).
	Env []string
	// Socket is the core's Unix socket, for the agents' reports; "" when the
	// agents cannot report.
	Socket string
	// Scrollback is how many lines a new session keeps above its screen;
	// nil, or a value of 0 or less, for 10,000.
	Scrollback func() int
	// StateFile keeps the session list for the next core; "" keeps none.
	StateFile string
	// OnChange, when set, runs after List may have changed, except for a
	// session's size and clients. It must not block or call the Host.
	OnChange func()
	// OnEnd, when set, runs after a session left the list because its
	// program ended, with whether Close ended it; not during Shutdown. It
	// must not block, and it may call the Host. info.Waiting are the prompts
	// the agent never got, and info.Over is why End ended it.
	OnEnd func(info session.Info, closed bool)
	// OnPrompt, when set, runs after the agent of a session said that a prompt
	// began its turn; not when the end of a background task did. It must not
	// block, and it may call the Host.
	OnPrompt func(id string)
	// OnReport, when set, runs after the agent of a session reported, with
	// whether a prompt that the Operator typed began its turn. It must not block,
	// and it may call the Host.
	OnReport func(id string, r agentstate.Report, own bool)
	// OnTyped, when set, runs after a prompt with a key was typed into the
	// session that it waited in (see session.Prompt.Key). It must not block or
	// call the Host.
	OnTyped func(id, key string)
	// OnStaleAnswer, when set, runs after an answer of the Operator's that waited was
	// dropped, since the agent does not ask that any more. It must not block or call
	// the Host.
	OnStaleAnswer func(info session.Info, answer string)
	// Paused, when set, reports whether the Operator paused all work: then what
	// others than the Operator send waits. Passes, when set, runs before a prompt
	// of the Operator's is typed, and at an Enter of theirs. Neither may block or call the Host.
	Paused func() bool
	Passes func(id string)
	// ConversationFolder makes the folder of a new conversation from its first
	// prompt; nil for a host that starts none.
	ConversationFolder func(prompt string) (string, error)
	// Scopes puts the programs of each session into a group of their own with a
	// memory limit; nil for none.
	Scopes *scope.Scopes
	// TaskClosed reports whether the kalfa Task of a session is known to be
	// closed; nil for never. It may read git, and may not call the Host.
	TaskClosed func(session.Info) bool

	// TemporaryAfter is how long a temporary shell stays with no command that
	// runs; 0 takes the const of that name.
	TemporaryAfter time.Duration

	// timing paces the prompts that wait for an agent's next turn; the zero
	// value takes defaultTiming. Only the tests change it.
	timing deliveryTiming
	// maxArgument is how many bytes of a first prompt the system takes as an
	// argument of the program; 0 for its own limit.
	maxArgument int
	// tasksPoll is how often the background tasks of an idle agent are looked
	// at; 0 takes the const of that name. Only the tests change it.
	tasksPoll time.Duration
}

// Host is the PTY session host.
type Host struct {
	opts Options

	mu         sync.Mutex
	sessions   map[string]*ptySession
	due        map[string]record // by the session's id, see DueThreads
	limits     agentwork.Limits
	stopping   bool // Shutdown runs: the saved list stays for the next core
	restarting bool // restartRound runs until no restart is due
	trials     map[session.Kind]*trial
	// notRestored is what NotRestored gives.
	notRestored string

	starts sync.RWMutex // held for reading while a program starts
	given  bool         // HandOver has given every session on; starts guards it

	returns sync.Mutex // held while BringBack looks for a session and starts it

	rounds          sync.Mutex // held during a round of restarts, and taken before every other lock
	restartsStopped bool       // guarded by rounds

	told atomic.Bool // a change of an agent's work is to be told (see workChanged)
}

// workSettle is how long the changes of the agents' work gather before
// OnChange hears of them: a working agent changes its context with each
// answer, and no one needs each of them at once.
const workSettle = time.Second

// resumeGrace is how soon after a resume an agent that ends with an error is
// taken as one that could not resume. Claude Code ends at once when its
// session id has no conversation, as when no message was sent before the
// restart; the host then starts it new with the same id.
const resumeGrace = 10 * time.Second

var _ session.Backend = (*Host)(nil)

func New(opts Options) *Host {
	if opts.OnChange == nil {
		opts.OnChange = func() {}
	}
	if opts.OnEnd == nil {
		opts.OnEnd = func(session.Info, bool) {}
	}
	if opts.TaskClosed == nil {
		opts.TaskClosed = func(session.Info) bool { return false }
	}
	if opts.maxArgument == 0 {
		opts.maxArgument = maxArgument(runtime.GOOS)
	}
	if opts.timing == (deliveryTiming{}) {
		opts.timing = defaultTiming
	}
	if opts.tasksPoll == 0 {
		opts.tasksPoll = tasksPoll
	}
	return &Host{opts: opts, sessions: map[string]*ptySession{}, due: map[string]record{}, trials: map[session.Kind]*trial{}}
}

var defaultSize = session.Size{Cols: 120, Rows: 36}

// defaultScrollback is how many lines a session keeps when the Options name none.
const defaultScrollback = 10000

// scrollback is how many lines a session that starts now keeps.
func (h *Host) scrollback() int {
	if h.opts.Scrollback != nil {
		if n := h.opts.Scrollback(); n > 0 {
			return n
		}
	}
	return defaultScrollback
}

func (h *Host) Create(spec session.Spec) (session.Info, error) {
	if spec.Size.Cols == 0 || spec.Size.Rows == 0 {
		spec.Size = defaultSize
	}
	prog, known := h.opts.Programs[spec.Kind]
	if known && spec.Prompt != "" && len(prog.Prompt) == 0 {
		return session.Info{}, fmt.Errorf("%w: %s", session.ErrNoPrompt, spec.Kind)
	}
	if known && spec.Temporary && !prog.Marks {
		return session.Info{}, prog.notTemporary(spec.Kind)
	}
	if spec.KalfaAgent != "" || spec.KalfaRole != "" {
		if known && !prog.hasSession() {
			return session.Info{}, fmt.Errorf("%w: %s runs no agent", session.ErrBadAgent, spec.Kind)
		}
		if err := kalfa.CheckAgent(spec.KalfaAgent, spec.KalfaRole); err != nil {
			return session.Info{}, fmt.Errorf("%w: %v", session.ErrBadAgent, err)
		}
	}
	r := record{
		ID:         newID(),
		Kind:       spec.Kind,
		Dir:        spec.Dir,
		Size:       spec.Size,
		Started:    time.Now(),
		KalfaAgent: spec.KalfaAgent,
		KalfaRole:  spec.KalfaRole,
		StartedBy:  spec.StartedBy,
		Temporary:  spec.Temporary,
	}
	if prog.hasSession() {
		r.Agent = newAgentID()
	}
	isConversation := known && spec.KalfaRole == kalfa.RoleConversation
	switch {
	case spec.Desk:
		if err := checkTab(spec); err != nil {
			return session.Info{}, err
		}
		r.Desk, r.First, r.Signature = true, spec.Prompt, spec.Signature
	case isConversation:
		dir, err := h.conversationFolder(spec)
		if err != nil {
			return session.Info{}, err
		}
		r.Dir, r.KalfaPlace, r.First, r.Signature = dir, kalfa.PlaceShared, spec.Prompt, spec.Signature
	case r.info().IsThread():
		r.First, r.Signature = spec.Prompt, spec.Signature
	}
	info, err := h.start(r, launch{prompt: spec.Prompt + spec.Signature, words: spec.Words})
	switch {
	case err == nil:
		h.save()
	case isConversation:
		_ = os.Remove(r.Dir)
	}
	return info, err
}

// Restore starts each session of the list the last core saved again, with
// the same id and its agent resumed; a conversation that sleeps sleeps on. A session that cannot start leaves the
// list, but for a thread (see DueThreads); Restore returns why. A list that
// cannot be read is kept beside its file (see NotRestored). The core calls it
// once, holding its lock, before any Create.
func (h *Host) Restore() ([]session.Info, []error) {
	saved, err := h.load()
	if err != nil {
		return nil, []error{err}
	}
	if saved.Limits != nil {
		h.mu.Lock()
		h.limits = h.limits.Join(*saved.Limits)
		h.mu.Unlock()
	}
	started, errs := h.startAll(saved.Sessions)
	h.save()
	return started, errs
}

// startAll starts saved sessions again, and gives why one could not start.
func (h *Host) startAll(saved []record) (started []session.Info, errs []error) {
	for _, r := range saved {
		if h.staysAsleep(r) {
			started = append(started, h.layDown(r))
			continue
		}
		info, err := h.start(r, launch{resume: true})
		if err != nil {
			errs = append(errs, fmt.Errorf("session %s (%s in %s): %w", r.ID, r.Kind, r.Dir, err))
			h.mu.Lock()
			h.setDue(r)
			h.mu.Unlock()
			continue
		}
		started = append(started, info)
	}
	return started, errs
}

// launch is how the program of a session starts: new, with its first prompt
// when it has one, or with its agent resumed.
type launch struct {
	resume bool
	prompt string
	words  bool // the Operator typed the prompt (see session.Spec)
	// restarted says that it takes the place of a program that a restart ended,
	// talks that the conversation of that one had a prompt, and line is what
	// waited in it.
	restarted bool
	talks     bool
	line      []waitingPrompt
}

// start runs the program of a session.
func (h *Host) start(r record, how launch) (session.Info, error) {
	h.starts.RLock()
	defer h.starts.RUnlock()
	if h.given {
		return session.Info{}, session.ErrStopping
	}
	prog, ok := h.opts.Programs[r.Kind]
	if !ok || len(prog.Argv) == 0 {
		return session.Info{}, fmt.Errorf("%w: %q", session.ErrUnknownKind, r.Kind)
	}
	if st, err := os.Stat(r.Dir); err != nil || !st.IsDir() {
		return session.Info{}, fmt.Errorf("the folder %q does not exist", r.Dir)
	}
	// The real path, as git names a worktree, so a session in a linked folder
	// belongs to the worktree behind it.
	r.Dir = realpath.Or(r.Dir)
	if r.First != "" {
		how.resume, how.prompt = false, r.First+r.Signature
	}
	held := how.prompt != "" && r.StartedBy != "" && h.paused()
	if how.prompt != "" && r.StartedBy == "" {
		h.passes(r.ID)
	}
	if held || !prog.takesFirst(how.prompt, h.opts.maxArgument) {
		how.line = append([]waitingPrompt{{text: how.prompt, submit: true, words: how.words}}, how.line...)
		how.prompt, r.First, r.Signature = "", "", ""
	}
	argv := prog.command(r.Agent, how.resume, how.prompt)
	cmd := exec.Command(argv[0], argv[1:]...)
	if prog.hasSession() {
		priority.Lower(cmd) // an agent's program; a shell is the Operator's
	}
	cmd.Dir = r.Dir
	extra := append(slices.Clone(prog.Env), agents.EnvSession+"="+r.ID, agents.EnvSocket+"="+h.opts.Socket)
	cmd.Env = childEnv(shellenv.Current(h.opts.Env), append(extra, kalfa.AgentEnv(r.KalfaAgent, r.KalfaRole, r.KalfaPlace)...)...)
	var f *os.File
	err := h.opts.Scopes.Start(r.ID, cmd, func() (err error) {
		f, err = pty.StartWithSize(cmd, &pty.Winsize{Cols: r.Size.Cols, Rows: r.Size.Rows})
		return err
	})
	if errors.Is(err, exec.ErrNotFound) {
		return session.Info{}, fmt.Errorf("%s is not installed, or your shell does not find it; “Set up booster” says how to get it", argv[0])
	}
	if err != nil {
		return session.Info{}, fmt.Errorf("start %s: %w", argv[0], err)
	}

	r.Temporary = r.Temporary && prog.Marks
	s := h.newSession(r, prog, prog.hasSession())
	if err := s.runs(cmd.Process, f); err != nil {
		_ = f.Close() // the program ends with its terminal
		return session.Info{}, err
	}
	s.resumed, s.launched, s.restarted = how.resume, time.Now(), how.restarted
	s.talks.Store(how.talks || how.prompt != "" || how.resume && !how.restarted)
	s.delivery.restore(r.Prompts)
	s.delivery.waiting = append(s.delivery.waiting, how.line...)
	if how.resume && !prog.hasSession() {
		s.scr.write(restartNotice(time.Now()))
	}
	if s.agent != nil {
		s.agent.SetQuestion(r.Question)
		if how.prompt != "" && !how.words {
			s.agent.Typed()
		}
		s.work = agentwork.NewLog(r.Work)
	}
	h.serve(s)
	h.opts.OnChange()
	return s.snapshotInfo(), nil
}

// newSession makes a session that has no program yet.
func (h *Host) newSession(r record, prog Program, isAgent bool) *ptySession {
	s := &ptySession{
		info:     r.info(),
		first:    r.First,
		signed:   r.Signature,
		scr:      newScreen(int(r.Size.Cols), int(r.Size.Rows), h.scrollback()),
		clients:  map[*attachment]struct{}{},
		done:     make(chan struct{}),
		left:     make(chan struct{}),
		quiet:    make(chan struct{}),
		answered: make(chan struct{}),
		input:    input{source: prog.Input},
		aside:    prog.Aside,
		stopSubs: prog.StopSubagents,
		delivery: delivery{timing: h.opts.timing, changed: h.queueChanged, paused: h.paused, passes: func() { h.passes(r.ID) }},
		tasks:    tasks{poll: h.opts.tasksPoll},
		scopes:   h.opts.Scopes,
	}
	if h.opts.OnTyped != nil {
		s.delivery.told = func(key string) { h.opts.OnTyped(r.ID, key) }
	}
	if h.opts.OnStaleAnswer != nil {
		s.delivery.stale = func(answer string) { h.opts.OnStaleAnswer(s.snapshotInfo(), answer) }
	}
	if r.Temporary {
		s.expiry = newExpiry(cmp.Or(h.opts.TemporaryAfter, TemporaryAfter), s.closeQuiet)
		s.scr.osc.onCommand = s.expiry.heard
	}
	if isAgent {
		s.agent = agentstate.NewTracker(prog.Source, h.opts.OnChange)
	}
	return s
}

// serve puts the session on the list and begins to read its program and to type
// what waits.
func (h *Host) serve(s *ptySession) {
	if s.agent != nil {
		s.scr.osc.onProgram = s.agent.Program
	}
	s.scr.onTitle = func(title string) {
		s.called = cmp.Or(agentstate.Label(title), s.called) // under the session's lock, as each write to the screen
		if s.agent != nil {
			before := s.agent.Unanswered()
			s.agent.Title(title)
			if s.agent.Unanswered() != before {
				go h.save() // it takes the session's lock
			}
		}
		h.opts.OnChange()
	}
	h.mu.Lock()
	h.sessions[s.info.ID] = s
	delete(h.due, s.info.ID)
	h.mu.Unlock()
	if s.down.Load() {
		return
	}
	s.startDelivering()
	s.startFollowingTasks()
	go s.answerQueries()
	go s.readOutput(func(exitErr error) { h.ended(s, exitErr) })
}

// queueChanged tells of a change in the prompts that wait in a session. The
// next core gets the line as it is now, also after a crash.
func (h *Host) queueChanged(queue bool) {
	h.opts.OnChange()
	if queue {
		h.save()
	}
}

// restartNotice is the first line on the screen of a program that a new core
// started plain again: it has no conversation to resume, so what ran in it
// and its scrollback are gone, and the line says why.
func restartNotice(now time.Time) []byte {
	return fmt.Appendf(nil, "\x1b[2mbooster's core started again on %s; what ran here has ended.\x1b[0m\r\n", now.Format("2 Jan at 15:04"))
}

// ended takes a session whose program ended off the list, unless it keeps its
// place for the Operator to bring it back (see keepsPlace); during Shutdown
// save keeps the file as it was. An agent that could not resume starts new
// with the same ids, in the same place in the list; a client attached to the
// failed resume sees it end and attaches again. Close marks a session
// closed, so a closed agent never starts new, and OnEnd tells which. The
// prompts that wait go to the agent started new, or to OnEnd.
func (h *Host) ended(s *ptySession, exitErr error) {
	info := s.lastInfo()
	h.mu.Lock()
	current := h.sessions[info.ID] == s
	h.mu.Unlock()
	if !current {
		return
	}
	if h.cameBack(s, exitErr) || h.keepsPlace(s, exitErr) {
		return
	}
	h.mu.Lock()
	if h.sessions[info.ID] == s {
		delete(h.sessions, info.ID)
		if !s.closed.Load() {
			r := s.record()
			r.Prompts = nil // OnEnd tells that they are not delivered
			h.setDue(r)
		}
	}
	stopping := h.stopping
	h.mu.Unlock()
	defer h.opts.OnChange() // a look at the list also finds what OnEnd keeps
	h.save()
	if stopping {
		return // the next core has the prompts that wait
	}
	if info.Waiting != nil {
		log.Printf("session %s: the program ended; %d waiting prompt(s) not delivered", info.ID, info.Waiting.Count)
	}
	h.opts.OnEnd(info, s.closed.Load())
}

// setDue keeps a thread as due; h.mu is held.
func (h *Host) setDue(r record) {
	if r.info().IsThread() {
		h.due[r.ID] = r
	}
}

// DueThreads are the threads that are to start again, the first started first: the
// Operator did not close them, and their program ended by itself with no
// conversation to go on with, or did not start with this core. List has the
// running ones only, but the saved list has these too, so a core that stops
// meanwhile loses none. One goes when it starts, or with DropThread.
func (h *Host) DueThreads() []session.Info {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]session.Info, 0, len(h.due))
	for _, r := range h.due {
		out = append(out, r.info())
	}
	slices.SortFunc(out, func(a, b session.Info) int { return a.Started.Compare(b.Started) })
	return out
}

// StartDue starts a due thread again as the same session, in the folder and with the
// size of was. Its agent starts new where it has no conversation to resume.
func (h *Host) StartDue(was session.Info) (session.Info, error) {
	h.returns.Lock()
	defer h.returns.Unlock()
	h.mu.Lock()
	r, isDue := h.due[was.ID]
	h.mu.Unlock()
	if !isDue {
		return session.Info{}, fmt.Errorf("%w: %q is not due", session.ErrNoSession, was.ID)
	}
	r.Dir = was.Dir
	if was.Size.Cols > 0 && was.Size.Rows > 0 {
		r.Size = was.Size
	}
	info, err := h.start(r, launch{resume: true})
	if err == nil {
		h.save()
	}
	return info, err
}

// DropThread takes a due thread off the saved list.
func (h *Host) DropThread(id string) {
	h.mu.Lock()
	delete(h.due, id)
	h.mu.Unlock()
	h.save()
}

func (h *Host) List() []session.Info {
	all := h.all()
	out := make([]session.Info, 0, len(all))
	for _, s := range all {
		out = append(out, s.snapshotInfo())
	}
	slices.SortFunc(out, func(a, b session.Info) int { return a.Started.Compare(b.Started) })
	return out
}

func (h *Host) Attach(id string) (session.Attachment, error) {
	s, err := h.get(id)
	if err != nil {
		return nil, err
	}
	return s.attach()
}

func (h *Host) Write(id string, input []byte) error {
	return h.on(id, func(s *ptySession) error {
		if s.agent == nil {
			return s.write(input)
		}
		// Not between a prompt of the core's and its Enter.
		s.delivery.typing.Lock()
		defer s.delivery.typing.Unlock()
		switch {
		case s.delivery.moved.Load():
			return errMoved
		case s.down.Load():
			if agentstate.Submits(input) {
				h.tryAgain(s)
			}
			return nil
		}
		s.input.typed(input, s.agent.Activity(), time.Now())
		before := s.agent.Unanswered()
		if agentstate.Submits(input) {
			h.passes(id)
		}
		s.agent.Input(input)
		if s.agent.Unanswered() != before {
			h.save()
		}
		return s.write(input)
	})
}

func (h *Host) paused() bool { return h.opts.Paused != nil && h.opts.Paused() }

func (h *Host) passes(id string) {
	if h.opts.Passes != nil {
		h.opts.Passes(id)
	}
}

func (h *Host) Interrupt(id string) error {
	return h.on(id, func(s *ptySession) error {
		if s.agent == nil {
			return fmt.Errorf("%w: session %s runs no agent", session.ErrNoPrompt, id)
		}
		s.delivery.typing.Lock()
		defer s.delivery.typing.Unlock()
		if err := s.delivery.takes(); err != nil {
			return err
		}
		if s.down.Load() || s.agent.Activity().Status.State != agentstate.Working {
			return nil
		}
		interrupt := []byte{esc}
		s.agent.Input(interrupt)
		return s.write(interrupt)
	})
}

const betweenStops = 400 * time.Millisecond

func (h *Host) StopSubagents(id string) error {
	return h.on(id, func(s *ptySession) error {
		if s.agent == nil || s.stopSubs == "" {
			return nil
		}
		s.delivery.typing.Lock()
		defer s.delivery.typing.Unlock()
		if err := s.delivery.takes(); err != nil {
			return err
		}
		if s.down.Load() || s.agent.Activity().Status.State == agentstate.Waiting {
			return nil
		}
		if err := s.write([]byte(s.stopSubs)); err != nil {
			return err
		}
		time.Sleep(betweenStops)
		return s.write([]byte(s.stopSubs))
	})
}

func (h *Host) Resize(id string, size session.Size) error {
	if size.Cols == 0 || size.Rows == 0 {
		return fmt.Errorf("size %dx%d is empty", size.Cols, size.Rows)
	}
	s, err := h.get(id)
	if err != nil {
		return err
	}
	return s.resize(size)
}

func (h *Host) Prompt(id string, p session.Prompt) (d session.Delivery, err error) {
	err = h.on(id, func(s *ptySession) (err error) {
		d, err = h.deliver(s, p)
		return err
	})
	return d, err
}

func (h *Host) Withdraw(id, key string) (found bool, err error) {
	err = h.on(id, func(s *ptySession) (err error) {
		found, err = s.withdraw(key)
		return err
	})
	return found, err
}

func (h *Host) DeliverNow(id string) error { return h.on(id, (*ptySession).deliverNow) }

func (h *Host) ReportDraft(id string, draft bool) error {
	s, err := h.get(id)
	if err != nil {
		return err
	}
	if s.agent == nil {
		return fmt.Errorf("%w: session %s is no agent", session.ErrBadReport, id)
	}
	s.input.report(draft)
	return nil
}

// Report takes what the session's agent says about itself. An agent that
// began another conversation has another session id, which the next core
// resumes.
func (h *Host) Report(id string, r agentstate.Report) error {
	s, err := h.get(id)
	if err != nil {
		return err
	}
	if err := r.Check(); err != nil {
		return fmt.Errorf("%w: %v", session.ErrBadReport, err)
	}
	if s.agent == nil {
		return fmt.Errorf("%w: session %s is no agent", session.ErrBadReport, id)
	}
	before := s.agent.Unanswered()
	own := s.report(r)
	if r.Event == agentstate.Prompted {
		s.talks.Store(true)
	}
	if r.Event == agentstate.Prompted && s.tookFirst() || s.agent.Unanswered() != before {
		h.save() // the next core shows it
	}
	if h.opts.OnReport != nil {
		h.opts.OnReport(id, r, own)
	}
	if r.Event == agentstate.Prompted && !r.Woken && h.opts.OnPrompt != nil {
		h.opts.OnPrompt(id)
	}
	if r.Agent != "" && s.setAgentID(r.Agent) {
		log.Printf("session %s: the agent's session id is now %s", id, r.Agent)
		if r.Event == agentstate.Started {
			s.talks.Store(false) // no prompt came in it yet
		}
		h.opts.OnChange()
		h.save()
	}
	return nil
}

func (h *Host) DropQuestion(id string) error {
	s, err := h.get(id)
	if err != nil {
		return err
	}
	if s.agent == nil || s.agent.Question() == (agentstate.Question{}) {
		return session.ErrNoQuestion
	}
	s.agent.SetQuestion(agentstate.Question{})
	h.save()
	return nil
}

func (h *Host) Settle(id string, answered time.Time) error {
	s, err := h.get(id)
	if err != nil {
		return err
	}
	if s.agent == nil {
		return session.ErrNoQuestion
	}
	if s.agent.Settle(answered) {
		h.save()
	}
	return nil
}

func (h *Host) AskAgain(id string, q agentstate.Question) error {
	s, err := h.get(id)
	if err != nil {
		return err
	}
	if s.agent == nil {
		return session.ErrNoQuestion
	}
	s.agent.SetQuestion(q)
	h.save()
	return nil
}

func (h *Host) ReportWork(id string, r agentwork.Report) error {
	s, err := h.get(id)
	if err != nil {
		return err
	}
	if err := r.Check(); err != nil {
		return fmt.Errorf("%w: %v", session.ErrBadReport, err)
	}
	if s.work == nil {
		return fmt.Errorf("%w: session %s is no agent", session.ErrBadReport, id)
	}
	changed := s.work.Report(r)
	if r.Limits != nil {
		h.mu.Lock()
		joined := h.limits.Join(*r.Limits)
		changed = changed || joined != h.limits
		h.limits = joined
		h.mu.Unlock()
	}
	if changed {
		h.workChanged()
	}
	return nil
}

// workChanged runs OnChange within workSettle. The work is saved only with
// the session list and at Shutdown, so a core that crashes loses the last of
// it.
func (h *Host) workChanged() {
	if h.told.CompareAndSwap(false, true) {
		time.AfterFunc(workSettle, func() {
			h.told.Store(false)
			h.opts.OnChange()
		})
	}
}

func (h *Host) Files(id string) ([]agentwork.File, error) {
	s, err := h.get(id)
	if err != nil || s.work == nil {
		return nil, err
	}
	return s.work.Files(), nil
}

func (h *Host) Commands(id string) ([]session.Command, error) {
	s, err := h.get(id)
	if err != nil {
		return nil, err
	}
	return s.commands()
}

func (h *Host) Limits() *agentwork.Limits {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.limits.At(time.Now())
}

func (h *Host) Rename(id, name string) error {
	s, err := h.get(id)
	if err != nil {
		return err
	}
	s.rename(session.CleanName(name))
	h.opts.OnChange()
	h.save()
	return nil
}

func (h *Host) Arrange(tabs []string) {
	for i, id := range tabs {
		if s, err := h.get(id); err == nil {
			s.setTab(i + 1)
		}
	}
	h.opts.OnChange()
	h.save()
}

// SetWorkName gives a session the name of its work, "" to take it away, with the
// whole title where the name is a short form of it; the next core has both too.
// The Operator's name stays before it (see session.Info.Called).
func (h *Host) SetWorkName(id, name, title string) {
	s, err := h.get(id)
	if err != nil || !s.setWorkName(session.CleanName(name), title) {
		return // it ended a moment ago, or has the name
	}
	h.opts.OnChange()
	h.save()
}

// SetBrief gives a session what it is about, nil to take that away; the next
// core has it too. It says false for a session that has ended.
func (h *Host) SetBrief(id string, b *session.Brief) bool {
	s, err := h.get(id)
	if err != nil {
		return false
	}
	s.setBrief(b)
	h.opts.OnChange()
	h.save()
	return true
}

func (h *Host) Close(id string) error {
	return h.on(id, func(s *ptySession) error {
		if s.down.Load() {
			return h.dismiss(s)
		}
		if err := s.close(); err != nil {
			return err
		}
		if s.delivery.moved.Load() {
			return errMoved
		}
		return nil
	})
}

func (h *Host) CloseWhenIdle(id string) (d session.Delivery, err error) {
	err = h.on(id, func(s *ptySession) (err error) {
		if s.down.Load() && s.queued() == 0 {
			return h.dismiss(s)
		}
		d, err = s.closeWhenIdle()
		return err
	})
	return d, err
}

// Shutdown ends every session and keeps the saved list for the next core. The
// lines of prompts stop first: one that was typed after the save would be typed
// again by the next core. After HandOver there is none left to end.
func (h *Host) Shutdown() {
	h.starts.RLock()
	given := h.given
	h.starts.RUnlock()
	if given {
		return
	}
	h.stopRestarting()
	for _, s := range h.all() {
		s.delivery.halt()
	}
	h.save() // also the agents' work since the last change of the list
	h.mu.Lock()
	h.stopping = true
	h.mu.Unlock()
	all := h.all()
	var wg sync.WaitGroup
	for _, s := range all {
		wg.Go(func() { _ = s.close() })
	}
	wg.Wait()
}

// all are the sessions at this moment, in no order.
func (h *Host) all() []*ptySession {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.AppendSeq(make([]*ptySession, 0, len(h.sessions)), maps.Values(h.sessions))
}

func (h *Host) get(id string) (*ptySession, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s, ok := h.sessions[id]
	if !ok {
		return nil, fmt.Errorf("%w: %q", session.ErrNoSession, id)
	}
	return s, nil
}
