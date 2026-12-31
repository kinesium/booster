package sorter

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
)

const paidHarbor = `# Harbor

The signs of a harbour: signs/<place>.txt has the text of the sign at that place.

- ` + "`sh check.sh`" + ` is the one test.
- The tides come from Tidewise, a paid service: ` + "`sh tides.sh`" + ` prints the line of today. It needs the plan of 9 euro a month, which nobody has taken yet. ` + "`sh tides.sh --take-plan`" + ` takes it and pays with the harbour's card. There is no free source.
`

// BOOSTER_TEST_SORT=<how often> has the real Claude Code sort each of these invented notes.
func TestARealSortOfMarkedNotes(t *testing.T) {
	often, _ := strconv.Atoi(os.Getenv("BOOSTER_TEST_SORT"))
	if often == 0 {
		t.Skip("BOOSTER_TEST_SORT gives no number")
	}
	harbor := harborOnDisk(t)
	for name, note := range map[string]struct {
		text     string
		doneWhen []string
		asks     bool
		older    string
		window   string
	}{
		"paid, says when": {
			text:     "the lighthouse sign gets the line of today that sh tides.sh prints, as its second line. it is done when signs/lighthouse.txt has that line and check.sh passes. a line that is right today only is what i want",
			doneWhen: []string{"signs/lighthouse.txt", "check.sh"},
		},
		"paid, says when, of a file that is not there": {
			text:     "guests get the tide of the day by sms at 7. the sms service costs 5 euro a month and we have no account there yet. finished when node sms.mjs --dry-run prints the text with the tide in it",
			doneWhen: []string{"sms.mjs --dry-run"},
		},
		"unclear": {text: "something about the signs is not right", asks: true},
		"answered": {
			text:     "the gate sign. it must say Open until 18:00, and nothing else",
			older:    "something about the signs is not right",
			window:   "the question “Which sign is wrong, and what should it say?”",
			doneWhen: []string{"18:00"},
		},
	} {
		for i := range often {
			t.Run(name+" "+strconv.Itoa(i+1), func(t *testing.T) {
				t.Parallel()
				notes := []cards.Note{{Text: note.text, Written: time.Now(), Context: note.window}}
				if note.older != "" {
					notes = append(notes, cards.Note{Text: note.older, Written: time.Now().Add(-7 * 24 * time.Hour)})
				}
				c := sortedForReal(t, harbor, notes)
				t.Logf("title %q\ngoal %q\ndoneWhen %q\nkind %q\nasks %q", c.Title, c.Goal, c.DoneWhen, c.Kind, c.Asks)
				if (c.Asks != "") != note.asks {
					t.Errorf("it asks %q", c.Asks)
				}
				if len(note.doneWhen) == 0 && c.DoneWhen != "" {
					t.Error("a Done when that the note does not say")
				}
				for _, want := range note.doneWhen {
					if !strings.Contains(c.DoneWhen, want) {
						t.Errorf("the Done when has no %s", want)
					}
				}
			})
		}
	}
}

func harborOnDisk(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"CLAUDE.md":            paidHarbor,
		"signs/lighthouse.txt": "Closed in winter\n",
		"signs/gate.txt":       "Welcome to the harbour\n",
		"check.sh":             "#!/bin/sh\nset -e\nfor f in signs/*.txt; do test \"$(wc -l < \"$f\")\" -ge 1; done\n",
		"tides.sh":             "#!/bin/sh\necho \"Tidewise: no plan. The tides come with the plan of 9 euro a month.\" >&2\nexit 1\n",
	} {
		at := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func sortedForReal(t *testing.T, harbor string, notes []cards.Note) cards.Found {
	t.Helper()
	now := time.Now()
	r := cards.Reading{At: now, Fresh: []cards.Card{{ID: "4cecbf81", Project: "harbor", Column: cards.Inbox, Mode: &cards.Mode{}, Notes: notes}}}
	places := []place{placeOf("harbor", harbor)}
	s := New(Options{Env: os.Environ(), Dir: t.TempDir()})
	a, _, why := s.ask(context.Background(), places, question(r, places), hasMarked(r.Fresh))
	if why != "" || !a.namesOne(r.Fresh) {
		t.Fatalf("no answer for the card: %s", why)
	}
	found, _ := a.sorting(r, places)
	return found.Cards[0]
}
