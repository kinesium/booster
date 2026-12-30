package icon

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/stevetosak/booster/internal/headless"
	"github.com/stevetosak/booster/internal/oneline"
)

var (
	ErrBusy   = errors.New("the icon of another Project is being drawn")
	ErrClosed = errors.New("the core stops")

	errStopped = errors.New("stopped")
)

type Options struct {
	Folder  string
	Program string
	Env     []string
}

type Order struct {
	Project string
	Dir     string
	Words   string
	Before  *Icon
	Others  []Icon
	Keep    func(Icon) error
}

type State struct {
	State   string `json:"state"` // "none", "drawing" or "failed"
	Seconds int    `json:"seconds,omitempty"`
	Error   string `json:"error,omitempty"`
}

type Maker struct {
	opts Options

	mu      sync.Mutex
	drawing string
	since   time.Time
	stop    context.CancelCauseFunc
	failed  map[string]string
	closed  bool
	runs    sync.WaitGroup
}

const (
	patience    = 5 * time.Minute
	corrections = 3
	looks       = 2
	maxWords    = 300
	pictureName = "icon.png"
)

var choice = headless.Choice{Model: "opus", Effort: "medium"}

func NewMaker(opts Options) *Maker {
	if opts.Program == "" {
		opts.Program = headless.Program
	}
	opts.Env = headless.Env(opts.Env)
	return &Maker{opts: opts, failed: map[string]string{}}
}

func (m *Maker) Of(project string) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	if project == m.drawing {
		return State{State: "drawing", Seconds: int(time.Since(m.since).Seconds())}
	}
	if why := m.failed[project]; why != "" {
		return State{State: "failed", Error: why}
	}
	return State{State: "none"}
}

func (m *Maker) Drawing() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.drawing != ""
}

func (m *Maker) Forget(project string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.failed, project)
}

func (m *Maker) Draw(o Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case m.closed:
		return ErrClosed
	case m.drawing == o.Project:
		return nil
	case m.drawing != "":
		return ErrBusy
	}
	ctx, stop := context.WithCancelCause(context.Background())
	ctx, done := context.WithTimeoutCause(ctx, patience, errors.New("it took more than 5 minutes"))
	m.drawing, m.since, m.stop = o.Project, time.Now(), stop
	delete(m.failed, o.Project)
	m.runs.Add(1)
	go func() {
		defer m.runs.Done()
		defer done()
		start := time.Now()
		err := m.draw(ctx, o)
		if err != nil && ctx.Err() != nil {
			err = context.Cause(ctx)
		}
		log.Printf("icon: one drawn in %.0f s, error: %v", time.Since(start).Seconds(), err)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.drawing = ""
		if err != nil && !errors.Is(err, errStopped) {
			m.failed[o.Project] = err.Error()
		}
	}()
	return nil
}

func (m *Maker) Close() {
	m.mu.Lock()
	m.closed = true
	if m.drawing != "" {
		m.stop(errStopped)
	}
	m.mu.Unlock()
	m.runs.Wait()
}

var (
	//go:embed prompt/style.md
	Style string
	//go:embed prompt/draw.md
	drawText string
	//go:embed prompt/correct.md
	correctText string
	//go:embed prompt/look.md
	lookText string

	drawPrompt    = template.Must(template.New("draw").Parse(drawText))
	correctPrompt = template.Must(template.New("correct").Parse(correctText))
	lookPrompt    = template.Must(template.New("look").Parse(lookText))
)

func fill(t *template.Template, with any) string {
	var b strings.Builder
	if err := t.Execute(&b, with); err != nil {
		panic(err)
	}
	return b.String()
}

func (o Order) prompt() string {
	var others []string
	for _, i := range o.Others {
		others = append(others, i.Shows)
	}
	before := ""
	if o.Before != nil {
		before = o.Before.Shows
	}
	return fill(drawPrompt, map[string]string{
		"Project": oneline.Of(o.Project, 80), "Others": strings.Join(others, ", "), "Before": before,
		"Words": oneline.Of(o.Words, maxWords), "Style": strings.TrimSpace(Style),
	})
}

func (m *Maker) draw(ctx context.Context, o Order) error {
	if err := os.MkdirAll(m.opts.Folder, 0o700); err != nil {
		return err
	}
	folder, err := os.MkdirTemp(m.opts.Folder, "draw-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	talk, err := headless.StartTalk(ctx, m.opts.Program, o.Dir, m.opts.Env,
		headless.FileArgs(choice, "--no-session-persistence", "--add-dir", folder))
	if err != nil {
		return err
	}
	defer talk.Close()
	got, good, err := o.ask(talk, o.prompt())
	if err == nil && good {
		err = errors.New("the agent drew nothing")
	}
	if err != nil {
		return err
	}
	for range looks {
		picture, err := got.Picture()
		if err != nil {
			return err
		}
		file := filepath.Join(folder, pictureName)
		if err := os.WriteFile(file, picture, 0o600); err != nil {
			return err
		}
		better, good, err := o.ask(talk, fill(lookPrompt, file))
		if ctx.Err() != nil {
			return err
		}
		if err != nil || good {
			break
		}
		got = better
	}
	return o.Keep(got)
}

func (o Order) ask(talk *headless.Talk, prompt string) (got Icon, good bool, err error) {
	for range corrections + 1 {
		answer, err := talk.Say(prompt, func(string) {})
		if err != nil {
			return Icon{}, false, err
		}
		svg, found := svgIn(answer)
		if !found && isGood(answer) {
			return Icon{}, true, nil
		}
		got, err = o.take(svg)
		if err == nil {
			return got, false, nil
		}
		var faults Faults
		if !errors.As(err, &faults) {
			return Icon{}, false, err
		}
		prompt = fill(correctPrompt, []string(faults))
	}
	return Icon{}, false, fmt.Errorf("no drawing passed the check in %d tries", corrections+1)
}

func (o Order) take(svg string) (Icon, error) {
	i, err := Parse([]byte(svg))
	if err != nil {
		return i, err
	}
	return i, Apart(i, o.Others)
}

func Apart(i Icon, others []Icon) error {
	for _, other := range others {
		if Alike(i, other) {
			return Faults{fmt.Sprintf("it looks like the icon of another Project, which shows %s: take another thing", other.Shows)}
		}
	}
	return nil
}

func svgIn(answer string) (string, bool) {
	from, to := strings.LastIndex(answer, "<svg"), strings.LastIndex(answer, "</svg>")
	if from < 0 || to < from {
		return "", false
	}
	return answer[from : to+len("</svg>")], true
}

func isGood(answer string) bool {
	return strings.EqualFold(strings.Trim(strings.TrimSpace(answer), ".*`\"' "), "good")
}
