package ptyhost

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

// drawing is a whole screen for a core that takes over, as output that draws it:
// ANSI is a form that every version of booster reads. A client gets less of it
// (see snapshot), since the program draws on without knowing that a client came;
// it must not notice either that another core reads it, so this also has what
// shows only in what the program writes next.
type drawing struct {
	// Above are the lines above the screen, and Wide is how many cells hold the
	// longest of them: a line keeps its length when the screen gets smaller.
	Above  [][]byte `json:"above,omitempty"`
	Wide   int      `json:"wide,omitempty"`
	Screen []byte   `json:"screen"`
}

// carried is what a screen keeps beside its cells.
type carried struct {
	at          uv.Position
	pastEdge    bool   // the next character goes to the next line
	last        string // the cell under the cursor then, drawn
	pen         string
	drawsLines  bool // the characters are those of line drawing
	margins     uv.Rectangle
	hidden      bool
	style       int         // of the cursor, as DECSCUSR has it
	saved       uv.Position // what ESC 8 gives back
	savedPen    string
	savedHidden bool
}

const (
	mainScreen = "\x1b[?1047l"
	altScreen  = "\x1b[?1047h"
	noPen      = "\x1b[m\x1b]8;;\x1b\\"
	letters    = "\x1b(B"
	lineSet    = "\x1b(0"
)

// carry gives the screen for a new one of the same size. It uses the screen up:
// some of what the emulator knows shows only in what it does with more output.
//
// Known gaps: the tab stops, the colours that a program gave the terminal, and
// which of the character sets is the one for line drawing.
func (s *screen) carry() drawing {
	modes, order := maps.Clone(s.modes), slices.Clone(s.order)
	rest := slices.Concat(s.char, s.open.bytes(), s.osc.held())
	_, _ = s.emu.Write([]byte{can}) // what follows is no part of an open sequence

	var d drawing
	if sb := s.emu.Scrollback(); sb != nil {
		for _, l := range slices.Clone(sb.Lines()) { // use can scroll
			d.Above, d.Wide = append(d.Above, []byte(l.Render())), max(d.Wide, len(l)+1)
		}
	}
	// The one that shows is drawn last: only one of them can wait at the edge.
	here, there := altScreen, mainScreen
	if !s.emu.IsAltScreen() {
		here, there = there, here
	}
	width, height := s.emu.Width(), s.emu.Height()
	shown, how := s.drawn(), s.use()
	_, _ = s.emu.WriteString(there)
	var b strings.Builder
	b.WriteString(there + noPen + "\x1b[H" + s.drawn())
	s.use().write(&b, width, height)
	b.WriteString(here + noPen + letters + "\x1b[H" + shown)
	how.write(&b, width, height)
	for _, k := range order {
		if !byState[k] {
			b.WriteString(modeSequence(k, modes[k]))
		}
	}
	if s.title != "" {
		fmt.Fprintf(&b, "\x1b]2;%s\x07", s.title)
	}
	b.Write(rest)
	d.Screen = []byte(b.String())
	return d
}

// page is how many lines above the screen are drawn at once.
const page = 100

// take makes a new screen the one that another core gave. The lines above it are
// drawn on a sheet and laid there: to scroll each of them through the screen
// takes seven times as long, and the program waits.
func (s *screen) take(d drawing) {
	// What the emulator answers to it was answered before.
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		buf := make([]byte, 4096)
		for {
			if n, err := s.emu.Read(buf); err != nil || string(buf[:n]) == lastAnswer {
				return
			}
		}
	}()
	defer func() {
		_, _ = s.emu.InputPipe().Write([]byte(lastAnswer))
		<-drained
	}()

	sheet := vt.NewEmulator(max(d.Wide, 1), page)
	for lines := range slices.Chunk(d.Above, page) {
		_, _ = sheet.WriteString("\x1b[H\x1b[J")
		for y, l := range lines {
			_, _ = fmt.Fprintf(sheet, "\x1b[%d;1H%s", y+1, l)
		}
		for y := range lines {
			s.emu.Scrollback().Push(lineOf(sheet, y))
		}
	}
	s.write(d.Screen)
}

