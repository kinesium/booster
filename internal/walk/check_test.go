package walk

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func texts(path string) (string, bool) {
	return "package app\n\nfunc open(key string) bool {\n\treturn key == \"1234\"\n}\n", path == "after/door.go"
}

const story = `{"title": "Who may open the door"}
{"scene": "whole", "name": "The whole", "boxes": [{"id": "you", "name": "You", "kind": "window", "at": [0, 0], "in": null}, {"id": "hall", "name": "Hall", "kind": "program", "at": [1, 0]}, {"id": "door", "name": "Door", "kind": "part", "at": [0, 0], "in": "hall"}, {"id": "house", "name": "House", "kind": "part", "at": [2, 0]}]}
{"scene": "whole", "step": {"say": "So who gets in here?", "at": "you", "do": [{"do": "show", "what": ["you"]}]}}
{"scene": "whole", "step": {"say": "You knock.", "at": "door", "do": [{"do": "show", "what": ["door"]}], "code": {"path": "after/door.go", "from": 3, "to": 4, "word": "key", "show": true}}}
{"scene": "whole", "choice": "Take the lock away", "step": {"say": "And now anyone walks in.", "at": "door", "do": [{"do": "mark", "what": ["door"], "as": "broken"}]}}
{"scene": "whole", "choice": "The door", "into": "door"}
{"scene": "door", "name": "The door", "beside": true, "boxes": [{"id": "lock", "name": "Lock", "kind": "part", "at": [0, 0]}]}
{"scene": "door", "step": {"say": "It looks at the key.", "at": "lock", "do": [{"do": "show", "what": ["lock"]}], "code": {"path": "after/door.go", "from": 4, "to": 4}}}
{"end": "Where would you put the key?"}
`

func TestTakePutsThePartsInTheirOrder(t *testing.T) {
	var d draft
	if lost := d.take("```json\n" + story + "```\n"); len(lost) > 0 {
		t.Fatalf("lost: %q", lost)
	}
	w := d.walk(texts)
	var names []string
	for _, p := range w.Parts {
		names = append(names, p.Name)
	}
	if want := []string{"The whole", "Take the lock away", "The door"}; !slices.Equal(names, want) {
		t.Errorf("parts: %q, want %q", names, want)
	}
	if w.Title != "Who may open the door" || w.End != "Where would you put the key?" || len(w.Files) != 1 || !w.Parts[1].Breaks || len(w.Scenes) != 2 {
		t.Errorf("the walk: %+v", w)
	}
}

func TestTakePutsACorrectedBeatInItsPlace(t *testing.T) {
	var d draft
	d.take(story)
	lost := d.take(`{"fix": 2, "scene": "whole", "step": {"say": "You ring.", "at": "door"}}
{"fix": 1, "scene": "whole", "choice": "Take the lock away", "step": {"say": "Now it is open.", "at": "door"}}
{"fix": 9, "scene": "whole", "step": {"say": "Nowhere.", "at": "door"}}
{"fix": 1, "scene": "cellar", "step": {"say": "Nowhere.", "at": "door"}}
{"scene": "whole", "step": {"say": 4}}`)
	s := d.scenes[whole]
	if len(s.beats) != 2 || s.beats[1].Say != "You ring." || s.choices[0].beats[0].Say != "Now it is open." || len(lost) != 3 {
		t.Errorf("beats %+v, choice %+v, lost %q", s.beats, s.choices[0].beats, lost)
	}
}

// broken has one fault of each kind that would stop the page or show nothing.
const broken = `{"scene": "whole", "name": "The whole", "boxes": [{"id": "a", "name": "A", "kind": "cloud", "at": [0, 0], "in": "b"}, {"id": "b", "name": "B", "kind": "part", "at": [0, 0], "in": "a"}, {"id": "c", "name": "C", "kind": "part", "at": [0, 1]}, {"id": "e", "name": "E", "kind": "part", "at": [0, 2]}, {"id": "f", "name": "F", "kind": "part", "at": [0, 99]}]}
{"scene": "whole", "step": {"say": "First.", "at": "ghost", "do": [{"do": "show", "what": ["c", "ghost"]}, {"do": "dance", "what": ["c"]}, {"do": "wire", "what": ["c", "e"]}], "touch": "ghost.x"}}
{"scene": "whole", "step": {"say": "Then openDoor() runs.", "at": "c", "do": [{"do": "show", "what": ["e", "f"]}, {"do": "wire", "what": ["c", "f"]}, {"do": "fill", "what": ["c"], "n": 3, "of": 0}, {"do": "mark", "what": ["c"], "as": "blue"}], "code": {"path": "after/door.go", "from": 3, "to": 400}}}
{"scene": "whole", "step": {"say": "", "at": "c"}}
{"scene": "whole", "step": {"say": "Last.", "at": "c", "code": {"path": "after/door.go", "from": 3, "to": 3, "word": "window"}}}
{"scene": "whole", "choice": "Down", "into": "cellar"}
`

func TestFaultsNameWhatIsWrong(t *testing.T) {
	var d draft
	d.take(broken)
	all := strings.Join(d.faults(texts), "\n")
	for _, want := range []string{
		"the cursor points at ghost", "show names ghost", `no move "dance"`, "wire uses e, which does not show yet", "touch names ghost",
		"a name of code is no speech", "the arrow from c to f runs behind e", `no mark "blue"`, "has no lines 3 to 400", "0 words", `"window" does not stand in`,
		"there is no such scene", "all that you say has",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no fault %q in:\n%s", want, all)
		}
	}
}

// TestMendLeavesOnlyWhatCanBeShown: a run that does not correct its faults still
// gives a walk that the page can play.
func TestMendLeavesOnlyWhatCanBeShown(t *testing.T) {
	var d draft
	d.take(broken)
	d.mend(texts)
	w := d.walk(texts)
	if len(w.Parts) != 1 || len(w.Parts[0].Beats) != 3 {
		t.Fatalf("parts: %+v", w.Parts)
	}
	boxes := w.Scenes[0].Boxes
	if boxes[0].Kind != "part" || boxes[0].In != "" || boxes[1].In != "a" || boxes[4].At[1] != mostGrid {
		t.Errorf("boxes: %+v", boxes)
	}
	first, second, last := w.Parts[0].Beats[0], w.Parts[0].Beats[1], w.Parts[0].Beats[2]
	if first.At != "c" || first.Touch != "" || len(first.Do) != 1 || !slices.Equal(first.Do[0].What, []string{"c"}) {
		t.Errorf("first: %+v", first)
	}
	if second.Code != nil || len(second.Do) != 2 {
		t.Errorf("second: %+v", second)
	}
	if last.Code == nil || last.Code.Word != "" {
		t.Errorf("last: %+v", last)
	}
	if b, err := json.Marshal(w); err != nil || strings.Contains(string(b), `"do":null`) {
		t.Errorf("the page gets %s, %v", b, err)
	}
}

func TestTheExampleHasOnlyFaultsOfItsLines(t *testing.T) {
	var d draft
	if lost := d.take(exampleText); len(lost) > 0 {
		t.Fatalf("lost: %q", lost)
	}
	for _, f := range d.faults(func(string) (string, bool) { return "", false }) {
		if !strings.Contains(f, "no file") {
			t.Error(f)
		}
	}
}
