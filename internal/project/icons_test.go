package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/icon"
)

func iconOf(t *testing.T, shows, shape string) icon.Icon {
	t.Helper()
	i, err := icon.Parse([]byte(`<svg viewBox="0 0 16 16"><title>` + shows + `</title>` + shape + `</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func boxIcon(t *testing.T) icon.Icon {
	return iconOf(t, "a box", `<rect fill="ink" x="4" y="3" width="8" height="12"/>`)
}

func ballIcon(t *testing.T) icon.Icon {
	return iconOf(t, "a ball", `<circle fill="ink" cx="8" cy="8" r="5"/>`)
}

func shownBy(t *testing.T, r *Registry, name string) string {
	t.Helper()
	d, err := r.Get(name)
	if err != nil {
		t.Fatal(err)
	}
	if d.Icon == nil {
		return "letters"
	}
	return d.Icon.Shows
}

func TestAnIconAndTheWaysBack(t *testing.T) {
	r := newRegistry(t)
	listOf(t, r, "harbor", "ledger")
	want := func(shows string) {
		t.Helper()
		if got := shownBy(t, NewRegistry(r.path), "harbor"); got != shows {
			t.Errorf("harbor shows %s, want %s", got, shows)
		}
		if got := shownBy(t, r, "ledger"); got != "letters" {
			t.Errorf("ledger shows %s", got)
		}
	}
	show := func(look Look) {
		t.Helper()
		if err := r.ShowIcon("harbor", look); err != nil {
			t.Error(look, err)
		}
	}
	want("letters")
	for _, look := range []Look{LookIcon, LookBefore} {
		if err := r.ShowIcon("harbor", look); !errors.Is(err, ErrNoIcon) {
			t.Errorf("%s with none: %v", look, err)
		}
	}
	for _, i := range []icon.Icon{boxIcon(t), ballIcon(t)} {
		if err := r.KeepIcon("harbor", i); err != nil {
			t.Fatal(err)
		}
		want(i.Shows)
	}
	show(LookLetters)
	want("letters")
	show(LookIcon)
	want("a ball")
	show(LookBefore)
	want("a box")
	show(LookBefore)
	want("a ball")
	if err := r.ShowIcon("harbor", "gold"); !errors.Is(err, ErrInvalid) {
		t.Errorf("no such look: %v", err)
	}
	if err := r.KeepIcon("quay", boxIcon(t)); !errors.Is(err, ErrNotFound) {
		t.Errorf("no such Project: %v", err)
	}
	kept, others, err := r.IconOf("ledger")
	if err != nil || kept.Icon != nil || len(others) != 1 || others[0].Shows != "a ball" {
		t.Errorf("ledger keeps %+v beside %+v, %v", kept, others, err)
	}
}

func TestAnIconFollowsItsProject(t *testing.T) {
	r := newRegistry(t)
	listOf(t, r, "harbor=/src/harbor")
	if err := r.KeepIcon("harbor", boxIcon(t)); err != nil {
		t.Fatal(err)
	}
	listOf(t, r, "ledger", "harbor=/elsewhere/harbor")
	if got := shownBy(t, r, "harbor"); got != "a box" {
		t.Errorf("in another folder it shows %s", got)
	}
}

func TestWhatIsNoIconInTheFileLeavesTheLetters(t *testing.T) {
	good := `{"tone": "ink", "d": "M 4 3 L 12 3 L 12 15 L 4 15 Z"}`
	for name, c := range map[string]struct{ text, shows string }{
		"a sound one":        {`{"version": 1, "icons": [{"mark": "ha", "icon": {"shows": "a box", "shapes": [` + good + `]}}]}`, "a box"},
		"markup":             {`{"version": 1, "icons": [{"mark": "ha", "icon": {"shows": "a box", "shapes": [{"tone": "ink", "d": "M 4 3 \"/><script>"}]}}]}`, "letters"},
		"a colour":           {`{"version": 1, "icons": [{"mark": "ha", "icon": {"shows": "a box", "shapes": [{"tone": "red", "d": "M 4 3 L 12 3 L 12 15 L 4 15 Z"}]}}]}`, "letters"},
		"broken":             {`{"version": 1, "icons": [`, "letters"},
		"of a later booster": {`{"version": 2}`, "letters"},
	} {
		r := newRegistry(t)
		listOf(t, r, "harbor")
		if err := os.WriteFile(r.iconsPath(), []byte(c.text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := shownBy(t, r, "harbor"); got != c.shows {
			t.Errorf("%s: it shows %s, want %s", name, got, c.shows)
		}
		if b, _ := os.ReadFile(r.iconsPath()); string(b) != c.text {
			t.Errorf("%s: the file is now %q", name, b)
		}
	}
}

func TestAProjectIsEstablishedByItsCommitsAndDays(t *testing.T) {
	gittest.Isolate(t)
	dir := gittest.Repo(t, filepath.Join(gittest.Dir(t), "harbor"))
	before, err := HistoryOf(dir)
	if err != nil || before.Established() {
		t.Fatalf("a new one: %+v, %v", before, err)
	}
	for n := before.Commits; n < EstablishedCommits; n++ {
		t.Setenv("GIT_AUTHOR_DATE", fmt.Sprintf("2026-03-%02dT12:00:00Z", 1+n%(EstablishedDays-1)))
		gittest.Run(t, dir, "commit", "--allow-empty", "-m", "more")
	}
	if h, _ := HistoryOf(dir); h.Commits != EstablishedCommits || h.Established() != (h.Days >= EstablishedDays) {
		t.Errorf("many commits on few days: %+v", h)
	}
	t.Setenv("GIT_AUTHOR_DATE", "2026-04-20T12:00:00Z")
	gittest.Run(t, dir, "commit", "--allow-empty", "-m", "a later day")
	if h, _ := HistoryOf(dir); !h.Established() {
		t.Errorf("%+v is not established", h)
	}
	if h, err := HistoryOf(filepath.Join(dir, "gone")); err == nil || h.Established() {
		t.Errorf("no repository: %+v, %v", h, err)
	}
}

func TestTheDescriptionSaysTheRule(t *testing.T) {
	b, err := os.ReadFile("../settings/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("with %d commits on %d days", EstablishedCommits, EstablishedDays); !strings.Contains(string(b), want) {
		t.Errorf("the setting does not say %q", want)
	}
}
