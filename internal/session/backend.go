// Package session defines what booster's core needs from a session host: it
// owns each agent's terminal, keeps its screen while no window shows it, and
// takes input and Action prompts. The PTY host (package ptyhost) is the first
// Backend; tmux may become a second one.
package session

import (
	"cmp"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/oneline"
)

// Kind names a program the core may start. A client names a kind, never a
// command line, so a page cannot make the core run an arbitrary program.
type Kind string

const (
	KindClaude Kind = "claude"
	KindPi     Kind = "pi"
	KindCastro Kind = "castro"
	KindShell  Kind = "shell"
)

// Spec is what a client asks for when it creates a session.
type Spec struct {
	Kind Kind `json:"kind"`
	// Dir is none for a conversation, which gets a folder of its own.
	Dir  string `json:"dir"`
	Size Size   `json:"size"`
	// Prompt is the first prompt of a new agent. The host does not keep it,
	// so an agent resumed after a core restart does not get it again; that of a
	// conversation, a tab of the Desk and a thread it keeps until the agent takes it.
	Prompt string `json:"prompt,omitempty"`
	// Signature is what stands below the first prompt and says who sent it, which only
	// the core writes. A folder or a name that comes from the prompt leaves it out.
	Signature string `json:"-"`
	// Words says that the Operator typed the first prompt in the window, so the first
	// turn is theirs. No request can say it of itself.
	Words bool `json:"-"`
	// KalfaAgent names the kalfa Agent the session works for and KalfaRole
	// its role; the program gets both in its environment, also after a core
	// restart. Only an agent takes them. A conversation has the role alone.
	KalfaAgent string `json:"kalfaAgent,omitempty"`
	KalfaRole  string `json:"kalfaRole,omitempty"`
	// StartedBy is the id of the session whose program asks for this one;
	// none when the Operator does, from the window or outside booster.
	StartedBy string `json:"startedBy,omitempty"`
	// Start is the key of a start of booster's own (package ownstart), as the program
	// that asks for the session got it.
	Start string `json:"start,omitempty"`
	// Temporary asks for a shell that ends by itself some time after its last
	// command finished. It needs a shell that marks its commands (OSC 133).
	Temporary bool `json:"temporary,omitempty"`
	// Desk asks for a tab of the Desk in a folder that the Operator chose.
	Desk bool `json:"desk,omitempty"`
}

// Size is a terminal size in cells.
type Size struct {
	Cols uint16 `json:"cols"`
	Rows uint16 `json:"rows"`
}

