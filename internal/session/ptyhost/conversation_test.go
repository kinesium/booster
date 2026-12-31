package ptyhost

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
)

const talkerScript = `
printf 'start %s agent=%s role=%s place=%s id=%s in %s\n' "$1" "${KALFA_AGENT-none}" "$KALFA_AGENT_ROLE" "$KALFA_PLACE" "$BOOSTER_SESSION_ID" "$PWD" >> "$TALK"
got() { printf 'got %s\n' "$1" >> "$TALK"; }
[ -n "$3" ] && got "$3"
` + harnessScript

const openingWords = "why does the fan run at night"

type talker struct {
	*rig
	talk, folders string
}

func newTalker(t *testing.T) *talker {
	t.Helper()
	r := &talker{rig: newRig(t), talk: filepath.Join(t.TempDir(), "talk"), folders: t.TempDir()}
	script := strings.Replace(talkerScript, `printf 'got:%s\n' "$line"`, `printf 'got:%s\n' "$line" && got "$line"`, 1)
	r.opts.Programs[kindAgent] = Program{
		Argv: []string{"bash", "-c", script, "talker"}, Start: []string{"start", idArg}, Resume: []string{"resume", idArg}, Prompt: []string{promptArg},
		Env: []string{"HARNESS_VERSION=" + r.version, "TALK=" + r.talk},
	}
	r.opts.ConversationFolder = func(string) (string, error) { return os.MkdirTemp(r.folders, "talk") }
	r.h = New(r.opts)
	t.Cleanup(func() { r.h.Shutdown() })
	return r
}

func (r *talker) lines(prefix string) []string {
	r.t.Helper()
	b, err := os.ReadFile(r.talk)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		r.t.Fatal(err)
	}
	return slices.DeleteFunc(strings.Split(strings.TrimSpace(string(b)), "\n"), func(l string) bool { return !strings.HasPrefix(l, prefix) })
}

func (r *talker) begins() session.Info {
	r.t.Helper()
	info, err := r.h.Create(session.Spec{Kind: kindAgent, Size: testSize, KalfaRole: kalfa.RoleConversation, Prompt: openingWords})
	if err != nil {
		r.t.Fatal(err)
	}
	r.shows(info.ID, "args:start "+info.Agent)
	r.says(info, agentstate.Started)
	if got := infoOf(r.t, r.h, info.ID).First; got != openingWords {
		r.t.Errorf("before its agent took the first prompt it says %q", got)
	}
	r.says(info, agentstate.Prompted, agentstate.Finished)
	if got := infoOf(r.t, r.h, info.ID).First; got != "" {
		r.t.Errorf("after its agent took the first prompt it still says %q", got)
	}
	return info
}

func (r *talker) fallsAsleep(info session.Info) {
	r.t.Helper()
	eventually(r.t, "it falls asleep", func() bool { return r.h.Sleep(info.ID) == nil })
	if got := infoOf(r.t, r.h, info.ID); !got.IsAsleep() || got.Status.State != agentstate.Idle {
		r.t.Fatalf("asleep it is %+v, %+v", got.Stopped, got.Status)
	}
}

func (r *talker) wakes(info session.Info, text string) {
	r.t.Helper()
	d, err := r.h.Prompt(info.ID, session.Prompt{Text: text, Submit: true, WhenIdle: true})
	if err != nil || !d.Queued {
		r.t.Fatalf("the prompt %q: %+v, %v", text, d, err)
	}
}

func (r *talker) getsOnce(info session.Info, text string) {
	r.t.Helper()
	r.shows(info.ID, "args:resume "+info.Agent)
	r.says(info, agentstate.Started)
	r.shows(info.ID, "got:"+text)
	r.says(info, agentstate.Prompted, agentstate.Finished)
	eventually(r.t, "it is awake and no prompt waits", func() bool {
		got := infoOf(r.t, r.h, info.ID)
		return got.Stopped == nil && got.Waiting == nil
	})
	time.Sleep(200 * time.Millisecond)
	if got := r.lines("got " + text); len(got) != 1 {
		r.t.Errorf("%q was typed %d times", text, len(got))
	}
}

func (r *talker) nextCore() {
	r.t.Helper()
	r.h.Shutdown()
	r.h = New(r.opts)
	if _, errs := r.h.Restore(); len(errs) > 0 {
		r.t.Fatal(errs)
	}
}

