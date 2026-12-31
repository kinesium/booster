package kalfa

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const buildsDoc = `{"schema":2,"follows":"dev","state":"held",
"live":{"kind":"dev","version":"0.4.0","commit":"aaaa","since":"2026-12-30T21:00:00.000Z","program":"/k/app/dev-aaaa/dist/kalfa","installed":[{"name":"claude","changes":["skills: link recall"]}]},
"before":{"kind":"release","version":"0.4.0","since":"2026-12-29T09:00:00.000Z","program":"/k/app/0.4.0/dist/kalfa"},
"newest":"bbbb","looked":"2026-12-30T22:00:00.000Z",
"fell":{"commit":"bbbb","at":"2026-12-30T21:30:00.000Z","step":"memory","reason":"the memory changed"}}`

func TestUpdateBuild(t *testing.T) {
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 12, day, hour, minute, 0, 0, time.UTC) }
	looked := at(30, 22, 0)
	want := Builds{
		Follows: FollowsDev, State: BuildHeld, Newest: "bbbb", Looked: &looked,
		Live:   &LiveBuild{Build{Kind: "dev", Version: "0.4.0", Commit: "aaaa", Since: at(30, 21, 0), Program: "/k/app/dev-aaaa/dist/kalfa"}, []InstalledChange{{"claude", []string{"skills: link recall"}}}},
		Before: &Build{Kind: "release", Version: "0.4.0", Since: at(29, 9, 0), Program: "/k/app/0.4.0/dist/kalfa"},
		Fell:   &BuildFall{Commit: "bbbb", At: at(30, 21, 30), Step: "memory", Reason: "the memory changed"},
	}
	back := prints(t, "setup update back --json", buildsDoc)
	for name, ask := range map[string]func() (Builds, error){
		"by itself": func() (Builds, error) { return prints(t, "setup update --json", buildsDoc).UpdateBuild(ctx, false) },
		"at a click": func() (Builds, error) {
			return prints(t, "setup update --json --again", buildsDoc).UpdateBuild(ctx, true)
		},
		"its own files":    func() (Builds, error) { return prints(t, "setup update state --json", buildsDoc).BuildState(ctx) },
		"back by the live": func() (Builds, error) { return back.BackToBuild(ctx, "") },
		"back by the one before": func() (Builds, error) {
			return fake(t, "exit 1").BackToBuild(ctx, back.Command)
		},
	} {
		if got, err := ask(); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v\n got %+v\nwant %+v", name, err, got, want)
		}
	}
}

func TestWhatStopsTheUpdateOfABuild(t *testing.T) {
	since := time.Date(2026, 12, 30, 20, 0, 0, 0, time.UTC)
	for kind, want := range map[string]string{"program": "program", "moon": buildOther} {
		got, err := prints(t, "setup update --json", `{"schema":2,"follows":"dev","state":"blocked","block":{"kind":"`+kind+`","reason":"no npm","way-out":"install it","since":"2026-12-30T20:00:00.000Z"}}`).UpdateBuild(ctx, false)
		if err != nil || !reflect.DeepEqual(got.Block, &BuildBlock{Kind: want, Reason: "no npm", WayOut: "install it", Since: since}) {
			t.Errorf("%s: %+v, %v", kind, got.Block, err)
		}
	}
	got, err := prints(t, "setup update --json", `{"schema":2,"follows":"dev","state":"held","fell":{"commit":"b","at":"2026-12-30T20:00:00.000Z","step":"moon","reason":"r"},"refused":{"reason":"tide","message":"not now"}}`).UpdateBuild(ctx, false)
	if err != nil || got.Fell.Step != buildOther || got.Refused.Message != "not now" {
		t.Errorf("words of a newer kalfa: %+v, %v", got, err)
	}
}

func TestAnUpdateOfABuildThatGivesNoAnswer(t *testing.T) {
	for name, c := range map[string]struct {
		script string
		is     error
		says   string
	}{
		"a kalfa from before the command": {`echo "kalfa setup: there is no command 'update'" >&2; exit 2`, ErrOld, ""},
		"a fault":                         {`echo "kalfa setup update: builds.yaml has the schema 9" >&2; exit 1`, nil, "the schema 9"},
		"a newer form":                    {`echo '{"schema":3,"follows":"dev","state":"dreaming"}'`, nil, "schema 3"},
		"a state that nobody knows":       {`echo '{"schema":2,"follows":"dev","state":"dreaming"}'`, nil, `"dreaming"`},
		"another thing to follow":         {`echo '{"schema":2,"follows":"moon"}'`, nil, `"moon"`},
		"a block with no word on it":      {`echo '{"schema":2,"follows":"dev","state":"blocked"}'`, nil, "not by what"},
		"no document":                     {`echo done`, nil, "no JSON document"},
	} {
		_, err := fake(t, c.script).UpdateBuild(ctx, false)
		if err == nil || c.is != nil && !errors.Is(err, c.is) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := fake(t, "").BackToBuild(ctx, "kalfa"); err == nil {
		t.Error("a program with no whole path was run")
	}
	if got, err := prints(t, "setup update --json", `{"schema":2,"follows":"release"}`).UpdateBuild(ctx, false); err != nil || got.Follows != FollowsRelease {
		t.Errorf("a machine of releases: %+v, %v", got, err)
	}
}

func TestAnUpdateOfABuildHoldsNoPipe(t *testing.T) {
	seen := filepath.Join(t.TempDir(), "seen")
	c := fake(t, `[ -p /dev/fd/1 ] || [ -p /dev/fd/2 ] || echo files > "`+seen+`"
echo '{"schema":2,"follows":"release"}'`)
	if _, err := c.UpdateBuild(ctx, false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(seen); string(b) != "files\n" {
		t.Error("it writes to a pipe of this process, which a takeover closes")
	}
}