// Info describes one live session.
type Info struct {
	ID    string `json:"id"`
	Kind  Kind   `json:"kind"`
	Dir   string `json:"dir"`
	Agent string `json:"agent,omitempty"` // the agent's own session id
	Name  string `json:"name,omitempty"`  // what the Operator named it
	Title string `json:"title"`           // what the program calls itself, an agent's without its state glyph
	// WorkName is what booster calls an agent's session by the work that it does
	// now (see package naming); none while booster has no name for it.
	WorkName  string `json:"workName,omitempty"`
	WorkTitle string `json:"workTitle,omitempty"`
	// ShortID is what kalfa calls the work of a worker, an orchestrator or a
	// request session by, as m3e3. No Backend knows it and nothing keeps it: the
	// feed and the core's list of the sessions add it. It is no key, since two
	// sessions can have the same one.
	ShortID string `json:"shortId,omitempty"`
	// Brief says in two sentences what an agent's work is for and where it
	// stands (see package brief); nil while booster has none.
	Brief   *Brief    `json:"brief,omitempty"`
	Size    Size      `json:"size"`
	Started time.Time `json:"started"`
	Clients int       `json:"clients"`
	// KalfaAgent and KalfaRole are the kalfa Agent and role the session was
	// started with (see Spec); `agent` already holds the agent's session id.
	KalfaAgent string `json:"kalfaAgent,omitempty"`
	KalfaRole  string `json:"kalfaRole,omitempty"`
	KalfaPlace string `json:"kalfaPlace,omitempty"`
	// StartedBy is the session that started this one (see Spec), which may
	// have ended since; none for one the Operator started.
	StartedBy string `json:"startedBy,omitempty"`
	// Status is what the agent does; nil for a program that is no agent.
	Status *agentstate.Status `json:"status,omitempty"`
	// Shown is what the Operator is shown of it; nil with no Status. Whoever
	// types prompts, ends sessions or waits for an agent goes by the Status.
	Shown *agentstate.Shown `json:"shown,omitempty"`
	// Usage is the agent's model, effort and context; nil until it reports
	// them.
	Usage *agentwork.Usage `json:"usage,omitempty"`
	// Tool is the tool the agent runs now, or asks about; nil when its turn
	// ended, and between two tools.
	Tool *agentwork.Tool `json:"tool,omitempty"`
	// Subagents are the agent's running subagents and the last ones that
	// ended, the first started first.
	Subagents []agentwork.Subagent `json:"subagents,omitempty"`
	// FilesWritten counts the files the agent wrote; Backend.Files has them.
	FilesWritten int `json:"filesWritten,omitempty"`
	// LastWrite is when the agent wrote a file last, so that a second write of
	// the same file is a change too; none before the first.
	LastWrite time.Time `json:"lastWrite,omitzero"`
	// Waiting are the prompts that wait for the agent's next turn; nil when
	// none does. In the Info of a session that ended they are the ones it
	// never got.
	Waiting *Waiting `json:"waiting,omitempty"`
	// Restart is why the restart that was asked for has not come yet (see
	// Backend.RestartAgents); "" when none is due.
	Restart WaitReason `json:"restart,omitempty"`
	// Over is the end of the work that the session was started for (see package
	// over); nil while that goes on. No Backend knows it of a live session: the feed
	// and the core's list of the sessions add it. In the Info of a session that ended
	// it is why Backend.End ended it.
	Over *Over `json:"over,omitempty"`
	// Proposes is the offer of a new thread that stands in this one.
	Proposes *Proposal `json:"proposes,omitempty"`
	// Owner is the session that this one asks in place of the Operator (see package
	// owners); nil for one that asks the Operator. It is added as Over is.
	Owner *Owner `json:"owner,omitempty"`
	// Temporary tells a shell that ends by itself after its last command (see
	// Spec).
	Temporary bool `json:"temporary,omitempty"`
	// Stopped says that the agent's program ended and the session keeps its
	// place, for the Operator to bring it back or to close it; nil while the
	// program runs.
	Stopped *Stop `json:"stopped,omitempty"`
	// First is how the first prompt of a conversation, a tab of the Desk or a thread
	// starts, until its agent takes it.
	First string `json:"first,omitempty"`
	Tab   int    `json:"tab,omitempty"`
	// Desk tells a tab of the Desk in a folder that the Operator chose.
	Desk bool `json:"desk,omitempty"`
}

// Proposal is an offer of a new thread for the last words in one, which open another
// subject.
type Proposal struct {
	Name string    `json:"name"`
	At   time.Time `json:"at"`
}

// Brief is what a session is about, for whoever rests on its row.
type Brief struct {
	Task   string `json:"task,omitempty"`   // what the work is for
	Status string `json:"status,omitempty"` // where it stands
	Now    string `json:"now,omitempty"`    // what goes on, in at most five words; none once another turn began
	State  string `json:"state,omitempty"`  // of the agent as it was written: works, waits or idle
	// At is the moment that it speaks of: what the session did later it does not
	// know.
	At time.Time `json:"at"`
}

// Stop is the end of an agent's program in a session that keeps its place.
type Stop struct {
	At time.Time `json:"at"`
	// Why is why it did not start again; none where it only ended.
	Why    string `json:"why,omitempty"`
	Asleep bool   `json:"asleep,omitempty"`
}

func (i Info) IsConversation() bool { return i.KalfaRole == kalfa.RoleConversation }

// IsThread says that the Operator talks with a kalfa Agent in the session.
func (i Info) IsThread() bool { return i.KalfaAgent != "" && i.KalfaRole == kalfa.RoleMain }

func (i Info) IsThreadOf(agent string) bool { return i.IsThread() && i.KalfaAgent == agent }

// HasOwnWork says that the session was started for one piece of work, a Task or a
// request, which has an end.
func (i Info) HasOwnWork() bool {
	switch i.KalfaRole {
	case kalfa.RoleWorker, kalfa.RoleOrchestrator, kalfa.RoleRequest:
		return true
	}
	return false
}

// ProjectDir is the folder by which a session belongs to a Project; none for a tab
// of the Desk, which stands there alone also in a Project's checkout.
func (i Info) ProjectDir() string {
	if i.Desk {
		return ""
	}
	return i.Dir
}

func (i Info) IsAsleep() bool { return i.Stopped != nil && i.Stopped.Asleep }

// Called is the name of a session: the Operator's, else that of its work, else
// the program's title; "" where it has none.
func (i Info) Called() string { return cmp.Or(i.Name, i.WorkName, i.Title) }

