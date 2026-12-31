package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/proctest"
	"github.com/stevetosak/booster/internal/realpath"
	"github.com/stevetosak/booster/internal/reports"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/shellenv"
)

// realKalfaEnv names the dist/kalfa.mjs of a kalfa that knows conversations.
const realKalfaEnv = "BOOSTER_TEST_KALFA"

// kalfaActs has the stand-in for Claude Code run the hooks of the real kalfa and do
// what an agent does with each prompt that kalfa sends. The test tells the Agent's
// request session when to ask and what to answer.
const kalfaActs = `
hears() {
	local source=startup prompt=${3//\\/\\\\}
	[ "$how" = --resume ] && source=resume
	prompt=${prompt//\"/\\\"}
	printf '{"hook_event_name":"%s","session_id":"%s","source":"%s","prompt":"%s","cwd":"%s"}' "$1" "$talk" "$source" "$prompt" "$PWD" |
		"$KALFA_HOOK" claude "$2" 2>&1 | tr '\n' ' '
}
runs() { kalfa agents request "$@" >> "$HOME/kalfa-said" 2>&1 || note "failed $BOOSTER_SESSION_ID $*"; }
begins() { note "told $BOOSTER_SESSION_ID $(hears SessionStart session.start)"; }
acts() {
	note "heard $BOOSTER_SESSION_ID $1"
	local thread added
	added=$(hears UserPromptSubmit prompt.submit "$1")
	note "added $BOOSTER_SESSION_ID $added"
	case "$KALFA_AGENT_ROLE $1" in
	"conversation Ask shop for "*)
		echo "Please make it." | runs new --to shop --summary "${1#Ask shop for }" ;;
	"conversation How does it stand?")
		thread=${added##*Request }
		thread=${thread%% *}
		kalfa agents request show "$thread" > "$HOME/read-$thread" < /dev/null
		case "$added" in
		*" asks a question"*) echo "Three." | runs reply "$thread" ;;
		*" is answered"*) runs done "$thread" < /dev/null ;;
		esac ;;
	"request kalfa request "*)
		thread=${1#kalfa request }
		thread=${thread%%:*}
		case "$1" in *" take $thread."*) runs take "$thread" < /dev/null ;; esac ;;
	"request ask "* | "request answer "*)
		local verb text
		read -r verb thread text <<< "$1"
		echo "$text" | runs "$verb" "$thread" ;;
	esac
}
`

type realKalfaRun struct {
	*conversationRun
	shop string
}

func newRealKalfaRun(t *testing.T) *realKalfaRun {
	t.Helper()
	program := os.Getenv(realKalfaEnv)
	if program == "" {
		t.Skipf("%s names no kalfa", realKalfaEnv)
	}
	r := &realKalfaRun{conversationRun: newConversationRun(t, "exec node '"+program+"' \"$@\"\n")}
	r.shop = filepath.Join(realpath.Or(r.dir), "shop")
	script(t, filepath.Join(r.dir, "bin", "booster"), `"$BOOSTER" "$@"
code=$?
printf '%s %s\n' "$code" "$*" >> "$HOME/booster-calls"
exit $code
`)
	r.environ = append(r.environ, "KALFA_HOOK="+filepath.Join(filepath.Dir(program), "kalfa-hook"), "GIT_CONFIG_NOSYSTEM=1",
		"XDG_CONFIG_HOME="+r.dir+"/config", "XDG_DATA_HOME="+r.dir+"/data", "XDG_STATE_HOME="+r.dir+"/state", "XDG_CACHE_HOME="+r.dir+"/cache")
	r.writes("acts", kalfaActs)
	r.writes("config/kalfa/config.yaml", "schema: 1\nmachine: scratch\nmodules: [memory, agents, meter]\nsync-list: [github.com/o/shop]\n")
	r.writes("data/kalfa/memory-shared/agents.yaml", "schema: 1\nagents:\n  shop:\n    store: github.com/o/shop\n")
	r.outside("git", "init", "-q", r.shop)
	r.outside("git", "-C", r.shop, "remote", "add", "origin", "https://github.com/o/shop.git")
	r.starts()
	r.runs(0, "project", "add", r.shop)
	return r
}

func (r *realKalfaRun) writes(name, text string) {
	r.t.Helper()
	path := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path+".new", []byte(text), 0o600); err != nil {
		r.t.Fatal(err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		r.t.Fatal(err)
	}
}

