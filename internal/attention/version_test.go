package attention

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stevetosak/booster/internal/updates"
	"github.com/stevetosak/booster/internal/versions"
)

type core struct{ views chan updates.View }

func (c *core) Subscribe() (<-chan updates.View, func()) { return c.views, func() {} }

// screen takes a notice from the n-th on, and keeps what it was asked for.
type screen struct {
	takes int
	asked []string
}

func (s *screen) Tell(n Notice, took func()) {
	if n.About != ofVersion || !n.Urgent {
		s.asked = append(s.asked, "not of the version")
	}
	if s.asked = append(s.asked, n.Title+": "+n.Body); len(s.asked) >= s.takes {
		took()
	}
}
func (s *screen) Withdraw(Subject) { s.asked = append(s.asked, "-") }

func TestAFallIsToldOnce(t *testing.T) {
	const text = "booster 1f3c9e2 did not hold: The version before runs again, with your sessions: it gave no answer for 30s"
	fell := func(ago time.Duration) updates.View {
		return updates.View{News: &versions.News{Is: versions.Fell, Commit: "1f3c9e27ab04", Why: "it gave no answer for 30s", At: time.Now().Add(-ago)}}
	}
	for name, c := range map[string]struct {
		views func() []updates.View // one each ten minutes
		takes int
		want  []string
	}{
		"nothing fell": {func() []updates.View {
			return []updates.View{{}, {News: &versions.News{Is: versions.Came, At: time.Now()}}}
		}, 1, nil},
		"one fell, and others look on":    {func() []updates.View { v := fell(time.Second); return []updates.View{v, v, v} }, 1, []string{text}},
		"a window showed it":              {func() []updates.View { return []updates.View{fell(time.Second), {}, {}} }, 1, []string{text, "-"}},
		"it fell long ago":                {func() []updates.View { return []updates.View{fell(time.Hour)} }, 1, nil},
		"the desktop did not take it yet": {func() []updates.View { return []updates.View{fell(time.Second)} }, 3, []string{text, text, text}},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, stop := context.WithCancel(t.Context())
				from, desktop := &core{make(chan updates.View, 1)}, &screen{takes: c.takes}
				go TellFall(ctx, desktop, from)
				for _, v := range c.views() {
					from.views <- v
					time.Sleep(10 * time.Minute)
				}
				stop()
				synctest.Wait()
				if !slices.Equal(desktop.asked, c.want) {
					t.Errorf("told %q, want %q", desktop.asked, c.want)
				}
			})
		})
	}
}
