package agentstate

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// shownScript drives a tracker as script does, and checks what the Operator is
// shown after each step, "<state>[: detail][ ?question][ +background]", beside
// what the program does when that is another state: "<shown> | <state>". More
// steps: an end of the turn with a last text and N background tasks, of them M
// programs ("ends [+N/M] [text]"), a prompt that the program gave itself
// ("woken", "untyped"), one that the core types ("core"), what the system shows
// of the programs ("runs M") and "needs no answer".
func shownScript(t *testing.T, steps ...string) *Tracker {
	t.Helper()
	now := t0
	tr := newTracker(Titles, nil, func() time.Time { return now })
	for i, step := range steps {
		do, want, _ := strings.Cut(step, " => ")
		what, arg, _ := strings.Cut(do, " ")
		now = now.Add(time.Second)
		switch what {
		case "ends":
			r := Report{Event: Finished, Text: arg}
			if tasks, text, _ := strings.Cut(arg, " "); strings.HasPrefix(tasks, "+") {
				r.Text = text
				if _, err := fmt.Sscanf(tasks, "+%d/%d", &r.Background, &r.Programs); err != nil {
					t.Fatal(err)
				}
			}
			tr.Report(r)
		case "woken":
			tr.Report(Report{Event: Prompted, Woken: true})
		case "untyped":
			tr.Report(Report{Event: Prompted, Untyped: true})
		case "core":
			tr.Typed()
		case "runs":
			var n int
			fmt.Sscan(arg, &n)
			tr.ProgramsRun(n)
		case "needs":
			tr.SetQuestion(Question{})
		case "settled":
			tr.Settle(now)
		case "answered":
			ago, err := time.ParseDuration(arg)
			if err != nil {
				t.Fatal(err)
			}
			tr.Settle(now.Add(-ago))
			if tr.Settle(now.Add(-ago)) {
				t.Errorf("step %d, %s: the same answer is new a second time", i+1, do)
			}
		default:
			perform(t, tr, do, &now)
		}
		got, state := tr.Shown(false), tr.Status()
		say := showShown(got)
		if got.State != state.State {
			say += " | " + string(state.State)
		}
		if say != want {
			t.Fatalf("step %d, %s: got %q, want %q", i+1, do, say, want)
		}
	}
	return tr
}

func showShown(s Shown) string {
	out := string(s.State)
	if s.Detail != "" {
		out += ": " + s.Detail
	}
	if s.Question != "" {
		out += " ?" + strings.TrimSuffix(s.Question, "?")
	}
	if s.Background > 0 {
		out += fmt.Sprintf(" +%d", s.Background)
	}
	return out
}

