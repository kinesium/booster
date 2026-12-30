package icon

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
)

const lighthouse = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">
  <title>a lighthouse</title>
  <path fill="ink" d="M6 6 L10 6 L12 16 L4 16 Z"/>
  <polygon fill="ink" points="4.8,5.4 8,1.5 11.2,5.4"/>
  <path fill="deep" d="M5.5 8H10.5L11 10H5Z"/>
</svg>`

func drawing(inside string) string {
	return `<svg viewBox="0 0 16 16"><title>a thing</title>` + inside + `</svg>`
}

const block = `<rect fill="ink" x="4" y="3" width="8" height="12"/>`

func parsed(t *testing.T, svg string) Icon {
	t.Helper()
	i, err := Parse([]byte(svg))
	if err != nil {
		t.Fatalf("%v\n%s", err, svg)
	}
	return i
}

func TestADrawingIsKeptAsTonesAndNumbers(t *testing.T) {
	i := parsed(t, lighthouse)
	if i.Shows != "a lighthouse" || len(i.Shapes) != 3 {
		t.Fatalf("%+v", i)
	}
	if want := (Shape{Deep, "M 5.5 8 L 10.5 8 L 11 10 L 5 10 Z"}); i.Shapes[2] != want {
		t.Errorf("%+v, want %+v", i.Shapes[2], want)
	}
	if want := (Shape{Ink, "M 4.8 5.4 L 8 1.5 L 11.2 5.4 Z"}); i.Shapes[1] != want {
		t.Errorf("%+v, want %+v", i.Shapes[1], want)
	}
}

func TestEachShapeIsTaken(t *testing.T) {
	for _, shape := range []string{
		`<circle fill="ink" cx="8" cy="8" r="5"/>`,
		`<ellipse fill="ink" cx="8" cy="8" rx="6" ry="4.5"/>`,
		`<path fill="ink" d="M3,3 Q8,1 13,3 V13 H3 Z"/>`,
		`<path fill="ink" d="M 3 3 L 13 3 13 13 3 13 Z"/>`,
		`<!-- a word --><rect fill="ink" x="4" y="3" width="8" height="12"></rect>`,
	} {
		i := parsed(t, drawing(shape))
		again := parsed(t, i.SVG())
		if len(again.Shapes) != 1 || again.Shapes[0] != i.Shapes[0] {
			t.Errorf("%s: %+v, and from its own SVG %+v", shape, i, again)
		}
	}
}

func TestWhatIsNoPlainDrawingIsRefused(t *testing.T) {
	for name, c := range map[string]struct{ svg, why string }{
		"a script":              {drawing(block + `<script>alert(1)</script>`), "<script> is not taken"},
		"a link":                {drawing(`<a href="https://x.invalid">` + block + `</a>`), "<a> is not taken"},
		"foreign content":       {drawing(block + `<foreignObject><body/></foreignObject>`), "<foreignObject> is not taken"},
		"an image":              {drawing(block + `<image href="x.png"/>`), "<image> is not taken"},
		"a use":                 {drawing(block + `<use xlink:href="#a"/>`), "<use> is not taken"},
		"a style":               {drawing(`<style>*{}</style>` + block), "<style> is not taken"},
		"a group":               {drawing(`<g>` + block + `</g>`), "<g> is not taken"},
		"a handler":             {drawing(`<rect onclick="x()" fill="ink" x="4" y="3" width="8" height="12"/>`), "takes no onclick"},
		"a style of a shape":    {drawing(`<rect style="x" fill="ink" x="4" y="3" width="8" height="12"/>`), "takes no style"},
		"a handler of the root": {`<svg viewBox="0 0 16 16" onload="x()"><title>a</title>` + block + `</svg>`, "<svg> takes no onload"},
		"a foreign attribute":   {drawing(`<rect xlink:href="x" fill="ink" x="4" y="3" width="8" height="12"/>`), "takes no href"},
		"a foreign shape":       {drawing(`<rect xmlns="urn:x" fill="ink" x="4" y="3" width="8" height="12"/>`), "<rect> is not taken"},
		"an animation":          {drawing(`<rect fill="ink" x="4" y="3" width="8" height="12"><animate/></rect>`), "something inside it"},
		"an entity":             {`<!DOCTYPE svg [<!ENTITY a "b">]>` + drawing(block), "no <!"},
		"an instruction":        {`<?xml-stylesheet href="x"?>` + drawing(block), "no <?"},
		"a colour":              {drawing(`<rect fill="#ff0000" x="4" y="3" width="8" height="12"/>`), `"ink", "light" or "deep"`},
		"an address as a fill":  {drawing(`<rect fill="url(#a)" x="4" y="3" width="8" height="12"/>`), `"ink", "light" or "deep"`},
		"loose text":            {drawing(block + `hello`), "text stands outside"},
		"markup in the title":   {`<svg viewBox="0 0 16 16"><title><b>a</b></title>` + block + `</svg>`, "takes only text"},
		"two drawings":          {drawing(block) + drawing(block), "after </svg>"},
		"half a drawing":        {`<svg viewBox="0 0 16 16"><title>a</title>`, "cannot be read"},
		"no drawing":            {`hello`, "cannot be read"},
		"nothing":               {``, "cannot be read"},
		"no text":               {"\xff\xfe", "no UTF-8"},
		"too much":              {drawing(block + strings.Repeat(" ", maxBytes)), "bytes"},
		"another grid":          {`<svg viewBox="0 0 24 24"><title>a</title>` + block + `</svg>`, `viewBox="0 0 16 16"`},
	} {
		if _, err := Parse([]byte(c.svg)); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v, want %q", name, err, c.why)
		}
	}
}

func TestAPathHasOnlyPlainSteps(t *testing.T) {
	for d, why := range map[string]string{
		"M3 3 l5 5 Z":              `"l" is not taken`,
		"M3 3 A5 5 0 0 1 9 9 Z":    `"A" is not taken`,
		"L3 3 L5 5 Z":              "begins with M",
		"M3 3 5 5 9 9 Z":           "M takes one pair",
		"M3 3 L5 Z":                "no plain number",
		"M3 3 L5":                  "L needs 2 numbers",
		"M3 3 L1e9 5 Z":            "no plain number",
		"M3 3 LNaN 5 Z":            "no plain number",
		"M3 3 L5.5.5 5 Z":          "no plain number",
		"M3 3 L9999 5 Z":           "no plain number",
		"M3 3 L5 5":                "two more steps",
		"":                         "two more steps",
		"M3 3 \"/><script> L5 5 Z": "no plain number",
		"M3 3" + strings.Repeat(" L5 5", maxSteps+1): "more than",
	} {
		if _, err := pathOf(d); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%.30q: %v, want %q", d, err, why)
		}
	}
}

func TestADrawingOutsideTheStyleIsRefused(t *testing.T) {
	for name, c := range map[string]struct{ svg, why string }{
		"no title":          {`<svg viewBox="0 0 16 16">` + block + `</svg>`, "<title> is missing"},
		"a long title":      {`<svg viewBox="0 0 16 16"><title>` + strings.Repeat("a", maxShows+1) + `</title>` + block + `</svg>`, "at most 60"},
		"no shape":          {drawing(``), "it has 0 shapes"},
		"nine shapes":       {drawing(strings.Repeat(block, 9)), "it has 9 shapes"},
		"no ink":            {drawing(strings.Replace(block, "ink", "light", 1)), "no shape is ink"},
		"out of the room":   {drawing(`<circle fill="ink" cx="8" cy="8" r="7.5"/>`), "shape 1 leaves the room"},
		"over the water":    {drawing(`<circle fill="ink" cx="8" cy="6" r="4"/>`), "does not stand in the water"},
		"a grain":           {drawing(block + `<circle fill="deep" cx="8" cy="6" r="0.4"/>`), "shape 2 is too small"},
		"a thin thing":      {drawing(`<rect fill="ink" x="7.5" y="2" width="1" height="13"/>`), "too thin"},
		"a full tile":       {drawing(`<rect fill="ink" x="1" y="1" width="14" height="15"/>`), "one block"},
		"a hidden thing":    {drawing(block + strings.Replace(block, "ink", "deep", 1)), "too thin"},
		"a curve that goes": {drawing(`<path fill="ink" d="M4 14 C4 -4 12 -4 12 14 Z"/>`), "leaves the room"},
	} {
		if _, err := Parse([]byte(c.svg)); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v, want %q", name, err, c.why)
		}
	}
}

func TestEachFaultIsSaidAtOnce(t *testing.T) {
	_, err := Parse([]byte(drawing(`<circle fill="deep" cx="8" cy="4.8" r="7"/><circle fill="light" cx="8" cy="5" r="0.2"/>`)))
	faults, ok := err.(Faults)
	if !ok || len(faults) != 4 {
		t.Errorf("%d faults: %v", len(faults), err)
	}
}

func TestAlike(t *testing.T) {
	a := parsed(t, lighthouse)
	near := parsed(t, strings.Replace(lighthouse, `L12 16 L4 16`, `L11.9 16 L4.1 16`, 1))
	other := parsed(t, drawing(`<circle fill="ink" cx="8" cy="8" r="5"/>`))
	if !Alike(a, near) || Alike(a, other) {
		t.Errorf("near %v, other %v", Alike(a, near), Alike(a, other))
	}
}

func TestThePictureHasTheThingAndTheWater(t *testing.T) {
	b, err := parsed(t, lighthouse).Picture()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	at := func(x, y float64) uint32 {
		r, _, _, _ := img.At(16+int(x*12), 16+int(y*12)).RGBA()
		return r >> 8
	}
	if thing, stripe, ground, sea, sunk := at(8, 4), at(8, 9), at(2, 4), at(2, 14), at(8, 14); thing < 240 || stripe >= ground || sea >= ground || sunk <= sea || sunk >= thing {
		t.Errorf("thing %d, stripe %d, ground %d, sea %d, sunk %d", thing, stripe, ground, sea, sunk)
	}
}
