package walk

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	mostWords  = 34
	mostOffer  = 9
	mostBoxes  = 7
	mostLines  = 21
	stripLines = 3
	cardChars  = 28
	lineChars  = 38
	leastTold  = 520
	mostTold   = 860
)

// checker follows the stage through the beats, and says what is wrong in them.
type checker struct {
	d     *draft
	text  func(path string) (string, bool)
	lines map[string][]string
	bad   []string
	words int
}

// faults is what the run is to correct, in words that it understands.
func (d *draft) faults(text func(path string) (string, bool)) []string {
	c := &checker{d: d, text: text, lines: map[string][]string{}}
	if d.scenes[whole] == nil || len(d.scenes[whole].beats) == 0 {
		return []string{`there is no scene "whole" with steps`}
	}
	for _, id := range d.order {
		c.scene(d.scenes[id])
	}
	if c.words < leastTold || c.words > mostTold {
		c.say("all that you say has %d words; 600 to 800 are right", c.words)
	}
	return c.bad
}

func (c *checker) say(format string, args ...any) {
	c.bad = append(c.bad, fmt.Sprintf(format, args...))
}

func (c *checker) scene(s *draftScene) {
	boxes := boxesOf(s)
	for _, b := range s.Boxes {
		if b.In != "" && boxes[b.In] == nil {
			c.say("scene %s: box %s stands in %s, which is no box", s.ID, b.ID, b.In)
		}
		if s.Beside && b.In == "" && b.At[0] > 1 {
			c.say("scene %s: box %s stands in column %d; only 0 and 1 have room beside the code", s.ID, b.ID, b.At[0])
		}
	}
	if len(s.beats) == 0 {
		c.say("scene %s: no steps", s.ID)
	}
	end := c.beats(s, boxes, s.beats, nil, "")
	for _, ch := range s.choices {
		if ch.into != "" {
			if c.d.scenes[ch.into] == nil {
				c.say("scene %s: choice %q goes into %s, and there is no such scene", s.ID, ch.name, ch.into)
			}
			continue
		}
		c.beats(s, boxes, ch.beats, end, fmt.Sprintf(", choice %q,", ch.name))
	}
}

func boxesOf(s *draftScene) map[string]*Box {
	boxes := map[string]*Box{}
	for i := range s.Boxes {
		boxes[s.Boxes[i].ID] = &s.Boxes[i]
	}
	return boxes
}

// show puts a box on the stage with the boxes that hold it.
func show(on map[string]bool, boxes map[string]*Box, id string) {
	for b := boxes[id]; b != nil && !on[b.ID]; b = boxes[b.In] {
		on[b.ID] = true
	}
}

// follow does what a move does to the boxes that show.
func follow(on map[string]bool, boxes map[string]*Box, m Move) {
	switch m.Do {
	case "show":
		for _, id := range m.What {
			show(on, boxes, id)
		}
	case "hide":
		for _, id := range m.What {
			delete(on, id)
			for _, b := range boxes {
				if b.In == id {
					delete(on, b.ID)
				}
			}
		}
	}
}

var codeName = regexp.MustCompile("`|[a-z][A-Z]|\\w_\\w|\\(\\)")
var names = strings.NewReplacer("TypeScript", "", "JavaScript", "", "GitHub", "", "macOS", "")

func (c *checker) beats(s *draftScene, boxes map[string]*Box, beats []Beat, from map[string]bool, label string) map[string]bool {
	on := maps.Clone(from)
	if on == nil {
		on = map[string]bool{}
	}
	for i, b := range beats {
		at := fmt.Sprintf("scene %s%s step %d", s.ID, label, i+1)
		n := len(strings.Fields(b.Say))
		c.words += n
		if n == 0 || n > mostWords {
			c.say("%s: %d words, 30 fit: %s", at, n, b.Say)
		}
		if codeName.MatchString(names.Replace(b.Say)) {
			c.say("%s: a name of code is no speech: %s", at, b.Say)
		}
		if moving, told := movesTake(b.Do), max(float64(n)*0.27, 0.9); moving > told*2 {
			c.say("%s: what moves takes %.1f s, and the words only %.1f s", at, moving, told)
		}
		if n := len(strings.Fields(b.Offer)); n > mostOffer {
			c.say("%s: the offer has %d words, 9 fit: %s", at, n, b.Offer)
		}
		for _, m := range b.Do {
			c.move(at, boxes, on, m)
			follow(on, boxes, m)
		}
		if !on[b.At] {
			c.say("%s: the cursor points at %s, which does not show", at, b.At)
		}
		if touched := strings.TrimSuffix(b.Touch, ".x"); touched != "" && !on[touched] {
			c.say("%s: touch names %s, which does not show", at, touched)
		}
		if outer := outermost(on, boxes); outer > mostBoxes {
			c.say("%s: %d boxes show, 6 fit", at, outer)
		}
		c.code(at, b.Code)
	}
	return on
}

