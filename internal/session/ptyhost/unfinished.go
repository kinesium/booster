package ptyhost

import "unicode/utf8"

// unfinished follows the program's output as far as the emulator has begun an
// escape sequence and not ended it. Such a start shows nowhere on the screen, so
// a core that takes over needs its bytes, or the rest of it would print as text.
type unfinished struct {
	state seqState
	buf   []byte // the sequence so far
	last  []byte // the last character outside a sequence
}

type seqState int

const (
	seqNone seqState = iota
	seqEsc           // after ESC
	seqCSI           // inside ESC [ …
	seqText          // inside a string: ESC P, X, ^ or _ (an OSC is the oscFilter's)
	seqEnd           // after an ESC inside such a string: its end, or another sequence
)

// maxUnfinished bounds the bytes kept of one sequence; a longer one, such as a
// picture, is given on without them.
const maxUnfinished = 64 * 1024

const (
	esc = 0x1b
	can = 0x18 // it ends any sequence
	sub = 0x1a // and so does this
)

// take follows p up to the first sequence in it that repeats a character (see
// screen.write), and says how much that is.
func (u *unfinished) take(p []byte) int {
	for i, b := range p {
		switch {
		case u.state != seqNone || b == esc:
			repeats := u.state == seqCSI && b == 'b'
			u.next(b)
			if repeats {
				return i + 1
			}
		case utf8.RuneStart(b) && b >= ' ':
			u.last = append(u.last[:0], b)
		case b >= utf8.RuneSelf:
			u.last = append(u.last, b)
		}
	}
	return len(p)
}

func (u *unfinished) next(b byte) {
	next := u.state
	switch {
	case b == esc && u.state == seqText:
		next = seqEnd
	case b == esc:
		next, u.buf = seqEsc, u.buf[:0]
	case b == can, b == sub:
		next = seqNone
	case u.state == seqText:
	case b < 0x20:
		return // the emulator has done what a control inside a sequence says
	case u.state == seqCSI:
		if b >= 0x40 && b <= 0x7e {
			next = seqNone
		}
	case b == '[':
		next = seqCSI
	case b == 'P', b == 'X', b == '^', b == '_':
		next = seqText
	case b > 0x2f: // below are more of the same, as in ESC ( B
		next = seqNone
	}
	u.state = next
	switch {
	case next == seqNone:
		u.buf = u.buf[:0]
	case len(u.buf) < maxUnfinished:
		u.buf = append(u.buf, b)
	}
}

// bytes are what the emulator got of the sequence it is in; none outside one.
func (u *unfinished) bytes() []byte {
	if len(u.buf) >= maxUnfinished {
		return nil
	}
	return u.buf
}

// cutChar is where p ends without the UTF-8 character that it has only the
// start of.
func cutChar(p []byte) int {
	for i := len(p) - 1; i >= 0 && i > len(p)-utf8.UTFMax; i-- {
		if utf8.RuneStart(p[i]) {
			if !utf8.FullRune(p[i:]) {
				return i
			}
			break
		}
	}
	return len(p)
}
