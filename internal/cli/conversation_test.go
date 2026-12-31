package cli

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/proctest"
	"github.com/stevetosak/booster/internal/session"
)

const standInClaude = `#!/usr/bin/env bash
shift 2
how=$1 talk=$2 first=$3
[ "$how" = --resume ] && [ ! -e "$HOME/talk-$talk" ] && { echo "No conversation found"; exit 1; }
[ "$how" = --session-id ] && [ -e "$HOME/talk-$talk" ] && { echo "already in use"; exit 1; }
note() { printf '%s\n' "$1" >> "$HOME/log"; }
says() { printf '{"hook_event_name":"%s","session_id":"%s"}' "$1" "$talk" | "$BOOSTER" hook claude; }
begins() { :; }
acts() { :; }
[ -f "$HOME/acts" ] && . "$HOME/acts"
answers() { : >> "$HOME/talk-$talk"; note "got $1"; says UserPromptSubmit; acts "$1"; says Stop; }
printf '\033[?2004h'
note "start $how $talk agent=${KALFA_AGENT-none} role=$KALFA_AGENT_ROLE place=$KALFA_PLACE id=$BOOSTER_SESSION_ID in $PWD"
note "pid $BOOSTER_SESSION_ID $$"
begins
says SessionStart
case "$first" in
*$'\n\nSent by '*)
	note "signed Sent by ${first##*$'\n\n'Sent by }"
	first=${first%$'\n\nSent by '*}
	;;
esac
[ -n "$first" ] && answers "$first"
while IFS= read -r line; do
	line=${line//$'\033[200~'/}
	line=${line//$'\033[201~'/}
	case "$line" in
	"") ;;
	"Sent by "*) note "signed $line" ;;
	*) answers "$line" ;;
	esac
done
`

type conversationRun struct {
	t       *testing.T
	dir     string
	environ []string
	paths   core.Paths
	client  *core.Client
	builds  int
}

func newConversationRun(t *testing.T, kalfa string) *conversationRun {
	t.Helper()
	dir, environ := scratchHome(t)
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(standInClaude), 0o700); err != nil {
		t.Fatal(err)
	}
	script(t, filepath.Join(bin, "kalfa"), kalfa)
	self, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	r := &conversationRun{t: t, dir: dir}
	r.environ = append(slices.DeleteFunc(environ, func(kv string) bool { return strings.HasPrefix(kv, "PATH=") }),
		"PATH="+bin+":"+os.Getenv("PATH"), "BOOSTER="+self, "KALFA_AGENT=other", "KALFA_AGENT_ROLE=conversation", "KALFA_PLACE=shared")
	return r
}

func (r *conversationRun) starts() {
	r.t.Helper()
	r.paths, r.client = runningCore(r.t, r.dir, instance.Dev, r.environ, "-conversations", filepath.Join(r.dir, "Talks"))
}

func (r *conversationRun) restarts() {
	r.t.Helper()
	info, err := core.ReadInfo(r.paths)
	if err != nil {
		r.t.Fatal(err)
	}
	if err := r.client.Shutdown(); err != nil {
		r.t.Fatal(err)
	}
	eventually(r.t, "the core ends", func() bool { return !proctest.Running(r.t, info.PID) || r.client.Ping() != nil })
	r.starts()
}

func (r *conversationRun) isTakenOver() {
	r.t.Helper()
	r.builds++
	if err := r.client.TakeOver(copyOf(r.t, filepath.Join(r.dir, fmt.Sprintf("booster-%d", r.builds))), nil); err != nil {
		r.t.Fatal(err)
	}
}

func (r *conversationRun) runs(want int, args ...string) (stdout, stderr string) {
	r.t.Helper()
	status, stdout, stderr := booster(r.t, r.paths.Socket, args...)
	if status != want {
		r.t.Fatalf("booster %q ended with %d, want %d: %s%s", args, status, want, stdout, stderr)
	}
	return strings.TrimSpace(stdout), stderr
}

func (r *conversationRun) log(prefix string) []string {
	b, _ := os.ReadFile(filepath.Join(r.dir, "log"))
	return slices.DeleteFunc(strings.Split(strings.TrimSpace(string(b)), "\n"), func(l string) bool { return !strings.HasPrefix(l, prefix) })
}

func (r *conversationRun) session(id string) session.Info {
	r.t.Helper()
	list, err := r.client.List()
	if err != nil {
		r.t.Fatal(err)
	}
	info, ok := find(list, id)
	if !ok {
		r.t.Fatalf("%s is not in the list %+v", id, list)
	}
	return info
}

func (r *conversationRun) program(id string) int {
	r.t.Helper()
	pids := r.log("pid " + id + " ")
	if len(pids) == 0 {
		r.t.Fatalf("no program of %s has started: %q", id, r.log(""))
	}
	pid, err := strconv.Atoi(strings.TrimPrefix(pids[len(pids)-1], "pid "+id+" "))
	if err != nil {
		r.t.Fatal(err)
	}
	return pid
}

func (r *conversationRun) fallsAsleep(id string) {
	r.t.Helper()
	pid := r.program(id)
	if !proctest.Running(r.t, pid) {
		r.t.Fatalf("its program does not run: %q", r.log("pid "))
	}
	eventually(r.t, "it falls asleep", func() bool { return r.client.Sleep(id) == nil })
	if proctest.Running(r.t, pid) || !r.session(id).IsAsleep() {
		r.t.Fatalf("it does not sleep, or its program runs on: %q, %+v", r.log(""), r.session(id))
	}
}

