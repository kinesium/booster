package cardwork

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/kalfa"
)

type noteHome struct {
	dir    string
	clock  time.Time
	open   map[string]bool
	notes  map[string]map[string]any
	writes int
	tell   []kalfa.Tell
}

func newNoteHome(t *testing.T) *noteHome {
	return &noteHome{dir: t.TempDir(), clock: noon, open: map[string]bool{"local/harbor": true}, notes: map[string]map[string]any{}}
}

func (h *noteHome) Version() string { return "one" }

func (h *noteHome) place(project string) kalfa.NotePlace {
	if project == "" {
		return kalfa.NotePlace{Layer: kalfa.LayerMachine, Dir: filepath.Join(h.dir, "rest"), Form: kalfa.FormNote}
	}
	return kalfa.NotePlace{Layer: kalfa.LayerProject, Key: "local/" + project, Dir: filepath.Join(h.dir, project), Form: kalfa.FormNote}
}

func (h *noteHome) list() kalfa.NoteList {
	out := kalfa.NoteList{Machine: "desk", Places: []kalfa.NotePlace{h.place(""), h.place("harbor"), h.place("ledger")}}
	for _, id := range slices.Sorted(maps.Keys(h.notes)) {
		shown := maps.Clone(h.notes[id])
		if reply := replyThatWaits(shown); reply != nil {
			shown["reply"] = reply
		}
		b, _ := json.Marshal(shown)
		n, _ := kalfa.ReadNote(b)
		out.Notes = append(out.Notes, n)
	}
	return out
}

func (h *noteHome) Ask(context.Context) (cards.Answer, error) {
	home := func(name string) cards.Home {
		p := h.place(name)
		return cards.Home{Project: name, Key: p.Key, Folder: cards.Folder{Dir: p.Dir, Key: p.Key}}
	}
	return cards.Answer{Layout: cards.Layout{Homes: []cards.Home{home("harbor"), home("ledger")}, Rest: cards.Folder{Dir: h.place("").Dir}}, Notes: new(h.list())}, nil
}

func (h *noteHome) ListNotes(context.Context) (kalfa.NoteList, error) { return h.list(), nil }

func (h *noteHome) ApplyNotes(_ context.Context, operator bool, doc []kalfa.Change) (kalfa.NoteList, error) {
	next := maps.Clone(h.notes)
	for _, c := range doc {
		id := c.Name()
		if c["remove"] != nil {
			delete(next, id)
			continue
		}
		set, _ := c["set"].(map[string]any)
		was := next[id]
		if add, ok := c["add"].(map[string]any); ok {
			set, was = add, map[string]any{"id": id, "layer": "project", "made": map[string]any{"at": h.clock, "machine": "desk"}}
		}
		n, err := h.changed(maps.Clone(was), set, operator)
		if err != nil {
			return kalfa.NoteList{}, fmt.Errorf("%w: %s: %w", kalfa.ErrRefused, id, err)
		}
		next[id] = n
	}
	h.notes = next
	out := h.list()
	out.Tell, h.tell = h.tell, nil
	return out, nil
}

