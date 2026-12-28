package ptyhost

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

// screen keeps what a client needs to show a session it attaches to: the
// emulator's cells, and the state the emulator does not hand out (the terminal
// modes and the title). It is not safe for concurrent use; the session's lock
// guards it.
type screen struct {
	emu  *vt.Emulator
	osc  oscFilter
	open unfinished
	char []byte // the start of a character whose rest did not come yet
	// repeat is how often the last character comes again (see write).
	repeat int
	// above are the lines from before another core took over, drawn; those that
	// came since are the emulator's. There are at most most of both.
	above [][]byte
	most  int
	modes map[modeKey]bool
	order []modeKey // modes in the order the program first set them
	title string
	// onTitle, when set, also gets each new title.
	onTitle func(string)
}

type modeKey struct {
	private bool // a DEC private mode (CSI ? n h), else an ANSI mode (CSI n h)
	n       int
}

// notReplayed are modes the snapshot sets in its own way or leaves out:
// the alternate screen (47, 1047, 1049) and the cursor (25) come from the
// emulator's state; saving the cursor (1048) has no state to restore;
// synchronized output (2026) would hold the client's drawing until the next
// frame ends.
var notReplayed = map[modeKey]bool{
	{true, 47}: true, {true, 1047}: true, {true, 1049}: true,
	{true, 25}: true, {true, 1048}: true, {true, 2026}: true,
}

func newScreen(cols, rows, scrollback int) *screen {
	s := &screen{
		emu:   vt.NewEmulator(cols, rows),
		most:  scrollback,
		modes: map[modeKey]bool{},
	}
	s.emu.SetScrollbackSize(scrollback)
	s.emu.SetCallbacks(vt.Callbacks{
		EnableMode:  func(m ansi.Mode) { s.setMode(m, true) },
		DisableMode: func(m ansi.Mode) { s.setMode(m, false) },
	})
	s.emu.RegisterCsiHandler('b', func(params ansi.Params) bool {
		n, _, _ := params.Param(0, 1)
		s.repeat = min(max(n, 1), s.emu.Width()*s.emu.Height())
		return true
	})
	s.emu.RegisterCsiHandler('J', func(params ansi.Params) bool {
		if n, _, _ := params.Param(0, 0); n == 3 && !s.emu.IsAltScreen() {
			s.above = nil
		}
		return false // the emulator does the rest
	})
	s.osc.onTitle = func(t string) {
		s.title = t
		if s.onTitle != nil {
			s.onTitle(t)
		}
	}
	return s
}

// write feeds the program's output to the emulator, the titles and program
// statuses taken out (see oscFilter). It repeats a character itself where the
// program asks for that (REP), since x/vt v0.1.0 repeats the last one of ASCII:
// the lines that Claude Code draws around its input came out as letters.
func (s *screen) write(p []byte) {
	p = append(s.char, s.osc.filter(p)...)
	whole := cutChar(p)
	s.char = append([]byte(nil), p[whole:]...)
	for rest := p[:whole]; len(rest) > 0; {
		n := s.open.take(rest)
		_, _ = s.emu.Write(rest[:n])
		if s.repeat > 0 {
			_, _ = s.emu.Write(bytes.Repeat(s.open.last, s.repeat))
			s.repeat = 0
		}
		rest = rest[n:]
	}
}

func (s *screen) setMode(m ansi.Mode, on bool) {
	k := modeKey{n: m.Mode()}
	if _, ok := m.(ansi.DECMode); ok {
		k.private = true
	}
	if _, seen := s.modes[k]; !seen {
		s.order = append(s.order, k)
	}
	s.modes[k] = on
}

// bracketedPaste reports whether the program asked for pastes in brackets.
func (s *screen) bracketedPaste() bool { return s.modes[modeKey{true, 2004}] }

// drawing reports whether the program is in the middle of a frame, as it says
// with synchronized output.
func (s *screen) drawing() bool { return s.modes[modeKey{true, 2026}] }

// snapshot renders the scrollback, the screen, the cursor, the modes and the
// title as one ANSI stream. Written into an empty terminal of the same size,
// it scrolls the scrollback lines up into the terminal's own scrollback and
// leaves the screen as the emulator has it.
//
// Known gaps: on the alternate screen the main screen's visible
// lines are lost (the emulator hands out only the active screen); soft
// wraps become hard line ends; the pen (the style of the next character),
// the character sets and the keypad and keyboard protocol modes are not
// restored.
func (s *screen) snapshot() []byte {
	var b strings.Builder
	lines := 0
	writeLine := func(l string) {
		if lines > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(l)
		lines++
	}
	for _, l := range s.before() {
		writeLine(string(l))
	}
	for _, l := range s.emu.Scrollback().Lines() {
		writeLine(l.Render())
	}
	if s.emu.IsAltScreen() {
		// The scrollback belongs to the main screen; the alternate screen
		// starts clear and is drawn below.
		b.WriteString("\x1b[?1049h\x1b[H")
		lines = 0
	}
	for y := range s.emu.Height() {
		writeLine(lineOf(s.emu, y).Render())
	}

	cur := s.emu.CursorPosition()
	fmt.Fprintf(&b, "\x1b[%d;%dH", cur.Y+1, cur.X+1)
	if s.emu.CursorHidden() {
		b.WriteString("\x1b[?25l")
	}
	for _, k := range s.order {
		if notReplayed[k] {
			continue
		}
		b.WriteString(modeSequence(k, s.modes[k]))
	}
	if s.title != "" {
		fmt.Fprintf(&b, "\x1b]2;%s\x07", s.title)
	}
	return []byte(b.String())
}

// before are the lines of above that still have a place.
func (s *screen) before() [][]byte {
	return s.above[max(0, len(s.above)+s.emu.ScrollbackLen()-s.most):]
}

func modeSequence(k modeKey, on bool) string {
	q, f := "", "l"
	if k.private {
		q = "?"
	}
	if on {
		f = "h"
	}
	return fmt.Sprintf("\x1b[%s%d%s", q, k.n, f)
}
