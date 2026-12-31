package kalfa

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const startedDoc = `{"schema":2,"action":"start","note":"5876ef58","task":"feat-boats","shortId":"m3e3","project":"github.com/pier/harbor","agent":"pilot","role":"worker","how":"started","session":{"host":"booster","id":"1d6140c7","machine":"desk"},"dir":"/src/harbor.worktrees/feat-boats","branch":"feat/boats","notes":["the worktree is new"]}`

func TestStartOwner(t *testing.T) {
	c := prints(t, "agents worker --note 5876ef58 --branch feat/boats --starter talk --json", startedDoc)
	got, err := c.StartOwner(ctx, "/run/booster.sock", OwnerStart{Note: "5876ef58", Role: RoleWorker, Branch: "feat/boats", Starter: "talk"})
	want := StartedOwner{Note: "5876ef58", Task: "feat-boats", ShortID: "m3e3", Role: RoleWorker, How: HowStarted, Session: HostSession{Host: HostBooster, ID: "1d6140c7", Machine: "desk"}, Notes: []string{"the worktree is new"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\n got %+v\nwant %+v", err, got, want)
	}
	c = prints(t, "agents orchestrator --note 5876ef58 --name boats --json", startedDoc)
	if _, err := c.StartOwner(ctx, "/s", OwnerStart{Note: "5876ef58", Role: RoleOrchestrator, Name: "boats"}); err != nil {
		t.Errorf("an orchestrator: %v", err)
	}
}

func TestTheCallOfAStartIsFromNoSession(t *testing.T) {
	for _, name := range []string{"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "BOOSTER_SESSION_ID", "BOOSTER_SOCKET", "BOOSTER_START", "KALFA_AGENT", "KALFA_AGENT_ROLE", "KALFA_HOST", "KALFA_SESSION", "HERDR_PANE_ID"} {
		t.Setenv(name, "of-the-core")
	}
	said := filepath.Join(t.TempDir(), "said")
	c := fake(t, `{ env; echo "stdin: $(cat)"; } > "`+said+`"
cat <<'DOC'
`+startedDoc+`
DOC
`)
	for what, environ := range map[string][]string{"the core's own": nil, "the login shell's": os.Environ()} {
		c.Env = environ
		if _, err := c.StartOwner(ctx, "/run/this.sock", OwnerStart{Note: "n", Role: RoleWorker, Name: "x", Text: "wait so\nand so", Key: "a-key"}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(said)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "of-the-core") || !strings.Contains(string(b), "BOOSTER_SOCKET=/run/this.sock\n") || !strings.Contains(string(b), "BOOSTER_START=a-key\n") || !strings.HasSuffix(string(b), "stdin: wait so\nand so\n") {
			t.Errorf("%s: %s", what, b)
		}
	}
}

func TestWhyAnOwnerDoesNotStart(t *testing.T) {
	start := func(script string) error {
		_, err := fake(t, script).StartOwner(ctx, "/s", OwnerStart{Note: "n", Role: RoleWorker, Name: "x"})
		return err
	}
	for reason, passes := range map[string]bool{"changed": true, "busy": true, "no-host": true, "not-started": true, "has-task": false, "other": false, "one-that-is-new": false} {
		var refused *Refusal
		err := start(`echo '{"schema":2,"action":"start","refused":{"reason":"` + reason + `","message":"kalfa says why","task":"feat-boats"}}'; exit 1`)
		if !errors.As(err, &refused) || refused.Message != "kalfa says why" || refused.Task != "feat-boats" || refused.Passes() != passes {
			t.Errorf("%s: %+v, %v", reason, refused, err)
		}
	}
	for what, script := range map[string]string{
		"a wrong command line":        `echo "kalfa agents worker: unknown option" >&2; exit 2`,
		"a fault of the program":      `echo "kalfa: a fault" >&2; exit 1`,
		"no session in the answer":    `echo '{"schema":2,"action":"start","task":"x"}'`,
		"no document in the answer":   `echo "started"`,
		"a refusal with another code": `echo '{"schema":2,"refused":{"reason":"busy","message":"m"}}'; exit 3`,
	} {
		var refused *Refusal
		if err := start(script); err == nil || errors.As(err, &refused) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func TestTheSignAndTheNextCards(t *testing.T) {
	agents, _, err := prints(t, "agents list --json", `{"schema":2,"agents":[{"name":"pilot","repositories":[],"systems":[]}],"replies":["go-on"],"starts":["guided","autonomous"],"problems":[]}`).Agents(ctx, t.TempDir())
	if err != nil || len(agents) != 1 || !reflect.DeepEqual(agents[0].Starts, []string{ModeGuided, ModeAutonomous}) {
		t.Errorf("%+v, %v", agents, err)
	}
	tasks, err := prints(t, "planner task list --json", `{"schema":2,"tasks":[{"id":"a","goal":"g","status":"closed","started":"2026-12-12","record":"/r","updated":"2026-12-12T10:00:00Z","nextCards":["5876ef58","a0506231"]}]}`).Tasks(ctx, t.TempDir())
	if err != nil || len(tasks) != 1 || !reflect.DeepEqual(tasks[0].NextCards, []string{"5876ef58", "a0506231"}) {
		t.Errorf("%+v, %v", tasks, err)
	}
}