func TestAQuestionIsShown(t *testing.T) {
	asks := []string{"report started => idle", "report prompted => working", "ends The cart is done. Merge? => waiting ?Merge | idle"}
	for name, steps := range map[string][]string{
		"the Operator answers": {
			"report prompted => working", "ends It is merged. => idle",
		},
		"the next turn asks too": {
			"report prompted => working", "ends And the list? => waiting ?And the list | idle",
		},
		"the Operator looks and types": {
			`type "h" => waiting ?Merge | idle`, `type "\x1b" => waiting ?Merge | idle`, `type "\r" => waiting ?Merge | idle`, "report prompted => working",
		},
		"a background task wakes the agent": {
			"woken => waiting ?Merge | working", "ends The tests pass. => waiting ?Merge | idle", "report prompted => working",
		},
		"another session says something": {
			"untyped => waiting ?Merge | working", "ends Noted. => waiting ?Merge | idle",
		},
		"the core types a prompt": {
			"core => waiting ?Merge | idle", "report prompted => waiting ?Merge | working", "ends The worker is done. => waiting ?Merge | idle",
			"report prompted => working",
		},
		"the turn of a prompt of the core's asks": {
			"core => waiting ?Merge | idle", "report prompted => waiting ?Merge | working", "ends Start the next? => waiting ?Start the next | idle",
		},
		"the core clears the conversation and goes on": {
			"core => waiting ?Merge | idle", "report started => waiting ?Merge | idle", "core => waiting ?Merge | idle", "report prompted => waiting ?Merge | working",
		},
		"the Operator clears the conversation": {
			"report started => idle",
		},
		"a compaction": {
			"report renewed => waiting ?Merge | idle",
		},
		"it needs no answer": {
			"needs no answer => idle", "woken => working", "ends Done. => idle",
		},
		"a permission in the turn of a prompt of the core's": {
			"core => waiting ?Merge | idle", "report prompted => waiting ?Merge | working", "report asked Bash => waiting: Bash ?Merge",
			"report answered => waiting ?Merge | working", "ends Done. => waiting ?Merge | idle",
		},
		"a prompt of the core's that landed inside a turn": {
			"report prompted => working", "core => working", "ends Merge now? => waiting ?Merge now | idle", "wait 20s => waiting ?Merge now | idle",
			`type "yes" => waiting ?Merge now | idle`, `type "\r" => waiting ?Merge now | idle`, "report prompted => working",
		},
		"the Operator types while a prompt of the core's is on its way": {
			"core => waiting ?Merge | idle", `type "\r" => waiting ?Merge | idle`, "report prompted => waiting ?Merge | working",
		},
		"a shell runs too": {
			"woken => waiting ?Merge | working", "ends +1/1 Wait, merge? => waiting ?Wait, merge +1 | idle", "runs 0 => waiting ?Wait, merge | idle",
		},
	} {
		t.Run(name, func(t *testing.T) { shownScript(t, append(asks[:len(asks):len(asks)], steps...)...) })
	}
}

func TestAnAnswerThatWasGivenElsewhere(t *testing.T) {
	const works = "report prompted => working"
	for name, steps := range map[string][]string{
		"to a question that stands":          {works, "ends Merge? => waiting ?Merge | idle", "settled => idle", works, "ends Merge? => waiting ?Merge | idle"},
		"before the turn ends":               {works, "settled => working", "ends Merge? => idle", works, "ends And now? => waiting ?And now | idle"},
		"before a turn that asks nothing":    {works, "settled => working", "ends Done. => idle", works, "ends Merge? => waiting ?Merge | idle"},
		"and then a prompt in the same turn": {works, "settled => working", works, "ends Which one? => waiting ?Which one | idle"},
		"while nothing runs":                 {"report started => idle", "settled => idle", works, "ends Merge? => waiting ?Merge | idle"},
	} {
		t.Run(name, func(t *testing.T) { shownScript(t, steps...) })
	}
}

func TestAnAnswerThatComesLate(t *testing.T) {
	const works, asks = "report prompted => working", "ends Merge? => waiting ?Merge | idle"
	for name, steps := range map[string][]string{
		"to a question that stands":           {works, asks, "wait 10s => waiting ?Merge | idle", "answered 5s => idle"},
		"while its turn runs":                 {works, "wait 10s => working", "answered 5s => working", "ends Merge? => idle"},
		"once its turn has ended":             {works, "wait 10s => working", asks, "answered 5s => idle"},
		"after a prompt of the Operator's":    {works, asks, "wait 10s => waiting ?Merge | idle", works, "answered 5s => working", "ends Which one? => waiting ?Which one | idle"},
		"after a new question":                {works, asks, "wait 10s => waiting ?Merge | idle", works, "ends Which one? => waiting ?Which one | idle", "answered 5s => waiting ?Which one | idle"},
		"again, once there is a new question": {works, asks, "answered 0s => idle", works, "ends Which one? => waiting ?Which one | idle", "answered 3s => waiting ?Which one | idle"},
	} {
		t.Run(name, func(t *testing.T) { shownScript(t, steps...) })
	}
}

