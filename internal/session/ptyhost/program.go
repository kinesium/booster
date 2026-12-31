package ptyhost

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"slices"
	"strings"

	"github.com/stevetosak/booster/internal/agentstate"
)

// Program is the command line of one session kind. It is data, so a new
// agent, or the Operator's own agent configuration, needs no new code.
type Program struct {
	Argv []string
	// Start follows Argv for a new session of an agent with its own session
	// id, and Resume follows it after a core restart (Start when Resume is
	// empty); "{id}" in them is that id. A program with no Start (a shell)
	// has no id and starts plain again, under a line that says so.
	Start, Resume []string
	// Prompt follows Start when a new session has a first prompt; "{prompt}"
	// in it is that prompt. A program without it takes none.
	Prompt []string
	// FileMark begins an argument that the program reads as a file, so a first
	// prompt that begins with it is typed; "" when there is none.
	FileMark string
	// Env is added to the program's environment.
	Env []string
	// Source is what tells the state of an agent beside its reports.
	Source agentstate.Source
	// Input is what tells whether unsent text stands in an agent's input.
	Input InputSource
	// Aside are the keys that set that text aside until the next prompt is
	// sent, after which the agent puts it back by itself; "" when it cannot.
	Aside string
	// StopSubagents are the keys that stop the agent's background subagents when
	// they are pressed twice; "" when none do.
	StopSubagents string
	// Marks says that the program marks the start and the end of each command
	// (OSC 133), without which no session of it is temporary.
	Marks bool
}

const (
	idArg     = "{id}"
	promptArg = "{prompt}"
)

// maxArgument is how many bytes one argument of a program has at most: Linux
// takes 128 KiB with the zero byte at its end (MAX_ARG_STRLEN), and macOS
// counts only all of them together.
func maxArgument(system string) int {
	if system == "linux" {
		return 128<<10 - 1
	}
	return math.MaxInt
}

// takesFirst reports whether a first prompt may be an argument of limit bytes at most.
func (p Program) takesFirst(prompt string, limit int) bool {
	return len(prompt) <= limit && (p.FileMark == "" || !strings.HasPrefix(prompt, p.FileMark))
}

func (p Program) hasSession() bool { return len(p.Start) > 0 }

// command is the command line of a session whose agent has the session id
// agent; resume picks the Resume arguments, and a new session gets prompt as
// its first prompt.
func (p Program) command(agent string, resume bool, prompt string) []string {
	extra := p.Start
	if resume && len(p.Resume) > 0 {
		extra = p.Resume
	}
	argv := slices.Clone(p.Argv)
	for _, a := range extra {
		argv = append(argv, strings.ReplaceAll(a, idArg, agent))
	}
	if resume || prompt == "" {
		return argv
	}
	for _, a := range p.Prompt {
		argv = append(argv, strings.ReplaceAll(a, promptArg, prompt))
	}
	return argv
}

// newAgentID is a random UUID (version 4), the form Claude Code needs.
func newAgentID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
	h := hex.EncodeToString(b[:])
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// newID is booster's own id of a session.
func newID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