// Label names a session as its tab does: what it is called, else its kind.
func (i Info) Label() string { return cmp.Or(i.Called(), string(i.Kind)) }

type Owner struct {
	Session  string `json:"session"`
	Question string `json:"question,omitempty"` // that waits for its answer
}

// Over is the end of a session's work: its Task was closed, whatever the answer to
// the Done when, or its request ended.
type Over struct {
	At time.Time `json:"at"`
	// Task or Thread is the id of that work in kalfa.
	Task   string `json:"task,omitempty"`
	Thread string `json:"thread,omitempty"`
	Text   string `json:"text,omitempty"` // what came of it, on one line
	// Holds is what the Operator left in the session that keeps it from its end.
	Holds WaitReason `json:"holds,omitempty"`
}

const (
	maxWorkID   = 200
	maxOverText = 300
)

func (o Over) Clean() (Over, error) {
	o.Task, o.Thread, o.Text = oneline.Of(o.Task, maxWorkID), oneline.Of(o.Thread, maxWorkID), oneline.Of(o.Text, maxOverText)
	switch {
	case (o.Task == "") == (o.Thread == ""):
		return Over{}, fmt.Errorf("%w: it names a Task or a request, and one of them", ErrBadOver)
	case o.Task != "" && o.Text == "":
		return Over{}, fmt.Errorf("%w: it has no text", ErrBadOver)
	}
	return o, nil
}

// Waiting are the prompts that wait in a session (see Prompt.WhenIdle).
type Waiting struct {
	Count int `json:"count"`
	// Reason is why the first one waits now.
	Reason WaitReason `json:"reason"`
	// First is how the first one's text starts, on one line.
	First string `json:"first"`
	// Keys are those of the prompts that have one (see Prompt.Key).
	Keys []string `json:"-"`
}

// WaitReason is why a prompt waits.
type WaitReason string

const (
	WaitTurn     WaitReason = "turn"     // the agent works, or it did not take the prompt before
	WaitQuestion WaitReason = "question" // the agent asks the Operator
	WaitDraft    WaitReason = "draft"    // text that is not sent stands in the agent's input
	WaitPanel    WaitReason = "panel"    // a menu or another panel is in the place of the input
	WaitQuiet    WaitReason = "quiet"    // the agent or the Operator did something a moment ago
	// WaitQueue is only why a Prompt that is IfReady was refused: other prompts,
	// or a close, wait before it.
	WaitQueue WaitReason = "queue"
	// WaitAsleep is only why a Prompt that is IfReady was refused.
	WaitAsleep WaitReason = "asleep"
	WaitPause  WaitReason = "pause" // the Operator paused all work

	// These hold only a restart, which would end what they name.
	WaitBackground WaitReason = "background" // background tasks run on after the turn
	WaitWakeup     WaitReason = "wakeup"     // the agent planned to wake itself
	WaitTrial      WaitReason = "trial"      // the first session on this harness has to come back before the others follow
	WaitProgram    WaitReason = "program"    // the harness is not found now
)

// RestartStep is what a restart of one agent's session waits for now; Holds is
// "" when nothing would be lost.
type RestartStep struct {
	Session string     `json:"session"`
	Kind    Kind       `json:"kind"`
	Holds   WaitReason `json:"holds,omitempty"`
}

// Attachment is one client's view of a session: the screen as it is now, then
// every byte the program writes after it, with no gap and no overlap.
type Attachment interface {
	// Snapshot is the screen, the scrollback and the terminal modes as one
	// ANSI stream, to write into an empty terminal of Size.
	Snapshot() []byte
	// Size is the terminal size the snapshot was made for.
	Size() Size
	// Output carries the program's output after the snapshot. It is closed
	// when the session ends or when the client reads too slowly; Err tells
	// which.
	Output() <-chan []byte
	// Err is nil while Output is open.
	Err() error
	// Detach stops the output. It is safe to call more than once.
	Detach()
}