func (r *talker) nextBuild() { r.h = movedTo(r.t, r.h, r.opts) }

func TestAConversationHasTheSameEnvironmentAtEveryStart(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	info := r.begins()
	if filepath.Dir(info.Dir) != realFolder(t, r.folders) {
		t.Errorf("it works in %s, want a folder in %s", info.Dir, r.folders)
	}
	r.fallsAsleep(info)
	r.wakes(info, "after a sleep")
	r.getsOnce(info, "after a sleep")
	r.nextCore()
	r.shows(info.ID, "args:resume "+info.Agent)
	r.says(info, agentstate.Started)
	r.nextBuild()
	r.install("2.0")
	r.h.RestartAgents(true)
	r.resumedOn(info, "2.0")
	starts := r.lines("start ")
	want := "agent=none role=conversation place=shared id=" + info.ID + " in " + info.Dir
	for i, how := range []string{"start", "resume", "resume", "resume"} {
		if i >= len(starts) || starts[i] != "start "+how+" "+want {
			t.Fatalf("start %d of %q, want %s %s", i, starts, how, want)
		}
	}
	if got := r.lines("got " + openingWords); len(got) != 1 {
		t.Errorf("the first prompt came %d times", len(got))
	}
}

func realFolder(t *testing.T, dir string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func TestAPromptWakesAConversationOnce(t *testing.T) {
	t.Parallel()
	for name, between := range map[string]func(*talker){
		"in the same core":                      func(*talker) {},
		"after a restart of the core":           (*talker).nextCore,
		"after a takeover":                      (*talker).nextBuild,
		"after two restarts and one takeover":   func(r *talker) { r.nextCore(); r.nextBuild(); r.nextCore() },
		"after a takeover and a harness update": func(r *talker) { r.nextBuild(); r.install("2.0"); r.h.RestartAgents(true) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newTalker(t)
			info := r.begins()
			r.fallsAsleep(info)
			between(r)
			r.shows(info.ID, "this conversation sleeps")
			if got := infoOf(t, r.h, info.ID); !got.IsAsleep() || got.Status.State != agentstate.Idle || got.Agent != info.Agent || len(r.lines("start ")) != 1 {
				t.Fatalf("it does not sleep on: %+v, %+v, starts %q", got.Stopped, got.Status, r.lines("start "))
			}
			r.wakes(info, "the result came")
			r.getsOnce(info, "the result came")
		})
	}
}

func TestAPromptThatWokeAConversationOutlivesTheCore(t *testing.T) {
	t.Parallel()
	for name, next := range map[string]func(*talker){"a restart": (*talker).nextCore, "a takeover": (*talker).nextBuild} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newTalker(t)
			info := r.begins()
			r.fallsAsleep(info)
			r.wakes(info, "one")
			r.wakes(info, "two")
			next(r)
			r.getsOnce(info, "one")
			r.getsOnce(info, "two")
		})
	}
}

func TestWhatKeepsAConversationAwake(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does func(*talker, session.Info)
		why  string
	}{
		"a turn":            {func(r *talker, i session.Info) { r.says(i, agentstate.Prompted) }, "its agent works"},
		"a question":        {func(r *talker, i session.Info) { r.says(i, agentstate.Prompted, agentstate.Asked) }, "asks a question"},
		"unsent text":       {func(r *talker, i session.Info) { r.types(i.ID, "half a") }, "text that is not sent"},
		"a background task": {func(r *talker, i session.Info) { r.finishes(i, agentstate.Report{Background: 1}) }, "background tasks"},
		"a planned wakeup":  {func(r *talker, i session.Info) { r.finishes(i, agentstate.Report{Wakeups: 1}) }, "planned to wake itself"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newTalker(t)
			info := r.begins()
			c.does(r, info)
			eventually(t, "it says why it stays awake", func() bool {
				err := r.h.Sleep(info.ID)
				return errors.Is(err, session.ErrAwake) && strings.Contains(err.Error(), c.why)
			})
			if got := infoOf(t, r.h, info.ID); got.Stopped != nil {
				t.Errorf("its program ended: %+v", got.Stopped)
			}
		})
	}
}

func (r *talker) finishes(info session.Info, rep agentstate.Report) {
	rep.Event, rep.Agent = agentstate.Finished, info.Agent
	report(r.t, r.h, info.ID, rep)
}

