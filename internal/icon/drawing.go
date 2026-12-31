// Package icon has the icon that an agent draws for its Project: the check of the
// drawing, its picture, and the run that makes it. The style is in prompt/style.md.
package icon

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/stevetosak/booster/internal/oneline"
)

type Tone string

const (
	Ink   Tone = "ink"
	Light Tone = "light"
	Deep  Tone = "deep"
)

var tones = []Tone{Ink, Light, Deep}

type Shape struct {
	Tone Tone   `json:"tone"`
	Path string `json:"d"`
}

type Icon struct {
	Shows  string  `json:"shows"`
	Shapes []Shape `json:"shapes"`
}

const (
	grid      = 16
	maxBytes  = 4096
	maxShapes = 8
	maxSteps  = 64
	maxShows  = 60

	leftEdge, rightEdge = 1.0, 15.0
	topEdge, bottomEdge = 1.0, 16.0
	standsIn            = 12.0
	smallest            = 1.0

	aboveWater   = 10
	leastCovered = 0.12
	mostCovered  = 0.75
	mostAlike    = 0.9
)

// Faults is why a drawing is refused, each fault in words that its agent can act on.
type Faults []string

func (f Faults) Error() string { return "the icon is refused: " + strings.Join(f, "; ") }

const svgSpace = "http://www.w3.org/2000/svg"

func Parse(svg []byte) (Icon, error) {
	if len(svg) > maxBytes {
		return Icon{}, Faults{fmt.Sprintf("it has %d bytes, and at most %d are taken", len(svg), maxBytes)}
	}
	if !utf8.Valid(svg) {
		return Icon{}, Faults{"it is no UTF-8 text"}
	}
	r := reader{d: xml.NewDecoder(bytes.NewReader(svg))}
	if err := r.read(); err != nil {
		return Icon{}, Faults{"it cannot be read: " + oneline.Of(err.Error(), 200)}
	}
	if len(r.faults) == 0 {
		r.faults = r.icon.faults()
	}
	if len(r.faults) > 0 {
		return Icon{}, r.faults
	}
	return r.icon, nil
}

type reader struct {
	d      *xml.Decoder
	icon   Icon
	faults Faults
}

func (r *reader) fault(format string, args ...any) {
	r.faults = append(r.faults, oneline.Of(fmt.Sprintf(format, args...), 200))
}

