package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/kalfabuilds"
	"github.com/stevetosak/booster/internal/proctest"
)

const (
	oldBuild = `{"schema":2,"follows":"dev","state":"waiting","reason":"nobody has looked","live":{"kind":"release","version":"0.4.0","since":"2026-12-30T20:00:00.000Z","program":"/k/0.4.0/dist/kalfa"}}`
	newBuild = `{"schema":2,"follows":"dev","state":"newest","live":{"kind":"dev","version":"0.4.0","commit":"abcdef1234567","since":"2026-12-30T21:00:00.000Z","program":"/k/dev/dist/kalfa","installed":[{"name":"claude","changes":["skills: link recall"]}]},"before":{"kind":"release","version":"0.4.0","since":"2026-12-30T20:00:00.000Z","program":"/k/0.4.0/dist/kalfa"}}`
)

func newCoreOfKalfaOnDev(t *testing.T, update string) *syncingCore {
	t.Helper()
	c := newSyncingCore(t)
	c.write("state", oldBuild)
	c.write("update", update)
	return c
}

func (c *syncingCore) ranOf(prefixes ...string) []string {
	b, _ := os.ReadFile(filepath.Join(c.dir, "ran"))
	return slices.DeleteFunc(strings.Split(string(b), "\n"), func(line string) bool {
		return !slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(line, p) })
	})
}

func (c *syncingCore) builds() (v kalfabuilds.View) {
	c.t.Helper()
	resp, err := http.Get("http://" + c.info.Addr + "/api/kalfa/builds?token=" + c.info.Token)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		c.t.Fatal(err)
	}
	return v
}

func TestKalfaIsUpToDateBeforeTheFirstSync(t *testing.T) {
	t.Parallel()
	c := newCoreOfKalfaOnDev(t, "sleep 1; echo switched >> ran; echo '"+newBuild+"'")
	c.start("-syncs", "-kalfa-first", "1m")
	eventually(t, "a sync", func() bool { return len(c.ranOf("sync run")) > 0 })
	if got, want := c.ranOf("setup update", "switched", "sync")[:4], []string{"setup update --json", "switched", "sync state --json", "sync run --json --limit 20 --code"}; !slices.Equal(got, want) {
		t.Errorf("kalfa ran %q, want %q", got, want)
	}
	v := c.builds()
	if v.Builds == nil || v.Builds.Live.Commit != "abcdef1234567" || len(v.News) != 1 || v.News[0].Is != kalfabuilds.Installed {
		t.Errorf("the window gets %+v", v)
	}
}

func TestTheSyncComesWhateverTheUpdateDoes(t *testing.T) {
	t.Parallel()
	for name, update := range map[string]string{
		"it is over the limit":  "sleep 30; echo '" + newBuild + "'",
		"it gives no document":  "exit 1",
		"it is offline":         "echo '" + strings.Replace(oldBuild, "waiting", "offline", 1) + "'",
		"there is no such word": "echo \"kalfa setup: there is no command 'update'\" >&2; exit 2",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newCoreOfKalfaOnDev(t, update)
			c.start("-syncs", "-kalfa-first", "2s")
			eventually(t, "a sync", func() bool { return len(c.ranOf("sync run")) > 0 })
		})
	}
}

func TestATakeoverLeavesTheUpdateOfKalfaToItsEnd(t *testing.T) {
	t.Parallel()
	c := newCoreOfKalfaOnDev(t, `echo $$ >> pids
if [ -e building ]; then echo '`+strings.Replace(oldBuild, `"state"`, `"busy":true,"state"`, 1)+`'; exit; fi
touch building; cp state before
sed 's/"state"/"busy":true,"state"/' before > state
while [ ! -e go ] && [ $((waits += 1)) -lt 1200 ]; do sleep 0.05; done
[ -e go ] || exit 1
echo '`+newBuild+`' > state; rm building; echo switched >> ran; cat state`)
	client := c.run("-syncs", "-kalfa-first", "1m")
	eventually(t, "the update goes on", func() bool { return len(c.ranOf("setup update --json")) == 1 })
	if err := client.TakeOver(copyOf(t, filepath.Join(c.dir, "booster-next")), nil); err != nil {
		t.Fatal(err)
	}
	var err error
	if c.info, err = core.ReadInfo(core.PathsIn(filepath.Join(c.dir, "booster-try"))); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the next version asks how it stands", func() bool { return len(c.ranOf("setup update state")) > 0 })
	if got := c.ranOf("sync"); len(got) != 0 {
		t.Errorf("a sync came before the update ended: %q", got)
	}
	c.write("go", "")
	eventually(t, "a sync", func() bool { return len(c.ranOf("sync run")) > 0 })
	if got := c.ranOf("switched", "sync run"); got[0] != "switched" || c.builds().Builds.Live.Commit != "abcdef1234567" {
		t.Errorf("in this order: %q, %+v", got, c.builds())
	}
}

func TestAStopEndsTheUpdateOfKalfa(t *testing.T) {
	t.Parallel()
	c := newCoreOfKalfaOnDev(t, "echo $$ > pid; sleep 60 & wait")
	client := c.run("-kalfa-first", "1m")
	var pid int
	eventually(t, "the update goes on", func() bool {
		b, _ := os.ReadFile(filepath.Join(c.dir, "pid"))
		pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		return pid != 0
	})
	if err := client.Shutdown(); err != nil {
		t.Fatal(err)
	}
	if !proctest.Gone(t, pid, 10*time.Second) || syscall.Kill(-pid, 0) == nil {
		t.Error("the update outlives the core that nobody follows")
	}
}