func TestAQuestionStandsWhileAConversationSleeps(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	info := r.begins()
	r.says(info, agentstate.Prompted)
	r.finishes(info, agentstate.Report{Text: "Shall I send it to kluster?"})
	r.fallsAsleep(info)
	r.nextCore()
	if got := shownOf(t, r.h, info.ID); got.State != agentstate.Waiting || got.Question != "Shall I send it to kluster?" {
		t.Errorf("it shows %+v", got)
	}
}

func TestOnlyAConversationSleeps(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	for _, role := range []string{"", kalfa.RoleWorker} {
		info := r.talksAs(role)
		if err := r.h.Sleep(info.ID); !errors.Is(err, session.ErrBadConversation) {
			t.Errorf("a session with the role %q: %v", role, err)
		}
	}
	if err := r.h.Sleep("gone"); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("an unknown one: %v", err)
	}
}

func TestAPromptThatIsRefusedLeavesNothing(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	info := r.begins()
	r.fallsAsleep(info)
	sleepsOn := func(what string) {
		t.Helper()
		if got := infoOf(t, r.h, info.ID); !got.IsAsleep() || got.Waiting != nil || len(r.lines("start ")) != 1 {
			t.Errorf("%s: %+v, %+v, %q", what, got.Stopped, got.Waiting, r.lines("start "))
		}
	}
	if d, err := r.h.Prompt(info.ID, session.Prompt{Text: "x", Submit: true, WhenIdle: true, IfReady: true}); err != nil || d.NotReady != session.WaitAsleep {
		t.Errorf("only when ready: %+v, %v", d, err)
	}
	sleepsOn("only when ready")
	if _, err := r.h.Prompt(info.ID, session.Prompt{Text: "x", Submit: true}); !errors.Is(err, session.ErrNoInput) {
		t.Errorf("at once: %v", err)
	}
	sleepsOn("at once")
	moved := info.Dir + "-moved"
	if err := os.Rename(info.Dir, moved); err != nil {
		t.Fatal(err)
	}
	if _, err := r.h.Prompt(info.ID, session.Prompt{Text: "lost", Submit: true, WhenIdle: true}); err == nil || !strings.Contains(err.Error(), "does not wake") {
		t.Errorf("with no folder: %v", err)
	}
	sleepsOn("with no folder")
	if err := os.Rename(moved, info.Dir); err != nil {
		t.Fatal(err)
	}
	r.wakes(info, "again")
	r.getsOnce(info, "again")
	r.fallsAsleep(info)
	if err := r.h.Close(info.ID); err != nil {
		t.Fatal(err)
	}
	if got := r.leaves(info.ID); got.KalfaPlace != kalfa.PlaceShared {
		t.Errorf("closed it was %+v", got)
	}
	if _, err := r.h.Prompt(info.ID, session.Prompt{Text: "x", Submit: true, WhenIdle: true}); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("a closed one: %v", err)
	}
	if len(r.lines("got lost")) != 0 {
		t.Error("a refused prompt was typed")
	}
}

func TestAPromptStartsAConversationThatEndedByItself(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	info := r.begins()
	r.types(info.ID, "crash\r")
	if got := r.stops(info.ID); got.IsAsleep() {
		t.Errorf("it sleeps: %+v", got.Stopped)
	}
	r.wakes(info, "go on")
	r.getsOnce(info, "go on")
}

func TestEnterWakesAConversation(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	info := r.begins()
	r.fallsAsleep(info)
	r.types(info.ID, "\r")
	r.shows(info.ID, "args:resume "+info.Agent)
}

