package cardwork

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/closings"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/ownstart"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/realpath"
	"github.com/stevetosak/booster/internal/session"
)

// The Board with a real kalfa, in homes that each test makes. The programs come from
// the environment, each the dist/kalfa.mjs of a checkout: one that keeps Notes and
// knows the new names of the commands, and one from before both.
const (
	newKalfaEnv = "BOOSTER_TEST_KALFA"
	oldKalfaEnv = "BOOSTER_TEST_KALFA_OLD"
)

// withoutFolders names the tests with a kalfa that lists Notes and names their places by
// kalfa notes alone.
const withoutFolders = "form 2, the places by kalfa notes"

// realHome is a machine with a kalfa, two Projects that go to the other machines,
// harbor and beacon, two that stay, ledger and orchard, and scratch in no repository.
type realHome struct {
	t        *testing.T
	dir      string
	apart    bool // it is one that names the places by kalfa notes
	checked  sync.Once
	client   *kalfa.Client
	projects []project.Project
}

func newRealHome(t *testing.T, env string) *realHome {
	t.Helper()
	program := os.Getenv(env)
	if program == "" {
		t.Skipf("%s names no kalfa", env)
	}
	h := &realHome{t: t, dir: t.TempDir(), apart: env == oldKalfaEnv}
	h.write("kalfa", "#!/bin/sh\necho \"$*\" >> '"+h.dir+"/runs'\n[ -f '"+h.dir+"/apart' ] && . '"+h.dir+"/apart'\n[ -f '"+h.dir+"/before' ] && . '"+h.dir+"/before'\nnode '"+program+"' \"$@\"\ncode=$?\n[ -f '"+h.dir+"/after' ] && . '"+h.dir+"/after'\nexit $code\n")
	if err := os.Chmod(filepath.Join(h.dir, "kalfa"), 0o755); err != nil {
		t.Fatal(err)
	}
	h.write("config/kalfa/config.yaml", "schema: 1\nmodules: [plans, requests]\nmachine: laptop\nsync-list: [github.com/pier/harbor, github.com/pier/beacon]\n")
	h.client = &kalfa.Client{Command: filepath.Join(h.dir, "kalfa"), Env: []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + h.dir, "XDG_CONFIG_HOME=" + h.dir + "/config", "XDG_DATA_HOME=" + h.dir + "/data",
		"XDG_STATE_HOME=" + h.dir + "/state", "XDG_CACHE_HOME=" + h.dir + "/cache", "GIT_CONFIG_NOSYSTEM=1",
	}}
	for name, key := range map[string]string{"harbor": "github.com/pier/harbor", "beacon": "github.com/pier/beacon", "ledger": "github.com/desk/ledger", "orchard": "github.com/desk/orchard", "scratch": ""} {
		dir := filepath.Join(h.dir, "src", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if key != "" {
			h.git(dir, "init", "-q")
			h.git(dir, "remote", "add", "origin", "https://"+key+".git")
		}
		h.projects = append(h.projects, project.Project{Name: name, Dir: dir})
	}
	slices.SortFunc(h.projects, func(a, b project.Project) int { return strings.Compare(a.Name, b.Name) })
	return h
}

// withoutFolders has it be a kalfa that lists Notes and does not know --folder.
func (h *realHome) withoutFolders() {
	h.apart = true
	h.write("apart", `case "$*" in *--folder*) echo "kalfa planner note list: Unknown option '--folder'" >&2; exit 2 ;; esac`)
}

// asksAsItShould: booster runs kalfa notes only for a kalfa that does not name the places
// with its Notes. Every test with a store ends with it.
func (h *realHome) asksAsItShould() {
	b, _ := os.ReadFile(filepath.Join(h.dir, "runs"))
	var notes, folders int
	for run := range strings.Lines(string(b)) {
		if strings.HasPrefix(run, "notes ") {
			notes++
		}
		if strings.Contains(run, "note list") && strings.Contains(run, "--folder=") {
			folders++
		}
	}
	switch {
	case !h.apart && (notes > 0 || folders == 0):
		h.t.Errorf("%d runs of kalfa notes and %d lists with the places", notes, folders)
	case h.apart && (notes == 0 || folders != 1):
		h.t.Errorf("%d runs of kalfa notes, and --folder was tried %d times", notes, folders)
	}
}