func wordsOf(n map[string]any) []map[string]any {
	b, _ := json.Marshal(n["words"])
	var out []map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

func taskOfNote(n map[string]any) string {
	task, _ := n["task"].(map[string]any)
	id, _ := task["id"].(string)
	return id
}

func replyThatWaits(n map[string]any) map[string]any {
	words := wordsOf(n)
	if n["mode"] == nil || len(words) == 0 {
		return nil
	}
	first, text := kalfa.SplitReply(words[0]["text"].(string))
	is, task, _ := strings.Cut(strings.Trim(first, "[]\n"), " ")
	if first == "" || task != taskOfNote(n) {
		return nil
	}
	return map[string]any{"is": is, "task": task, "text": text, "written": words[0]["written"]}
}

func (h *noteHome) reply(n, set, reply map[string]any, operator bool) error {
	key, _ := n["key"].(string)
	task := taskOfNote(n)
	switch {
	case !operator:
		return errors.New("a reply is the Operator's alone")
	case set["mode"] != nil || set["words"] != nil:
		return errors.New("a reply gives the mark and the words itself")
	case reply["written"] != nil || reply["task"] != nil:
		return errors.New("unrecognized keys in a reply")
	case task == "":
		return errors.New("it has no Task to reply to")
	case !h.open[key]:
		return fmt.Errorf("%s is closed to autonomous work; the Operator opens it", key)
	}
	line := fmt.Sprintf("[%s %s]", reply["is"], task)
	if text, _ := reply["text"].(string); text != "" {
		line += "\n" + text
	}
	n["words"] = append([]map[string]any{{"text": line, "written": h.clock}}, wordsOf(n)...)
	n["mode"] = map[string]any{"is": kalfa.ModeAutonomous, "at": h.clock, "machine": "desk", "changed": h.clock}
	delete(n, "reply")
	return nil
}

func (h *noteHome) checkWords(was, set map[string]any) error {
	for _, w := range wordsOf(set) {
		text := w["text"].(string)
		if first, _ := kalfa.SplitReply(text); first != "" && !slices.ContainsFunc(wordsOf(was), func(o map[string]any) bool { return o["text"] == text }) {
			return errors.New("words that begin with a mark such as [go-on <task>] are a reply, and only the field reply gives one")
		}
	}
	return nil
}

func (h *noteHome) changed(n, set map[string]any, operator bool) (map[string]any, error) {
	was := maps.Clone(n)
	if err := h.checkWords(was, set); err != nil {
		return nil, err
	}
	mode, isNamed := set["mode"]
	for name, v := range set {
		switch {
		case name == "mode":
		case v == nil:
			delete(n, name)
		default:
			n[name] = v
		}
	}
	if n["state"] == "ready" && was["state"] != "ready" {
		n["ready"] = map[string]any{"at": h.clock, "machine": "desk"}
	}
	if n["state"] == "done" || n["state"] == "dropped" {
		n["closed"] = map[string]any{"at": h.clock}
	} else {
		delete(n, "closed")
	}
	isBack := (was["state"] == "done" || was["state"] == "dropped") && n["state"] == "inbox"
	if n["state"] == "ready" || n["state"] == "deferred" || was["key"] != n["key"] || was["task"] != nil && n["task"] == nil || isBack || isNamed && mode == nil {
		if task := taskOfNote(n); n["mode"] != nil && task != "" {
			h.tell = append(h.tell, kalfa.Tell{Task: task, Text: "kalfa worker: The Operator made this work guided."})
		}
		delete(n, "mode")
	}
	reply, isReply := set["reply"].(map[string]any)
	if _, named := set["reply"]; named && !isReply {
		return nil, errors.New("a reply is never taken back by null")
	}
	if isReply {
		if err := h.reply(n, set, reply, operator); err != nil {
			return nil, err
		}
	} else if mode == kalfa.ModeAutonomous {
		key, _ := n["key"].(string)
		switch {
		case !operator:
			return nil, errors.New("the mode autonomous is the Operator's alone: it needs --operator, which only they give")
		case !h.open[key]:
			return nil, fmt.Errorf("%s is closed to autonomous work; the Operator opens it: kalfa agents change pilot --autonomous open", key)
		}
		n["mode"] = map[string]any{"is": kalfa.ModeAutonomous, "at": h.clock, "machine": "desk", "changed": h.clock}
	} else if mode, ok := n["mode"].(map[string]any); ok {
		for _, part := range []string{"title", "words", "goal", "doneWhen", "kind"} {
			if _, ok := set[part]; ok {
				mode = maps.Clone(mode)
				mode["changed"] = h.clock
				n["mode"] = mode
			}
		}
	}
	h.writes++
	n["version"] = fmt.Sprint(h.writes)
	return n, nil
}

func (h *noteHome) edit(id string, fn func(n map[string]any)) {
	n := maps.Clone(h.notes[id])
	fn(n)
	h.writes++
	n["version"] = fmt.Sprint(h.writes)
	h.notes[id] = n
}

type autonomousDesk struct {
	*desk
	home *noteHome
}

func newAutonomousDesk(t *testing.T) *autonomousDesk {
	t.Helper()
	d := &autonomousDesk{desk: newDesk(t), home: newNoteHome(t)}
	d.src.StartAfter = StartAfter
	d.core()
	return d
}

func (d *autonomousDesk) core() {
	d.t.Helper()
	store := cards.New(d.dir, d.home, nil)
	store.UseNotes(d.home)
	if err := store.Load(); err != nil {
		d.t.Fatal(err)
	}
	d.Deck = New(store, d.Deck.src)
	d.Deck.clock = func() time.Time { return d.home.clock }
	d.giver()
}

func (d *autonomousDesk) later(by time.Duration) {
	d.home.clock = d.home.clock.Add(by)
	d.look()
}

func (d *autonomousDesk) marked(text string) string {
	d.t.Helper()
	c, err := d.Add(cards.Draft{Project: "harbor", Text: text, Autonomous: true})
	if err != nil {
		d.t.Fatal(err)
	}
	return c.ID
}

func (d *autonomousDesk) shaped(text string) string {
	d.t.Helper()
	id := d.marked(text)
	if _, err := d.Shape(id, cards.Shape{Goal: new("Find a boat by its name."), DoneWhen: new("A test finds it."), Kind: new("small")}); err != nil {
		d.t.Fatal(err)
	}
	return id
}

func (d *autonomousDesk) task(id, task string) {
	d.t.Helper()
	d.home.edit(id, func(n map[string]any) { n["task"] = map[string]any{"id": task} })
	d.core()
}

func TestAMarkedCardStartsByItself(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.marked("find a boat by its name")
	raw := d.get(id)
	if raw.Column != cards.Inbox || raw.Start != nil || !slices.Equal(raw.Needs, []cards.Part{cards.PartGoal, cards.PartDoneWhen, cards.PartKind}) {
		t.Fatalf("a marked note with nothing but words: %s, %+v, needs %v", raw.Column, raw.Start, raw.Needs)
	}
	d.later(time.Hour)
	d.waiting("with no goal", "m1", 0)

	if _, err := d.Shape(id, cards.Shape{Goal: new("Find it."), DoneWhen: new("A test finds it."), Kind: new("small")}); err != nil {
		t.Fatal(err)
	}
	c := d.get(id)
	if c.Column != cards.Ready || len(c.Needs) != 0 || !c.Start.Starts.Equal(d.home.clock.Add(StartAfter)) {
		t.Errorf("with all three: %s, %+v, needs %v", c.Column, c.Start, c.Needs)
	}
	if stored, _ := d.Store.Get(id); stored.Column != cards.Inbox || d.home.notes[id]["state"] != "inbox" {
		t.Errorf("booster wrote its place: %s, %v", stored.Column, d.home.notes[id]["state"])
	}
	d.later(StartAfter - time.Second)
	d.says("a second before its time", id, "starts by itself at "+c.Start.Starts.Local().Format("15:04"))
	if !d.g.next.Equal(c.Start.Starts) {
		t.Errorf("the Giver wakes at %s, want %s", d.g.next, c.Start.Starts)
	}
	d.later(time.Second)
	d.waiting("at its time", "m1", 1)
	got := d.take("m1", true)
	for _, want := range []string{"kalfa agents worker --note " + id + " --branch", "Kind of work: small", "find a boat by its name", "booster card refused -reason"} {
		if !strings.Contains(got, want) {
			t.Errorf("the prompt has no %q:\n%s", want, got)
		}
	}
	d.look()
	d.says("once the agent has it", id, "given to session m1")
	d.core()
	d.later(time.Hour)
	d.waiting("after another core and an hour", "m1", 0)
}

func TestTheYesOfAMarkIsTakenBack(t *testing.T) {
	d := newAutonomousDesk(t)
	early, waits, taken := d.shaped("early"), "", ""
	d.place(early, cards.Inbox)
	if c := d.get(early); c.Mode != nil || c.Column != cards.Inbox || d.home.notes[early]["mode"] != nil {
		t.Errorf("one move to Inbox left the mark: %+v", c)
	}
	d.later(time.Hour)
	d.waiting("a card that was taken back", "m1", 0)

	waits = d.shaped("in line")
	d.later(StartAfter)
	d.waiting("the next card", "m1", 1)
	d.place(waits, cards.Inbox)
	d.look()
	d.waiting("taken back out of the line", "m1", 0)

	taken = d.shaped("taken")
	d.later(StartAfter)
	d.take("m1", true)
	d.look()
	d.place(taken, cards.Inbox)
	d.look()
	if got := d.take("m1", true); !strings.Contains(got, "moved it back to Inbox") {
		t.Errorf("the agent that has it is told %q", got)
	}
}

func TestChangedWordsStartTheTimeAgain(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.shaped("the map")
	d.later(StartAfter - time.Minute)
	if _, err := d.Edit(id, cards.Edit{Goal: new("Show every pier.")}); err != nil {
		t.Fatal(err)
	}
	d.later(time.Minute)
	d.waiting("at the old time", "m1", 0)
	d.later(StartAfter - time.Minute)
	d.waiting("at the new time", "m1", 1)
	if _, err := d.Edit(id, cards.Edit{Goal: new("Show no pier.")}); err != nil {
		t.Fatal(err)
	}
	d.look()
	d.waiting("changed while it waits in the line", "m1", 0)
	d.later(StartAfter)
	if got := d.take("m1", true); !strings.Contains(got, "Show no pier.") {
		t.Errorf("the prompt has the old words: %s", got)
	}
}

func TestACoreThatStopsStartsNothingTwice(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.shaped("the map")
	d.core()
	d.later(StartAfter)
	d.waiting("the wait goes over a stop", "m1", 1)
	d.core()
	d.look()
	d.waiting("stopped while it waits in the line", "m1", 1)
	d.take("m1", false)
	d.core()
	d.look()
	d.waiting("stopped once the agent had it", "m1", 0)
	d.says("then", id, "given to session m1")
}

func TestKalfaRefusesAStart(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.shaped("the map")
	if _, err := d.Refused(id, "why"); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("a card that no session was asked for: %v", err)
	}
	d.later(StartAfter)
	d.take("m1", true)
	d.look()
	if _, err := d.Refused(id, "local/harbor is closed to autonomous work"); err != nil {
		t.Fatal(err)
	}
	d.core()
	d.later(time.Hour)
	d.says("refused, over a stop", id, "not given: local/harbor is closed to autonomous work")
	d.waiting("refused", "m1", 0)
	if _, err := d.GiveAgain(id); err != nil {
		t.Fatal(err)
	}
	d.look()
	d.waiting("given again by the Operator", "m1", 1)
	d.take("m1", true)
	d.look()
	if _, err := d.Refused(id, "again"); err != nil {
		t.Fatal(err)
	}
	d.place(id, cards.Inbox)
	d.look()
	d.waiting("a session that started nothing is told nothing", "m1", 0)
}

