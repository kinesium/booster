package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stevetosak/booster/internal/agents"
	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/shellenv"
)

// realCastroEnv names the program castro of 0.12.0 or later. Its test needs a kalfa too
// (realKalfaEnv).
const realCastroEnv = "BOOSTER_TEST_CASTRO"

// realPiEnv names the program pi, of 1.0.4 or later.
const realPiEnv = "BOOSTER_TEST_PI"

// scriptedModel is a model of pi and castro that costs nothing: it answers by the last words
// that it gets.
const scriptedModel = `
import { fauxAssistantMessage, fauxProvider, fauxText, fauxToolCall } from "@earendil-works/pi-ai";

const wordsOf = (content) => (typeof content === "string" ? content : content.map((part) => part.text ?? "").join(""));

function answerTo(context) {
  const last = context.messages.at(-1);
  if (last.role === "toolResult") return fauxAssistantMessage([fauxText("It is written.")]);
  const words = wordsOf(last.content);
  if (/hand(s|ing)? ?off/i.test(words)) return fauxAssistantMessage([fauxText("## What comes next\n\nThe lamp. Which colour shall it have?")]);
  if (words.includes("Task mend-the-pier")) return fauxAssistantMessage([fauxToolCall("write", { path: "pier.md", content: "It leans.\\n" })]);
  if (words.includes("Close the Task")) return fauxAssistantMessage([
    fauxToolCall("bash", { command: "printf '**Done when:** holds — the pier stands\\n\\n**Found:** nothing\\n' | kalfa planner task close --task mend-the-pier > \"$HOME/closed\" 2>&1" }),
  ]);
  return fauxAssistantMessage([fauxText("Heard: " + words.slice(0, 200))]);
}

export default function (pi) {
  const faux = fauxProvider({ provider: "booster-test", models: [{ id: "scripted", name: "Scripted" }] });
  pi.registerProvider({
    ...faux.provider,
    name: "Scripted",
    auth: { apiKey: { name: "key", login: async () => ({ type: "api_key", key: "scripted" }), resolve: async ({ credential }) => (credential?.key ? { auth: { apiKey: credential.key }, source: "stored" } : undefined) } },
  });
  faux.setResponses(Array.from({ length: 200 }, () => async (context) => answerTo(context)));
}
`

type realCastroRun struct {
	*realKalfaRun
}

func newRealCastroRun(t *testing.T) *realCastroRun {
	t.Helper()
	r := newRealPiRun(t, "castro", realCastroEnv)
	r.writes(".castro/kalfa.json", `{"use":"on","moved":"2026-12-30T00:00:00.000Z"}`)
	return r
}

// newRealPiRun is a run whose name, pi or castro, is the program that env names.
func newRealPiRun(t *testing.T, name, env string) *realCastroRun {
	t.Helper()
	program := os.Getenv(env)
	if program == "" {
		t.Skipf("%s names no %s", env, name)
	}
	r := &realCastroRun{newRealKalfaRun(t)}
	r.writes("model.ts", scriptedModel)
	r.writes("."+name+"/agent/auth.json", `{"booster-test":{"type":"api_key","key":"scripted"}}`)
	script(t, filepath.Join(r.dir, "bin", name), `echo "`+name+` $BOOSTER_SESSION_ID $*" >> "$HOME/log"
export PI_OFFLINE=1 PI_TELEMETRY=0 CASTRO_RELEASES_URL=http://127.0.0.1:1
exec '`+program+`' -e "$HOME/model.ts" --model booster-test/scripted "$@"
`)
	return r
}

func (r *realCastroRun) within(what string, so func(session.Info) bool, id string) session.Info {
	r.t.Helper()
	var info session.Info
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(50 * time.Millisecond) {
		if info = r.session(id); so(info) {
			return info
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("not in a minute: %s; the session is %+v, its status %+v, the talk\n%s\nand its castro logged\n%s", what, info, info.Status, r.said(id), r.reads(".castro/logs/castro.log"))
		}
	}
}

func (r *realCastroRun) asks(path string, out any) {
	r.t.Helper()
	res, err := r.overSocket().Get("http://core/api/" + path)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		r.t.Fatalf("%s is answered with %s: %v", path, res.Status, err)
	}
}