func (r *reader) read() error {
	root, err := r.next()
	if err != nil {
		return err
	}
	if root == nil || !named(root.Name, "svg") {
		return errors.New("it does not begin with <svg>")
	}
	r.root(root.Attr)
	for {
		el, err := r.next()
		if err != nil {
			return err
		}
		if el == nil {
			break
		}
		if named(el.Name, "title") {
			err = r.title()
		} else {
			err = r.shape(el)
		}
		if err != nil {
			return err
		}
	}
	after, err := r.next()
	if err == nil && after != nil {
		return errors.New("something stands after </svg>")
	}
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func named(n xml.Name, want string) bool {
	return n.Local == want && (n.Space == "" || n.Space == svgSpace)
}

// next is the next element, nil at the end of the one around it.
func (r *reader) next() (*xml.StartElement, error) {
	for {
		t, err := r.d.Token()
		if err != nil {
			return nil, err
		}
		switch t := t.(type) {
		case xml.StartElement:
			return &t, nil
		case xml.EndElement:
			return nil, nil
		case xml.CharData:
			if len(bytes.TrimSpace(t)) > 0 {
				r.fault("text stands outside <title>")
			}
		case xml.ProcInst, xml.Directive:
			return nil, errors.New("only elements are taken, with no <? and no <!")
		}
	}
}

func (r *reader) root(attrs []xml.Attr) {
	box := ""
	for _, a := range attrs {
		switch {
		case a.Name.Space == "" && a.Name.Local == "xmlns" && a.Value == svgSpace:
		case a.Name.Space == "" && a.Name.Local == "viewBox":
			box = strings.Join(strings.Fields(a.Value), " ")
		default:
			r.fault("<svg> takes no %s", a.Name.Local)
		}
	}
	if box != "0 0 16 16" {
		r.fault(`<svg> needs viewBox="0 0 16 16"`)
	}
}

func (r *reader) title() error {
	var text strings.Builder
	for {
		t, err := r.d.Token()
		if err != nil {
			return err
		}
		switch t := t.(type) {
		case xml.CharData:
			text.Write(t)
		case xml.StartElement:
			return errors.New("<title> takes only text")
		case xml.EndElement:
			r.icon.Shows = strings.Join(strings.Fields(text.String()), " ")
			return nil
		}
	}
}

var takes = map[string][]string{
	"path":    {"d"},
	"circle":  {"cx", "cy", "r"},
	"ellipse": {"cx", "cy", "rx", "ry"},
	"rect":    {"x", "y", "width", "height"},
	"polygon": {"points"},
}

func (r *reader) shape(el *xml.StartElement) error {
	name := el.Name.Local
	wants, ok := takes[name]
	if !ok || !named(el.Name, name) {
		r.fault("<%s> is not taken, only path, circle, ellipse, rect, polygon and one title", name)
		return r.d.Skip()
	}
	given := map[string]string{}
	for _, a := range el.Attr {
		if a.Name.Space != "" || a.Name.Local != "fill" && !slices.Contains(wants, a.Name.Local) {
			r.fault("<%s> takes no %s, only %s and fill", name, a.Name.Local, strings.Join(wants, ", "))
			continue
		}
		given[a.Name.Local] = a.Value
	}
	tone := Tone(given["fill"])
	if !slices.Contains(tones, tone) {
		r.fault(`<%s> needs a fill of "ink", "light" or "deep"`, name)
	}
	steps, err := stepsOf(name, given)
	if err != nil {
		r.fault("<%s>: %v", name, err)
	} else {
		r.icon.Shapes = append(r.icon.Shapes, Shape{Tone: tone, Path: steps.String()})
	}
	inside, err := r.next()
	if err == nil && inside != nil {
		return fmt.Errorf("<%s> has something inside it", name)
	}
	return err
}

var number = regexp.MustCompile(`^-?(\d{1,3}(\.\d{0,6})?|\.\d{1,6})$`)

func numberOf(s string) (float64, error) {
	if !number.MatchString(s) {
		return 0, fmt.Errorf("%q is no plain number", oneline.Of(s, 20))
	}
	return strconv.ParseFloat(s, 64)
}

func stepsOf(name string, given map[string]string) (steps, error) {
	switch name {
	case "path":
		return pathOf(given["d"])
	case "polygon":
		var n []float64
		for _, f := range strings.FieldsFunc(given["points"], func(c rune) bool { return c == ' ' || c == ',' || c == '\n' || c == '\t' }) {
			v, err := numberOf(f)
			if err != nil {
				return nil, err
			}
			if n = append(n, v); len(n) > 2*maxSteps {
				return nil, errTooLong
			}
		}
		if len(n) < 6 || len(n)%2 != 0 {
			return nil, errors.New("points needs three or more pairs")
		}
		out := steps{{'M', n[:2]}}
		for i := 2; i < len(n); i += 2 {
			out = append(out, step{'L', n[i : i+2]})
		}
		return append(out, step{'Z', nil}), nil
	}
	v := map[string]float64{}
	for _, want := range takes[name] {
		n, err := numberOf(given[want])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", want, err)
		}
		v[want] = n
	}
	if name == "rect" {
		x, y, w, h := v["x"], v["y"], v["width"], v["height"]
		if w <= 0 || h <= 0 {
			return nil, errors.New("its width and height are above 0")
		}
		return steps{{'M', []float64{x, y}}, {'L', []float64{x + w, y}}, {'L', []float64{x + w, y + h}}, {'L', []float64{x, y + h}}, {'Z', nil}}, nil
	}
	rx, ry := v["rx"], v["ry"]
	if name == "circle" {
		rx, ry = v["r"], v["r"]
	}
	if rx <= 0 || ry <= 0 {
		return nil, errors.New("its radius is above 0")
	}
	return round(v["cx"], v["cy"], rx, ry), nil
}