func (r *realKalfaRun) reads(name string) string {
	b, _ := os.ReadFile(filepath.Join(r.dir, name))
	return string(b)
}

// outside runs a program as a person does it in a terminal outside booster.
func (r *realKalfaRun) outside(name string, args ...string) string {
	r.t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = r.dir, shellenv.WithoutIdentity(r.environ)
	out, err := cmd.Output()
	if err != nil {
		r.t.Fatalf("%s %q: %v", name, args, err)
	}
	return string(out)
}

type requestThread struct {
	Status string
	From   struct {
		Agent   string
		Session struct{ Host, ID string }
	}
	Sessions struct{ Receiver struct{ ID string } }
	Messages []struct{ Verb, By, Text string }
}

func (r *realKalfaRun) thread(id string) requestThread {
	r.t.Helper()
	var out struct{ Request requestThread }
	if err := json.Unmarshal([]byte(r.outside(filepath.Join(r.dir, "bin", "kalfa"), "agents", "request", "show", id, "--json")), &out); err != nil {
		r.t.Fatal(err)
	}
	return out.Request
}

func (r *realKalfaRun) becomes(id, status string) requestThread {
	r.t.Helper()
	eventually(r.t, id+" is written", func() bool { return r.reads("data/kalfa/memory-shared/requests/"+id+".yaml") != "" })
	eventually(r.t, id+" is "+status, func() bool { return r.thread(id).Status == status })
	return r.thread(id)
}

func (r *realKalfaRun) calls(pattern string) []string {
	return regexp.MustCompile(`(?m)^`+pattern+`.*$`).FindAllString(r.reads("booster-calls"), -1)
}

func (r *realKalfaRun) kept() []string {
	names, err := filepath.Glob(filepath.Join(r.dir, "cache", "kalfa", "results", "*.json"))
	if err != nil {
		r.t.Fatal(err)
	}
	return names
}