func TestOnlyTheOperatorMarks(t *testing.T) {
	d := newAutonomousDesk(t)
	c, err := d.Add(cards.Draft{Project: "harbor", Text: "guided"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Shape(c.ID, cards.Shape{Mode: new(kalfa.ModeAutonomous)}); !errors.Is(err, cards.ErrMode) {
		t.Errorf("an agent marks a card: %v", err)
	}
	if d.get(c.ID).Mode != nil || d.home.notes[c.ID]["mode"] != nil {
		t.Error("the card is marked all the same")
	}
	marked := d.shaped("marked")
	if _, err := d.Shape(marked, cards.Shape{Mode: new("guided")}); err != nil || d.get(marked).Mode != nil {
		t.Errorf("an agent takes the mark away: %v", err)
	}
	if _, err := d.Shape(marked, cards.Shape{Kind: new("large")}); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("a kind that kalfa does not know: %v", err)
	}
}

func TestTheSortGivesAKindToAMarkedCardAlone(t *testing.T) {
	d := newAutonomousDesk(t)
	marked, guided := d.marked("find a boat"), ""
	c, err := d.Add(cards.Draft{Project: "harbor", Text: "the sums"})
	if err != nil {
		t.Fatal(err)
	}
	guided = c.ID
	found := func(id string) cards.Found {
		return cards.Found{Card: id, Title: "T", Goal: "G", DoneWhen: "D", Kind: "small"}
	}
	d.home.clock = d.home.clock.Add(time.Minute)
	if refused, err := d.Sort(cards.Sorting{At: d.home.clock, Cards: []cards.Found{found(marked), found(guided)}}); err != nil || len(refused) > 0 {
		t.Fatal(refused, err)
	}
	if c := d.get(marked); c.Kind != "small" || c.Column != cards.Ready || !c.Mode.Changed.Equal(d.home.clock) {
		t.Errorf("the marked card: %s, %q, %+v", c.Column, c.Kind, c.Mode)
	}
	if c := d.get(guided); c.Kind != "" || c.Column != cards.Inbox || c.Goal != "G" {
		t.Errorf("the guided card: %s, %q", c.Column, c.Kind)
	}
}

func TestAClosedProjectTakesNoMark(t *testing.T) {
	d := newAutonomousDesk(t)
	if _, err := d.Add(cards.Draft{Project: "ledger", Text: "the sums", Autonomous: true}); !errors.Is(err, kalfa.ErrRefused) {
		t.Errorf("a mark in a closed Project: %v", err)
	}
	if list, _ := d.List(); len(list) != 0 || len(d.Problems()) != 0 {
		t.Errorf("something of it stayed: %+v, %v", list, d.Problems())
	}
	files := newDesk(t)
	if _, err := files.Add(cards.Draft{Project: "harbor", Text: "the sums", Autonomous: true}); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("a mark where the cards are files: %v", err)
	}
}

