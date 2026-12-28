package scope

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestUnitIn(t *testing.T) {
	const user = "0::/user.slice/user-1000.slice/user@1000.service/"
	for cgroup, want := range map[string]string{
		user + "app.slice/booster-core.service\n":                     "booster-core.service",
		user + "app.slice/app-org.gnome.Terminal.slice/vte-1.scope\n": "vte-1.scope",
		user + "app.slice/box.service/inner.scope\n":                  "box.service", // it has its own groups below
		user + "app.slice\n":                                          "",
		"0::/user.slice/user-1000.slice/session-2.scope\n":            "", // of the system's systemd
		"0::/\n": "",
		"":       "",
		"5:memory:/x\n" + user + "app.slice/booster-dev-core.service\n": "booster-dev-core.service",
	} {
		if got := unitIn(cgroup); got != want {
			t.Errorf("unitIn(%q) = %q, want %q", cgroup, got, want)
		}
	}
}

func TestLimits(t *testing.T) {
	for _, c := range []struct {
		percent      int
		name         string
		memory, swap any
	}{
		{40, "Scale", uint32(1717986918), uint32(214748364)},
		{99, "Scale", uint32(4252017622), uint32(531502202)},
		{100, "", uint64(math.MaxUint64), uint64(math.MaxUint64)},
	} {
		got := limits(c.percent)
		if len(got) != 2 || got[0] != set("MemoryMax"+c.name, c.memory) || got[1] != set("MemorySwapMax"+c.name, c.swap) {
			t.Errorf("limits(%d) = %v", c.percent, got)
		}
	}
}

// TestStartWithoutSystemd: the program runs all the same, as the one that it was,
// and sees nothing of the way to it.
func TestStartWithoutSystemd(t *testing.T) {
	s := New("booster-test", func() int { return 40 })
	s.dial = func() (*dbus.Conn, error) { return nil, errors.New("no bus here") }
	cmd := exec.Command("sh", "-c", `echo $$ $# "$2"; [ -e /proc/$$/fd/3 ] && echo open || echo closed`, "name", "-n", "two  words")
	var out strings.Builder
	cmd.Stdout = &out
	if err := s.Start("a", cmd, cmd.Start); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if want := strconv.Itoa(cmd.Process.Pid) + " 2 two  words\nclosed\n"; out.String() != want {
		t.Errorf("output %q, want %q", out.String(), want)
	}
	s.End("a")
	s.Renew()
}

func TestStartKeepsTheError(t *testing.T) {
	s := New("booster-test", func() int { return 40 })
	for _, program := range []string{"no-such-program", filepath.Join(t.TempDir(), "gone")} {
		cmd := exec.Command(program)
		if err := s.Start("a", cmd, cmd.Start); !errors.Is(err, exec.ErrNotFound) && !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: %v", program, err)
		}
	}
}

func TestNoScopes(t *testing.T) {
	var s *Scopes
	cmd := exec.Command("true")
	if err := s.Start("a", cmd, cmd.Run); err != nil {
		t.Error(err)
	}
	s.Adopt("a", func() []int { t.Error("asked for the programs"); return nil })
	s.End("a")
	s.Renew()
}
