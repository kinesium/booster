package proposal

import (
	"context"
	_ "embed"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/stevetosak/booster/internal/headless"
	"github.com/stevetosak/booster/internal/session"
)

var model = headless.Choice{Model: "haiku", Effort: "low"}

// instruction has the model say what the talk and the prompt are about before it judges.
// Over 16 real prompts of 12 words and more, asked twice, it found 13 of 14 new subjects
// and one that was none; with the verdict alone it was wrong two to five times as often.
//
//go:embed instruction.txt
var instruction string

type question struct {
	Subject string   `json:"subject"`
	Before  []string `json:"before"`
	Agent   string   `json:"agent"`
	Prompt  string   `json:"prompt"`
}

func (o *Offers) ask(ctx context.Context, q question) (headless.Answer, string) {
	input, err := json.Marshal(q)
	if err != nil {
		return headless.Answer{}, "its question cannot be written"
	}
	return headless.Ask(ctx, headless.Question{
		Program: o.opts.Program, Dir: o.opts.Dir, Env: o.opts.Env, Input: input, Timeout: o.opts.Timeout,
		Args: headless.TextArgs(model, "--safe-mode", "--no-session-persistence", "--system-prompt", strings.TrimSpace(instruction)),
	})
}

const maxName = 48

// nameIn is the name of the other subject in a run's answer, "" for none.
func nameIn(answer string) (name string, ok bool) {
	lines := strings.Split(strings.TrimSpace(answer), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if last == "=" {
		return "", true
	}
	rest, isOther := strings.CutPrefix(last, "+")
	name = session.CleanName(strings.Trim(rest, " .\"'`*“”"))
	if !isOther || name == "" || utf8.RuneCountInString(name) > maxName {
		return "", false
	}
	return name, true
}
