package walk

import (
	"encoding/json"
	"slices"
	"strings"
)

// Walk is what the page plays: its parts one after another, each on the stage of a
// scene.
type Walk struct {
	Title  string  `json:"title"`
	End    string  `json:"end"`
	Scenes []Scene `json:"scenes"`
	Parts  []Part  `json:"parts"`
	// Files are the texts of the code that it shows, by the paths of its beats.
	Files map[string]string `json:"files"`
}

// Scene is a stage with its boxes.
type Scene struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Boxes []Box  `json:"boxes"`
	// Beside says that the code stands beside the stage all the time.
	Beside bool `json:"beside"`
}

// Box is a part that works, in the grid of its scene or of the box that holds it.
type Box struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	At   [2]int `json:"at"`
	In   string `json:"in,omitempty"`
	Many int    `json:"many,omitempty"`
}

// Part is a chain of beats that the voice says in one breath. One that breaks
// something starts from the stage as the scene's first part leaves it.
type Part struct {
	Scene  string `json:"scene"`
	Name   string `json:"name"`
	Breaks bool   `json:"breaks"`
	Beats  []Beat `json:"beats"`
}

// Beat is what is said while one thing moves or one place in the code lights up.
type Beat struct {
	Say   string `json:"say"`
	At    string `json:"at"`
	Do    []Move `json:"do"`
	Code  *Code  `json:"code,omitempty"`
	Touch string `json:"touch,omitempty"`
	Offer string `json:"offer,omitempty"`
}

// Move is a change on the stage.
type Move struct {
	Do    string   `json:"do"`
	What  []string `json:"what"`
	Text  string   `json:"text,omitempty"`
	Lines []string `json:"lines,omitempty"`
	As    string   `json:"as,omitempty"`
	N     int      `json:"n,omitempty"`
	Of    int      `json:"of,omitempty"`
}

// Code are the lines that a beat is about; its path begins with before/ or after/.
type Code struct {
	Path string `json:"path"`
	From int    `json:"from"`
	To   int    `json:"to"`
	Word string `json:"word,omitempty"`
	Show bool   `json:"show,omitempty"`
}

var (
	moves = []string{"show", "hide", "wire", "cut", "send", "put", "set", "mark", "fill"}
	kinds = []string{"window", "screen", "program", "part", "file", "list", "queue"}
	marks = []string{"gone", "broken", "good", "old", "idea", "on"}
)

// whole is the scene that a walk begins with.
const whole = "whole"

// draft is a walk as the run writes it: scenes with choices, of which each breaks
// something or leads into a box.
type draft struct {
	title, end string
	scenes     map[string]*draftScene
	order      []string
}

type draftScene struct {
	Scene
	beats   []Beat
	choices []*choice
}

type choice struct {
	name  string
	beats []Beat
	into  string
}

type draftLine struct {
	Title  *string `json:"title"`
	End    *string `json:"end"`
	Scene  string  `json:"scene"`
	Name   string  `json:"name"`
	Beside *bool   `json:"beside"`
	Boxes  []Box   `json:"boxes"`
	Choice string  `json:"choice"`
	Into   string  `json:"into"`
	Step   *Beat   `json:"step"`
	Fix    int     `json:"fix"`
}

// take reads the lines that the run wrote into the draft, and returns those that it
// could not read.
func (d *draft) take(text string) (lost []string) {
	for l := range strings.SplitSeq(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "```") {
			continue
		}
		var line draftLine
		if err := json.Unmarshal([]byte(l), &line); err != nil {
			if strings.HasPrefix(l, "{") {
				lost = append(lost, clip(l, 160)+" ("+err.Error()+")")
			}
			continue
		}
		if !d.put(line) {
			lost = append(lost, clip(l, 160))
		}
	}
	return lost
}

func (d *draft) put(l draftLine) bool {
	switch {
	case l.Title != nil:
		d.title = *l.Title
		return true
	case l.End != nil:
		d.end = *l.End
		return true
	case l.Scene == "":
		return false
	}
	if l.Boxes != nil {
		s := d.scene(l.Scene)
		s.Boxes = l.Boxes
		if l.Name != "" {
			s.Name = l.Name
		}
		if l.Beside != nil {
			s.Beside = *l.Beside
		}
		return true
	}
	s := d.scenes[l.Scene]
	if s == nil {
		return false
	}
	if l.Choice == "" {
		return l.Step != nil && putBeat(&s.beats, l.Fix, *l.Step)
	}
	i := slices.IndexFunc(s.choices, func(c *choice) bool { return c.name == l.Choice })
	if i < 0 {
		if l.Fix > 0 {
			return false
		}
		s.choices = append(s.choices, &choice{name: l.Choice})
		i = len(s.choices) - 1
	}
	if l.Into != "" {
		s.choices[i].into = l.Into
		return true
	}
	return l.Step != nil && putBeat(&s.choices[i].beats, l.Fix, *l.Step)
}

func (d *draft) scene(id string) *draftScene {
	if d.scenes == nil {
		d.scenes = map[string]*draftScene{}
	}
	s := d.scenes[id]
	if s == nil {
		s = &draftScene{Scene: Scene{ID: id, Name: id}}
		d.scenes[id] = s
		d.order = append(d.order, id)
	}
	return s
}

// putBeat puts a beat in the place of the one with the number fix, or at the end.
func putBeat(beats *[]Beat, fix int, b Beat) bool {
	if fix == 0 || fix == len(*beats)+1 {
		*beats = append(*beats, b)
		return true
	}
	if fix < 0 || fix > len(*beats) {
		return false
	}
	(*beats)[fix-1] = b
	return true
}

// parts is the walk as it plays: a scene, what breaks in it, then each scene inside.
func (d *draft) parts() []Part {
	var parts []Part
	seen := map[string]bool{}
	var play func(id string)
	play = func(id string) {
		s := d.scenes[id]
		if s == nil || seen[id] || len(s.beats) == 0 {
			return
		}
		seen[id] = true
		parts = append(parts, Part{Scene: id, Name: s.Name, Beats: s.beats})
		for _, c := range s.choices {
			if len(c.beats) > 0 {
				parts = append(parts, Part{Scene: id, Name: c.name, Breaks: true, Beats: c.beats})
			}
		}
		for _, c := range s.choices {
			play(c.into)
		}
	}
	play(whole)
	return parts
}

func (d *draft) beatCount() int {
	n := 0
	for _, s := range d.scenes {
		n += len(s.beats)
		for _, c := range s.choices {
			n += len(c.beats)
		}
	}
	return n
}

const lastWord = "That was the walk. What would you do differently?"

func (d *draft) walk(text func(path string) (string, bool)) Walk {
	w := Walk{Title: d.title, End: d.end, Parts: d.parts(), Files: map[string]string{}}
	if strings.TrimSpace(w.End) == "" {
		w.End = lastWord
	}
	for _, p := range w.Parts {
		if !slices.ContainsFunc(w.Scenes, func(s Scene) bool { return s.ID == p.Scene }) {
			w.Scenes = append(w.Scenes, d.scenes[p.Scene].Scene)
		}
		for _, b := range p.Beats {
			if b.Code != nil {
				if t, ok := text(b.Code.Path); ok {
					w.Files[b.Code.Path] = t
				}
			}
		}
	}
	return w
}

// Lines are what the voice says in the part, one for each beat.
func (p Part) Lines() []string {
	lines := make([]string, len(p.Beats))
	for i, b := range p.Beats {
		lines[i] = b.Say
	}
	return lines
}