func TestWhatTakesTheMarkAway(t *testing.T) {
	d := newAutonomousDesk(t)
	for what, change := range map[string]func(id string) error{
		"for later":       func(id string) error { _, err := d.Place(id, cards.Place{Later: new(true)}); return err },
		"another Project": func(id string) error { _, err := d.Edit(id, cards.Edit{Project: new("ledger")}); return err },
		"closed and back": func(id string) error {
			return errors.Join(second(d.Close(id, cards.Closing{})), second(d.PutBack(id, cards.Back{})))
		},
		"a Task taken away": func(id string) error {
			d.task(id, "gone")
			d.reread()
			return second(d.Link(id, cards.Links{Task: &cards.Task{}}))
		},
		"merged and split":  func(id string) error { return d.mergeAndSplit(id) },
		"taken by an agent": func(id string) error { return second(d.Shape(id, cards.Shape{Mode: new("guided")})) },
		"deferred by one":   func(id string) error { return second(d.Shape(id, cards.Shape{Later: new(true)})) },
	} {
		id := d.shaped(what)
		if err := change(id); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		if c := d.get(id); c.Mode != nil || c.Start != nil || d.home.notes[id]["mode"] != nil {
			t.Errorf("%s: the mark stayed: %+v, kalfa has %v", what, c.Mode, d.home.notes[id]["mode"])
		}
	}
	id := d.shaped("in the order")
	if _, err := d.Place(id, cards.Place{Column: new(cards.Ready), Before: new("")}); !errors.Is(err, cards.ErrInvalid) || d.get(id).Mode == nil {
		t.Errorf("a card that starts by itself was given a turn: %v", err)
	}
}