func TestAnAnswerToAQuestionOfTheLastCore(t *testing.T) {
	tr := newTracker(Titles, nil, func() time.Time { return t0.Add(time.Hour) })
	asked := Question{Text: "Merge?", Asked: t0}
	tr.SetQuestion(asked)
	if tr.Settle(t0.Add(-time.Second)); !tr.Question().Is(asked) {
		t.Error("an answer from before the question takes it away")
	}
	if tr.Settle(t0.Add(time.Second)); !tr.Question().IsNone() {
		t.Error("the question outlives its answer")
	}
}

func TestBackgroundTasksAreShownAsWork(t *testing.T) {
	for name, steps := range map[string][]string{
		"until the agent wakes": {
			"ends +1/1 => working +1 | idle", "woken => working", "ends => idle",
		},
		"until the system shows it no more": {
			"ends +2/2 => working +2 | idle", "runs 2 => working +2 | idle", "runs 1 => working +1 | idle", "runs 2 => working +1 | idle", "runs 0 => idle",
		},
		"one that is no program stays": {
			"ends +3/2 => working +3 | idle", "runs 0 => working +1 | idle",
		},
		"more processes than tasks": {
			"ends +1/1 => working +1 | idle", "runs 4 => working +1 | idle",
		},
		"the next turn says it anew": {
			"ends +1/1 => working +1 | idle", "runs 0 => idle", "report prompted => working", "ends +1/1 => working +1 | idle",
		},
		"a report that counts them only": {
			"ends +1/0 => working +1 | idle", "runs 0 => working +1 | idle",
		},
	} {
		t.Run(name, func(t *testing.T) {
			shownScript(t, append([]string{"report started => idle", "report prompted => working"}, steps...)...)
		})
	}
}

// TestShownSince: a question is shown since it was asked, also while the agent
// works, and background tasks since the agent's turn ended.
func TestShownSince(t *testing.T) {
	asked := t0.Add(3 * time.Second)
	tr := shownScript(t, "report started => idle", "report prompted => working", "ends Merge? => waiting ?Merge | idle", "core => waiting ?Merge | idle", "report prompted => waiting ?Merge | working")
	if got := tr.Shown(false).Since; !got.Equal(asked) {
		t.Errorf("a question is shown since %s, want %s", got, asked)
	}
	tr = shownScript(t, "report started => idle", "report prompted => working", "ends +1/1 => working +1 | idle")
	if got := tr.Shown(false).Since; !got.Equal(asked) {
		t.Errorf("a background task is shown since %s, want %s", got, asked)
	}
}

// TestNoQuestionOfASessionThatEnds: nobody can answer it there.
func TestNoQuestionOfASessionThatEnds(t *testing.T) {
	tr := shownScript(t, "report started => idle", "report prompted => working", "ends +1/1 Merge? => waiting ?Merge +1 | idle")
	if got := showShown(tr.Shown(true)); got != "working +1" {
		t.Errorf("a session that ends by itself is shown as %q", got)
	}
}

// TestAQuestionOutlivesTheCore: it stands again before the resumed agent has
// reported, and the agent's start does not answer it.
func TestAQuestionOutlivesTheCore(t *testing.T) {
	tr := NewTracker(Titles, nil)
	tr.SetQuestion(Question{Text: "Merge?", Asked: t0})
	if got := tr.Shown(false); showShown(got) != "waiting ?Merge" || !got.Since.Equal(t0) {
		t.Errorf("before the first report: %+v", got)
	}
	tr.Report(Report{Event: Started})
	if got := tr.Question(); got.Text != "Merge?" {
		t.Errorf("after the start the question is %+v", got)
	}
	tr.Report(Report{Event: Prompted})
	if got := tr.Question(); got != (Question{}) {
		t.Errorf("after the answer the question is %+v", got)
	}
}