// round is an ellipse as four curves; k puts their middle on it.
func round(x, y, rx, ry float64) steps {
	const k = 0.5522847498
	kx, ky := k*rx, k*ry
	return steps{
		{'M', []float64{x, y - ry}},
		{'C', []float64{x + kx, y - ry, x + rx, y - ky, x + rx, y}},
		{'C', []float64{x + rx, y + ky, x + kx, y + ry, x, y + ry}},
		{'C', []float64{x - kx, y + ry, x - rx, y + ky, x - rx, y}},
		{'C', []float64{x - rx, y - ky, x - kx, y - ry, x, y - ry}},
		{'Z', nil},
	}
}

func (i Icon) faults() Faults {
	var out Faults
	switch n := utf8.RuneCountInString(i.Shows); {
	case n == 0:
		out = append(out, "<title> is missing: say in a few words what it shows")
	case n > maxShows || oneline.Of(i.Shows, maxShows) != i.Shows:
		out = append(out, fmt.Sprintf("<title> has at most %d plain characters", maxShows))
	}
	if len(i.Shapes) == 0 || len(i.Shapes) > maxShapes {
		return append(out, fmt.Sprintf("it has %d shapes, and 1 to %d are taken", len(i.Shapes), maxShapes))
	}
	count, lowest, hasInk := 0, 0.0, false
	for n, s := range i.Shapes {
		p, err := pathOf(s.Path)
		if err != nil || !slices.Contains(tones, s.Tone) {
			return append(out, fmt.Sprintf("shape %d cannot be read", n+1))
		}
		count += len(p)
		hasInk = hasInk || s.Tone == Ink
		b := boxOf(p.lines())
		if b.left < leftEdge-slack || b.right > rightEdge+slack || b.top < topEdge-slack || b.bottom > bottomEdge+slack {
			out = append(out, fmt.Sprintf("shape %d leaves the room for it: x from %g to %g and y from %g to %g, and it has x from %.1f to %.1f and y from %.1f to %.1f", n+1, leftEdge, rightEdge, topEdge, bottomEdge, b.left, b.right, b.top, b.bottom))
		}
		if b.right-b.left < smallest-slack || b.bottom-b.top < smallest-slack {
			out = append(out, fmt.Sprintf("shape %d is too small to be seen: make it %g or more wide and high, or leave it out", n+1, smallest))
		}
		lowest = math.Max(lowest, b.bottom)
	}
	if count > maxSteps {
		out = append(out, fmt.Sprintf("its shapes have %d steps together, and at most %d are taken", count, maxSteps))
	}
	if !hasInk {
		out = append(out, "no shape is ink, the tone of the thing itself")
	}
	if lowest < standsIn {
		out = append(out, fmt.Sprintf("it does not stand in the water: its lowest point is at y %.1f, and it goes down to %g or more", lowest, standsIn))
	}
	if len(out) > 0 {
		return out
	}
	switch c := i.covered(); {
	case c < leastCovered:
		out = append(out, fmt.Sprintf("it is too thin to be read at 16 pixels: ink and light cover %.0f %% of the room above the water, and %.0f %% is the least", c*100, leastCovered*100))
	case c > mostCovered:
		out = append(out, fmt.Sprintf("it is one block: ink and light cover %.0f %% of the room above the water, and %.0f %% is the most", c*100, mostCovered*100))
	}
	return out
}

func (i Icon) Check() error {
	if f := i.faults(); len(f) > 0 {
		return f
	}
	return nil
}

func (i Icon) SVG() string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="` + svgSpace + `" viewBox="0 0 16 16">` + "\n  <title>")
	_ = xml.EscapeText(&b, []byte(i.Shows))
	b.WriteString("</title>\n")
	for _, s := range i.Shapes {
		fmt.Fprintf(&b, "  <path fill=%q d=%q/>\n", s.Tone, s.Path)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