func (d *autonomousDesk) mergeAndSplit(id string) error {
	other, err := d.Add(cards.Draft{Project: "harbor", Text: "the other"})
	if err != nil {
		return err
	}
	one, err := d.Merge([]string{id, other.ID}, false, "")
	if err != nil {
		return err
	}
	if one.Mode != nil {
		return errors.New("the merged card is marked")
	}
	return second(d.Split(one.ID, ""))
}

func TestACardMarkedOnAnotherMachine(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.shaped("the map")
	d.markIsOf(id, "laptop")
	d.later(time.Hour)
	d.waiting("marked elsewhere", "m1", 0)
	d.says("marked elsewhere", id, "starts on the machine laptop")
	if _, err := d.GiveAgain(id); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("start it here: %v", err)
	}
}

func (d *autonomousDesk) markIsOf(id, machine string) {
	d.home.edit(id, func(n map[string]any) {
		mode := maps.Clone(n["mode"].(map[string]any))
		mode["machine"] = machine
		n["mode"] = mode
	})
	d.core()
}

func TestASortLeavesACardMarkedOnAnotherMachine(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.marked("the map")
	byHand := cards.Kind{ByHand: true}
	isFresh := func() bool {
		r := d.Read(byHand)
		at := slices.IndexFunc(r.Fresh, func(c cards.Card) bool { return c.ID == id })
		return at >= 0 && r.Takes(r.Fresh[at])
	}
	sort := func(r cards.Reading, found cards.Found) ([]error, error) {
		so := r.Sorting()
		so.Cards = []cards.Found{found}
		return d.Sort(so)
	}
	words := cards.Found{Card: id, Title: "T", Goal: "G", DoneWhen: "D", Kind: "small", Topic: "Maps"}
	built := cards.Found{Card: id, Mark: &cards.Mark{Kind: cards.Built, Reason: "r", Proof: "p"}}
	leaves := func(when string, r cards.Reading) {
		t.Helper()
		before := d.get(id)
		for _, found := range []cards.Found{words, built} {
			if refused, err := sort(r, found); err != nil || len(refused) != 1 {
				t.Errorf("%s: refused %v, %v", when, refused, err)
			}
		}
		if now := d.get(id); now.Title != "" || now.Goal != "" || now.Kind != "" || now.Topic != "" || now.Mark != nil || !now.Mode.Changed.Equal(before.Mode.Changed) {
			t.Errorf("%s: the sort changed it: %+v", when, now.Card)
		}
	}
	if !isFresh() || d.News().Own != 1 {
		t.Fatal("a card marked here is not for the sort")
	}
	during := d.Read(byHand)
	d.home.clock = d.home.clock.Add(time.Minute)
	d.markIsOf(id, "laptop")
	leaves("marked there during the run", during)
	if n := d.News(); isFresh() || n.All != 0 || n.Own != 0 {
		t.Errorf("a card marked elsewhere is for the sort: %+v", n)
	}
	leaves("marked there before the run", d.Read(byHand))

	d.markIsOf(id, "desk")
	if !isFresh() || d.News().Own != 1 {
		t.Error("no sort read it, and it is not new once its mark is of this machine")
	}
	if refused, err := sort(d.Read(byHand), words); err != nil || len(refused) > 0 || d.get(id).Goal != "G" {
		t.Errorf("a card marked here: %v, %v", refused, err)
	}
}

