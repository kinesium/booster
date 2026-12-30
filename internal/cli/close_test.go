package cli

import (
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/session"
)

// TestClose: what booster close says to the core, and its status. -finished with no
// -until-seen is the form of an older kalfa.
func TestClose(t *testing.T) {
	const (
		queued = "queued: the session ends when its agent's turn has ended\n"
		usage  = "booster: usage: booster close [-idle] <id>, or booster close -idle -until-seen -finished <task> <id> <text | ->, or booster close -idle -until-seen -request <thread> <id>\n"
		done   = `over {"task":"feat-cart","text":"merged"}`
	)
	for name, c := range map[string]struct {
		args   []string
		answer *session.Delivery // nil when the core refuses it
		body   string            // the JSON the core gets, null for none; "" when no call may reach it
		status int
		stdout string
		stderr string // a fault (status 1) has the time before it
	}{
		"at once":                  {[]string{"s1"}, &session.Delivery{}, "null", 0, "", ""},
		"when idle":                {[]string{"-idle", "s1"}, &session.Delivery{Queued: true}, "null", 0, queued, ""},
		"when idle, idle now":      {[]string{"-idle", "s1"}, &session.Delivery{}, "null", 0, "", ""},
		"until seen":               {[]string{"-idle", "-until-seen", "-finished", "feat-cart", "s1", "merged"}, &session.Delivery{}, done, 0, "", ""},
		"until seen, refused":      {[]string{"-idle", "-until-seen", "-finished", "feat-cart", "s1", "merged"}, nil, done, 1, "", session.ErrNoSession.Error() + "\n"},
		"the form of before":       {[]string{"-idle", "-finished", "feat-cart", "s1", "merged"}, &session.Delivery{}, done, 0, "", ""},
		"a request":                {[]string{"-idle", "-until-seen", "-request", "new-label", "s1"}, &session.Delivery{}, `over {"thread":"new-label"}`, 0, "", ""},
		"a text with a dash":       {[]string{"-idle", "-until-seen", "-finished", "t", "s1", "-x"}, &session.Delivery{}, `over {"task":"t","text":"-x"}`, 0, "", ""},
		"a text from stdin":        {[]string{"-idle", "-until-seen", "-finished", "t", "s1", "-"}, &session.Delivery{}, `over {"task":"t"}`, 0, "", ""},
		"finished with no text":    {[]string{"-idle", "-until-seen", "-finished", "feat-cart", "s1"}, nil, "", 2, "", usage},
		"until seen, not idle":     {[]string{"-until-seen", "-finished", "feat-cart", "s1", "merged"}, nil, "", 2, "", usage},
		"until seen, with no work": {[]string{"-idle", "-until-seen", "s1"}, nil, "", 2, "", usage},
		"a request not until seen": {[]string{"-idle", "-request", "new-label", "s1"}, nil, "", 2, "", usage},
		"a request with a text":    {[]string{"-idle", "-until-seen", "-request", "new-label", "s1", "x"}, nil, "", 2, "", usage},
		"a Task and a request":     {[]string{"-idle", "-until-seen", "-finished", "t", "-request", "r", "s1", "x"}, nil, "", 2, "", usage},
		"a text with no Task":      {[]string{"-idle", "s1", "merged"}, nil, "", 2, "", usage},
		"an empty Task":            {[]string{"-idle", "-until-seen", "-finished", "", "s1", "merged"}, nil, "", 2, "", usage},
		"an empty request":         {[]string{"-idle", "-until-seen", "-request", "", "s1"}, nil, "", 2, "", usage},
		"no session":               {[]string{"-idle"}, nil, "", 2, "", usage},
	} {
		t.Run(name, func(t *testing.T) {
			socket, bodies := promptCore(t, c.answer)
			status, stdout, stderr := booster(t, socket, append([]string{"close"}, c.args...)...)
			body := ""
			select {
			case got := <-bodies:
				body = strings.TrimPrefix(strings.TrimPrefix(got, "/api/sessions/s1 "), "/api/sessions/s1/")
			default:
			}
			if status != c.status || stdout != c.stdout || body != c.body {
				t.Errorf("status %d, stdout %q, the core got %s; want %d, %q, %s", status, stdout, body, c.status, c.stdout, c.body)
			}
			if stderr != c.stderr && (status != 1 || !strings.HasSuffix(stderr, c.stderr)) {
				t.Errorf("stderr %q, want %q", stderr, c.stderr)
			}
		})
	}
}
