package ptyhost

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

// drawnFrom is a screen that got the output, whose answers go nowhere.
func drawnFrom(output []byte) *screen {
	s := newScreen(20, 6, 100)
	go drain(s)
	s.write(output)
	return s
}

// carriedFrom is the screen that a core which takes over makes of that one.
func carriedFrom(output []byte) *screen {
	before := drawnFrom(output)
	defer quit(before)
	s := newScreen(20, 6, 100)
	s.take(before.carry())
	go drain(s)
	return s
}

func drain(s *screen) { _, _ = io.Copy(io.Discard, s.emu) }

// quit ends what reads the screen's answers. Without it each screen of a test
// stays, with the 4 MB that the emulator's parser holds.
func quit(screens ...*screen) {
	for _, s := range screens {
		_ = s.emu.InputPipe().(*io.PipeWriter).Close()
	}
}

// tells is what a screen shows, and what it does with output that shows the
// rest of what it keeps. It uses the screen up.
func tells(s *screen) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%q\n", s.snapshot())
	fmt.Fprintf(&b, "in a frame %v, brackets %v\n", s.drawing(), s.bracketedPaste())
	s.write([]byte("ab\r\ncd\x1b8ef"))
	fmt.Fprintf(&b, "%q\n", s.snapshot())
	s.write([]byte("\x1b[?1049l\x1b8gh\n\n\n\n\n\n\nij"))
	fmt.Fprintf(&b, "%q\n", s.snapshot())
	return b.String()
}

// sample has all that a takeover can fall into: characters of several bytes,
// colours, links, a line that is full, margins, titles, strings and frames.
const sample = "plain \x1b[1;31mred ✳ wörld\x1b[0m\r\n" +
	"\x1b]0;✳ a title; with more\x07" +
	strings20 + "x\r\n" +
	"\x1b]8;;https://example.com/a\x1b\\a link\x1b]8;;\x1b\\ \x1b[48;2;10;20;30m on\r\n" +
	"\x1b[?2004h\x1b[?1h\x1b[?2026h\x1b[2;4r\x1b[3;1H\x1b[44mscrolls\n\n\n\x1b[r\x1b[?2026l" +
	"\x1b[2;7H\x1b7\x1b[5;1H\x1b(0qqq\x1b(B\x1bP+q544e\x1b\\\x1b[3 q\x1b[32mmore\r\n1\r\n2\r\n3\r\n4" +
	"\x1b[?1049h\x1b[H\x1b[7mfull ⏺ screen\x1b[m\x1b[3;5r\x1b[5;20H\x1b[33m界!!\x1b7\x1b[?25l" +
	"\x1b[2;2H\x1b]7501;state=working\x07inside ─\x1b[5b┐\x1b[?1049l\x1b[3Jnothing above\r\n\n\n\n"

const strings20 = "12345678901234567890"

// TestCarryAtEachByte gives the screen on after each byte of the output; the
// next one must do with the rest what the first one would have done.
func TestCarryAtEachByte(t *testing.T) {
	for cut := range len(sample) + 1 {
		before, rest := []byte(sample[:cut]), []byte(sample[cut:])
		stays := drawnFrom(before)
		next := carriedFrom(before)
		if a, b := string(stays.snapshot()), string(next.snapshot()); a != b {
			t.Fatalf("after %q\nthe screen is  %q\nand carried is %q", before, a, b)
		}
		stays.write(rest)
		next.write(rest)
		a, b := tells(stays), tells(next)
		quit(stays, next)
		if a != b {
			t.Fatalf("carried after %q\nit goes on as\n%s\nand not as\n%s", before, b, a)
		}
	}
}

// TestCarryOfAnyOutput takes parts of the output in any order. What takes the
// cursor away from the edge moves it once more, so that the fault of x/vt that
// carry does not give on (see use) shows nowhere.
func TestCarryOfAnyOutput(t *testing.T) {
	const moved = "\x1b[C\x1b[D"
	parts := []string{
		"a", "✳", "é", "界", strings20, "\r", "\n", "\b", "\t", "\x1b[m", "\x1b[1m", "\x1b[38;5;200m", "\x1b[41m",
		"\x1b[H", "\x1b[3;3H", "\x1b[6;20H", "\x1b[2;5r", "\x1b[r", "\x1b7", "\x1b8" + moved, "\x1bM", "\x1bD",
		"\x1b[2J", "\x1b[K", "\x1b[2L" + moved, "\x1b[2M" + moved, "\x1b[3P", "\x1b[4@", "\x1b[?25l", "\x1b[?25h",
		"\x1b[?1049h", "\x1b[?1049l" + moved, "\x1b[?7l", "\x1b[?7h", "\x1b(0", "\x1b(B", "\x1b[?2026h", "\x1b[?2026l", "\x1b[2 q",
		"\x1b]2;t\x07", "\x1b]8;id=1;https://example.com\x1b\\", "\x1b]8;;\x1b\\", "\x1bP1;2q\x1b\\", "\x1b[?6h", "\x1b[?6l", "\x1b[3b", "\x1b[3J",
	}
	const shards = 8
	for shard := range uint64(shards) {
		t.Run(fmt.Sprint(shard), func(t *testing.T) {
			t.Parallel()
			for seed := shard; seed < *carrySeeds; seed += shards {
				r := rand.New(rand.NewPCG(seed, 1))
				var all []byte
				for range 3 + r.IntN(40) {
					all = append(all, parts[r.IntN(len(parts))]...)
				}
				cut := r.IntN(len(all) + 1)
				stays, next := drawnFrom(all[:cut]), carriedFrom(all[:cut])
				stays.write(all[cut:])
				next.write(all[cut:])
				a, b := tells(stays), tells(next)
				quit(stays, next)
				if a != b {
					t.Fatalf("seed %d: %q, carried, then %q\nit goes on as\n%s\nand not as\n%s", seed, all[:cut], all[cut:], b, a)
				}
			}
		})
	}
}

// carrySeeds is how many outputs TestCarryOfAnyOutput makes; a change of carry
// is worth more of them: go test -run AnyOutput -args -carry-seeds 40000.
var carrySeeds = flag.Uint64("carry-seeds", 2000, "how many random outputs to carry")

func TestCarryOfALongScrollback(t *testing.T) {
	line := []byte("\x1b[32m" + strings.Repeat("a word ", 12) + "\x1b[0m and \x1b[1mmore\x1b[0m of it\r\n")
	s := newScreen(120, 36, 10000)
	s.write(bytes.Repeat(line, 10036))
	s.emu.Resize(90, 30)
	above := s.emu.Scrollback().Lines()[0].Render()
	from := time.Now()
	out := s.carry()
	gave := time.Since(from)
	next := newScreen(90, 30, 10000)
	next.take(out)
	t.Logf("given in %v and taken in %v", gave, time.Since(from)-gave)
	next.write([]byte("\x1b[30;1H" + strings.Repeat("new\r\n", 100)))
	lines := strings.Split(string(next.drawnAbove()), "\n")
	if len(lines) != 10001 || lines[0] != above || lines[9998] != "new" {
		t.Errorf("%d lines above the screen, from %q to %q, want %q first", len(lines), lines[0], lines[9998], above)
	}
}

func TestACharacterThatRepeats(t *testing.T) {
	s := newScreen(10, 2, 10)
	s.write([]byte("a─\x1b[3"))
	s.write([]byte("b┐\x1b[1mb\x1b[bc"))
	if got := lineOf(s.emu, 0).String(); got != "a────┐bbc" {
		t.Errorf("the line is %q", got)
	}
}