func outermost(on map[string]bool, boxes map[string]*Box) int {
	n := 0
	for id := range on {
		holds := false
		for other := range on {
			holds = holds || boxes[other] != nil && boxes[other].In == id
		}
		if !holds {
			n++
		}
	}
	return n
}

func movesTake(list []Move) float64 {
	t := 0.0
	for _, m := range list {
		switch m.Do {
		case "send":
			t += 0.9 * float64(max(len(m.What)-1, 0))
		case "fill":
			t += 1.1
		case "put":
			t += 0.19 * float64(max(len(m.Lines), 1))
		default:
			t += 0.26
		}
	}
	return t
}

func (c *checker) move(at string, boxes map[string]*Box, on map[string]bool, m Move) {
	if !slices.Contains(moves, m.Do) {
		c.say("%s: no move %q", at, m.Do)
		return
	}
	for _, id := range m.What {
		if boxes[id] == nil {
			c.say("%s: %s names %s, which is no box of this scene", at, m.Do, id)
		}
	}
	if m.Do == "mark" && !slices.Contains(marks, m.As) {
		c.say("%s: no mark %q", at, m.As)
	}
	if m.Do == "wire" || m.Do == "cut" || m.Do == "send" {
		if len(m.What) < 2 {
			c.say("%s: %s needs two boxes", at, m.Do)
		}
		for _, id := range m.What {
			if boxes[id] != nil && !on[id] {
				c.say("%s: %s uses %s, which does not show yet", at, m.Do, id)
			}
		}
	}
	if m.Do == "wire" || m.Do == "send" {
		for i := 1; i < len(m.What); i++ {
			if z := between(boxes, on, m.What[i-1], m.What[i]); z != "" {
				c.say("%s: the arrow from %s to %s runs behind %s; give one of them another place", at, m.What[i-1], m.What[i], z)
			}
		}
	}
	if n := len([]rune(m.Text)); n > cardChars {
		c.say("%s: the card has %d characters, 24 fit: %s", at, n, m.Text)
	}
	for _, l := range m.Lines {
		if n := len([]rune(l)); n > lineChars {
			c.say("%s: a line has %d characters, 34 fit: %s", at, n, l)
		}
	}
}

// between is a box that stands in the way of the arrow from a to b.
func between(boxes map[string]*Box, on map[string]bool, a, b string) string {
	p, q := boxes[a], boxes[b]
	if p == nil || q == nil || p.In != q.In {
		return ""
	}
	for _, id := range slices.Sorted(maps.Keys(on)) {
		o := boxes[id]
		if o == nil || id == a || id == b || o.In != p.In {
			continue
		}
		for k := range 2 {
			if p.At[k] == q.At[k] && q.At[k] == o.At[k] && min(p.At[1-k], q.At[1-k]) < o.At[1-k] && o.At[1-k] < max(p.At[1-k], q.At[1-k]) {
				return id
			}
		}
	}
	return ""
}

func (c *checker) linesOf(path string) []string {
	if had, ok := c.lines[path]; ok {
		return had
	}
	var lines []string
	if t, ok := c.text(path); ok {
		lines = strings.Split(t, "\n")
	}
	c.lines[path] = lines
	return lines
}

