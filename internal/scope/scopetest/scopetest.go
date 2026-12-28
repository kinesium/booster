// Package scopetest gives tests the scopes of the user's systemd, and commands
// that take memory without harm to the machine.
package scopetest

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/scope"
)

// required names the variable that makes a test fail where there is no systemd of
// the user, instead of being skipped: CI sets it.
const required = "BOOSTER_TEST_SCOPES"

// Share is the limit that New gives, in percent of the machine's memory. It is
// small, so a test takes little.
const Share = 1

// Greedy is a shell command that takes memory until it is ended. Where nothing
// ends it the shell's own limit of 1 GB does, and it fails with another code than
// Ended.
const Greedy = `(ulimit -v 1000000; exec tail /dev/zero)`

// Ended is the exit code of a command that the kernel ended.
const Ended = 137

// New gives scopes with the limit Share, whose names no other test has.
func New(t testing.TB) *scope.Scopes {
	t.Helper()
	out, err := exec.Command("systemctl", "--user", "show", "--property=Version", "--value").CombinedOutput()
	if err != nil {
		why := fmt.Sprintf("no systemd of the user: %s", cmp.Or(strings.TrimSpace(string(out)), err.Error()))
		if os.Getenv(required) != "" {
			t.Fatal(why)
		}
		t.Skip(why)
	}
	return scope.New("booster-test", func() int { return Share })
}