// Backend is a session host.
type Backend interface {
	Create(Spec) (Info, error)
	List() []Info
	Attach(id string) (Attachment, error)
	// Write sends a client's input (keys, pastes, terminal replies) to the
	// program.
	Write(id string, input []byte) error
	Resize(id string, size Size) error
	// Interrupt ends the turn of the session's agent, and does nothing where none runs.
	Interrupt(id string) error
	// Prompt delivers an Action prompt to the agent as if the Operator had
	// pasted it: at once, or as the agent's next turn (see Prompt).
	Prompt(id string, p Prompt) (Delivery, error)
	// Withdraw takes the prompt with that key off the line of the session, and
	// reports whether it still waited there: one that was typed is the agent's.
	Withdraw(id, key string) (bool, error)
	// DeliverNow types the first prompt that waits in the session now, as a
	// Prompt that is not WhenIdle, but not into a question or a menu
	// (ErrNoInput).
	DeliverNow(id string) error
	// ReportDraft takes the agent's word on whether text that is not sent
	// stands in its input.
	ReportDraft(id string, draft bool) error
	// Report takes what the session's agent says about itself.
	Report(id string, r agentstate.Report) error
	// DropQuestion says that what the session's agent asks in its last text
	// needs no answer; ErrNoQuestion when it asks nothing there.
	DropQuestion(id string) error
	Settle(id string, answered time.Time) error
	// ReportWork takes what the session's agent says of its work.
	ReportWork(id string, r agentwork.Report) error
	// Files are the files the session's agent wrote, the first written first.
	Files(id string) ([]agentwork.File, error)
	// Commands are the commands that run in a session's shell, read now: the
	// one in the foreground first, then its jobs in the background and its
	// stopped ones. A shell at its prompt has none; an error says that the
	// host cannot tell.
	Commands(id string) ([]Command, error)
	// Limits are the account's usage limits as the agents last reported them;
	// nil when none did.
	Limits() *agentwork.Limits
	// Rename names the session (see CleanName); an empty name takes the
	// name away.
	Rename(id, name string) error
	Arrange(tabs []string)
	// Close ends the session's program.
	Close(id string) error
	// BringBack starts the agent of a session again in its conversation, with
	// the session's id, Agent, role and starter: one that keeps its place, or one
	// that left the list, by what is known of it. A session that runs stays as it
	// is.
	BringBack(was Info) (Info, error)
	// Sleep ends the program of a conversation, which keeps its place until the
	// next prompt starts it again; ErrAwake while something would be lost.
	Sleep(id string) error
	// CloseWhenIdle ends the session's program once its agent's turn has
	// ended, no background task runs and no unsent text stands in its input,
	// after the prompts that wait in it (see Prompt's WhenIdle); at once for a
	// program that is no agent or an agent that is ready now. Delivery.Queued
	// says it waits. The next core does not know of a close that waits.
	CloseWhenIdle(id string) (Delivery, error)
	// End ends a session whose work is over, now or not at all: it gives what
	// CloseWhenIdle would wait for, and "" once the session has ended.
	End(id string, why Over) (WaitReason, error)
	// Rest is Sleep for a session whose work is over.
	Rest(id string) error
	// RestartSteps are the agents' sessions, the first started first, with what
	// holds a restart of each now.
	RestartSteps() []RestartStep
	// RestartAgents starts the program of each agent's session again, in its
	// conversation: each once nothing holds it, or with now at once, whatever
	// ends with it. For each kind one session goes first, and when that one does
	// not come back the others are left as they are. A session that does not come
	// back stays in the list and waits for the Operator, whose Enter in it tries
	// again. Shells are left alone.
	RestartAgents(now bool)
	// KeepAgents takes back the restarts that have not come yet.
	KeepAgents()
	// Shutdown ends every session.
	Shutdown()
}

// maxName is how many characters a session's name may have.
const maxName = 80

// CleanName makes one printable line of at most maxName characters.
func CleanName(name string) string {
	name = strings.Join(strings.FieldsFunc(name, func(r rune) bool { return unicode.IsSpace(r) || !unicode.IsPrint(r) }), " ")
	if r := []rune(name); len(r) > maxName {
		name = strings.TrimSpace(string(r[:maxName]))
	}
	return name
}

// Command is a command that runs in a shell.
type Command struct {
	// Line is its command line, on one line and cut when it is long; none
	// when the system does not give it.
	Line  string       `json:"line,omitempty"`
	State CommandState `json:"state"`
}

// CommandState is how a command runs in its shell.
type CommandState string

const (
	CommandForeground CommandState = "foreground"
	CommandBackground CommandState = "background"
	CommandStopped    CommandState = "stopped"
)

