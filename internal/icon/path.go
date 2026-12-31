package icon

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type step struct {
	letter byte
	n      []float64
}

type steps []step

const slack = 0.02

var (
	errTooLong = fmt.Errorf("it has more than %d steps", maxSteps)

	pathWord  = regexp.MustCompile(`[A-Za-z]|[^A-Za-z\s,]+`)
	needs     = map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'Q': 4, 'Z': 0}
	drawnWith = "M, L, H, V, C, Q and Z, all with capital letters"
)

// pathOf reads a path into the steps M, L, C and Z.
func pathOf(d string) (steps, error) {
	words := pathWord.FindAllString(d, -1)
	var out steps
	var x, y, startX, startY float64
	for len(words) > 0 {
		letter := words[0][0]
		need, ok := needs[letter]
		if len(words[0]) != 1 || !ok {
			return nil, fmt.Errorf("%q is not taken: a path has only %s", words[0], drawnWith)
		}
		if (len(out) == 0) != (letter == 'M') && len(out) == 0 {
			return nil, errors.New("a path begins with M")
		}
		words = words[1:]
		for first := true; first || need > 0 && len(words) > 0 && !isLetter(words[0]); first = false {
			if len(words) < need {
				return nil, fmt.Errorf("%c needs %d numbers", letter, need)
			}
			n := make([]float64, need)
			for i := range n {
				v, err := numberOf(words[i])
				if err != nil {
					return nil, err
				}
				n[i] = v
			}
			words = words[need:]
			switch letter {
			case 'M':
				if !first {
					return nil, errors.New("M takes one pair: write L before the next one")
				}
				startX, startY = n[0], n[1]
			case 'H':
				n = []float64{n[0], y}
			case 'V':
				n = []float64{x, n[0]}
			case 'Q':
				n = []float64{x + 2*(n[0]-x)/3, y + 2*(n[1]-y)/3, n[2] + 2*(n[0]-n[2])/3, n[3] + 2*(n[1]-n[3])/3, n[2], n[3]}
			case 'Z':
				n = nil
			}
			to := letter
			switch letter {
			case 'H', 'V':
				to = 'L'
			case 'Q':
				to = 'C'
			}
			if out = append(out, step{to, n}); len(out) > maxSteps {
				return nil, errTooLong
			}
			if letter == 'Z' {
				x, y = startX, startY
			} else {
				x, y = n[len(n)-2], n[len(n)-1]
			}
		}
	}
	if len(out) < 3 {
		return nil, errors.New("a path needs an M and two more steps")
	}
	return out, nil
}

func isLetter(s string) bool { return s[0] >= 'A' && s[0] <= 'Z' || s[0] >= 'a' && s[0] <= 'z' }

func (p steps) String() string {
	var b strings.Builder
	for i, s := range p {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte(s.letter)
		for _, n := range s.n {
			b.WriteByte(' ')
			b.WriteString(strconv.FormatFloat(math.Round(n*100)/100+0, 'f', -1, 64))
		}
	}
	return b.String()
}

type edge struct{ x0, y0, x1, y1 float64 }

const curveParts = 12

// lines are the edges of the path with its curves cut into straight parts, each
// part of the path closed.
func (p steps) lines() []edge {
	var out []edge
	var x, y, startX, startY float64
	to := func(nx, ny float64) {
		out = append(out, edge{x, y, nx, ny})
		x, y = nx, ny
	}
	for _, s := range p {
		switch s.letter {
		case 'M':
			to(startX, startY)
			x, y = s.n[0], s.n[1]
			startX, startY = x, y
		case 'L':
			to(s.n[0], s.n[1])
		case 'C':
			x0, y0 := x, y
			for i := 1; i <= curveParts; i++ {
				t := float64(i) / curveParts
				u := 1 - t
				a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
				to(a*x0+b*s.n[0]+c*s.n[2]+d*s.n[4], a*y0+b*s.n[1]+c*s.n[3]+d*s.n[5])
			}
		case 'Z':
			to(startX, startY)
		}
	}
	to(startX, startY)
	return out[1:]
}

type box struct{ left, top, right, bottom float64 }

func boxOf(lines []edge) box {
	b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, l := range lines {
		b.left, b.right = math.Min(b.left, math.Min(l.x0, l.x1)), math.Max(b.right, math.Max(l.x0, l.x1))
		b.top, b.bottom = math.Min(b.top, math.Min(l.y0, l.y1)), math.Max(b.bottom, math.Max(l.y0, l.y1))
	}
	return b
}
