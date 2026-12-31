package results

import (
	"bytes"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

var (
	shopMain  = session.Info{ID: "m", Kind: session.KindClaude, KalfaAgent: "shop", KalfaRole: kalfa.RoleMain}
	shopTwo   = session.Info{ID: "n", Kind: session.KindClaude, KalfaAgent: "shop", KalfaRole: kalfa.RoleMain}
	shopOther = session.Info{ID: "a", Kind: session.KindClaude, KalfaAgent: "shop"}
	worker    = session.Info{ID: "w", Kind: session.KindClaude, KalfaAgent: "shop", KalfaRole: kalfa.RoleWorker}
	postMain  = session.Info{ID: "p", Kind: session.KindClaude, KalfaAgent: "post", KalfaRole: kalfa.RoleMain}
	shell     = session.Info{ID: "a", Kind: session.KindShell}
)

func open(t *testing.T, path string, onChange func()) *Store {
	t.Helper()
	s, err := Open(path, onChange)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func add(t *testing.T, s *Store, agent, session, text string) {
	t.Helper()
	addOf(t, s, agent, session, "", text)
}

func addOf(t *testing.T, s *Store, agent, session, repository, text string) {
	t.Helper()
	if err := s.Add(agent, session, repository, text); err != nil {
		t.Fatal(err)
	}
}

// lines gives the results that wait as "text@session", with " agent" for one that is
// the Agent's and "!" for one that was seen.
func lines(s *Store, live ...session.Info) []string {
	out := []string{}
	for _, w := range s.Waiting(live) {
		line := w.Text + "@" + w.Session
		if w.OfAgent {
			line += " agent"
		}
		if w.Seen {
			line += "!"
		}
		out = append(out, line)
	}
	return out
}

func expect(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %q, want %q", what, got, want)
	}
}

// TestWhoGetsAResult: the session that started the work while it lives, else the
// Agent, whose first thread stands for all of them.
func TestWhoGetsAResult(t *testing.T) {
	for _, c := range []struct {
		name, session string
		live          []session.Info
		want          string
	}{
		{"its session", "a", []session.Info{postMain, shopMain, shopOther}, "x@a"},
		{"its session is a thread", "m", []session.Info{shopOther, shopMain}, "x@m"},
		{"its session is the second thread", "n", []session.Info{shopMain, shopTwo}, "x@n"},
		{"its thread is closed", "n", []session.Info{postMain, shopMain}, "x@m agent"},
		{"no session", "", []session.Info{postMain, worker, shopMain}, "x@m agent"},
		{"a session that ended", "gone", []session.Info{worker, shopMain}, "x@m agent"},
		{"a shell", "a", []session.Info{shell, shopMain}, "x@m agent"},
		{"no thread", "gone", []session.Info{postMain, worker, shopOther}, "x@ agent"},
		{"nothing lives", "", nil, "x@ agent"},
	} {
		s := open(t, filepath.Join(t.TempDir(), "results.json"), nil)
		add(t, s, "shop", c.session, "x")
		expect(t, c.name, lines(s, c.live...), c.want)
	}
}

func TestSeenAndGiven(t *testing.T) {
	changes := 0
	s := open(t, filepath.Join(t.TempDir(), "results.json"), func() { changes++ })
	live := []session.Info{shopMain, shopOther, postMain}
	add(t, s, "shop", "", "1")
	add(t, s, "shop", "a", "2")
	add(t, s, "post", "", "3")
	did := func(what string, err error, change bool) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if (changes > 0) != change {
			t.Errorf("%s: %d changes were told", what, changes)
		}
		changes = 0
	}
	changes = 0
	did("a session that nothing waits for", s.Saw("w", live), false)
	did("the Operator opens a", s.Saw("a", live), true)
	did("again", s.Saw("a", live), false)
	expect(t, "seen", lines(s, live...), "1@m agent", "2@a!", "3@p agent")
	// The Operator saw it in a, not in the thread.
	expect(t, "a ends", lines(s, shopMain, postMain), "1@m agent", "2@m agent", "3@p agent")

	did("a prompt in a worker", s.Given("w", live), false)
	did("a prompt in m", s.Given("m", live), true)
	expect(t, "given to m", lines(s, live...), "2@a!", "3@p agent")
	did("a prompt in m, which gets what a left", s.Given("m", []session.Info{shopMain, postMain}), true)
	expect(t, "given to m again", lines(s, live...), "3@p agent")
}