// reportBy waits for the report on the work of a live session, as the window gets it.
func (r *realKalfaRun) reportBy(id string) reports.Report {
	r.t.Helper()
	info, err := core.ReadInfo(r.paths)
	if err != nil {
		r.t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(r.t.Context(), 15*time.Second)
	defer stop()
	window, _, err := websocket.Dial(ctx, "ws://"+info.Addr+"/api/events?token="+info.Token, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	defer func() { _ = window.CloseNow() }()
	window.SetReadLimit(1 << 20)
	for {
		_, b, err := window.Read(ctx)
		if err != nil {
			r.t.Fatalf("no report on the work of %s: %v", id, err)
		}
		var view struct{ Reports []reports.Report }
		if err := json.Unmarshal(b, &view); err != nil {
			r.t.Fatalf("%s: %v", b, err)
		}
		if i := slices.IndexFunc(view.Reports, func(p reports.Report) bool { return p.By == id && p.End == reports.Done }); i >= 0 {
			return view.Reports[i]
		}
	}
}

// sees puts a report away, as the button Seen of the window does.
func (r *realKalfaRun) sees(report reports.Report) {
	r.t.Helper()
	info, err := core.ReadInfo(r.paths)
	if err != nil {
		r.t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(r.t.Context(), http.MethodDelete, "http://"+info.Addr+"/api/reports/"+report.ID+"?token="+info.Token, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		r.t.Fatalf("Seen is answered with %s", res.Status)
	}
}

// livesUntilSeen: the request session still answers once its thread has ended, and it
// ends when the Operator has seen the report.
func (r *realKalfaRun) livesUntilSeen(id, thread string) {
	r.t.Helper()
	eventually(r.t, "the work of the request session is over", func() bool {
		over := r.session(id).Over
		return over != nil && over.Thread == thread
	})
	const later = "Which columns are new?"
	r.runs(0, "prompt", id, later)
	eventually(r.t, "the request session still answers", func() bool { return len(r.log("heard "+id+" "+later)) == 1 })
	r.sees(r.reportBy(id))
	eventually(r.t, "the request session ends once its report is seen", func() bool {
		list, err := r.client.List()
		_, lives := find(list, id)
		return err == nil && !lives
	})
}

type neighbour struct{ ID, Dir, Talk, Agent, Role, Program string }

func (r *realKalfaRun) neighbours(ids ...string) (out []neighbour) {
	r.t.Helper()
	list, err := r.client.List()
	if err != nil {
		r.t.Fatal(err)
	}
	for _, s := range list {
		if !slices.Contains(ids, s.ID) {
			continue
		}
		n := neighbour{ID: s.ID, Dir: s.Dir, Talk: s.Agent, Agent: s.KalfaAgent, Role: s.KalfaRole}
		if s.Kind == session.KindShell {
			_ = os.Remove(filepath.Join(r.dir, "shell-pid"))
			r.runs(0, "prompt", s.ID, `echo $$ > "$HOME/shell-pid"`)
			eventually(r.t, "the shell answers", func() bool { return strings.HasSuffix(r.reads("shell-pid"), "\n") })
			n.Program = strings.TrimSpace(r.reads("shell-pid"))
		} else {
			n.Program = strconv.Itoa(r.program(s.ID))
		}
		if pid, err := strconv.Atoi(n.Program); err != nil || !proctest.Running(r.t, pid) || s.Stopped != nil {
			r.t.Errorf("the program of %+v does not run: %v", n, err)
		}
		out = append(out, n)
	}
	return out
}

// TestAConversationAsksAnAgentWithARealKalfa: a conversation gives work to an Agent and
// gets the question and the answer back over a new build of the core and over a restart.
// Neither starts a turn: it sleeps on, and the Operator's next prompt brings each once. The
// Agent's request session lives until the Operator has seen the report, also where the
// conversation was closed before the answer, which then stays in kalfa. The sessions beside
// it notice nothing of it.
func TestAConversationAsksAnAgentWithARealKalfa(t *testing.T) {
	for name, while := range map[string]func(*conversationRun){"a takeover": (*conversationRun).isTakenOver, "a restart": (*conversationRun).restarts} {
		t.Run(name, func(t *testing.T) {
			r := newRealKalfaRun(t)
			restarted := name == "a restart"

			var beside []string
			for _, args := range [][]string{
				{"-kind", "claude", "-dir", r.shop, "-agent", "shop", "-role", kalfa.RoleMain, "-prompt", "Good morning"},
				{"-kind", "claude", "-dir", r.dir, "-prompt", "Good evening"},
				{"-dir", r.dir},
			} {
				id, _ := r.runs(0, append([]string{"new"}, args...)...)
				beside = append(beside, id)
			}
			eventually(t, "the sessions beside it have had their prompts", func() bool { return len(r.log("added ")) == 2 })
			before := r.neighbours(beside...)

			const asked = "a-wider-table"
			id, _ := r.runs(0, "new", "-kind", "claude", "-role", "conversation", "-prompt", "Ask shop for a wider table")
			sent := r.becomes(asked, "taken")
			info := r.session(id)
			if !strings.HasSuffix(info.Dir, "-ask-shop-for-a-wider-table") || filepath.Base(filepath.Dir(info.Dir)) != "Talks" {
				t.Errorf("its folder is %s", info.Dir)
			}
			if sent.From.Agent != "conversation" || sent.From.Session.Host != "booster" || sent.From.Session.ID != id {
				t.Errorf("the thread is from %+v, want the conversation %s", sent.From, id)
			}
			works := r.session(sent.Sessions.Receiver.ID)
			if works.KalfaAgent != "shop" || works.KalfaRole != kalfa.RoleRequest || works.Dir != r.shop || slices.Contains(beside, works.ID) {
				t.Errorf("the request session is %+v", works)
			}

			const next = "How does it stand?"
			waits := func(how string) {
				t.Helper()
				eventually(t, "booster hears that it "+how, func() bool {
					return len(r.calls("0 result -session "+id+" Request "+asked+" to Agent shop "+how)) == 1
				})
				if turns := r.log("heard " + id + " "); !r.session(id).IsAsleep() || len(turns) != len(r.log("pid "+id+" ")) {
					t.Errorf("a turn started when it %s: %q", how, turns)
				}
				r.runs(0, "prompt", id, next)
			}

			r.fallsAsleep(id)
			r.runs(0, "prompt", works.ID, "ask "+asked+" How many columns?")
			waits("asks a question")
			eventually(t, "the conversation replies", func() bool {
				m := r.thread(asked).Messages
				return m[len(m)-1].Verb == "reply" && m[len(m)-1].By == "conversation"
			})
			eventually(t, "the reply comes to the request session", func() bool {
				return len(r.log("heard "+works.ID+" kalfa request "+asked+": the conversation that asked replied ")) == 1
			})
			if !strings.Contains(r.reads("read-"+asked), "How many columns?") {
				t.Errorf("the conversation read %q", r.reads("read-"+asked))
			}

			r.fallsAsleep(id)
			while(r.conversationRun)
			if !r.session(id).IsAsleep() || len(r.log("pid "+id+" ")) != 2 {
				t.Fatalf("it did not sleep on: %q", r.log("start "))
			}
			r.runs(0, "prompt", works.ID, "answer "+asked+" Merged as abc123.")
			waits("is answered")
			r.becomes(asked, "done")
			if !strings.Contains(r.reads("read-"+asked), "Merged as abc123.") {
				t.Errorf("the conversation read %q", r.reads("read-"+asked))
			}
			r.livesUntilSeen(works.ID, asked)

			r.fallsAsleep(id)
			heard := r.log("heard " + id + " ")
			if want := "heard " + id + " " + next; len(heard) != 3 || heard[1] != want || heard[2] != want {
				t.Errorf("the conversation got %q, want its first prompt and the Operator's two", heard)
			}
			added := r.log("added " + id + " ")
			for i, want := range [][2]bool{{false, false}, {true, false}, {false, true}} {
				if len(added) != 3 || strings.Contains(added[i], " asks a question") != want[0] || strings.Contains(added[i], " is answered") != want[1] {
					t.Fatalf("with its prompts came %q, want nothing, the question and the answer, each once", added)
				}
			}
			if got := r.calls(`\d prompt ` + id + " kalfa "); len(got) != 0 {
				t.Errorf("kalfa typed %q", got)
			}
			starts := slices.DeleteFunc(r.log("start "), func(l string) bool { return !strings.Contains(l, " id="+id+" ") })
			same := info.Agent + " agent=none role=conversation place=shared id=" + id + " in " + info.Dir
			if want := []string{"start --session-id " + same, "start --resume " + same, "start --resume " + same}; !slices.Equal(starts, want) {
				t.Errorf("its starts are %q, want %q", starts, want)
			}
			if told := r.log("told " + id + " "); len(told) != 3 || !strings.Contains(told[0], "This is a conversation") || !strings.Contains(told[2], asked) {
				t.Errorf("kalfa told it at its starts %q", told)
			}
			if kept := r.kept(); len(kept) != 0 {
				t.Errorf("kalfa still keeps %q", kept)
			}

			const refused = "a-lower-shelf"
			closed, _ := r.runs(0, "new", "-kind", "claude", "-role", "conversation", "-prompt", "Ask shop for a lower shelf")
			works = r.session(r.becomes(refused, "taken").Sessions.Receiver.ID)
			r.runs(0, "close", closed)
			r.runs(0, "prompt", works.ID, "answer "+refused+" Merged as def456.")
			r.becomes(refused, "answered")
			eventually(t, "booster keeps the result", func() bool {
				return len(r.calls("0 result -session "+closed+" Request "+refused+" to Agent shop is answered: ")) == 1
			})
			if got := r.calls(`\d prompt ` + closed + " kalfa "); len(got) != 0 {
				t.Errorf("kalfa typed %q", got)
			}
			if kept := r.kept(); len(kept) != 1 || !strings.HasPrefix(filepath.Base(kept[0]), "conversation.booster-"+closed+".") {
				t.Errorf("kalfa keeps %q", kept)
			}
			r.livesUntilSeen(works.ID, refused)
			if status := r.thread(refused).Status; status != "answered" {
				t.Errorf("the request is %s, want it to wait for the conversation", status)
			}

			after := r.neighbours(beside...)
			if restarted {
				for i := range min(len(before), len(after)) {
					before[i].Program, after[i].Program = "", ""
				}
			}
			if fmt.Sprint(before) != fmt.Sprint(after) || len(after) != 3 {
				t.Errorf("the sessions beside it were %+v and are %+v", before, after)
			}
			for _, id := range beside[:2] {
				if got := r.log("heard " + id + " "); len(got) != 1 {
					t.Errorf("a session beside it got %q", got)
				}
			}
			if failed := r.log("failed "); len(failed) != 0 {
				t.Errorf("kalfa refused %q: %s", failed, r.reads("kalfa-said"))
			}
		})
	}
}
