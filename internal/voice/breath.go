package voice

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
)

// word is what the recogniser heard, with its first and its last ms.
type word struct {
	text     string
	from, to int
}

func (w *word) UnmarshalJSON(b []byte) error {
	var f [3]any
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	text, ok1 := f[0].(string)
	from, ok2 := f[1].(float64)
	to, ok3 := f[2].(float64)
	if !ok1 || !ok2 || !ok3 {
		return errors.New("a word is no [text, from, to]")
	}
	*w = word{text, int(from), int(to)}
	return nil
}

var (
	camel     = regexp.MustCompile(`([a-z])([A-Z])`)
	dotted    = regexp.MustCompile(`(\w)\.([A-Za-z])`)
	slashed   = regexp.MustCompile(`(^|\s)/(\w)`)
	parted    = regexp.MustCompile(`(\w)/(\w)`)
	slashLast = regexp.MustCompile(`(\w)/([\s,.;:?!]|$)`)
	answers   = regexp.MustCompile(`\b4(?:0[1-9]|1\d|2\d)\b`)
)

// aloud is a line as it is said: a voice reads code names, paths and the numbers of
// answers wrong as they are written.
func aloud(line string) string {
	line = strings.NewReplacer("`", "", "…", "...").Replace(line)
	line = camel.ReplaceAllString(line, "$1 $2")
	line = dotted.ReplaceAllString(line, "$1 dot $2")
	line = slashed.ReplaceAllString(line, "${1}slash $2")
	line = parted.ReplaceAllString(line, "$1 slash $2")
	line = slashLast.ReplaceAllString(line, "$1$2")
	line = strings.ReplaceAll(line, "_", " ")
	line = answers.ReplaceAllStringFunc(line, func(n string) string { return strings.Join(strings.Split(n, ""), " ") })
	return strings.Join(strings.Fields(line), " ")
}

const (
	step      = 10 // ms
	quiet     = 400
	leastRest = 12 // steps of quiet that make a rest
	lead      = 90 // ms that the picture begins before its word
)

// span is from one ms to another.
type span struct{ from, to int }

// spoken is a word of the lines, with the beat that it is in.
type spoken struct {
	plain, text string
	beat        int
}

var (
	noLetter = regexp.MustCompile(`[^a-z0-9']`)
	apart    = regexp.MustCompile(`[^\s-]+`)
	ending   = regexp.MustCompile(`[.?!]["')]*$`)
)

func plain(w string) string { return noLetter.ReplaceAllString(strings.ToLower(w), "") }

// breathe sets the length of each pause by what is said around it, and returns the
// sound with the ms at which each line begins in it and its whole length.
func breathe(raw []int16, lines []string, heard []word) ([]int16, []int, error) {
	const perMs = rate / 1000
	loud := loudSteps(raw)
	first, last := slices.Index(loud, true), len(loud)-1
	if first < 0 {
		return nil, nil, errors.New("the voice said nothing")
	}
	for !loud[last] {
		last--
	}
	last++
	rests := restsIn(loud, first, last)

	var want []spoken
	for b, l := range lines {
		for _, w := range apart.FindAllString(l, -1) {
			if p := plain(w); p != "" {
				want = append(want, spoken{p, w, b})
			}
		}
	}
	when := timesOf(want, heard, rests, first*step, last*step)

	starts := make([]int, len(lines))
	for b := range lines {
		i := slices.IndexFunc(want, func(w spoken) bool { return w.beat == b })
		switch {
		case b == 0:
			starts[b] = first * step
		case i < 0:
			starts[b] = starts[b-1]
		default:
			t, rest := when(i)
			starts[b] = t
			if rest != nil {
				starts[b] = rest.to
			}
		}
	}

	lengths := restLengths(want, when)
	from := max(0, first*step-40)
	var out []int16
	type moved struct{ at, by int }
	var shifts []moved
	edge := from
	for _, r := range rests {
		own := r.to - r.from
		length, set := lengths[r]
		if !set {
			length = min(own, 320)
		}
		half := min(own, length) / 2
		out = append(out, raw[edge*perMs:(r.from+half)*perMs]...)
		if length > own {
			out = append(out, make([]int16, (length-own)*perMs)...)
			edge = r.to - (own - half)
		} else {
			edge = r.to - (length - half)
		}
		shifts = append(shifts, moved{r.to, length - own})
	}
	out = append(out, raw[edge*perMs:min(len(raw), (last*step+100)*perMs)]...)

	begins := make([]int, 0, len(lines)+1)
	for b, s := range starts {
		at := 0
		if b > 0 {
			at = s - from - lead
			for _, m := range shifts {
				if m.at <= s {
					at += m.by
				}
			}
			at = max(at, begins[b-1])
		}
		begins = append(begins, at)
	}
	return out, append(begins, max(len(out)/perMs, begins[len(begins)-1])), nil
}