// byState are the modes that carry gives by the state they made: the alternate
// screen, and the cursor, shown and saved.
var byState = map[modeKey]bool{
	{true, 47}: true, {true, 1047}: true, {true, 1049}: true, {true, 25}: true, {true, 1048}: true,
}

// drawn is what the active screen shows, line by line.
func (s *screen) drawn() string {
	lines := make([]string, s.emu.Height())
	for y := range lines {
		lines[y] = lineOf(s.emu, y).Render()
	}
	return strings.Join(lines, "\r\n")
}

func lineOf(emu *vt.Emulator, y int) uv.Line {
	l := make(uv.Line, emu.Width())
	for x := range l {
		if c := emu.CellAt(x, y); c != nil {
			l[x] = *c
		}
	}
	return l
}

// use finds what the active screen keeps beside its cells, by using it.
func (s *screen) use() carried {
	c := carried{at: s.emu.CursorPosition(), hidden: s.emu.CursorHidden()}
	style, blink := s.emu.CursorStyle()
	c.style = 2*int(style) + 1
	if !blink {
		c.style++
	}

	edge := s.emu.Width() - 1
	if c.at.X == edge {
		c.last = lineOf(s.emu, c.at.Y)[edge:].Render()
	} else {
		// x/vt v0.1.0 lets a cursor that ESC 8 or a deleted line took away from
		// the edge still wrap; a terminal does not.
		_, _ = s.emu.WriteString("\x1b[?6l" + cursorTo(c.at))
	}
	_, _ = s.emu.WriteString("q")
	drew := c.at
	if after := s.emu.CursorPosition(); c.at.X == edge && after.X != edge {
		c.pastEdge, drew = true, uv.Pos(0, after.Y)
	}
	if cell := s.emu.CellAt(drew.X, drew.Y); cell != nil {
		c.pen, c.drawsLines = penOf(cell), cell.Content != "q"
	}

	// With the origin mode on, the corners are those of the margins.
	_, _ = s.emu.WriteString("\x1b[?6h\x1b[H")
	c.margins.Min = s.emu.CursorPosition()
	_, _ = s.emu.WriteString("\x1b[9999;9999H")
	c.margins.Max = s.emu.CursorPosition().Add(uv.Pos(1, 1))

	_, _ = s.emu.WriteString("\x1b[?6l\x1b8")
	c.saved, c.savedHidden = s.emu.CursorPosition(), s.emu.CursorHidden()
	_, _ = s.emu.WriteString("\x1b[Hq")
	if cell := s.emu.CellAt(0, 0); cell != nil {
		c.savedPen = penOf(cell)
	}
	return c
}

// penOf is the output that makes a pen draw as the cell was drawn.
func penOf(c *uv.Cell) string {
	pen := noPen
	if !c.Style.IsZero() {
		pen += c.Style.String()
	}
	if !c.Link.IsZero() {
		pen += ansi.SetHyperlink(c.Link.URL, c.Link.Params)
	}
	return pen
}

func cursorTo(p uv.Position) string { return fmt.Sprintf("\x1b[%d;%dH", p.Y+1, p.X+1) }

// write gives what makes another screen, with the same cells on it, keep the
// same. The program's modes come after it, since they change how it is taken.
func (c carried) write(b *strings.Builder, width, height int) {
	hide := func(hidden bool) { b.WriteString(modeSequence(modeKey{true, 25}, !hidden)) }

	if c.margins.Min.Y > 0 || c.margins.Max.Y < height {
		b.WriteString(ansi.SetTopBottomMargins(c.margins.Min.Y+1, c.margins.Max.Y))
	}
	if c.margins.Min.X > 0 || c.margins.Max.X < width {
		b.WriteString("\x1b[?69h" + ansi.SetLeftRightMargins(c.margins.Min.X+1, c.margins.Max.X) + "\x1b[?69l")
	}
	b.WriteString(cursorTo(c.saved))
	b.WriteString(c.savedPen)
	hide(c.savedHidden)
	b.WriteString("\x1b7")
	b.WriteString(cursorTo(c.at))
	if c.pastEdge {
		b.WriteString(noPen + cmp.Or(c.last, " "))
	}
	b.WriteString(c.pen)
	if c.drawsLines {
		b.WriteString(lineSet)
	}
	fmt.Fprintf(b, "\x1b[%d q", c.style)
	hide(c.hidden)
}