func TestAnAgentLeavesTheWordsOfACardMarkedOnAnotherMachine(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.marked("the map")
	d.markIsOf(id, "laptop")
	for name, sh := range map[string]cards.Shape{
		"title": {Title: new("T")}, "goal": {Goal: new("G")}, "Done when": {DoneWhen: new("D")}, "kind": {Kind: new("small")},
		"the mark away with a goal": {Mode: new("guided"), Goal: new("G")},
	} {
		if _, err := d.Shape(id, sh); !errors.Is(err, cards.ErrInvalid) || !strings.Contains(err.Error(), "laptop") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := d.Shape(id, cards.Shape{Mode: new("guided")}); err != nil || d.get(id).Mode != nil {
		t.Errorf("the mark away: %v", err)
	}
	if _, err := d.Shape(id, cards.Shape{Goal: new("G")}); err != nil {
		t.Errorf("a guided card: %v", err)
	}
}

func TestTheOperatorChangesTheWordsOfACardMarkedOnAnotherMachine(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.marked("the map")
	d.markIsOf(id, "laptop")
	if c, err := d.Edit(id, cards.Edit{Goal: new("Mine")}); err != nil || c.Goal != "Mine" {
		t.Errorf("%q, %v", c.Goal, err)
	}
}

func TestMarkedCardsStandFirstInReady(t *testing.T) {
	d := newAutonomousDesk(t)
	guided := d.ready("harbor", "guided")
	first := d.shaped("first")
	d.home.clock = d.home.clock.Add(time.Minute)
	last := d.shaped("last")
	var got []string
	list, err := d.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if c.Column == cards.Ready {
			got = append(got, c.ID)
		}
	}
	if want := []string{first, last, guided}; !slices.Equal(got, want) {
		t.Errorf("Ready has %v, want %v", got, want)
	}
}