func loudSteps(raw []int16) []bool {
	const size = rate / 1000 * step
	loud := make([]bool, 0, len(raw)/size+1)
	for part := range slices.Chunk(raw, size) {
		loud = append(loud, slices.ContainsFunc(part, func(s int16) bool { return s > quiet || s < -quiet }))
	}
	return loud
}

func restsIn(loud []bool, first, last int) []span {
	var rests []span
	since := -1
	for i := first; i < last; i++ {
		switch {
		case !loud[i] && since < 0:
			since = i
		case loud[i] && since >= 0:
			if i-since >= leastRest {
				rests = append(rests, span{since * step, i * step})
			}
			since = -1
		}
	}
	return rests
}

// timesOf gives the ms at which a word begins, with the rest just before it: as it
// was heard, else by the letters between the words that were heard around it.
func timesOf(want []spoken, heard []word, rests []span, from, to int) func(i int) (int, *span) {
	var got []word
	for _, h := range heard {
		for _, w := range apart.FindAllString(h.text, -1) {
			if p := plain(w); p != "" {
				got = append(got, word{p, h.from, h.to})
			}
		}
	}
	letters := make([]int, len(want)+1)
	for i, w := range want {
		letters[i+1] = letters[i] + len(w.plain) + 1
	}
	known := map[int]int{0: from, len(want): to}
	for i, j := range same(want, got) {
		if i > 0 {
			known[i] = got[j].from
		}
	}
	return func(i int) (int, *span) {
		a, b := i, i
		for ; ; a-- {
			if _, ok := known[a]; ok {
				break
			}
		}
		for ; ; b++ {
			if _, ok := known[b]; ok {
				break
			}
		}
		t := known[a]
		if b > a {
			t += (known[b] - known[a]) * (letters[i] - letters[a]) / max(1, letters[b]-letters[a])
		}
		var near *span
		for k := range rests {
			r := &rests[k]
			if r.from-260 <= t && t <= r.to+120 && (near == nil || abs(r.to-t) < abs(near.to-t)) {
				near = r
			}
		}
		return t, near
	}
}

func abs(n int) int { return max(n, -n) }

// same pairs the words of the lines with those that were heard, by the longest run of
// words that both have in the same order.
func same(want []spoken, got []word) map[int]int {
	most := make([][]int, len(want)+1)
	for i := range most {
		most[i] = make([]int, len(got)+1)
	}
	for i := len(want) - 1; i >= 0; i-- {
		for j := len(got) - 1; j >= 0; j-- {
			if want[i].plain == got[j].text {
				most[i][j] = most[i+1][j+1] + 1
			} else {
				most[i][j] = max(most[i+1][j], most[i][j+1])
			}
		}
	}
	pairs := map[int]int{}
	for i, j := 0, 0; i < len(want) && j < len(got); {
		switch {
		case want[i].plain == got[j].text:
			pairs[i] = j
			i++
			j++
		case most[i+1][j] >= most[i][j+1]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// restLengths is how long the voice rests between two sentences, by the rest.
func restLengths(want []spoken, when func(int) (int, *span)) map[span]int {
	lengths := map[span]int{}
	begin := 0
	for i := 0; i < len(want)-1; i++ {
		if !ending.MatchString(want[i].text) {
			continue
		}
		end := i + 1
		for end < len(want)-1 && !ending.MatchString(want[end].text) {
			end++
		}
		if _, r := when(i + 1); r != nil {
			lengths[*r] = restBetween(want[begin:i+1], want[i+1:end+1], r.to-r.from)
		}
		begin = i + 1
	}
	return lengths
}

var opens = map[string]float64{"and": 230, "because": 220, "which": 220, "or": 240, "then": 260, "it": 320, "that": 340, "but": 430, "so": 480}

// restBetween is the rest between two sentences in ms: by what was just said and what
// comes, with a share of the voice's own pause. No two of them are alike.
func restBetween(said, comes []spoken, own int) int {
	last := strings.ToLower(said[len(said)-1].text)
	var t float64
	switch {
	case strings.HasSuffix(last, "..."):
		t = 700
	case strings.HasSuffix(last, "?") && len(said) > 3 && slices.Contains([]string{"right?", "huh?", "no?"}, last):
		t = 420
	case strings.HasSuffix(last, "?"):
		t = 780
	default:
		var known bool
		if t, known = opens[strings.Trim(comes[0].plain, "'0123456789")]; !known {
			t = 540
		}
		if len(said) <= 3 {
			t += 260
		} else if len(comes) <= 3 {
			t += 180
		}
	}
	words := make([]string, len(said))
	for i, w := range said {
		words[i] = w.text
	}
	sum := sha256.Sum256([]byte(strings.Join(words, " ")))
	t *= 0.88 + 0.24*float64(sum[0])/255
	return int(math.Round(0.8*t + 0.2*float64(min(own, 900))))
}
