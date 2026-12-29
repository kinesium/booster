package scope

import (
	"errors"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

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

// TestTheFirstProgramStays: it can end after its group was read, and what is to be
// moved is then not nothing.
func TestTheFirstProgramStays(t *testing.T) {
	ended := exec.Command("true")
	if err := ended.Run(); err != nil {
		t.Fatal(err)
	}
	gone, self := ended.Process.Pid, os.Getpid()
	group := cgroupOf("self")
	for name, c := range map[string]struct{ pids, want []int }{
		"alone":                      {[]int{gone}, []int{gone}},
		"with one that runs":         {[]int{gone, self}, []int{gone, self}},
		"another one that ended too": {[]int{self, gone}, []int{self}},
	} {
		if got := together(group, c.pids); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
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

// TestABusThatDoesNotAnswer: a session waits for its scope no longer than the time
// limit.
func TestABusThatDoesNotAnswer(t *testing.T) {
	address := filepath.Join(t.TempDir(), "bus")
	silent, err := net.Listen("unix", address)
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+address)
	s := New("booster-test", func() int { return 40 })
	cmd := exec.Command("true")
	began := time.Now()
	if err := s.Start("a", cmd, cmd.Start); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Error(err)
	}
	if took := time.Since(began); took > callTimeout+2*time.Second {
		t.Errorf("the program began after %v", took)
	}
}