func TestTheEndOfAnAutonomousCard(t *testing.T) {
	d := newAutonomousDesk(t)
	id := d.shaped("the map")
	d.later(StartAfter)
	d.take("m1", true)
	d.look()
	closed := noon.Add(2 * time.Hour)
	brief := &kalfa.Brief{Changed: "The map opens at the piers.", Decisions: []kalfa.Decision{{Text: "All piers.", Alternative: "the nearest"}}, See: "Open it.", Proof: "PR #4", Undo: "Revert #4."}
	for _, one := range []struct {
		task string
		end  *kalfa.End
		want kalfa.End
	}{
		{"map-done", nil, kalfa.End{Is: kalfa.EndDone}},
		{"map-drawn", &kalfa.End{Is: kalfa.EndDesign, Page: "docs/map.md"}, kalfa.End{Is: kalfa.EndDesign, Page: "docs/map.md"}},
		{"map-stuck", &kalfa.End{Is: kalfa.EndStopped, For: "payment"}, kalfa.End{Is: kalfa.EndStopped, For: "payment"}},
	} {
		d.kalfa.tasks = []kalfa.Task{{ID: one.task, Status: kalfa.StatusClosed, ClosedAt: &closed, Mode: kalfa.ModeAutonomous, End: one.end}}
		d.kalfa.close[one.task], d.kalfa.briefs = []kalfa.Part{{Name: kalfa.PartDoneWhen, Text: "holds — PR #4"}}, map[string]*kalfa.Brief{one.task: brief}
		d.task(id, one.task)
		d.overviewAnew()
		d.reread()
		for _, when := range []string{"read from kalfa", "archived by kalfa"} {
			c := d.get(id)
			if c.Column != ForYou || c.Work.Result == nil || c.Work.Result.End == nil || *c.Work.Result.End != one.want || c.Work.Result.Brief == nil || c.Work.Result.Brief.Undo != brief.Undo {
				t.Fatalf("%s, %s: %s, %+v", one.task, when, c.Column, c.Work)
			}
			d.kalfa.tasks = nil
			d.overviewAnew()
			d.reread()
		}
	}
	d.look()
	if _, err := d.Close(id, cards.Closing{How: cards.Accepted}); err != nil {
		t.Fatal(err)
	}
	d.look()
	d.waiting("accepted, and its session is told nothing of a yes that is gone", "m1", 0)
}