// TestAResultOfTheAgentIsForEachOfItsThreads: the Operator sees it in any of them, and a
// prompt in any of them brings it, once. One that a thread started is for that one alone.
func TestAResultOfTheAgentIsForEachOfItsThreads(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "results.json"), nil)
	live := []session.Info{postMain, shopMain, shopTwo, worker}
	add(t, s, "shop", "", "a card")
	add(t, s, "shop", "gone", "a closed thread")
	add(t, s, "shop", "m", "the first")
	add(t, s, "shop", "n", "the second")
	did := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	did(s.Saw("w", live))
	did(s.Saw("p", live))
	expect(t, "seen in a worker and in another Agent's thread", lines(s, live...), "a card@m agent", "a closed thread@m agent", "the first@m", "the second@n")
	did(s.Saw("n", live))
	expect(t, "seen in the second thread", lines(s, live...), "a card@m agent!", "a closed thread@m agent!", "the first@m", "the second@n!")
	did(s.Given("p", live))
	did(s.Given("n", live))
	expect(t, "a prompt in the second thread", lines(s, live...), "the first@m")
	expect(t, "the reports stay", reported(s, live...), "a card@m", "a closed thread@m", "the first@m+", "the second@n")
	expect(t, "the first thread closes", lines(s, postMain, shopTwo), "the first@n agent")
}

// TestTheNextCore: what waits is there after a restart, also that it was seen.
func TestTheNextCore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.json")
	s := open(t, path, nil)
	live := []session.Info{shopMain, shopOther}
	add(t, s, "shop", "a", "1")
	if err := s.Saw("a", live); err != nil {
		t.Fatal(err)
	}
	add(t, s, "shop", "", "2")
	next := open(t, path, nil)
	expect(t, "the next core", lines(next, live...), "1@a!", "2@m agent")
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("the file: %v, %v", st, err)
	}
	next.now = func() time.Time { return time.Now().Add(keep + time.Hour) }
	expect(t, "after 30 days", lines(next, live...))
}

func TestText(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "results.json"), nil)
	long := strings.Repeat("č", maxText+1)
	for _, c := range []struct{ text, want string }{
		{"  Task <b>fix</b>\n\tclosed \x1b[31m& more‮ ", "Task <b>fix</b> closed [31m& more"},
		{long[:2*maxText], long[:2*maxText]},
		{long, long[:2*(maxText-1)] + "…"},
	} {
		add(t, s, "shop", "", c.text)
		all := s.Waiting(nil)
		if got := all[len(all)-1].Text; got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
	for _, c := range []struct{ agent, text string }{{"", "x"}, {"Shop", "x"}, {"../x", "x"}, {"shop", ""}, {"shop", " \n "}} {
		if err := s.Add(c.agent, "", "", c.text); !errors.Is(err, ErrInvalid) {
			t.Errorf("Agent %q, text %q: %v", c.agent, c.text, err)
		}
	}
	if n := len(s.Waiting(nil)); n != 3 {
		t.Errorf("%d results wait, want 3", n)
	}
}

// TestABadFile: the core starts all the same, and its log has none of the
// file's text.
func TestABadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.json")
	if err := os.WriteFile(path, []byte(`{"results":[{"text":"private words"`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	s := open(t, path, nil)
	expect(t, "a bad file", lines(s))
	add(t, s, "shop", "", "1")
	expect(t, "the next core", lines(open(t, path, nil)), "1@ agent")
	if aside, _ := filepath.Glob(path + ".bad-*"); len(aside) != 1 {
		t.Errorf("kept aside: %q", aside)
	}
	if strings.Contains(out.String(), "private") || out.Len() == 0 {
		t.Errorf("the log: %s", out.String())
	}
}

func TestAResultWaitsForItsConversationAlone(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "results.json"), nil)
	add(t, s, kalfa.RoleConversation, "c", "the answer")
	talk := session.Info{ID: "c", Kind: session.KindClaude, KalfaRole: kalfa.RoleConversation}
	other := session.Info{ID: "d", Kind: session.KindClaude, KalfaRole: kalfa.RoleConversation}
	expect(t, "closed", lines(s, shopMain, other), "the answer@")
	expect(t, "open", lines(s, shopMain, other, talk), "the answer@c")
	if err := s.Given("d", []session.Info{other}); err != nil {
		t.Fatal(err)
	}
	expect(t, "after a prompt in another one", lines(s, talk), "the answer@c")
	if err := s.Given("c", []session.Info{talk}); err != nil {
		t.Fatal(err)
	}
	expect(t, "after its prompt", lines(s, talk))
}