func (r *realCastroRun) said(id string) string {
	r.t.Helper()
	var out struct {
		Turns []struct{ Who, Text string }
	}
	r.asks("sessions/"+id+"/transcript", &out)
	var texts []string
	for _, turn := range out.Turns {
		if turn.Text != "" {
			texts = append(texts, turn.Who+": "+turn.Text)
		}
	}
	return strings.Join(texts, "\n")
}

// presses types keys as the Operator does, in the terminal.
func (r *realCastroRun) presses(id, keys string) {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	window, err := core.ReadInfo(r.paths)
	if err != nil {
		r.t.Fatal(err)
	}
	conn, _, err := websocket.Dial(ctx, "ws://"+window.Addr+"/api/sessions/"+id+"/attach?token="+window.Token, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	defer conn.CloseNow()
	if err := conn.Write(ctx, websocket.MessageBinary, []byte(keys)); err != nil {
		r.t.Fatal(err)
	}
	conn.Close(websocket.StatusNormalClosure, "")
}

// waits reports whether a result with this text waits for a prompt. Its report
// stays in the file beside it.
func (r *realCastroRun) waits(text string) bool {
	files, err := filepath.Glob(filepath.Join(r.dir, "state", "*", "results.json"))
	if err != nil || len(files) != 1 {
		r.t.Fatalf("the results are in %q: %v", files, err)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		r.t.Fatal(err)
	}
	var kept struct {
		Results []struct{ Text string }
	}
	if err := json.Unmarshal(b, &kept); err != nil {
		r.t.Fatal(err)
	}
	return slices.ContainsFunc(kept.Results, func(result struct{ Text string }) bool { return result.Text == text })
}

// givesWork is the Agent's main session that gives a worker its Task, which kalfa
// starts in Claude Code; the program booster of this run starts castro in its place.
func (r *realCastroRun) givesWork() (main, worker string) {
	r.t.Helper()
	main, _ = r.runs(0, "new", "-kind", "claude", "-dir", r.shop, "-agent", "shop", "-role", kalfa.RoleMain, "-prompt", "Good morning")
	script(r.t, filepath.Join(r.dir, "bin", "booster"), `if [ "$1 $2 $3" = "new -kind claude" ]; then
  shift 3
  set -- new -kind castro "$@"
fi
"$BOOSTER" "$@"
code=$?
printf '%s %s\n' "$code" "$*" >> "$HOME/booster-calls"
exit $code
`)
	cmd := exec.Command(filepath.Join(r.dir, "bin", "kalfa"), "agents", "worker", "--name", "mend-the-pier", "Mend the pier", "--done-when", "it stands")
	cmd.Dir = r.shop
	cmd.Env = append(shellenv.WithoutIdentity(r.environ), agents.EnvSession+"="+main, agents.EnvSocket+"="+r.paths.Socket)
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("kalfa starts no worker: %v\n%s", err, out)
	}
	list, err := r.client.List()
	if err != nil {
		r.t.Fatal(err)
	}
	for _, s := range list {
		if s.Kind == session.KindCastro {
			return main, s.ID
		}
	}
	r.t.Fatalf("no castro runs: %+v", list)
	return "", ""
}

func rests(s session.Info) bool { return s.Status.State == agentstate.Idle }