// Prompt is an Action prompt for a session's program.
type Prompt struct {
	Text string `json:"text"`
	// Submit presses Enter after the text.
	Submit bool `json:"submit"`
	// WhenIdle makes the prompt the agent's next turn: it waits while the
	// agent works or asks the Operator, while text that is not sent stands in
	// its input, and while it is not yet quiet, and each prompt that waits
	// follows only once the agent took the one before. A program that is no
	// agent takes it at once.
	//
	// A prompt that is not WhenIdle and that is submitted never takes the
	// unsent text with it: that text is set aside and the agent gives it back
	// after the Enter; when that cannot be done, ErrDraft refuses the prompt.
	// One that is not submitted joins the text.
	WhenIdle bool `json:"whenIdle,omitempty"`
	// IfReady types the prompt only when a WhenIdle one would be typed at
	// once; else it is dropped, and Delivery.NotReady says why. It needs no
	// WhenIdle beside it, but a core from before IfReady types a prompt without
	// WhenIdle whatever the agent does, so a client sends both.
	IfReady bool `json:"ifReady,omitempty"`
	// KeepOpen takes back a close that waits for the agent's turn to end (see
	// Backend.CloseWhenIdle), which a prompt after it would never outlive: the
	// prompt is more work for a session whose work was called done.
	KeepOpen bool `json:"keepOpen,omitempty"`
	// Key names a prompt of the core's own, which only an agent takes. It is as
	// WhenIdle, but it always goes through the line, where the next core finds it
	// too: so it can be taken back until it is typed (Backend.Withdraw), and the
	// host tells when it is. No client gives one.
	Key string `json:"-"`
	// Operator says that the Operator sends it, so it passes a pause of all work.
	// The core sets it from who asks; no client can.
	Operator bool `json:"-"`
	// Answers is the question that the Operator answers with it: the agent gets it
	// only while it asks just that (ErrOtherQuestion).
	Answers agentstate.Question `json:"-"`
	// Words says that the Operator typed it in the window as their next words, so the
	// turn that it begins is theirs, as one from the terminal.
	Words bool `json:"-"`
	// From is the id of the session whose program sends it, as that program says.
	From string `json:"from,omitempty"`
}

// Delivery is what became of a prompt.
type Delivery struct {
	// Queued says the prompt waits for the agent's next turn. The next core
	// keeps it; a program that ends first never gets it (see Info.Waiting).
	Queued bool `json:"queued"`
	// NotReady is why a prompt that is IfReady was neither typed nor kept.
	NotReady WaitReason `json:"notReady,omitempty"`
}

var (
	ErrNoSession   = errors.New("no such session")
	ErrUnknownKind = errors.New("unknown session kind")
	// ErrNoPrompt refuses a first prompt for a program that takes none.
	ErrNoPrompt = errors.New("this kind of session takes no first prompt")
	// ErrQueueFull refuses a prompt to a session that has too many waiting.
	ErrQueueFull = errors.New("too many prompts wait for this session")
	// ErrStopping refuses a prompt once the host shuts down: the next core would
	// not know of it.
	ErrStopping = errors.New("booster's core stops now")
	// ErrNoneWaits says that no prompt waits in the session.
	ErrNoneWaits = errors.New("no prompt waits in this session")
	// ErrNoQuestion says that the agent's last text asks nothing.
	ErrNoQuestion    = errors.New("this session's agent asks nothing in its last text")
	ErrOtherQuestion = errors.New("the agent does not ask this any more, so it did not get your answer")
	// ErrDraft refuses a prompt that would submit the Operator's unsent text.
	ErrDraft = errors.New("the session holds text that is not sent, and it cannot be set aside: send it or clear it first")
	// ErrNoInput refuses a prompt that would answer a question or a menu.
	ErrNoInput = errors.New("the session shows a question or a menu and no input: answer it or close it first")
	// ErrNotTemporary refuses a temporary session for a program that is no shell,
	// or for a shell that does not mark its commands.
	ErrNotTemporary = errors.New("this session cannot be temporary")
	// ErrBadAgent refuses a kalfa Agent or role that is malformed, or one
	// for a program that is no agent.
	ErrBadAgent        = errors.New("bad kalfa Agent")
	ErrBadConversation = errors.New("bad conversation")
	ErrBadTab          = errors.New("bad tab of the Desk")
	ErrBadThread       = errors.New("bad thread")
	ErrAwake           = errors.New("the session cannot sleep now")
	// ErrBadOver refuses an Over that says nothing, or one of a session that has no
	// work of its own.
	ErrBadOver = errors.New("bad end of the work")
	// ErrBadReport refuses a report that is malformed or from no agent.
	ErrBadReport = errors.New("bad agent report")
	// ErrEnded closes an Attachment whose program ended.
	ErrEnded = errors.New("the session ended")
	// ErrTooSlow closes an Attachment that did not keep up with the output;
	// the client attaches again and gets a fresh snapshot.
	ErrTooSlow = errors.New("the client did not keep up with the output")
)