func (c *checker) code(at string, code *Code) {
	if code == nil {
		return
	}
	lines := c.linesOf(code.Path)
	switch n := code.To - code.From + 1; {
	case lines == nil:
		c.say("%s: no file %s", at, code.Path)
	case code.From < 1 || code.To < code.From || code.To > len(lines):
		c.say("%s: %s has no lines %d to %d", at, code.Path, code.From, code.To)
	case code.Word != "" && !hasWord(lines[code.From-1:code.To], code.Word):
		c.say("%s: %q does not stand in %s %d to %d", at, code.Word, code.Path, code.From, code.To)
	case code.Show && n > stripLines:
		c.say("%s: %d lines under the picture, 3 fit", at, n)
	case n > mostLines:
		c.say("%s: %d lines of code, at most 12", at, n)
	}
}

func hasWord(lines []string, word string) bool {
	return slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, word) })
}

// mend takes out what cannot be shown, for faults that the run did not correct: the
// page can rely on each box, file and line that a walk names.
func (d *draft) mend(text func(path string) (string, bool)) {
	c := &checker{d: d, text: text, lines: map[string][]string{}}
	for _, id := range d.order {
		s := d.scenes[id]
		s.Boxes = soundBoxes(s.Boxes)
		boxes := boxesOf(s)
		var end map[string]bool
		s.beats, end = c.sound(boxes, s.beats, nil)
		for _, ch := range s.choices {
			ch.beats, _ = c.sound(boxes, ch.beats, end)
		}
	}
}

const mostGrid = 12

func soundBoxes(list []Box) []Box {
	var sound []Box
	for _, b := range list {
		if b.ID == "" || slices.ContainsFunc(sound, func(o Box) bool { return o.ID == b.ID }) {
			continue
		}
		if !slices.Contains(kinds, b.Kind) {
			b.Kind = "part"
		}
		b.At[0], b.At[1] = min(max(b.At[0], 0), mostGrid), min(max(b.At[1], 0), mostGrid)
		sound = append(sound, b)
	}
	in := map[string]string{}
	for _, b := range sound {
		in[b.ID] = b.In
	}
	for i := range sound {
		steps := 0
		for id := sound[i].In; id != ""; id = in[id] {
			if _, known := in[id]; !known || steps > len(sound) {
				sound[i].In, in[sound[i].ID] = "", ""
				break
			}
			steps++
		}
	}
	return sound
}

func (c *checker) sound(boxes map[string]*Box, beats []Beat, from map[string]bool) ([]Beat, map[string]bool) {
	on := maps.Clone(from)
	if on == nil {
		on = map[string]bool{}
	}
	var sound []Beat
	at := ""
	for _, b := range beats {
		if strings.TrimSpace(b.Say) == "" {
			continue
		}
		do := []Move{}
		for _, m := range b.Do {
			if m, ok := soundMove(boxes, on, m); ok {
				do = append(do, m)
				follow(on, boxes, m)
			}
		}
		b.Do = do
		if !on[b.At] {
			b.At = at
		}
		if !on[b.At] {
			b.At = ""
			if shown := slices.Sorted(maps.Keys(on)); len(shown) > 0 {
				b.At = shown[0]
			}
		}
		at = b.At
		if !on[strings.TrimSuffix(b.Touch, ".x")] {
			b.Touch = ""
		}
		b.Code = c.soundCode(b.Code)
		sound = append(sound, b)
	}
	return sound, on
}

func soundMove(boxes map[string]*Box, on map[string]bool, m Move) (Move, bool) {
	needsShown := m.Do == "wire" || m.Do == "cut" || m.Do == "send"
	m.What = slices.DeleteFunc(slices.Clone(m.What), func(id string) bool { return boxes[id] == nil || needsShown && !on[id] })
	switch {
	case !slices.Contains(moves, m.Do), len(m.What) == 0, needsShown && len(m.What) < 2:
		return m, false
	case m.Do == "mark":
		return m, slices.Contains(marks, m.As)
	case m.Do == "fill":
		return m, m.Of > 0 && m.N >= 0 && m.N <= m.Of && boxes[m.What[0]].Kind == "queue"
	}
	return m, true
}

func (c *checker) soundCode(code *Code) *Code {
	if code == nil {
		return nil
	}
	lines := c.linesOf(code.Path)
	if lines == nil || code.From < 1 || code.To < code.From || code.To > len(lines) {
		return nil
	}
	sound := *code
	if !hasWord(lines[code.From-1:code.To], code.Word) {
		sound.Word = ""
	}
	if code.To-code.From >= stripLines {
		sound.Show = false
	}
	return &sound
}
