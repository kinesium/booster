package memsync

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
)

// knew is the file of a core whose kalfa said these names.
func knew(t *testing.T, names ...string) (file string) {
	t.Helper()
	file = filepath.Join(t.TempDir(), "state", "sync-machines.json")
	inBubble(t, func(m *machine) { m.names, m.others = file, names }, func(m *machine) {
		m.after(time.Minute)
		m.wantNames("the core before", On, names...)
	})
	return file
}

func (m *machine) wantNames(what string, stand Stand, names ...string) {
	m.t.Helper()
	if v := m.View(); v.Stand != stand || v.Machines == nil || !slices.Equal(v.Machines, names) {
		m.t.Errorf("%s: %s with %q, want %s with %q", what, v.Stand, v.Machines, stand, names)
	}
}

// wantNext looks at a core that starts with that file, before kalfa said anything to it.
func wantNext(t *testing.T, file string, names ...string) {
	t.Helper()
	next := &machine{t: t}
	next.Runner = New(Options{Kalfa: next, Names: file})
	next.wantNames("the next core", Asking, names...)
}

// TestACoreStartsWithTheNamesOfTheOneBefore: the first calls after a takeover can fail for
// minutes on a busy machine.
func TestACoreStartsWithTheNamesOfTheOneBefore(t *testing.T) {
	late := errors.New("kalfa did not answer within 10s")
	file := knew(t, "macbook")
	inBubble(t, func(m *machine) { m.names, m.err, m.unsaid = file, late, late }, func(m *machine) {
		m.wantNames("before the first answer", Asking, "macbook")
		m.after(gather)
		m.wantNames("after a first call that failed", Asking, "macbook")
		if v := m.View(); v.Fault == "" || v.Sync != nil || v.Block != nil {
			t.Errorf("after a first call that failed: %+v", v)
		}
		m.err = nil
		m.after(time.Minute)
		m.wantNames("while only the call for the names fails", On, "macbook")
		asked := len(m.named)
		m.Say(Card)
		m.after(time.Minute)
		if asked == 0 || len(m.named) != asked+1 {
			t.Errorf("kalfa was asked for the names %d times, and %d times after one more run", asked, len(m.named))
		}
	})
	wantNext(t, file, "macbook")
}

func TestKalfaReplacesTheNamesOfTheFile(t *testing.T) {
	for what, now := range map[string][]string{"another machine": {"mill"}, "one more": {"macbook", "mill"}, "none": nil} {
		t.Run(what, func(t *testing.T) {
			file := knew(t, "macbook")
			inBubble(t, func(m *machine) { m.names, m.others = file, now }, func(m *machine) {
				m.wantNames("before the first answer", Asking, "macbook")
				m.after(time.Minute)
				m.wantNames("after it", On, now...)
				m.Say(Card)
				m.after(time.Minute)
				if len(m.named) != 1 {
					t.Errorf("kalfa was asked for the names %d times, want once", len(m.named))
				}
			})
			wantNext(t, file, now...)
		})
	}
}

func TestAMachineThatDoesNotSyncAnyMoreHasNoNames(t *testing.T) {
	file := knew(t, "macbook")
	inBubble(t, func(m *machine) { m.names, m.answer = file, kalfa.SyncAnswer{} }, func(m *machine) {
		m.after(gather + offFor)
		m.wantNames("it does not sync", Off)
		wantNext(t, file)
		m.answer, m.others = stands(kalfa.SyncInStep), []string{"mill"}
		m.Say(Focus)
		m.after(time.Minute)
		m.wantNames("once it syncs again", On, "mill")
	})
}

// TestAnOldKalfaSaysNothingOfTheNames: a machine that shared its memory and got an older
// kalfa has to update it, and asks the new one for the names.
func TestAnOldKalfaSaysNothingOfTheNames(t *testing.T) {
	file := knew(t, "macbook")
	inBubble(t, func(m *machine) { m.names, m.err, m.unsaid = file, kalfa.ErrOld, kalfa.ErrOld }, func(m *machine) {
		m.after(time.Minute)
		m.wantNames("an old kalfa", Old, "macbook")
		if b := m.View().Block; !b.Same(kalfa.BlockOldKalfa, time.Time{}) {
			t.Errorf("an old kalfa is blocked by %+v", b)
		}
		wantNext(t, file, "macbook")
		m.err, m.unsaid, m.others = nil, nil, []string{"mill"}
		m.Say(Update)
		m.after(time.Minute)
		m.wantNames("after its update", On, "mill")
	})
}

func TestAFileOfNamesThatCannotBeRead(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sync-machines.json")
	if err := os.WriteFile(file, []byte(`{"machines": ["mac`), 0o600); err != nil {
		t.Fatal(err)
	}
	var said bytes.Buffer
	log.SetOutput(&said)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	inBubble(t, func(m *machine) { m.names, m.others = file, []string{"macbook"} }, func(m *machine) {
		m.wantNames("before the first answer", Asking)
		if !strings.Contains(said.String(), "memory sync: the names of the other machines from before: "+file) {
			t.Errorf("the log: %q", said.String())
		}
		m.after(time.Minute)
		m.wantNames("after it", On, "macbook")
	})
	wantNext(t, file, "macbook")
}

func TestACoreThatNeverKnewAnotherMachine(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sync-machines.json")
	inBubble(t, func(m *machine) { m.names = file }, func(m *machine) {
		m.wantNames("before the first answer", Asking)
		m.after(time.Minute)
		m.wantNames("after it", On)
	})
	wantNext(t, file)
}

func TestACoreThatStartsNoSyncHasNoNames(t *testing.T) {
	if v := New(Options{Names: knew(t, "macbook")}).View(); v.Stand != Off || v.Machines == nil || len(v.Machines) != 0 {
		t.Errorf("the view: %+v", v)
	}
}