// TestAHandoffWithARealCastro: a worker in castro keeps its place, its Task, its name,
// its files and the results that wait for it when castro moves it to a new conversation,
// and the next core resumes that one. A cleared conversation is another one, as in every
// agent.
func TestAHandoffWithARealCastro(t *testing.T) {
	r := newRealCastroRun(t)
	main, id := r.givesWork()
	was := r.within("the first turn ends", func(s session.Info) bool { return rests(s) && s.FilesWritten == 1 }, id)
	r.runs(0, "overview", "-refresh")
	was = r.within("the work has its name", func(s session.Info) bool { return s.WorkName != "" }, id)

	if _, err := r.client.Prompt(id, session.Prompt{Text: "half a thought"}); err != nil {
		t.Fatal(err)
	}
	r.within("the draft is seen", func(session.Info) bool {
		_, stderr := r.runs(3, "prompt", "-if-ready", id, "x")
		return strings.Contains(stderr, "draft")
	}, id)
	r.runs(0, "prompt", "-now", id, "And the rope")
	r.within("the prompt went in beside the draft", func(s session.Info) bool {
		return rests(s) && strings.Contains(r.said(id), "agent: Heard: And the rope")
	}, id)
	r.within("the draft is back", func(session.Info) bool {
		_, stderr := r.runs(3, "prompt", "-if-ready", id, "x")
		return strings.Contains(stderr, "draft")
	}, id)
	r.presses(id, "\r")
	r.within("the draft is sent", func(s session.Info) bool {
		return rests(s) && strings.Contains(r.said(id), "Heard: half a thought")
	}, id)

	r.runs(0, "result", "-agent", "shop", "-session", id, "The lamp is lit")
	r.runs(0, "prompt", id, "/handoff")
	now := r.within("castro hands off", func(s session.Info) bool { return s.Agent != was.Agent && rests(s) }, id)
	if now.WorkName != was.WorkName || now.ShortID != was.ShortID || now.FilesWritten != was.FilesWritten || now.KalfaRole != was.KalfaRole || now.Shown.Question != "" {
		t.Errorf("after the handoff the session is %+v, shown %+v\nbefore %+v", now, now.Shown, was)
	}
	if !r.waits("The lamp is lit") {
		t.Error("the handoff took the result, which no prompt brought to the agent")
	}
	r.runs(0, "prompt", id, "And the boat")
	r.within("the new conversation answers", func(s session.Info) bool { return rests(s) && strings.Contains(r.said(id), "Heard: And the boat") }, id)
	if r.waits("The lamp is lit") {
		t.Error("the result waits on after the prompt that brought it")
	}

	r.restarts()
	r.runs(0, "prompt", id, "And the shed")
	last := r.within("the next core resumes it", func(s session.Info) bool { return rests(s) && strings.Contains(r.said(id), "Heard: And the shed") }, id)
	if last.Agent != now.Agent || last.WorkName != was.WorkName || last.ShortID != was.ShortID {
		t.Errorf("after the restart the session is %+v, want the conversation %s", last, now.Agent)
	}
	said := r.said(id)
	at := -1
	for _, text := range []string{"It is written.", "Heard: And the rope", "Heard: half a thought", "Which colour shall it have?", "Heard: And the boat", "Heard: And the shed"} {
		next := strings.Index(said, text)
		if next <= at || strings.Count(said, text) != 1 {
			t.Errorf("the transcript has %q %d times, at %d after %d:\n%s", text, strings.Count(said, text), next, at, said)
		}
		at = next
	}

	r.runs(0, "prompt", id, "Close the Task")
	eventually(t, "the Task closes", func() bool { return strings.Contains(r.reads("closed"), "closed") })
	eventually(t, "its result waits for the session that gave the work", func() bool {
		return len(r.calls("0 result .*-session "+main+" .*mend-the-pier")) == 1
	})
	eventually(t, "the worker ends as a finished one", func() bool { return len(r.calls("0 close -idle -finished mend-the-pier "+id)) == 1 })
}

func TestAClearedConversationWithARealCastro(t *testing.T) {
	r := newRealCastroRun(t)
	id, _ := r.runs(0, "new", "-kind", "castro", "-dir", r.dir, "-prompt", "@name hello")
	was := r.within("the first turn ends", func(s session.Info) bool {
		return rests(s) && strings.Contains(r.said(id), "you: @name hello\nagent: Heard: @name hello")
	}, id)
	r.runs(0, "prompt", id, "/new")
	r.within("another conversation begins", func(s session.Info) bool { return s.Agent != was.Agent }, id)
	r.runs(0, "prompt", id, "And good night")
	r.within("it answers", func(s session.Info) bool { return rests(s) && strings.Contains(r.said(id), "Heard: And good night") }, id)
	if said := r.said(id); strings.Contains(said, "@name hello") {
		t.Errorf("it has the words of the one before:\n%s", said)
	}
}

func TestAFirstPromptWithARealPi(t *testing.T) {
	r := newRealPiRun(t, "pi", realPiEnv)
	id, _ := r.runs(0, "new", "-kind", "pi", "-dir", r.dir, "-prompt", "@name hello")
	r.within("it runs with that text", func(s session.Info) bool {
		return rests(s) && strings.Contains(r.said(id), "you: @name hello\nagent: Heard: @name hello")
	}, id)
}