func TestAConversationFromItsStartToItsClose(t *testing.T) {
	r := newConversationRun(t, `env | grep '^KALFA_AGENT\|^KALFA_PLACE' >> "$HOME/kalfa-env"; echo ran >> "$HOME/kalfa-ran"; echo '{"schema":1}'`+"\n")
	r.starts()
	id, _ := r.runs(0, "new", "-kind", "claude", "-role", "conversation", "-prompt", "Why does the fan run at night?")
	eventually(t, "the first prompt comes", func() bool { return len(r.log("got Why does the fan")) == 1 })
	if signed := r.log("signed "); !slices.Equal(signed, []string{"signed Sent by a program outside booster's sessions, not by the user in booster's window."}) {
		t.Errorf("below it stands %q", signed)
	}
	info := r.session(id)
	if !strings.HasSuffix(info.Dir, "-why-does-the-fan-run-at-night") || filepath.Base(filepath.Dir(info.Dir)) != "Talks" {
		t.Errorf("its folder is %s", info.Dir)
	}

	for i, step := range []struct {
		answer string
		while  func()
	}{
		{"kalfa request result one", func() {}},
		{"kalfa request result two", r.restarts},
		{"kalfa request result three", r.isTakenOver},
		{"kalfa request result four", func() { r.isTakenOver(); r.restarts() }},
	} {
		r.fallsAsleep(id)
		step.while()
		if starts := r.log("start "); len(starts) != i+1 || !r.session(id).IsAsleep() {
			t.Fatalf("%s: it did not sleep on: %q", step.answer, starts)
		}
		r.runs(0, "prompt", id, step.answer)
		eventually(t, step.answer+" is typed", func() bool { return len(r.log("got "+step.answer)) > 0 })
	}
	r.fallsAsleep(id)

	starts := r.log("start ")
	same := info.Agent + " agent=none role=conversation place=shared id=" + id + " in " + info.Dir
	for i, line := range starts {
		how := "--resume "
		if i == 0 {
			how = "--session-id "
		}
		if line != "start "+how+same {
			t.Errorf("start %d is %q, want %s%s", i, line, how, same)
		}
	}
	if got, signed := r.log("got "), r.log("signed "); len(starts) != 5 || len(got) != 5 || len(signed) != 5 {
		t.Errorf("%d starts, the prompts %q and the senders %q, want 5, each one once, and a sender for each", len(starts), got, signed)
	}

	r.runs(0, "result", "-session", id, "an answer that was refused")
	shell, _ := r.runs(0, "new", "-dir", r.dir)
	r.runs(1, "result", "-session", shell, "x")
	if err := r.client.Sleep(shell); err == nil {
		t.Error("a shell sleeps")
	}
	r.runs(0, "close", id)
	if _, stderr := r.runs(1, "prompt", id, "too late"); !strings.Contains(stderr, session.ErrNoSession.Error()) {
		t.Errorf("a closed one says %q", stderr)
	}
	r.runs(0, "result", "-session", id, "an answer to a closed one")
	if st, err := os.Stat(info.Dir); err != nil || !st.IsDir() {
		t.Errorf("its folder after the close: %v", err)
	}

	r.runs(0, "overview", "-refresh")
	if ran, err := os.ReadFile(filepath.Join(r.dir, "kalfa-ran")); err != nil || len(ran) == 0 {
		t.Errorf("the core ran no kalfa: %v", err)
	}
	if env, _ := os.ReadFile(filepath.Join(r.dir, "kalfa-env")); len(env) != 0 {
		t.Errorf("the core ran kalfa as a session: %s", env)
	}
}

func (r *conversationRun) overSocket() *http.Client {
	return &http.Client{Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", r.paths.Socket)
	}}}
}

func (r *conversationRun) sets(key, value string) (status int) {
	r.t.Helper()
	req, err := http.NewRequestWithContext(r.t.Context(), http.MethodPut, "http://core/api/settings/"+key, strings.NewReader(strconv.Quote(value)))
	if err != nil {
		r.t.Fatal(err)
	}
	res, err := r.overSocket().Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestTheSettingMovesThePlaceOfNewConversations(t *testing.T) {
	r := newConversationRun(t, `echo '{"schema":1}'`+"\n")
	r.starts()
	begins := func(prompt string) session.Info {
		id, _ := r.runs(0, "new", "-kind", "claude", "-role", "conversation", "-prompt", prompt)
		return r.session(id)
	}
	in := func(info session.Info) string { return filepath.Base(filepath.Dir(info.Dir)) }

	before := begins("Before the move")
	if status := r.sets("desk.talks", "~/Elsewhere"); status >= 300 {
		t.Fatalf("the setting is answered with %d", status)
	}
	after := begins("After the move")
	if in(before) != "Talks" || in(after) != "Elsewhere" {
		t.Errorf("the folders are %s and %s", before.Dir, after.Dir)
	}
	if now := r.session(before.ID); now.Dir != before.Dir {
		t.Errorf("the older one moved to %s", now.Dir)
	}

	if err := os.MkdirAll(filepath.Join(r.dir, "repo", ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, place := range []string{"~/repo/talks", "talks", "/dev/null/talks"} {
		if status := r.sets("desk.talks", place); status != http.StatusBadRequest {
			t.Errorf("%s is answered with %d", place, status)
		}
	}
	r.restarts()
	if again := begins("After the restart"); in(again) != "Elsewhere" {
		t.Errorf("after a restart its folder is %s", again.Dir)
	}
}