func (h *realHome) git(dir string, args ...string) {
	h.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, h.client.Env
	if out, err := cmd.CombinedOutput(); err != nil {
		h.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (h *realHome) write(name, text string) {
	h.t.Helper()
	path := filepath.Join(h.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

// kalfa runs a command as a person does it, in a Project or with "" outside all.
func (h *realHome) kalfa(dir, stdin string, args ...string) {
	h.t.Helper()
	cmd := exec.Command(h.client.Command, args...)
	if dir = filepath.Join(h.dir, "src", dir); dir == filepath.Join(h.dir, "src") {
		dir = "/"
	}
	cmd.Dir, cmd.Env, cmd.Stdin = dir, h.client.Env, strings.NewReader(stdin)
	if out, err := cmd.CombinedOutput(); err != nil {
		h.t.Fatalf("kalfa %v: %v\n%s", args, err, out)
	}
}

const oldCard = `{"schema":1,"id":%q,"project":%q,"machine":"desk","column":"inbox","notes":[{"text":"Sweep the pier","written":"2026-01-05T09:12:44.123456789Z"}]}`

// keepCards has homes hold cards as files, as those from before the Note do.
func (h *realHome) keepCards(shared, local bool) {
	h.t.Helper()
	if shared {
		h.write("data/kalfa/memory-shared/format.yaml", "format: 6\n")
		h.write("data/kalfa/memory-shared/projects/github.com/pier/beacon/notes/aaaaaaaa.json", fmt.Sprintf(oldCard, "aaaaaaaa", "beacon"))
	}
	if local {
		h.write("data/kalfa/memory/format.yaml", "format: 6\n")
		h.write("data/kalfa/memory/notes/bbbbbbbb.json", fmt.Sprintf(oldCard, "bbbbbbbb", "scratch"))
	}
}

// state is booster's folder for this machine, where kalfa's move looks for it.
func (h *realHome) state() string { return filepath.Join(h.dir, "state", "booster") }

// store is a core that starts with the homes.
func (h *realHome) store() *cards.Store {
	h.t.Helper()
	h.checked.Do(func() { h.t.Cleanup(h.asksAsItShould) })
	list := func() ([]project.Project, error) { return h.projects, nil }
	s := cards.New(h.state(), Places{Projects: list, List: h.client.ListNotesOf, Notes: h.client.Notes, All: h.client.AllNotes}, nil)
	s.UseNotes(h.client)
	if err := s.Load(); err != nil {
		h.t.Fatal(err)
	}
	return s
}

// files are the cards and topics in the places for notes, with the form of each.
func (h *realHome) files() map[string]int {
	h.t.Helper()
	out := map[string]int{}
	_ = filepath.WalkDir(filepath.Join(h.dir, "data"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Base(filepath.Dir(path)) != "notes" {
			return err
		}
		var head struct{ Schema int }
		b, _ := os.ReadFile(path)
		if err := json.Unmarshal(b, &head); err != nil {
			h.t.Errorf("%s: %v", path, err)
		}
		rel, _ := filepath.Rel(filepath.Join(h.dir, "data", "kalfa"), path)
		out[rel] = head.Schema
		return nil
	})
	if len(out) == 0 {
		h.t.Error("no card has a file")
	}
	return out
}

// note is a Note as kalfa lists it.
func (h *realHome) note(id string) map[string]any {
	h.t.Helper()
	list, err := h.client.ListNotes(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	for _, n := range list.Notes {
		if n.ID == id {
			return n.Fields
		}
	}
	return nil
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// yes makes a change again with the Operator's yes to what goes to other machines.
func yes[T any](t *testing.T, change func(yes string) (T, error)) T {
	t.Helper()
	out, err := change("")
	var share *cards.ShareError
	if errors.As(err, &share) {
		out, err = change(share.Share.Yes)
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestTheBoardWithARealKalfa does every action of the Board, and after each group of
// them reads the homes anew, as the next core does: what it finds is what the store
// said.
func TestTheBoardWithARealKalfa(t *testing.T) {
	for _, k := range []struct {
		name, env     string
		shared, local bool // the home holds cards as files
	}{
		{"form 2", newKalfaEnv, false, false},
		{withoutFolders, newKalfaEnv, false, false},
		{"form 1", newKalfaEnv, true, true},
		{"form 1 of an old kalfa", oldKalfaEnv, true, true},
		{"only the Shared home has Notes", newKalfaEnv, false, true},
		{"only the Local home has Notes", newKalfaEnv, true, false},
	} {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()
			h := newRealHome(t, k.env)
			if k.name == withoutFolders {
				h.withoutFolders()
			}
			h.keepCards(k.shared, k.local)
			everyAction(t, h)
			for path, form := range h.files() {
				inFiles := k.local
				if strings.HasPrefix(path, "memory-shared") {
					inFiles = k.shared
				}
				if (form == 1) != inFiles {
					t.Errorf("%s has the form %d", path, form)
				}
			}
		})
	}
}

func everyAction(t *testing.T, h *realHome) {
	s := h.store()
	same := func(when string) {
		t.Helper()
		if p := s.Problems(); len(p) > 0 {
			t.Errorf("%s: %q", when, p)
		}
		next := h.store()
		for _, l := range [][2]any{{s.List(), next.List()}, {s.Topics(), next.Topics()}, {s.Archive(), next.Archive()}} {
			a, _ := json.MarshalIndent(l[0], "", " ")
			b, _ := json.MarshalIndent(l[1], "", " ")
			was, now := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
			for i := range min(len(was), len(now)) {
				if was[i] != now[i] {
					t.Errorf("%s: the next core reads%s\nand not%s", when, strings.Join(now[max(i-4, 0):i+1], "\n"), was[i])
					break
				}
			}
			if len(was) != len(now) {
				t.Errorf("%s: the next core reads %d lines and not %d", when, len(now), len(was))
			}
		}
	}
	add := func(project, text string) string {
		t.Helper()
		return must(s.Add(cards.Draft{Project: project, Text: text, Context: "the harbor", Of: "harbor"}))(t).ID
	}
	get := func(id string) cards.Card { t.Helper(); return must(s.Get(id))(t) }

	// Notes of each kind of Project, and the Operator's changes of one.
	gate, buoy, rope, tree, loose := add("harbor", "Open the gate"), add("harbor", "Paint the buoy"), add("beacon", "Coil the rope"), add("ledger", "Count the trees"), add("scratch", "A loose end")
	must(s.Edit(gate, cards.Edit{Text: new("Open the gate\n\nat noon"), Title: new("The gate"), Goal: new("It opens"), DoneWhen: new("It stands open")}))(t)
	must(s.Edit(gate, cards.Edit{Goal: new("")}))(t)
	if c := get(gate); c.Notes[0].Text != "Open the gate\n\nat noon" || c.Title != "The gate" || c.Goal != "" || !slices.Equal(c.Yours, []cards.Part{cards.PartTitle, cards.PartDoneWhen}) || !c.Shared || !c.Fresh {
		t.Errorf("the edited card: %+v", c)
	}
	same("after the edits")

	// An agent shapes and links; what the Operator gave stays theirs.
	must(s.Shape(buoy, cards.Shape{Title: new("The buoy"), Goal: new("It is red"), TopicName: new("Paint"), TopicAbout: new("what needs paint")}))(t)
	if _, err := s.Shape(gate, cards.Shape{Title: new("Another")}); !errors.Is(err, cards.ErrYours) {
		t.Errorf("an agent's title on the Operator's: %v", err)
	}
	must(s.Shape(rope, cards.Shape{Mark: &cards.Mark{Kind: cards.Built, Reason: "it is coiled", Proof: "a1b2c3"}}))(t)
	must(s.RefuseMark(rope))(t)
	must(s.Shape(tree, cards.Shape{Mark: &cards.Mark{Kind: cards.Built, Reason: "they are counted", Proof: "d4e5f6"}}))(t)
	must(s.Close(tree, cards.Closing{How: cards.Built}))(t)
	must(s.PutBack(tree, cards.Back{Mark: true}))(t)
	same("after the marks")

	// A topic and its cards: by hand, for later, and the sort.
	paint := get(buoy).Topic
	must(s.Place(gate, cards.Place{Topic: &paint}))(t)
	must(s.Place(gate, cards.Place{Later: new(true)}))(t)
	if c := get(gate); !c.Later || c.Topic != paint {
		t.Errorf("a card for later: %+v", c)
	}
	must(s.Place(gate, cards.Place{Later: new(false)}))(t)
	must(s.EditTopic(cards.Operator, paint, new("Paint and gates"), nil))(t)
	empty := must(s.AddTopic(cards.Operator, loose, "Ends", "loose ones"))(t)
	must(s.Place(loose, cards.Place{Topic: &empty.ID}))(t)
	n1, n2 := add("ledger", "Number the pages"), add("orchard", "Number the rows")
	refused, err := s.Sort(cards.Sorting{At: time.Now(), About: map[string]string{"Numbers": "what is counted"}, Cards: []cards.Found{{Card: n1, Title: "Pages", Topic: "Numbers"}, {Card: n2, Title: "Rows", Goal: "Each has one", Topic: "Numbers"}}})
	if err != nil || len(refused) > 0 {
		t.Fatalf("the sort: %v, %v", refused, err)
	}
	if a, b := get(n1), get(n2); a.Topic == "" || a.Topic != b.Topic || b.Goal != "Each has one" {
		t.Errorf("the sorted cards: %+v, %+v", a, b)
	}
	same("after the sort")

	// Ready: the order, the start, a wait, and the work.
	must(s.Place(gate, cards.Place{Column: new(cards.Ready)}))(t)
	must(s.Place(loose, cards.Place{Column: new(cards.Ready)}))(t)
	must(s.Place(rope, cards.Place{Column: new(cards.Ready), Before: &gate}))(t)
	order := func() (out []string) {
		for _, c := range s.List() {
			if c.Column == cards.Ready {
				out = append(out, c.ID)
			}
		}
		return out
	}
	if got := order(); !slices.Equal(got, []string{rope, gate, loose}) {
		t.Errorf("Ready: %v", got)
	}
	_, starts := s.Board()
	if !starts.Here(get(gate)) || starts.Waiting[gate] {
		t.Errorf("the gate does not start here: %+v, %+v", get(gate), starts)
	}
	given := must(s.Give(gate, *get(gate).Approved, cards.Session{ID: "m1", Title: "the desk"}))(t)
	if err := s.Came(gate, given, cards.Taken); err != nil {
		t.Fatal(err)
	}
	must(s.Wait(gate, rope, "the rope holds it"))(t)
	must(s.Unwait(gate))(t)
	must(s.Link(gate, cards.Links{Task: &cards.Task{ID: "feat-gate"}, PullRequest: new("https://github.com/pier/harbor/pull/7")}))(t)
	must(s.SendBack(gate, "It squeaks", cards.Session{ID: "m1", Title: "the desk", Project: "harbor"}, *get(gate).Task))(t)
	same("after the start")
	must(s.Accept(gate, cards.Result{Verdict: "holds", Proof: "it opens", Done: "a hinge"}))(t)
	if c := get(gate); c.Closed == nil || c.Closed.How != cards.Accepted || c.Closed.Verdict != "holds" || c.Closed.Result != "it opens" || c.Closed.Done != "a hinge" || c.Task.ID != "feat-gate" || c.PullRequest == "" {
		t.Errorf("the accepted card: %+v", c)
	}
	if _, _, err := s.GiveAgain(rope); err != nil {
		t.Fatal(err)
	}
	must(s.Send([]string{rope}, func([]cards.Card) (cards.Session, error) {
		return cards.Session{ID: "s9", Title: "by hand", Project: "beacon"}, nil
	}))(t)
	must(s.Close(loose, cards.Closing{Result: "tied"}))(t)
	same("after the close")

	// Several cards as one, and the way back.
	a, b := add("harbor", "Wash the deck"), add("harbor", "Dry the deck")
	deck := must(s.Merge([]string{a, b}, false, ""))(t)
	if len(deck.Notes) != 2 || len(deck.Joined.Cards) != 2 {
		t.Errorf("the merged card: %+v", deck)
	}
	if _, err := s.Get(a); !errors.Is(err, cards.ErrNotFound) {
		t.Errorf("a part is still a card: %v", err)
	}
	same("after the merge")
	must(s.Split(deck.ID, ""))(t)
	if get(a).Notes[0].Text != "Wash the deck" || get(b).Notes[0].Context != "the harbor" {
		t.Errorf("the parts: %+v, %+v", get(a), get(b))
	}
	plan := must(s.TopicToReady(get(n1).Topic, "", ""))(t)
	if plan.Column != cards.Ready || !plan.IsPlan() {
		t.Errorf("the topic as a Plan: %+v", plan)
	}
	same("after the Plan")
	must(s.Place(plan.ID, cards.Place{Column: new(cards.Inbox)}))(t)
	if get(n1).Topic == "" || get(n2).Column != cards.Inbox {
		t.Errorf("the topic again: %+v, %+v", get(n1), get(n2))
	}

	// From this machine to the others and back, with the Operator's yes.
	if _, err := s.Edit(n1, cards.Edit{Project: new("beacon")}); err == nil {
		t.Error("a card goes to the other machines without a yes")
	}
	yes(t, func(yes string) (cards.Card, error) {
		return s.Edit(n1, cards.Edit{Project: new("beacon"), Share: yes})
	})
	if c := get(n1); !c.Shared || c.Project != "beacon" || c.Topic != "" {
		t.Errorf("the card that went: %+v", c)
	}
	same("after the way out")
	must(s.Edit(n1, cards.Edit{Project: new("scratch")}))(t)
	if get(n1).Shared {
		t.Error("the card did not come back")
	}
	if err := s.DeleteTopic(paint); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(b); err != nil {
		t.Fatal(err)
	}
	if get(buoy).Topic != "" {
		t.Error("a card is in a topic that is gone")
	}
	same("at the end")
}

// follow runs the store as the core does, until the test ends.
func (h *realHome) follow(s *cards.Store) {
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		s.Run(ctx)
	}()
	h.t.Cleanup(func() { cancel(); <-ended })
	time.Sleep(300 * time.Millisecond) // the folders are watched
}

// within waits until something is so, and fails after the limit.
func within(t *testing.T, limit time.Duration, what string, is func() bool) {
	t.Helper()
	start := time.Now()
	for !is() {
		if time.Since(start) > limit {
			t.Fatalf("not within %s: %s", limit, what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func texts(s *cards.Store) []string {
	var out []string
	for _, c := range s.List() {
		for _, n := range c.Notes {
			out = append(out, n.Text)
		}
	}
	slices.Sort(out)
	return out
}

// onApply is a piece of shell for a run that writes.
const onApply = `case "$*" in *"note apply"*) %s ;; esac`

// TestAWriteThatFailsLosesNoText: kalfa fails before it writes, or writes and never
// answers. The Board shows the change at once, also in the next core, and kalfa has one
// Note with the last words of the Operator in the end.
func TestAWriteThatFailsLosesNoText(t *testing.T) {
	for _, f := range []struct{ name, hook, does string }{
		{"it fails", "before", "cat >/dev/null; echo 'Memory home: this change was not written, because the lock cannot be taken' >&2; exit 1"},
		{"it does not answer", "before", "exec sleep 60"},
		{"it writes and does not answer", "after", "exec sleep 60"},
	} {
		t.Run(f.name, func(t *testing.T) {
			t.Parallel()
			h := newRealHome(t, newKalfaEnv)
			h.client.Timeout = 2 * time.Second
			s := h.store()
			kept := must(s.Add(cards.Draft{Project: "harbor", Text: "It was there"}))(t).ID
			h.write(f.hook, fmt.Sprintf(onApply, f.does))
			c, err := s.Add(cards.Draft{Project: "harbor", Text: "Open the gate"})
			if err != nil {
				t.Fatalf("a note is refused while kalfa is away: %v", err)
			}
			must(s.Edit(c.ID, cards.Edit{Text: new("Open the gate at noon")}))(t)
			must(s.Edit(kept, cards.Edit{Text: new("It is still there")}))(t)
			must(s.Place(kept, cards.Place{Column: new(cards.Ready)}))(t)
			want := []string{"It is still there", "Open the gate at noon"}
			if got := texts(s); !slices.Equal(got, want) {
				t.Errorf("the Board shows %q", got)
			}
			if _, starts := s.Board(); !starts.Waiting[kept] {
				t.Error("a yes that kalfa does not have counts")
			}
			if _, err := s.Shape(kept, cards.Shape{Title: new("A title")}); !errors.Is(err, cards.ErrWaits) {
				t.Errorf("an agent changes what waits: %v", err)
			}
			if p := s.Problems(); len(p) != 1 || !strings.Contains(p[0], "2 changes of yours wait for kalfa") {
				t.Errorf("the Operator is told %q", p)
			}
			s = h.store() // the next core
			if got := texts(s); !slices.Equal(got, want) {
				t.Errorf("the next core shows %q", got)
			}
			if err := os.Remove(filepath.Join(h.dir, f.hook)); err != nil {
				t.Fatal(err)
			}
			h.follow(s)
			within(t, 20*time.Second, "kalfa has what waited", func() bool { _, starts := s.Board(); return len(s.Problems()) == 0 && !starts.Waiting[kept] })
			list, err := h.client.ListNotes(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, n := range list.Notes {
				for _, w := range n.Fields["words"].([]any) {
					got = append(got, w.(map[string]any)["text"].(string))
				}
			}
			if slices.Sort(got); !slices.Equal(got, want) || h.note(kept)["state"] != "ready" {
				t.Errorf("kalfa has %q, and %v", got, h.note(kept))
			}
			if b, err := os.ReadFile(filepath.Join(h.state(), "cards-waiting.json")); err != nil || strings.TrimSpace(string(b)) != "{}" {
				t.Errorf("what waited is still kept: %s, %v", b, err)
			}
		})
	}
}

// TestWhatKalfaRefuses goes back to the caller, and the card is as it was.
func TestWhatKalfaRefuses(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	s := h.store()
	c := must(s.Add(cards.Draft{Project: "harbor", Text: "Open the gate"}))(t)
	h.write("before", fmt.Sprintf(onApply, `cat >/dev/null; echo "changes.0: title: it is one line" >&2; exit 1`))
	if _, err := s.Edit(c.ID, cards.Edit{Title: new("The gate")}); !errors.Is(err, kalfa.ErrRefused) {
		t.Errorf("a refused edit: %v", err)
	}
	if now := must(s.Get(c.ID))(t); now.Title != "" || len(s.Problems()) > 0 {
		t.Errorf("the card is %+v, and the Operator is told %q", now, s.Problems())
	}
}

// TestTwoWritesAtOnce: somebody changes the Note after booster read it. booster's
// change is made on the Note as it is then, and both stay.
func TestTwoWritesAtOnce(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	s := h.store()
	c := must(s.Add(cards.Draft{Project: "harbor", Text: "Open the gate"}))(t)
	marker := filepath.Join(h.dir, "once")
	h.write("before", fmt.Sprintf(onApply, "if [ ! -f '"+marker+"' ]; then : > '"+marker+"'; ( cd '"+h.dir+"/src/harbor'; '"+h.client.Command+"' planner note change "+c.ID+" --goal 'It opens' </dev/null ) >/dev/null 2>&1; fi"))
	must(s.Edit(c.ID, cards.Edit{Title: new("The gate")}))(t)
	if now := must(s.Get(c.ID))(t); now.Title != "The gate" || now.Goal != "It opens" {
		t.Errorf("the card is %+v", now)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("nobody changed the Note in between")
	}
}

// TestAChangeFromOutsideShows within two seconds, in both forms.
func TestAChangeFromOutsideShows(t *testing.T) {
	const limit = 2 * time.Second
	t.Run("form 2", func(t *testing.T) {
		t.Parallel()
		h := newRealHome(t, newKalfaEnv)
		s := h.store()
		c := must(s.Add(cards.Draft{Project: "harbor", Text: "Open the gate"}))(t)
		h.follow(s)
		h.kalfa("harbor", "", "planner", "note", "change", c.ID, "--title", "The gate")
		within(t, limit, "the title from outside", func() bool { c, _ := s.Get(c.ID); return c.Title == "The gate" })
		h.kalfa("", "It drips", "planner", "note", "add", "--layer", "machine", "--title", "The tap")
		within(t, limit, "a Note from outside", func() bool { return len(s.List()) == 2 })
	})
	t.Run("form 1", func(t *testing.T) {
		t.Parallel()
		h := newRealHome(t, newKalfaEnv)
		h.keepCards(true, true)
		s := h.store()
		h.follow(s)
		h.write("data/kalfa/memory-shared/projects/github.com/pier/beacon/notes/cccccccc.json", fmt.Sprintf(oldCard, "cccccccc", "beacon"))
		within(t, limit, "a card from outside", func() bool { _, err := s.Get("cccccccc"); return err == nil })
	})
}

// move has kalfa make Notes of the cards of both homes. The other machine is one that
// the Shared home knows.
func (h *realHome) move() {
	h.t.Helper()
	home := filepath.Join(h.dir, "data", "kalfa", "memory-shared")
	h.git(home, "init", "-q")
	h.git(home, "add", "format.yaml")
	h.git(home, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "start", "--", "format.yaml")
	h.git(home, "update-ref", "refs/remotes/kalfa/machines/desk", "HEAD")
	h.kalfa("", "", "planner", "note", "migrate", "--yes")
}

// TestTheMoveOfTheHomes: while booster runs, the homes become ones with Notes. Every
// card shows as before, and one that an agent got is not given again, also by the next
// core. One that another machine starts can start here.
func TestTheMoveOfTheHomes(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.keepCards(true, true)
	h.write("data/kalfa/memory-shared/projects/github.com/pier/beacon/notes/dddddddd.json",
		`{"schema":1,"id":"dddddddd","machine":"desk","column":"ready","approved":"2026-01-06T10:00:00.987654321+01:00","readyOn":"desk","notes":[{"text":"Light the lamp","written":"2026-01-05T09:12:44.123456789Z"}],"fromLater":{"a":1}}`)
	s := h.store()
	gate := must(s.Add(cards.Draft{Project: "harbor", Text: "Open the gate", Context: "the ledger", Of: "ledger"}))(t).ID
	must(s.Shape(gate, cards.Shape{Title: new("The gate"), TopicName: new("Gates")}))(t)
	must(s.Place(gate, cards.Place{Column: new(cards.Ready)}))(t)
	must(s.Link(gate, cards.Links{PullRequest: new("https://github.com/desk/ledger/pull/7")}))(t)
	given := must(s.Give(gate, *must(s.Get(gate))(t).Approved, cards.Session{ID: "m1", Title: "the desk"}))(t)
	if err := s.Came(gate, given, cards.Taken); err != nil {
		t.Fatal(err)
	}
	h.follow(s)
	before, err := json.Marshal([]any{s.List(), s.Topics()})
	if err != nil {
		t.Fatal(err)
	}
	noAdded := func(s *cards.Store) string { // only a Note says when it was made
		list := s.List()
		for i := range list {
			list[i].Added = time.Time{}
		}
		b, _ := json.Marshal([]any{list, s.Topics()})
		return string(b)
	}
	h.move()
	within(t, 2*time.Second, "the Notes show", func() bool { c, _ := s.Get(gate); return !c.Added.IsZero() })
	stays := func(when string, s *cards.Store) {
		t.Helper()
		if got := noAdded(s); got != string(before) {
			t.Errorf("%s the Board is\n%s\nand was\n%s", when, got, before)
		}
		list, starts := s.Board()
		c := list[slices.IndexFunc(list, func(c cards.Card) bool { return c.ID == gate })]
		if g, ok := starts.Given[gate]; !ok || g.State != cards.Taken || !g.For(c) || !starts.Here(c) {
			t.Errorf("%s the card would be given again: %+v, %+v", when, starts, c)
		}
		if _, err := s.Give(gate, *c.Approved, cards.Session{ID: "m2"}); !errors.Is(err, cards.ErrOnItsWay) {
			t.Errorf("%s the card is given again: %v", when, err)
		}
		if p := s.Problems(); len(p) > 0 {
			t.Errorf("%s the Operator is told %q", when, p)
		}
	}
	stays("after the move", s)
	stays("in the next core", h.store())

	lamp := must(s.Get("dddddddd"))(t)
	if _, starts := s.Board(); !starts.Elsewhere(lamp) {
		t.Errorf("the lamp starts here already: %+v", lamp)
	}
	again, _, err := s.GiveAgain("dddddddd")
	if err != nil {
		t.Fatal(err)
	}
	if _, starts := s.Board(); !starts.Here(again) || again.Approved.Equal(*lamp.Approved) {
		t.Errorf("the lamp does not start here: %+v", again)
	}
	if block := h.note("dddddddd")["booster"].(map[string]any); fmt.Sprint(block["unknown"]) != "map[fromLater:map[a:1]]" {
		t.Errorf("what booster does not know did not stay: %v", block)
	}

	// The way back, with what changed in between.
	must(s.Edit("aaaaaaaa", cards.Edit{Goal: new("It is seen from afar")}))(t)
	moved := noAdded(s)
	h.kalfa("", "", "planner", "note", "migrate", "--back")
	within(t, 2*time.Second, "the cards are files again", func() bool { c, _ := s.Get(gate); return c.Added.IsZero() })
	if got := noAdded(s); got != moved {
		t.Errorf("after the way back the Board is\n%s\nand was\n%s", got, moved)
	}
	must(s.Edit("aaaaaaaa", cards.Edit{Title: new("The beacon")}))(t)
	if got := noAdded(h.store()); got != noAdded(s) || len(s.Problems()) > 0 {
		t.Errorf("the next core shows\n%s\nand this one\n%s\nwith %q", got, noAdded(s), s.Problems())
	}
}

// TestTheMoveWhileBoosterWaits: a question to kalfa failed, so booster waits before the
// next one, longer after each. The homes change their form in that time, and the Board
// has all its cards at every moment, also while kalfa still gives no answer.
func TestTheMoveWhileBoosterWaits(t *testing.T) {
	for _, answers := range []bool{true, false} {
		t.Run(fmt.Sprintf("kalfa answers again: %t", answers), func(t *testing.T) {
			t.Parallel()
			h := newRealHome(t, newKalfaEnv)
			h.keepCards(true, true)
			s := h.store()
			must(s.Add(cards.Draft{Project: "harbor", Text: "Open the gate"}))(t)
			h.follow(s)
			fails := `case "$*" in *"note list"*) echo 'the lock cannot be taken' >&2; exit 1 ;; esac`
			h.write("before", fails)
			h.write("data/kalfa/memory/notes/cccccccc.json", fmt.Sprintf(oldCard, "cccccccc", "scratch")) // a reason to ask
			within(t, 2*time.Second, "the question fails", func() bool { return len(s.List()) == 4 && len(s.Problems()) > 0 })
			time.Sleep(3300 * time.Millisecond) // it failed three times, and the next one is in four seconds
			isNote := func() bool { c, err := s.Get("cccccccc"); return err == nil && !c.Added.IsZero() }
			all := func(when string) {
				t.Helper()
				if n := len(s.List()); n != 4 {
					t.Fatalf("%s the Board has %d cards of 4: %q", when, n, s.Problems())
				}
			}
			if answers {
				if err := os.Remove(filepath.Join(h.dir, "before")); err != nil {
					t.Fatal(err)
				}
			}
			moved := make(chan struct{})
			go func() { defer close(moved); h.move() }()
			for done := false; !done; time.Sleep(5 * time.Millisecond) {
				select {
				case <-moved:
					done = true
				default:
				}
				all("during the move")
			}
			if !answers {
				for range 100 {
					all("after the move, with no answer,")
					time.Sleep(5 * time.Millisecond)
				}
				if _, err := s.Edit("cccccccc", cards.Edit{Title: new("The lamp")}); err == nil {
					t.Error("a card file is written over a Note")
				}
				if err := os.Remove(filepath.Join(h.dir, "before")); err != nil {
					t.Fatal(err)
				}
			}
			limit := 2 * time.Second
			if !answers {
				limit = 10 * time.Second // the next try
			}
			within(t, limit, "the Notes show", func() bool { all("until the Notes show"); return isNote() })
			if answers { // the way back, in the same wait
				h.write("before", fails)
				h.kalfa("", "", "planner", "note", "change", "cccccccc", "--title", "The lamp")
				within(t, 2*time.Second, "the question fails again", func() bool { return len(s.Problems()) > 0 })
				time.Sleep(3300 * time.Millisecond)
				if err := os.Remove(filepath.Join(h.dir, "before")); err != nil {
					t.Fatal(err)
				}
				h.kalfa("", "", "planner", "note", "migrate", "--back")
				within(t, limit, "the files show", func() bool { all("until the files show"); return !isNote() })
			}
			if p := s.Problems(); len(p) > 0 {
				t.Errorf("the Operator is told %q", p)
			}
		})
	}
}

// TestNotesThatKalfaWrote: what has no words of the Operator's, an id that is a slug,
// the Personal layer, and the states that only kalfa gives.
func TestNotesThatKalfaWrote(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	add := func(args ...string) {
		h.t.Helper()
		h.kalfa("", "Change the washer.", append([]string{"planner", "note", "add"}, args...)...)
	}
	add("--layer", "machine", "--title", "The tap", "--id", "fix-the-tap")
	add("--layer", "personal", "--title", "The boat", "--id", "the-boat", "--state", "deferred", "--when", "the spring")
	add("--layer", "machine", "--title", "The roof", "--id", "the-roof")
	add("--layer", "machine", "--title", "The door", "--id", "the-door")
	h.kalfa("", "", "planner", "note", "change", "the-roof", "--state", "dropped", "--result", "it holds")
	h.kalfa("", "", "planner", "note", "change", "the-door", "--state", "done", "--result", "it shuts")
	s := h.store()
	get := func(id string) cards.Card { t.Helper(); return must(s.Get(id))(t) }
	if c := get("fix-the-tap"); c.Title != "The tap" || c.Body != "Change the washer." || len(c.Notes) != 0 || c.Added.IsZero() || c.Project != "" || c.Name() != "The tap" {
		t.Errorf("a Note with no words: %+v", c)
	}
	if c := get("the-boat"); !c.Personal || get("fix-the-tap").Personal || !c.Later || c.Condition != "the spring" || c.Column != cards.Inbox {
		t.Errorf("a deferred one: %+v", c)
	}
	if c := get("the-roof"); c.Column != cards.Done || c.Closed.How != cards.Dropped || c.Closed.Result != "it holds" {
		t.Errorf("a dropped one: %+v", c)
	}
	if c := get("the-door"); c.Closed.How != cards.InKalfa || c.Closed.Result != "it shuts" {
		t.Errorf("one that is done: %+v", c)
	}
	// They are cards like the others.
	must(s.Place("the-boat", cards.Place{Later: new(false)}))(t)
	if n := h.note("the-boat"); n["state"] != "inbox" || n["condition"] != nil || n["layer"] != "personal" {
		t.Errorf("the one that is for now: %v", n)
	}
	must(s.Edit("fix-the-tap", cards.Edit{Text: new("It drips"), Goal: new("It is dry")}))(t)
	if n := h.note("fix-the-tap"); fmt.Sprint(n["yours"]) != "[goal]" || n["body"] != "Change the washer." || len(n["words"].([]any)) != 1 {
		t.Errorf("the edited one: %v", n)
	}
	must(s.PutBack("the-roof", cards.Back{}))(t)
	if n := h.note("the-roof"); n["state"] != "inbox" || n["closed"] != nil {
		t.Errorf("the one that came back: %v", n)
	}
	yes(t, func(yes string) (cards.Card, error) {
		return s.Edit("the-boat", cards.Edit{Project: new("harbor"), Share: yes})
	})
	if n := h.note("the-boat"); n["layer"] != "project" || n["shared"] != true {
		t.Errorf("the one that got a Project: %v", n)
	}
	must(s.Merge([]string{"fix-the-tap", "the-roof"}, false, ""))(t)
	if len(s.Problems()) > 0 {
		t.Errorf("the Operator is told %q", s.Problems())
	}
}

func TestACardOfAnAgentWithARealKalfa(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	s := h.store()
	own := must(s.Add(cards.Draft{Project: "harbor", Text: "Paint the gate"}))(t).ID
	must(s.Shape(own, cards.Shape{Title: new("The gate"), TopicName: new("Paint")}))(t)
	topic := must(s.Get(own))(t).Topic
	for _, args := range [][]string{{"--title", "The hinge", "--id", "the-hinge", "--topic", topic}, {"--title", "The lock", "--id", "the-lock"}, {"--title", "The bell", "--id", "the-bell", "--state", "deferred", "--when", "the spring"}} {
		h.kalfa("harbor", "It is loose.", append([]string{"planner", "note", "add"}, args...)...)
	}
	s = h.store()
	agents := func(id string, want bool) {
		t.Helper()
		if c := must(h.store().Get(id))(t); c.Agents != want {
			t.Errorf("%s is an agent's: %v, with %v", id, c.Agents, c.Yours)
		}
	}
	agents(own, false)
	for _, id := range []string{"the-hinge", "the-lock", "the-bell"} {
		agents(id, true)
		before := h.note(id)
		must(s.Place(id, cards.Place{Mine: new(true)}))(t)
		agents(id, false)
		if c := must(h.store().Get(id))(t); c.Topic != text(before["topic"]) || c.Later != (id == "the-bell") || c.Column != cards.Inbox {
			t.Errorf("%s moved: %+v", id, c)
		}
		must(s.Place(id, cards.Place{Mine: new(false)}))(t)
		agents(id, true)
	}
	must(s.Place("the-lock", cards.Place{Topic: &topic}))(t)
	agents("the-lock", false)
	must(s.Place("the-lock", cards.Place{Topic: new(""), Mine: new(false)}))(t)
	agents("the-lock", true)

	if _, err := s.Close(own, cards.Closing{How: cards.Dropped}); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("a card of the Operator is closed as not to be done: %v", err)
	}
	must(s.Close("the-lock", cards.Closing{How: cards.Dropped}))(t)
	if n := h.note("the-lock"); n["state"] != "dropped" {
		t.Errorf("the closed one: %v", n)
	}
	must(s.PutBack("the-lock", cards.Back{}))(t)
	agents("the-lock", true)

	if plan := must(s.TopicToReady(topic, "", ""))(t); len(plan.Joined.Cards) != 1 || plan.Joined.Cards[0].ID != own {
		t.Errorf("the Plan of the topic: %+v", plan.Joined)
	}
	if c := must(s.Get("the-hinge"))(t); c.Column != cards.Inbox || !c.Agents {
		t.Errorf("the agent's card of that topic: %+v", c)
	}
	if len(s.Problems()) > 0 {
		t.Errorf("the Operator is told %q", s.Problems())
	}
}

func text(v any) string { s, _ := v.(string); return s }

// TestATopicFollowsWithAClick: the Projects of a topic's cards go to the other machines
// one after the other. The cards keep their topic, whose own words go only after the
// Operator read them.
func TestATopicFollowsWithAClick(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	s := h.store()
	a, b := must(s.Add(cards.Draft{Project: "ledger", Text: "Count the trees"}))(t).ID, must(s.Add(cards.Draft{Project: "orchard", Text: "Count the rows"}))(t).ID
	must(s.Shape(a, cards.Shape{TopicName: new("Counting"), TopicAbout: new("what is counted")}))(t)
	topic := must(s.Get(a))(t).Topic
	must(s.Place(b, cards.Place{Topic: &topic}))(t)
	for _, name := range []string{"ledger", "orchard"} {
		h.kalfa(name, "", "sync", "add", "--yes")
		s = h.store()
		if must(s.Get(a))(t).Topic != topic || must(s.Get(b))(t).Topic != topic {
			t.Fatalf("after %s went a card lost its topic", name)
		}
	}
	if got := s.Topics(); len(got) != 1 || !got[0].MayGo || got[0].Of != cards.OfLocal || len(s.Problems()) != 1 {
		t.Fatalf("the topic is %+v, and the Operator is told %q", got, s.Problems())
	}
	must(s.Shape(a, cards.Shape{Goal: new("It is counted")}))(t) // the cards change as before
	if _, err := s.LetTopicGo(topic, "Counting", "other words"); !errors.Is(err, cards.ErrInvalid) {
		t.Errorf("words go that the Operator did not read: %v", err)
	}
	if got := must(s.LetTopicGo(topic, "Counting", "what is counted"))(t); got.Of != cards.OfShared || got.MayGo || len(s.Problems()) > 0 {
		t.Errorf("the topic is %+v, and the Operator is told %q", got, s.Problems())
	}
	if must(s.Get(a))(t).Topic != topic || must(s.Get(b))(t).Topic != topic {
		t.Error("a card lost its topic")
	}
}

// TestADayStaysADay: kalfa keeps the day alone of an old deferred item. The card has
// the begin of it on this machine and says so, and a change leaves it in the Note.
func TestADayStaysADay(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	for _, id := range []string{"the-boat", "the-roof", "the-door"} {
		h.kalfa("", "", "planner", "note", "add", "--layer", "machine", "--title", id, "--id", id)
	}
	h.kalfa("", "", "planner", "note", "change", "the-roof", "--state", "dropped", "--result", "it holds")
	day := func(id, field, at string) {
		t.Helper()
		path := "data/kalfa/memory/notes/" + id + ".json"
		b, err := os.ReadFile(filepath.Join(h.dir, path))
		if err != nil {
			t.Fatal(err)
		}
		var note map[string]any
		if err := json.Unmarshal(b, &note); err != nil {
			t.Fatal(err)
		}
		note[field].(map[string]any)["at"] = at
		b, _ = json.Marshal(note)
		h.write(path, string(b))
	}
	day("the-boat", "made", "2026-11-12")
	day("the-door", "made", "2026-11-12T00:00:01Z")
	day("the-roof", "made", "2026-11-01")
	day("the-roof", "closed", time.Now().Format(time.DateOnly))
	s := h.store()
	boat, door, roof := must(s.Get("the-boat"))(t), must(s.Get("the-door"))(t), must(s.Get("the-roof"))(t)
	if want := time.Date(2026, 11, 12, 0, 0, 0, 0, time.Local); !boat.Added.Equal(want) || !boat.AddedDay || door.AddedDay {
		t.Errorf("the cards: %+v, %+v", boat, door)
	}
	if y, m, d := time.Now().Date(); !roof.Closed.At.Equal(time.Date(y, m, d, 0, 0, 0, 0, time.Local)) || !roof.Closed.Day || !roof.AddedDay {
		t.Errorf("the dropped card: %+v, %+v", roof, roof.Closed)
	}
	must(s.Edit("the-boat", cards.Edit{Goal: new("It floats"), Text: new("In the spring")}))(t)
	yes(t, func(yes string) (cards.Card, error) {
		return s.Edit("the-boat", cards.Edit{Project: new("harbor"), Share: yes})
	})
	if made := h.note("the-boat")["made"].(map[string]any); made["at"] != "2026-11-12" || h.note("the-boat")["goal"] != "It floats" {
		t.Errorf("the Note is %v", h.note("the-boat"))
	}
	if c := must(s.Get("the-boat"))(t); !c.AddedDay {
		t.Errorf("the changed card: %+v", c)
	}
}

// sharedText is all that lies in the Shared home.
func (h *realHome) sharedText() string {
	h.t.Helper()
	var out strings.Builder
	_ = filepath.WalkDir(filepath.Join(h.dir, "data", "kalfa", "memory-shared"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(path)
			out.Write(b)
		}
		return nil
	})
	return out.String()
}

// TestAProjectGoesWhileTheCoreRuns: kalfa sync add takes a Project to the other machines
// while one core runs on. Right after it, and later, a note of this machine goes to that
// Project only with the Operator's yes to its text, and a topic whose cards all went
// can follow them.
func TestAProjectGoesWhileTheCoreRuns(t *testing.T) {
	for _, k := range []struct {
		name, env     string
		shared, local bool // the home holds cards as files
	}{
		{"form 2", newKalfaEnv, false, false},
		{withoutFolders, newKalfaEnv, false, false},
		{"form 1", newKalfaEnv, true, true},
		{"form 1 of an old kalfa", oldKalfaEnv, true, true},
		{"only the Shared home has Notes", newKalfaEnv, false, true},
	} {
		home := func(t *testing.T) *realHome {
			h := newRealHome(t, k.env)
			if k.name == withoutFolders {
				h.withoutFolders()
			}
			h.keepCards(k.shared, k.local)
			return h
		}
		for _, has := range []string{"with cards", "with none", "with none whose folder stays"} {
			t.Run(k.name+", a Project "+has, func(t *testing.T) {
				t.Parallel()
				h := home(t)
				s := h.store()
				if has == "with cards" {
					must(s.Add(cards.Draft{Project: "ledger", Text: "Count the trees"}))(t)
				}
				for _, from := range []string{"scratch", "orchard"} {
					text := "A loose end of " + from
					loose := must(s.Add(cards.Draft{Project: from, Text: text}))(t).ID
					if from == "scratch" { // at once: the core has not looked since
						h.kalfa("ledger", "", "sync", "add", "--yes")
						if has == "with none whose folder stays" {
							if err := os.MkdirAll(filepath.Join(h.dir, "data/kalfa/memory/projects/github.com/desk/ledger/notes"), 0o755); err != nil {
								t.Fatal(err)
							}
						}
					}
					_, err := s.Edit(loose, cards.Edit{Project: new("ledger")})
					var share *cards.ShareError
					if !errors.As(err, &share) || share.Share.Project != "ledger" || !strings.Contains(fmt.Sprint(share.Share.Cards), text) {
						t.Errorf("a note of %s goes without a question that shows it: %v", from, err)
					}
					if strings.Contains(h.sharedText(), text) {
						t.Fatalf("a note of %s is in the Shared home without a yes", from)
					}
					yes(t, func(yes string) (cards.Card, error) {
						return s.Edit(loose, cards.Edit{Project: new("ledger"), Share: yes})
					})
					if c := must(s.Get(loose))(t); !c.Shared || !strings.Contains(h.sharedText(), text) {
						t.Errorf("with the yes the card is %+v", c)
					}
				}
				if p := s.Problems(); len(p) > 0 {
					t.Errorf("the Operator is told %q", p)
				}
			})
		}
		t.Run(k.name+", a topic", func(t *testing.T) {
			t.Parallel()
			h := home(t)
			s := h.store()
			a, b := must(s.Add(cards.Draft{Project: "ledger", Text: "Count the trees"}))(t).ID, must(s.Add(cards.Draft{Project: "orchard", Text: "Count the rows"}))(t).ID
			must(s.Shape(a, cards.Shape{TopicName: new("Counting"), TopicAbout: new("what is counted")}))(t)
			topic := must(s.Get(a))(t).Topic
			must(s.Place(b, cards.Place{Topic: &topic}))(t)
			h.follow(s)
			h.kalfa("ledger", "", "sync", "add", "--yes")
			h.kalfa("orchard", "", "sync", "add", "--yes")
			follows := func() bool { got := s.Topics(); return len(got) == 1 && got[0].MayGo }
			if k.local { // where the cards are files it goes by itself
				follows = func() bool { got := s.Topics(); return len(got) == 1 && got[0].Of == cards.OfShared }
			}
			within(t, 10*time.Second, "the topic can follow its cards", follows)
			if !k.local {
				must(s.LetTopicGo(topic, "Counting", "what is counted"))(t)
			}
			if got := s.Topics(); got[0].Of != cards.OfShared {
				t.Errorf("the topic is %+v", got)
			}
			// A look in the middle of kalfa sync add finds a Project whose Notes are not moved yet.
			within(t, 10*time.Second, "the Operator is told of no problem", func() bool { return len(s.Problems()) == 0 })
			if must(s.Get(a))(t).Topic != topic || must(s.Get(b))(t).Topic != topic {
				t.Error("a card lost its topic")
			}
		})
	}
}

// TestWhatWaitsAsksAfterAProjectWent: the Operator moved a note to a Project of this
// machine while kalfa gave no answer, and then the Project went to the others. What
// waited stays here until they say yes to its text, also in the next core.
func TestWhatWaitsAsksAfterAProjectWent(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	s := h.store()
	loose := must(s.Add(cards.Draft{Project: "scratch", Text: "A loose end"}))(t).ID
	there := must(s.Add(cards.Draft{Project: "ledger", Text: "Count the trees"}))(t).ID
	h.write("before", fmt.Sprintf(onApply, "cat >/dev/null; echo 'the lock cannot be taken' >&2; exit 1"))
	must(s.Edit(loose, cards.Edit{Project: new("ledger")}))(t)
	must(s.Edit(there, cards.Edit{Goal: new("All of them have a number")}))(t)
	fresh := must(s.Add(cards.Draft{Project: "ledger", Text: "A new thought"}))(t).ID
	if err := os.Remove(filepath.Join(h.dir, "before")); err != nil {
		t.Fatal(err)
	}
	h.kalfa("ledger", "", "sync", "add", "--yes")
	private := []string{"A loose end", "A new thought", "All of them have a number"}
	for _, when := range []string{"this core", "the next core"} {
		if when == "the next core" {
			s = h.store()
		}
		h.follow(s)
		within(t, 10*time.Second, "nothing is on its way", func() bool { return !strings.Contains(fmt.Sprint(s.Problems()), "for kalfa, and nothing is lost") })
		for _, text := range private {
			if strings.Contains(h.sharedText(), text) {
				t.Fatalf("%s sent %q without a yes", when, text)
			}
		}
		if p := fmt.Sprint(s.Problems()); !strings.Contains(p, "2 cards of ledger") || !strings.Contains(p, "goes to your other machines now") {
			t.Errorf("%s tells the Operator %s", when, p)
		}
	}
	for _, id := range []string{loose, fresh} {
		if _, err := s.Edit(id, cards.Edit{Project: new("ledger")}); !errors.As(err, new(*cards.ShareError)) {
			t.Errorf("no question: %v", err)
		}
		yes(t, func(yes string) (cards.Card, error) {
			return s.Edit(id, cards.Edit{Project: new("ledger"), Share: yes})
		})
	}
	must(s.Edit(there, cards.Edit{Goal: new("All of them have a number"), Title: new("The trees")}))(t)
	for _, text := range private {
		if !strings.Contains(h.sharedText(), text) {
			t.Errorf("%q did not go with the yes", text)
		}
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}

// TestNobodySaysWhereAProjectIs: kalfa takes changes, and does not say where the
// Projects lie. What was moved to a Project of this machine is kept and goes nowhere
// until kalfa says it.
func TestNobodySaysWhereAProjectIs(t *testing.T) {
	for _, apart := range []bool{false, true} {
		t.Run(fmt.Sprintf("by kalfa notes: %t", apart), func(t *testing.T) {
			t.Parallel()
			nobodySays(t, apart)
		})
	}
}

func nobodySays(t *testing.T, apart bool) {
	h := newRealHome(t, newKalfaEnv)
	asks := `"planner note list"*--folder*`
	if apart {
		h.withoutFolders()
		asks = `"notes "*`
	}
	s := h.store()
	add := func(text string) string {
		return must(s.Add(cards.Draft{Project: "scratch", Text: text}))(t).ID
	}
	waits, moved := add("A loose end"), add("Another end")
	h.write("before", fmt.Sprintf(onApply, "cat >/dev/null; echo 'the lock cannot be taken' >&2; exit 1"))
	must(s.Edit(waits, cards.Edit{Project: new("ledger")}))(t)
	h.write("before", `case "$*" in `+asks+`) echo 'no places' >&2; exit 1 ;; esac`)
	must(s.Edit(moved, cards.Edit{Project: new("ledger")}))(t)
	h.follow(s)
	time.Sleep(3 * time.Second)
	must(s.Edit(waits, cards.Edit{Goal: new("It is tied")}))(t)
	for _, id := range []string{waits, moved} {
		if c := must(s.Get(id))(t); c.Project != "ledger" {
			t.Errorf("the card is %+v", c)
		}
		if n := h.note(id); n["layer"] != "machine" || n["key"] != nil {
			t.Errorf("a Note went while nobody knew where: %v", n)
		}
	}
	if p := fmt.Sprint(s.Problems()); !strings.Contains(p, "2 changes of yours wait for kalfa") {
		t.Errorf("the Operator is told %s", p)
	}
	if err := os.Remove(filepath.Join(h.dir, "before")); err != nil {
		t.Fatal(err)
	}
	within(t, 15*time.Second, "the Note goes to its Project", func() bool {
		return h.note(waits)["key"] == "github.com/desk/ledger" && h.note(moved)["key"] == "github.com/desk/ledger"
	})
	if n := h.note(waits); n["layer"] != "project" || n["shared"] == true || n["goal"] != "It is tied" {
		t.Errorf("the Note is %v", n)
	}
}

// TestPutBackAsksForTheYes: a closed Plan of two Projects, of which one goes to the other
// machines since, is its cards again only with the Operator's yes to the text that goes.
func TestPutBackAsksForTheYes(t *testing.T) {
	for _, k := range []struct {
		name  string
		files bool
	}{{"form 1", true}, {"form 2", false}} {
		t.Run(k.name, func(t *testing.T) {
			h := newRealHome(t, newKalfaEnv)
			h.keepCards(k.files, k.files)
			s := h.store()
			goes, stays := must(s.Add(cards.Draft{Project: "ledger", Text: "Count the trees"}))(t).ID, must(s.Add(cards.Draft{Project: "orchard", Text: "Count the rows"}))(t).ID
			must(s.Shape(goes, cards.Shape{TopicName: new("Counting")}))(t)
			topic := must(s.Get(goes))(t).Topic
			must(s.Place(stays, cards.Place{Topic: &topic}))(t)
			plan := must(s.TopicToReady(topic, "", ""))(t).ID
			must(s.Close(plan, cards.Closing{}))(t)
			h.kalfa("ledger", "", "sync", "add", "--yes")
			s = h.store()
			before := h.files()
			var share *cards.ShareError
			for _, yes := range []string{"", "another yes"} {
				if _, err := s.PutBack(plan, cards.Back{Share: yes}); !errors.As(err, &share) {
					t.Fatalf("put back with the yes %q: %v", yes, err)
				}
				if c := must(s.Get(plan))(t); c.Closed == nil || !maps.Equal(h.files(), before) {
					t.Fatalf("with the yes %q the Plan is %+v, in %v", yes, c, h.files())
				}
			}
			if says := fmt.Sprint(share.Share.Cards); share.Share.Project != "ledger" || !strings.Contains(says, "Count the trees") || strings.Contains(says, "Count the rows") {
				t.Errorf("the question: %+v", share.Share)
			}
			must(s.PutBack(plan, cards.Back{Share: share.Share.Yes}))(t)
			for _, s := range []*cards.Store{s, h.store()} { // also as the next core reads it
				if a, b := must(s.Get(goes))(t), must(s.Get(stays))(t); a.Column != cards.Inbox || !a.Shared || b.Column != cards.Inbox || b.Shared {
					t.Errorf("the cards: %+v, %+v", a, b)
				}
			}
			for path := range h.files() {
				if goesThere := strings.HasPrefix(path, "memory-shared"); strings.Contains(path, goes) != goesThere && (strings.Contains(path, goes) || strings.Contains(path, stays)) {
					t.Errorf("a card lies at %s", path)
				}
			}
		})
	}
}

// TestTheNamesOfBothKalfas: what booster asks and what it writes into a prompt, with a
// kalfa from before the new names and with one that has them.
func TestTheNamesOfBothKalfas(t *testing.T) {
	for env, want := range map[string]string{newKalfaEnv: "kalfa agents worker", oldKalfaEnv: "kalfa worker"} {
		t.Run(env, func(t *testing.T) {
			t.Parallel()
			h := newRealHome(t, env)
			ctx, dir := context.Background(), filepath.Join(h.dir, "src", "harbor")
			if got := h.client.Spell("agents worker"); got != want {
				t.Errorf("a worker is %q, want %q", got, want)
			}
			_, tasks := h.client.Tasks(ctx, dir)
			_, _, plans := h.client.Plans(ctx, dir)
			_, _, agents := h.client.Agents(ctx, dir)
			_, _, requests := h.client.Requests(ctx, dir)
			_, _, deferred := h.client.Deferred(ctx, dir, kalfa.LayerProject)
			_, _, places := h.client.AllNotes(ctx)
			if err := errors.Join(tasks, plans, agents, requests, deferred, places); err != nil {
				t.Error(err)
			}
			if _, err := h.client.Closing(ctx, dir, "no-such-task"); err == nil || strings.Contains(err.Error(), "unknown") || strings.Contains(err.Error(), "no command") {
				t.Errorf("a Task that is not there: %v", err)
			}
		})
	}
}

// TestThePlaceOfEachFolder: kalfa names with its Notes the place of a Project that holds
// none, of one that is an Agent's, and of a folder in no repository or gone, as kalfa
// notes does. A card of each goes there.
func TestThePlaceOfEachFolder(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.write("data/kalfa/memory-shared/agents.yaml", "schema: 1\nagents:\n  harbor:\n    store: github.com/pier/harbor\n")
	h.projects = append(h.projects, project.Project{Name: "gone", Dir: filepath.Join(h.dir, "src", "gone")})
	list, err := h.client.ListNotesOf(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var named []string
	for _, p := range list.Places {
		if p.Layer == kalfa.LayerProject {
			named = append(named, p.Key)
		}
	}
	if !slices.Equal(named, []string{"github.com/pier/harbor"}) {
		t.Fatalf("with no folder kalfa names %v, and only harbor is an Agent's", named)
	}
	places := Places{Projects: func() ([]project.Project, error) { return h.projects, nil }, List: h.client.ListNotesOf, Notes: h.client.Notes, All: h.client.AllNotes}
	got, err := places.Ask(context.Background())
	if err != nil || got.Notes == nil {
		t.Fatalf("Ask: %+v, %v", got, err)
	}
	places.List = func(context.Context, ...string) (kalfa.NoteList, error) { return kalfa.NoteList{}, kalfa.ErrNoFolders }
	want, err := places.Ask(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%+v", got.Layout) != fmt.Sprintf("%+v", want.Layout) {
		t.Errorf("with the Notes the places are\n%+v\nand by kalfa notes\n%+v", got.Layout, want.Layout)
	}
	if err := os.Remove(filepath.Join(h.dir, "runs")); err != nil { // kalfa notes was this test's
		t.Fatal(err)
	}
	s := h.store()
	for name, place := range map[string]string{"harbor": "github.com/pier/harbor", "beacon": "github.com/pier/beacon", "ledger": "github.com/desk/ledger", "scratch": "", "gone": ""} {
		c := must(s.Add(cards.Draft{Project: name, Text: "A note of " + name}))(t)
		n := h.note(c.ID)
		if key, _ := n["key"].(string); place != "" && (key != place || n["layer"] != "project") || place == "" && n["layer"] != "machine" {
			t.Errorf("the Note of %s is %v", name, n)
		}
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}

func TestAnAutonomousCardWithARealKalfa(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(context.Background(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Autonomous == nil {
		t.Skip("this kalfa knows no autonomous work")
	}
	s := h.store()
	draft := cards.Draft{Project: "ledger", Text: "a line for each month", Autonomous: true}
	if _, err := s.Add(draft); *agents[0].Autonomous || !errors.Is(err, kalfa.ErrRefused) {
		t.Fatalf("a mark in a closed Project: %v", err)
	}
	h.kalfa("", "", "agents", "change", "clerk", "--autonomous", "open")
	before := time.Now().Add(-time.Second)
	c := must(s.Add(draft))(t)
	if c.Mode == nil || c.Mode.Changed.Before(before) || len(c.Needs()) != 3 || c.StartsItself() {
		t.Fatalf("a marked card: %+v", c)
	}
	first := c.Mode.Changed
	c = must(s.Shape(c.ID, cards.Shape{Title: new("A line for each month"), Goal: new("Show each month."), DoneWhen: new("A test shows twelve."), Kind: new("small")}))(t)
	if !c.StartsItself() || !c.Mode.Changed.After(first) || c.Column != cards.Inbox {
		t.Fatalf("with a goal, a Done when and a kind: %+v, %+v", c, c.Mode)
	}
	if again := must(h.store().Get(c.ID))(t); !reflect.DeepEqual(again, c) {
		t.Errorf("the next core reads %+v\nwant %+v", again, c)
	}
	last := c.Mode.Changed
	if c = must(s.Edit(c.ID, cards.Edit{Goal: new("Show each month and the year.")}))(t); !c.Mode.Changed.After(last) {
		t.Errorf("other words, and the time stays %s", c.Mode.Changed)
	}
	if _, err := s.Shape(c.ID, cards.Shape{Mode: new(kalfa.ModeAutonomous)}); !errors.Is(err, cards.ErrMode) {
		t.Errorf("an agent marks: %v", err)
	}
	c = must(s.Place(c.ID, cards.Place{Column: new(cards.Inbox)}))(t)
	if c.Mode != nil || h.note(c.ID)["mode"] != nil || c.Goal == "" {
		t.Errorf("taken back: %+v, kalfa has %v", c, h.note(c.ID)["mode"])
	}
	for what, change := range map[string]func(id string) (cards.Card, error){
		"ready":     func(id string) (cards.Card, error) { return s.Place(id, cards.Place{Column: new(cards.Ready)}) },
		"later":     func(id string) (cards.Card, error) { return s.Place(id, cards.Place{Later: new(true)}) },
		"elsewhere": func(id string) (cards.Card, error) { return s.Edit(id, cards.Edit{Project: new("orchard")}) },
	} {
		one := must(s.Add(draft))(t)
		if one = must(change(one.ID))(t); one.Mode != nil || h.note(one.ID)["mode"] != nil {
			t.Errorf("%s: the mark stays: %+v, kalfa has %v", what, one.Mode, h.note(one.ID)["mode"])
		}
	}
	closed := must(s.Add(draft))(t)
	if closed = must(s.Close(closed.ID, cards.Closing{}))(t); closed.Mode == nil {
		t.Error("a closed card lost its mark")
	}
	if closed = must(s.PutBack(closed.ID, cards.Back{}))(t); closed.Mode != nil {
		t.Error("a card that came back kept its mark")
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}

func TestACardThatIsThereIsMarkedWithARealKalfa(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(context.Background(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Autonomous == nil {
		t.Skip("this kalfa knows no autonomous work")
	}
	s := h.store()
	raw := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for each month"}))(t)
	ready := must(s.Add(cards.Draft{Project: "ledger", Text: "the sum of the year"}))(t)
	ready = must(s.Place(ready.ID, cards.Place{Column: new(cards.Ready)}))(t)
	if _, err := s.MakeAutonomous(raw.ID); !errors.Is(err, kalfa.ErrRefused) || must(s.Get(raw.ID))(t).Mode != nil {
		t.Fatalf("a mark in a closed Project: %v", err)
	}
	if change, err := h.client.OpenAgent(context.Background(), "clerk", true); err != nil || !change.Written || change.Refused != nil || change.Agent.Autonomous == nil || !*change.Agent.Autonomous {
		t.Fatalf("booster opens the Project: %+v, %v", change, err)
	}
	for _, id := range []string{raw.ID, ready.ID} {
		c := must(s.MakeAutonomous(id))(t)
		n := h.note(id)
		if c.Mode == nil || c.Mode.Changed.IsZero() || c.Column != cards.Inbox || c.Approved != nil || n["state"] != "inbox" || n["mode"] == nil {
			t.Errorf("the marked card: %+v, kalfa has %v", c, n)
		}
	}
	sorted := func(found cards.Found) {
		t.Helper()
		so := s.Read(cards.Kind{}).Sorting()
		so.Cards = []cards.Found{found}
		if refused, err := s.Sort(so); err != nil || len(refused) > 0 {
			t.Fatalf("the sort: %v, %v", refused, err)
		}
	}
	sorted(cards.Found{Card: raw.ID, Title: "A line for each month", Asks: "Of which year?"})
	if c := must(h.store().Get(raw.ID))(t); c.Asks != "Of which year?" {
		t.Errorf("the next core reads the question %q", c.Asks)
	}
	c := must(s.AnswerAsk(raw.ID, "of this one"))(t)
	if again := must(h.store().Get(raw.ID))(t); c.Asks != "" || len(c.Notes) != 2 || !c.Fresh || !reflect.DeepEqual(again.Notes, c.Notes) {
		t.Errorf("the answered card: %+v\nthe next core reads %+v", c, again.Notes)
	}
	sorted(cards.Found{Card: raw.ID, Goal: "Show each month.", DoneWhen: "A test shows twelve.", Kind: "small"})
	if c := must(s.Get(raw.ID))(t); !c.StartsItself() || c.Fresh {
		t.Errorf("with its words: %+v", c)
	}
	if c := must(s.Guide(raw.ID))(t); c.Mode != nil || h.note(raw.ID)["mode"] != nil || c.Goal == "" {
		t.Errorf("guided again: %+v", c)
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}

func (h *realHome) task(card, id, header string) {
	h.t.Helper()
	err := filepath.WalkDir(filepath.Join(h.dir, "data", "kalfa"), func(path string, e os.DirEntry, err error) error {
		if err != nil || e.Name() != card+".json" {
			return err
		}
		name, err := filepath.Rel(h.dir, filepath.Join(filepath.Dir(filepath.Dir(path)), "tasks", id+".md"))
		if err != nil {
			return err
		}
		h.write(name, "---\nschema: 1\ngoal: Show each month.\nbranch: feat/"+id+"\ndone-when: A test shows twelve.\nkind: small\nmode: autonomous\nstarted: 2026-01-05\nstarted-at: 2026-01-05T09:00:00.000Z\n"+header+"---\n")
		return filepath.SkipAll
	})
	if err != nil {
		h.t.Fatal(err)
	}
}

func TestAFindWithARealKalfa(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(t.Context(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Autonomous == nil {
		t.Skip("this kalfa knows no autonomous work")
	}
	h.kalfa("", "", "agents", "change", "clerk", "--autonomous", "open")
	s := h.store()
	own := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for each month", Autonomous: true}))(t)
	h.task(own.ID, "month-one", "status: closed\nclosed: 2026-01-06\nclosed-at: 2026-01-06T10:00:00.000Z\nupdated: 2026-01-06T10:00:00.000Z\n")
	must(s.Link(own.ID, cards.Links{Task: &cards.Task{ID: "month-one"}}))(t)
	h.kalfa("ledger", "Found on the way.", "planner", "note", "add", "--title", "The sums have no year", "--task", "month-one")
	h.kalfa("ledger", "Found on the way too.", "planner", "note", "add", "--title", "The pages have no number")

	s = h.store()
	ledger := h.projects[slices.IndexFunc(h.projects, func(p project.Project) bool { return p.Name == "ledger" })]
	projects := project.Overview{Projects: []project.Detail{{Project: ledger}}}
	closed, err := closings.Open(filepath.Join(h.dir, "card-results.json"))
	if err != nil {
		t.Fatal(err)
	}
	src := Sources{Sessions: func() []session.Info { return nil }, Projects: func() (project.Overview, error) { return projects, nil }}
	read := make(chan struct{}, 1)
	o := overview.New(overview.Sources{Closed: closed, Kalfa: h.client, Projects: src.Projects, Sessions: src.Sessions, Linked: s.Linked, OnTasks: func() { read <- struct{}{} }})
	src.Tasks = o.Tasks
	d := New(s, src)
	if _, err := o.View(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	<-read

	columns := func() map[string]cards.Column {
		t.Helper()
		out := map[string]cards.Column{}
		for _, c := range must(d.List())(t) {
			out[c.Name()] = c.Column
		}
		return out
	}
	want := map[string]cards.Column{own.Name(): ForYou, "The sums have no year": cards.Inbox, "The pages have no number": cards.Inbox}
	if got := columns(); !maps.Equal(got, want) {
		t.Errorf("before a look: %v, want %v", got, want)
	}
	NewGiver(d, GiverSources{}).untieFinds()
	if got := columns(); !maps.Equal(got, want) {
		t.Errorf("after a look: %v, want %v", got, want)
	}
	for _, c := range s.List() {
		if task := h.note(c.ID)["task"]; (task != nil) != (c.ID == own.ID) {
			t.Errorf("kalfa has %q tied to %v", c.Name(), task)
		}
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}

func TestACardMadeGuidedInWorkWithARealKalfa(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(t.Context(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Autonomous == nil {
		t.Skip("this kalfa knows no autonomous work")
	}
	h.kalfa("", "", "agents", "change", "clerk", "--autonomous", "open")
	s := h.store()
	c := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for each month", Autonomous: true}))(t)
	h.task(c.ID, "month-one", "status: open\nupdated: 2026-01-05T09:00:00.000Z\n")
	must(s.Link(c.ID, cards.Links{Task: &cards.Task{ID: "month-one"}}))(t)
	s = h.store()
	isCounted := func(when string, want bool) {
		t.Helper()
		list, starts := h.store().Board()
		i := slices.IndexFunc(list, func(o cards.Card) bool { return o.ID == c.ID })
		if i < 0 || list[i].Mode != nil || list[i].Task == nil || starts.Counted[c.ID] != want {
			t.Errorf("%s: %+v, counted %v", when, list, starts.Counted)
		}
	}
	h.kalfa("ledger", "", "planner", "note", "change", c.ID, "--mode", "guided")
	isCounted("with kalfa's own command", true)
	if s = h.store(); must(s.Guide(c.ID))(t).Task == nil {
		t.Error("the window took its Task away")
	}
	isCounted("in the window", false)
	if block, _ := h.note(c.ID)["booster"].(map[string]any); block["freed"] != true {
		t.Errorf("the other machines read %v", block)
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}

func TestATaskThatARealKalfaTakesOffItsCardKeepsItsPlace(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(t.Context(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Autonomous == nil {
		t.Skip("this kalfa knows no autonomous work")
	}
	h.kalfa("", "", "agents", "change", "clerk", "--autonomous", "open")

	const (
		open = "status: open\nupdated: 2026-01-05T09:00:00.000Z\n"
		done = "status: closed\nclosed: 2026-01-06\nclosed-at: 2026-01-06T10:00:00.000Z\nupdated: 2026-01-06T10:00:00.000Z\n"
	)
	s := h.store()
	var ids []string
	for _, name := range []string{"month-one", "month-two", "month-three"} {
		c := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for " + name, Autonomous: true}))(t)
		must(s.Shape(c.ID, cards.Shape{Goal: new("Show each month."), DoneWhen: new("A test shows twelve."), Kind: new("small")}))(t)
		ids = append(ids, c.ID)
		if name != "month-three" {
			h.task(c.ID, name, open)
			must(s.Link(c.ID, cards.Links{Task: &cards.Task{ID: name}}))(t)
		}
	}
	closed, err := closings.Open(filepath.Join(h.dir, "card-results.json"))
	if err != nil {
		t.Fatal(err)
	}
	ledger := h.projects[slices.IndexFunc(h.projects, func(p project.Project) bool { return p.Name == "ledger" })]
	projects := func() (project.Overview, error) {
		return project.Overview{Projects: []project.Detail{{Project: ledger}}}, nil
	}
	sessions := func() []session.Info { return nil }
	var started []string
	startsAfterALook := func() []string {
		t.Helper()
		s := h.store()
		read := make(chan struct{}, 1)
		o := overview.New(overview.Sources{Closed: closed, Kalfa: h.client, Projects: projects, Sessions: sessions, Linked: s.Linked, OnTasks: func() { read <- struct{}{} }})
		d := New(s, Sources{Sessions: sessions, Projects: projects, Tasks: o.Tasks})
		if _, err := o.View(t.Context(), true); err != nil {
			t.Fatal(err)
		}
		<-read
		g := NewGiver(d, GiverSources{
			Owner:      func(context.Context, []project.Detail, string) (string, error) { return "clerk", nil },
			KnownOwner: func([]project.Detail, string) (string, bool) { return "clerk", true },
			Sessions:   sessions,
			Agents:     func() []kalfa.Agent { return []kalfa.Agent{{Name: "clerk", Starts: []string{kalfa.ModeAutonomous}}} },
			StartOwner: func(_ context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error) {
				started = append(started, s.Note)
				return kalfa.StartedOwner{}, &kalfa.Refusal{Reason: "not-ready", Message: "the test starts nothing"}
			},
			Starts:  ownstart.New(),
			Changed: func(string) {},
		})
		g.look(t.Context())
		g.Stop()
		return started
	}
	if got := startsAfterALook(); len(got) > 0 {
		t.Fatalf("with two in work %v started", got)
	}
	h.kalfa("ledger", "", "planner", "note", "change", ids[0], "--task", "")
	if n := h.note(ids[0]); n["task"] != nil || n["mode"] != nil {
		t.Fatalf("kalfa left the Task or the mark: %v", n)
	}
	if got := startsAfterALook(); len(got) > 0 {
		t.Errorf("with one of the two untied %v started", got)
	}
	h.task(ids[0], "month-one", done)
	if got := startsAfterALook(); !slices.Equal(got, ids[2:]) {
		t.Errorf("once that Task has a result %v started, want %v", got, ids[2:])
	}
}

func TestAnOwnerWhoseTaskARealKalfaTakesOffItsCardIsWoken(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	const (
		open = "status: open\nupdated: 2026-01-05T09:00:00.000Z\n"
		done = "status: closed\nclosed: 2026-01-06\nclosed-at: 2026-01-06T10:00:00.000Z\nupdated: 2026-01-06T10:00:00.000Z\n"
	)
	s := h.store()
	inWork := func(task string) string {
		t.Helper()
		c := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for " + task}))(t)
		must(s.Place(c.ID, cards.Place{Column: new(cards.Ready)}))(t)
		h.task(c.ID, task, open)
		must(s.Link(c.ID, cards.Links{Task: &cards.Task{ID: task}}))(t)
		return c.ID
	}
	first, second := inWork("month-one"), inWork("month-two")

	closed, err := closings.Open(filepath.Join(h.dir, "card-results.json"))
	if err != nil {
		t.Fatal(err)
	}
	ledger := h.projects[slices.IndexFunc(h.projects, func(p project.Project) bool { return p.Name == "ledger" })]
	worktree := filepath.Join(realpath.Or(h.dir), "src", "ledger.worktrees", "month-two")
	projects := func() (project.Overview, error) {
		return project.Overview{Projects: []project.Detail{{Project: ledger, Worktrees: []project.Worktree{{Dir: realpath.Or(ledger.Dir), Branch: "main"}, {Dir: worktree, Branch: "feat/month-two"}}}}}, nil
	}
	owner := session.Info{ID: "w2", Kind: session.KindClaude, Dir: worktree, KalfaAgent: "clerk", KalfaRole: kalfa.RoleWorker, Started: time.Now()}
	sessions := func() []session.Info { return []session.Info{owner} }
	var prompts []session.Prompt
	nextCore := func(do func(d *Deck, g *Giver)) {
		t.Helper()
		s := h.store()
		read := make(chan struct{}, 1)
		o := overview.New(overview.Sources{Closed: closed, Kalfa: h.client, Projects: projects, Sessions: sessions, Linked: s.Linked, OnTasks: func() { read <- struct{}{} }})
		d := New(s, Sources{Sessions: sessions, Projects: projects, Tasks: o.Tasks})
		if _, err := o.View(t.Context(), true); err != nil {
			t.Fatal(err)
		}
		<-read
		g := NewGiver(d, GiverSources{
			Owner:      func(context.Context, []project.Detail, string) (string, error) { return "clerk", nil },
			KnownOwner: func([]project.Detail, string) (string, bool) { return "clerk", true },
			Open:       func(context.Context, string) (session.Info, error) { return session.Info{}, session.ErrNoSession },
			Sessions:   sessions,
			Agents:     func() []kalfa.Agent { return nil },
			Prompt: func(id string, p session.Prompt) (session.Delivery, error) {
				if id != owner.ID {
					t.Errorf("the session %s gets %q", id, p.Text)
				}
				prompts = append(prompts, p)
				return session.Delivery{Queued: true}, nil
			},
			Changed: func(string) {},
		})
		defer g.Stop()
		do(d, g)
	}
	looks := func(_ *Deck, g *Giver) {
		g.look(t.Context())
		g.look(t.Context())
	}

	nextCore(func(d *Deck, g *Giver) {
		if c := must(d.Wait(second, first, "both change the months"))(t); c.Work == nil || c.Work.Waits == nil || c.Work.Session != owner.ID {
			t.Fatalf("the card that waits: %+v", c.Work)
		}
	})
	h.kalfa("ledger", "", "planner", "note", "change", second, "--task", "")
	if n := h.note(second); n["task"] != nil {
		t.Fatalf("kalfa left the Task: %v", n)
	}
	nextCore(looks)
	if len(prompts) > 0 {
		t.Fatalf("before the other card has its result its owner gets %+v", prompts)
	}
	h.task(first, "month-one", done)
	nextCore(looks)
	if len(prompts) != 1 || !strings.Contains(prompts[0].Text, "booster card show "+first) {
		t.Errorf("once the other card has its result its owner gets %+v", prompts)
	}
}

func TestAnAnswerWithARealKalfa(t *testing.T) {
	const (
		open    = "status: open\nupdated: 2026-01-05T09:00:00.000Z\n"
		done    = "status: closed\nclosed: 2026-01-06\nclosed-at: 2026-01-06T10:00:00.000Z\nupdated: 2026-01-06T10:00:00.000Z\n"
		stopped = "end:\n  is: stopped\n  for: payment\n" + done
		design  = "end:\n  is: design\n" + done
	)
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(context.Background(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || !slices.Contains(agents[0].Replies, kalfa.ReplyGoOn) {
		t.Skip("this kalfa takes no answer")
	}
	h.kalfa("", "", "agents", "change", "clerk", "--autonomous", "open")
	s := h.store()
	var told []kalfa.Tell
	s.OnTell(func(list []kalfa.Tell) { told = append(told, list...) })
	marked := func(id, header string) cards.Card {
		t.Helper()
		c := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for " + id, Autonomous: true}))(t)
		h.task(c.ID, id, header)
		return must(s.Link(c.ID, cards.Links{Task: &cards.Task{ID: id}}))(t)
	}
	words := func(id string) (out []string) {
		for _, w := range h.note(id)["words"].([]any) {
			out = append(out, w.(map[string]any)["text"].(string))
		}
		return out
	}

	c := marked("month-one", done)
	for what, of := range map[string]cards.Task{"another Task": {Project: "ledger", ID: "month-zero"}, "another Project": {Project: "harbor", ID: "month-one"}} {
		if _, err := s.Reply(c.ID, kalfa.ReplyGoOn, "A switch.", of); !errors.Is(err, cards.ErrInvalid) {
			t.Errorf("an answer to %s: %v", what, err)
		}
	}
	first := c.Mode.At
	c = must(s.Reply(c.ID, kalfa.ReplyGoOn, "A switch.\nIn blue.", *c.Task))(t)
	if c.Reply == nil || c.Reply.Is != kalfa.ReplyGoOn || c.Reply.Task != "month-one" || c.Reply.Text != "A switch.\nIn blue." || !c.Mode.At.After(first) || c.HasWork() {
		t.Fatalf("an answered card: %+v, %+v", c, c.Reply)
	}
	if got, want := words(c.ID), []string{"[go-on month-one]\nA switch.\nIn blue.", "a line for month-one"}; !slices.Equal(got, want) {
		t.Errorf("kalfa has the words %q\nwant %q", got, want)
	}
	if again := must(h.store().Get(c.ID))(t); !reflect.DeepEqual(again, c) {
		t.Errorf("the next core reads %+v\nwant %+v", again, c)
	}

	c = marked("month-two", stopped)
	c = must(s.Reply(c.ID, kalfa.ReplyUndo, "", *c.Task))(t)
	if c.Reply == nil || c.Reply.Is != kalfa.ReplyUndo || words(c.ID)[0] != "[undo month-two]" {
		t.Errorf("an undo with no words: %+v, kalfa has %q", c.Reply, words(c.ID))
	}
	c = must(s.Leave(c.ID))(t)
	if c.Task != nil || c.Mode != nil || c.Reply != nil || c.Column != cards.Inbox || h.note(c.ID)["task"] != nil {
		t.Errorf("a card that is put back: %+v, kalfa has %v", c, h.note(c.ID))
	}
	block, _ := h.note(c.ID)["booster"].(map[string]any)
	if settled, _ := block["settled"].(map[string]any); settled["at"] == nil || !reflect.DeepEqual(settled["task"], map[string]any{"id": "month-two"}) {
		t.Errorf("the other machines read %v", block)
	}
	c = must(s.Edit(c.ID, cards.Edit{Text: new("a line for each month")}))(t)
	if got, want := words(c.ID), []string{"[undo month-two]", "a line for each month"}; !slices.Equal(got, want) {
		t.Errorf("after an edit kalfa has the words %q\nwant %q", got, want)
	}

	c = marked("month-three", open)
	if _, err := s.Reply(c.ID, kalfa.ReplyGoOn, "A switch.", *c.Task); !errors.Is(err, kalfa.ErrRefused) {
		t.Errorf("an answer to a Task in work: %v", err)
	}
	if again := must(s.Get(c.ID))(t); !reflect.DeepEqual(again, c) || len(told) > 0 {
		t.Errorf("a refused answer left %+v\nwant %+v, told %+v", again, c, told)
	}
	if c = must(s.Guide(c.ID))(t); c.Mode != nil || c.Task == nil {
		t.Errorf("made guided in work: %+v", c)
	}
	if len(told) != 1 || told[0].Task != "month-three" || told[0].Text == "" || !slices.Equal(told[0].Projects, []string{"ledger"}) {
		t.Errorf("the session of its Task hears %+v", told)
	}

	c = marked("month-drawn", design)
	if _, err := s.Reply(c.ID, kalfa.ReplyGoOn, "Build it.", *c.Task); !errors.Is(err, kalfa.ErrRefused) {
		t.Errorf("an answer to a design: %v", err)
	}

	c = marked("month-four", done)
	h.kalfa("", "", "agents", "change", "clerk", "--autonomous", "closed")
	if _, err := s.Reply(c.ID, kalfa.ReplyGoOn, "A switch.", *c.Task); !errors.Is(err, kalfa.ErrRefused) {
		t.Errorf("an answer in a closed Project: %v", err)
	}
	if p := s.Problems(); len(p) > 0 {
		t.Errorf("the Operator is told %q", p)
	}
}

const standInHost = `#!/bin/sh
case "$1 $2" in
"project list") cat '%[1]s/host-projects' ;;
"list -json") cat '%[1]s/host-sessions' ;;
"new -kind")
	echo "$* with the key $BOOSTER_START" >> '%[1]s/host-new'
	[ -f '%[1]s/host-fails' ] && { echo "POST /api/sessions: it cannot start now" >&2; exit 1; }
	cp '%[1]s/host-after' '%[1]s/host-sessions'
	echo w1 ;;
esac
`

func (h *realHome) hostStarts(yes bool) {
	h.t.Helper()
	if !yes {
		h.write("host-fails", "")
	} else if err := os.Remove(filepath.Join(h.dir, "host-fails")); err != nil {
		h.t.Fatal(err)
	}
}

func TestAnOwnerWithARealKalfa(t *testing.T) {
	h := newRealHome(t, newKalfaEnv)
	h.kalfa("ledger", "", "agents", "add", ".", "--name", "clerk")
	agents, _, err := h.client.Agents(t.Context(), "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || !slices.Contains(agents[0].Starts, kalfa.ModeGuided) {
		t.Skip("this kalfa starts no owner")
	}
	ledger := filepath.Join(realpath.Or(h.dir), "src", "ledger")
	h.write("bin/booster", fmt.Sprintf(standInHost, h.dir))
	if err := os.Chmod(filepath.Join(h.dir, "bin", "booster"), 0o755); err != nil {
		t.Fatal(err)
	}
	h.write("host-sessions", "[]")
	h.write("host-projects", jsonOf(t, project.Overview{Projects: []project.Detail{{Project: project.Project{Name: "ledger", Dir: ledger}}}}))
	h.write("host-after", jsonOf(t, []session.Info{{ID: "w1", Kind: session.KindClaude, Dir: ledger, KalfaAgent: "clerk", KalfaRole: kalfa.RoleWorker, Started: time.Now()}}))
	h.client.Env[0] = "PATH=" + filepath.Join(h.dir, "bin") + ":" + os.Getenv("PATH")

	s := h.store()
	c := must(s.Add(cards.Draft{Project: "ledger", Text: "a line for each month"}))(t)
	start := func(name string) (kalfa.StartedOwner, *kalfa.Refusal) {
		t.Helper()
		out, err := h.client.StartOwner(t.Context(), filepath.Join(h.dir, "core.sock"), kalfa.OwnerStart{Note: c.ID, Role: kalfa.RoleWorker, Name: name, Text: "Look what else changes the same files.", Key: "k-1"})
		var refused *kalfa.Refusal
		if err != nil && !errors.As(err, &refused) {
			t.Fatal(err)
		}
		return out, refused
	}
	refuses := func(what, name, reason, task string, passes bool) {
		t.Helper()
		if _, refused := start(name); refused == nil || refused.Reason != reason || refused.Task != task || refused.Passes() != passes || refused.Message == "" {
			t.Errorf("%s: %+v", what, refused)
		}
	}
	refuses("in the inbox", "months", "not-ready", "", false)
	c = must(s.Place(c.ID, cards.Place{Column: new(cards.Ready)}))(t)
	h.hostStarts(false)
	refuses("with a host that starts nothing", "months", "not-started", "months", true)
	if got := must(h.store().Get(c.ID))(t); got.Task == nil || got.Task.ID != "months" {
		t.Errorf("the card is tied to %+v", got.Task)
	}
	h.hostStarts(true)
	refuses("under another name", "years", kalfa.RefusedHasTask, "months", false)
	for _, how := range []string{kalfa.HowStarted, "here"} {
		if got, refused := start("months"); refused != nil || got.How != how || got.Task != "months" || got.Note != c.ID || got.Session.ID != "w1" || got.Role != kalfa.RoleWorker {
			t.Errorf("%s: %+v, %+v", how, got, refused)
		}
	}
	b, _ := os.ReadFile(filepath.Join(h.dir, "host-new"))
	if runs := strings.Count(string(b), "new -kind"); runs != 2 || !strings.Contains(string(b), "Look what else changes the same files.") || strings.Count(string(b), "with the key k-1\n") != 2 {
		t.Errorf("the host was asked %d times: %s", runs, b)
	}
}