// TestTheQuestionOfADialogOutlivesTheProgram: only while the dialog is open.
func TestTheQuestionOfADialogOutlivesTheProgram(t *testing.T) {
	boat := Report{Event: Asked, Detail: "AskUserQuestion", Text: "Which colour\nfor the boat?"}
	asks := func(r Report) func(*Tracker) { return func(tr *Tracker) { tr.Report(r) } }
	title := func(s string) func(*Tracker) { return func(tr *Tracker) { tr.Title(s) } }
	types := func(s string) func(*Tracker) { return func(tr *Tracker) { tr.Input([]byte(s)) } }
	open := []func(*Tracker){title("◐ x"), asks(Report{Event: Prompted}), title("✳ x"), asks(boat)}
	for name, c := range map[string]struct {
		steps []func(*Tracker)
		want  string
	}{
		"open":                          {nil, "Which colour for the boat?"},
		"open, and the program went":    {[]func(*Tracker){title(""), func(tr *Tracker) { tr.Down("it ended") }}, "Which colour for the boat?"},
		"open, and Ctrl+C leaves it":    {[]func(*Tracker){types("\x03")}, "Which colour for the boat?"},
		"answered":                      {[]func(*Tracker){title("◐ x")}, ""},
		"answered, and the turn ended":  {[]func(*Tracker){title("◐ x"), asks(Report{Event: Finished}), title("✳ x")}, ""},
		"answered, and the text asks":   {[]func(*Tracker){title("◐ x"), asks(Report{Event: Finished, Text: "Merge?"}), title("✳ x")}, "Merge?"},
		"ended with Esc":                {[]func(*Tracker){types("\x1b")}, ""},
		"another dialog says no text":   {[]func(*Tracker){title("◐ x"), title("✳ x"), asks(Report{Event: Asked, Detail: "MCP"})}, ""},
		"the conversation was cleared":  {[]func(*Tracker){asks(Report{Event: Started})}, ""},
		"a rule answers while it works": {[]func(*Tracker){title("◐ x"), asks(boat)}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			tr := NewTracker(Titles, nil)
			for _, step := range append(open[:len(open):len(open)], c.steps...) {
				step(tr)
			}
			if got := tr.Unanswered().Text; got != c.want {
				t.Errorf("the next core is told %q, want %q", got, c.want)
			}
		})
	}
}

// TestALostQuestionThatIsAskedAgain: the answer to the new dialog is the answer
// to the lost one, and that to another dialog is not.
func TestALostQuestionThatIsAskedAgain(t *testing.T) {
	for again, want := range map[string]string{"Which colour?": "", "May I use Bash: make?": "Which colour?"} {
		tr := NewTracker(Titles, nil)
		tr.SetQuestion(Question{Text: "Which colour?", Asked: t0})
		tr.Report(Report{Event: Started})
		tr.Title("✳ x")
		tr.Typed()
		tr.Title("◐ x")
		tr.Report(Report{Event: Prompted})
		tr.Title("✳ x")
		tr.Report(Report{Event: Asked, Text: again})
		if got := tr.Unanswered().Text; got != again {
			t.Errorf("while %q is open the next core is told %q", again, got)
		}
		tr.Title("◐ x")
		if got := tr.Unanswered().Text; got != want {
			t.Errorf("after the answer to %q the question is %q, want %q", again, got, want)
		}
	}
}

// TestWhatIsShownDelaysNoPrompt: a prompt that waits goes by the activity, in
// which neither a question that goes nor a shell that ends counts.
func TestWhatIsShownDelaysNoPrompt(t *testing.T) {
	now, told := t0, 0
	tr := newTracker(Titles, func() { told++ }, func() time.Time { return now })
	tr.Report(Report{Event: Started})
	tr.Report(Report{Event: Finished, Text: "Merge?", Background: 1, Programs: 1})
	before := tr.Activity()
	if before.Status.State != Idle || before.Status.Background != 1 {
		t.Errorf("the agent's activity is %+v", before)
	}
	for what, change := range map[string]func(){
		"the question": func() { tr.SetQuestion(Question{}) },
		"the shell":    func() { tr.ProgramsRun(0) },
	} {
		now, told = now.Add(time.Minute), 0
		change()
		if told != 1 {
			t.Errorf("the end of %s is told %d times", what, told)
		}
		if got := tr.Activity(); got != before {
			t.Errorf("the end of %s changes the activity from %+v to %+v", what, before, got)
		}
	}
}