func TestWhichConversationsAreRefused(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	for name, c := range map[string]struct {
		spec session.Spec
		want error
	}{
		"with an Agent":     {session.Spec{Kind: kindAgent, KalfaAgent: "harbour", Prompt: "x"}, session.ErrBadAgent},
		"with a folder":     {session.Spec{Kind: kindAgent, Dir: t.TempDir(), Prompt: "x"}, session.ErrBadConversation},
		"with no words":     {session.Spec{Kind: kindAgent, Prompt: " \n"}, session.ErrBadConversation},
		"in a shell":        {session.Spec{Kind: kindShell}, session.ErrBadAgent},
		"of a kind unknown": {session.Spec{Kind: "none", Prompt: "x"}, session.ErrUnknownKind},
	} {
		c.spec.KalfaRole = kalfa.RoleConversation
		if _, err := r.h.Create(c.spec); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	r.opts.Programs[kindAgent] = Program{Argv: []string{"no-such-program"}, Start: []string{idArg}, Prompt: []string{promptArg}}
	if _, err := r.h.Create(session.Spec{Kind: kindAgent, KalfaRole: kalfa.RoleConversation, Prompt: "x"}); err == nil {
		t.Error("a program that is not installed started")
	}
	if left, err := os.ReadDir(r.folders); err != nil || len(left) != 0 {
		t.Errorf("the refused ones left %v, %v", left, err)
	}
}

func TestTheFirstPromptIsKeptUntilTheAgentTakesIt(t *testing.T) {
	t.Parallel()
	for name, next := range map[string]func(*talker, session.Info){
		"a restart of the core": func(r *talker, _ session.Info) { r.nextCore() },
		"a takeover and a harness update": func(r *talker, info session.Info) {
			r.nextBuild()
			before, _ := r.h.get(info.ID)
			r.h.RestartAgents(true)
			eventually(r.t, "the host has the new program", func() bool {
				now, _ := r.h.get(info.ID)
				return now != before
			})
		},
		"its end and a prompt": func(r *talker, info session.Info) {
			r.types(info.ID, "crash\r")
			r.stops(info.ID)
			r.wakes(info, "more")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newTalker(t)
			info, err := r.h.Create(session.Spec{Kind: kindAgent, Size: testSize, KalfaRole: kalfa.RoleConversation, Prompt: openingWords, Signature: "\n\nSent by an agent."})
			if err != nil {
				t.Fatal(err)
			}
			r.shows(info.ID, "args:start "+info.Agent)
			if got := infoOf(t, r.h, info.ID).First; got != openingWords {
				t.Errorf("before its agent took the first prompt it says %q", got)
			}
			next(r, info)
			eventually(t, "it starts new with its first prompt", func() bool {
				return len(r.lines("start start ")) == 2 && len(r.lines("got "+openingWords)) == 2 && len(r.lines("Sent by an agent.")) == 2
			})
			r.says(info, agentstate.Started, agentstate.Prompted, agentstate.Finished)
			r.nextCore()
			eventually(t, "from then on it is resumed", func() bool {
				return len(r.lines("start resume ")) == 1 && len(r.lines("got "+openingWords)) == 2
			})
		})
	}
}

func (r *talker) thread() session.Info {
	r.t.Helper()
	info, err := r.h.Create(session.Spec{Kind: kindAgent, Dir: r.t.TempDir(), Size: testSize, KalfaAgent: "harbor", KalfaRole: kalfa.RoleMain, Prompt: openingWords})
	if err != nil {
		r.t.Fatal(err)
	}
	r.shows(info.ID, "args:start "+info.Agent)
	r.says(info, agentstate.Started, agentstate.Prompted)
	r.finishes(info, agentstate.Report{Text: "Shall I send it to kluster?"})
	return info
}

func TestTheOperatorsWordsWakeAThreadAndAnswerIt(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		prompt session.Prompt
		asks   string
	}{
		"the Operator's words": {session.Prompt{Operator: true, Words: true}, ""},
		"a program's prompt":   {session.Prompt{}, "Shall I send it to kluster?"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newTalker(t)
			info := r.thread()
			r.fallsAsleepAsking(info)
			r.nextCore()
			if got := infoOf(t, r.h, info.ID); !got.IsAsleep() || !got.IsThread() {
				t.Fatalf("after the next core it is %+v", got)
			}
			c.prompt.Text, c.prompt.Submit, c.prompt.WhenIdle = "go on", true, true
			if d, err := r.h.Prompt(info.ID, c.prompt); err != nil || !d.Queued {
				t.Fatalf("%+v, %v", d, err)
			}
			r.shows(info.ID, "args:resume "+info.Agent)
			r.says(info, agentstate.Started)
			r.shows(info.ID, "got:go on")
			r.says(info, agentstate.Prompted, agentstate.Finished)
			if got := shownOf(t, r.h, info.ID).Question; got != c.asks {
				t.Errorf("then it asks %q, want %q", got, c.asks)
			}
		})
	}
}

func (r *talker) fallsAsleepAsking(info session.Info) {
	r.t.Helper()
	eventually(r.t, "it falls asleep", func() bool { return r.h.Rest(info.ID) == nil })
	if got := shownOf(r.t, r.h, info.ID); got.State != agentstate.Waiting {
		r.t.Errorf("asleep it shows %+v", got)
	}
}