// reported gives the reports as "text@session", with "+" for one that the next
// prompt still brings to the agent.
func reported(s *Store, live ...session.Info) []string {
	out := []string{}
	for _, r := range s.Reports(live) {
		line := r.Text + "@" + r.Session
		if r.Waits {
			line += "+"
		}
		out = append(out, line)
	}
	return out
}

func TestAReportStaysUntilItIsPutAway(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.json")
	s := open(t, path, nil)
	live := []session.Info{shopMain, shopOther}
	add(t, s, "shop", "m", "Task fix-cart closed, Done when holds: the cart adds up")
	add(t, s, "shop", "a", "Request new-label to Agent post is done")
	expect(t, "new", reported(s, live...), "Task fix-cart closed, Done when holds: the cart adds up@m+", "Request new-label to Agent post is done@a+")
	if err := s.Given("m", live); err != nil {
		t.Fatal(err)
	}
	expect(t, "the agent has the first", reported(open(t, path, nil), live...), "Task fix-cart closed, Done when holds: the cart adds up@m", "Request new-label to Agent post is done@a+")
	if err := s.PutAway(s.Reports(live)[1].ID); err != nil {
		t.Fatal(err)
	}
	expect(t, "the second is seen", reported(open(t, path, nil), live...), "Task fix-cart closed, Done when holds: the cart adds up@m")
	expect(t, "its result still waits for the agent", lines(s, live...), "Request new-label to Agent post is done@a")
	if err := s.PutAway("gone"); err != nil {
		t.Errorf("a report that is gone: %v", err)
	}
	expect(t, "a: its session ends", reported(s), "Task fix-cart closed, Done when holds: the cart adds up@")
}

func TestTheLastReportOfAWorkTakesThePlaceOfTheOneBefore(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "results.json"), nil)
	add(t, s, "shop", "m", "Task fix-cart closed, Done when not met: a")
	add(t, s, "shop", "m", "it says no name")
	add(t, s, "shop", "m", "Task fix-cart closed, Done when holds: a")
	add(t, s, "shop", "m", "it says no name")
	expect(t, "the reports", reported(s, shopMain), "it says no name@m+", "Task fix-cart closed, Done when holds: a@m+", "it says no name@m+")
	if n := len(s.Waiting(nil)); n != 4 {
		t.Errorf("%d results wait, want all 4", n)
	}
	expect(t, "the Tasks", s.Reported(OfTask), "fix-cart")
	expect(t, "the requests", s.Reported(OfRequest))
}

func TestTwoRepositoriesWithTheSameTaskIDKeepBothReports(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.json")
	s := open(t, path, nil)
	addOf(t, s, "shop", "m", "o/shop", "Task fix-cart closed: the shop's")
	addOf(t, s, "shop", "m", "o/yard", "Task fix-cart closed: the yard's")
	expect(t, "both", reported(s, shopMain), "Task fix-cart closed: the shop's@m+", "Task fix-cart closed: the yard's@m+")
	s = open(t, path, nil)
	addOf(t, s, "shop", "m", "o/shop", "Task fix-cart closed: the shop's again")
	expect(t, "the shop's is closed again, in the next core", reported(s, shopMain), "Task fix-cart closed: the yard's@m+", "Task fix-cart closed: the shop's again@m+")
	var of []string
	for _, r := range s.Reports(nil) {
		of = append(of, r.Repository)
	}
	expect(t, "their repositories", of, "o/yard", "o/shop")
}

func TestARepositoryIsNamedByItsKey(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "results.json"), nil)
	for _, bad := range []string{"shop", "o/../shop", "/src/shop", "o/a shop", "O/Shop", "o/shop/"} {
		if err := s.Add("shop", "", bad, "Task fix-cart closed"); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	expect(t, "none is kept", reported(s))
}

func TestAFileFromBeforeTheReportsHasThemOfWhatWaits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.json")
	at := time.Now().Add(-time.Hour).Format(time.RFC3339)
	if err := os.WriteFile(path, []byte(`{"results":[{"id":"1","agent":"shop","text":"Task a closed","at":"`+at+`"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := open(t, path, nil)
	expect(t, "an older file", reported(s, shopMain), "Task a closed@m+")
	if err := s.PutAway("1"); err != nil {
		t.Fatal(err)
	}
	expect(t, "put away, in the next core", reported(open(t, path, nil), shopMain))
}
