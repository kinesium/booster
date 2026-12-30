package walk

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/stevetosak/booster/internal/headless"
	"github.com/stevetosak/booster/internal/jsonfile"
)

// Doing is what a run that writes a walk does now.
type Doing string

const (
	Reading    Doing = "reading"
	Writing    Doing = "writing"
	Hearing    Doing = "hearing"
	Correcting Doing = "correcting"
	Saying     Doing = "saying"
)

// State is where the walk of a merge stands.
type State struct {
	State string `json:"state"` // "none", "making", "ready" or "failed"
	Doing Doing  `json:"doing,omitempty"`
	// Beats is how many it has so far.
	Beats   int    `json:"beats,omitempty"`
	Seconds int    `json:"seconds,omitempty"`
	Error   string `json:"error,omitempty"`
}

var (
	// ErrBusy means that a walk is being written already.
	ErrBusy = errors.New("another walk is being written")
	// ErrNone means that the merge has no walk.
	ErrNone = errors.New("no such walk")
	// ErrClosed means that the core stops.
	ErrClosed = errors.New("the core stops")

	errStopped = errors.New("stopped")
)

// Options configure a Maker.
type Options struct {
	// Folder holds the walks.
	Folder string
	// Program is Claude Code's program; "" for claude on the core's PATH.
	Program string
	// Env is the run's environment, the login shell's.
	Env []string
	// Record is what the record of the work on a branch says; nil for none.
	Record func(ctx context.Context, dir, branch string) string
}

// Maker writes walks, one at a time, and keeps them.
type Maker struct {
	opts Options

	mu     sync.Mutex
	making string // the commit whose walk is written now
	since  time.Time
	doing  Doing
	beats  int
	stop   context.CancelCauseFunc
	failed map[string]string
	closed bool
	runs   sync.WaitGroup
}

const (
	choiceModel  = "opus"
	choiceEffort = "medium"
	// patience ends a run that hangs; a walk takes some three minutes.
	patience = 15 * time.Minute
	// corrections is how often the run gets its faults back.
	corrections = 3
	workPrefix  = "work-"
)

// New is a Maker over its folder, without what a core that was killed left there.
func New(opts Options) *Maker {
	if opts.Program == "" {
		opts.Program = headless.Program
	}
	opts.Env = headless.Env(opts.Env)
	if left, err := filepath.Glob(filepath.Join(opts.Folder, workPrefix+"*")); err == nil {
		for _, dir := range left {
			_ = os.RemoveAll(dir)
		}
	}
	return &Maker{opts: opts, failed: map[string]string{}}
}

var commitID = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

func (m *Maker) file(commit string) (string, bool) {
	return filepath.Join(m.opts.Folder, commit+".json"), commitID.MatchString(commit)
}

// Of says where the walk of a merge stands.
func (m *Maker) Of(commit string) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	if commit == m.making {
		return State{State: "making", Doing: m.doing, Beats: m.beats, Seconds: int(time.Since(m.since).Seconds())}
	}
	if file, ok := m.file(commit); ok {
		if _, err := os.Stat(file); err == nil {
			return State{State: "ready"}
		}
	}
	if why := m.failed[commit]; why != "" {
		return State{State: "failed", Error: why}
	}
	return State{State: "none"}
}

// Walk is the walk of a merge, ErrNone when it has none.
func (m *Maker) Walk(commit string) (Walk, error) {
	file, ok := m.file(commit)
	if !ok {
		return Walk{}, ErrNone
	}
	var w Walk
	found, err := jsonfile.Read(file, &w)
	if err == nil && !found {
		err = ErrNone
	}
	return w, err
}

// Making says that a run writes a walk now.
func (m *Maker) Making() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.making != ""
}

// Make starts to write the walk of a merge of the repository around dir. The walk is
// ready once said, nil for none, has returned with it.
func (m *Maker) Make(dir string, merge Merge, said func(context.Context, Walk)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case m.closed:
		return ErrClosed
	case m.making == merge.Commit:
		return nil
	case m.making != "":
		return ErrBusy
	}
	ctx, stop := context.WithCancelCause(context.Background())
	ctx, done := context.WithTimeoutCause(ctx, patience, errors.New("it took more than 15 minutes"))
	m.making, m.since, m.doing, m.beats, m.stop = merge.Commit, time.Now(), Reading, 0, stop
	delete(m.failed, merge.Commit)
	m.runs.Add(1)
	go func() {
		defer m.runs.Done()
		defer done()
		start := time.Now()
		err := m.make(ctx, dir, merge, said)
		if err != nil && ctx.Err() != nil {
			err = context.Cause(ctx)
		}
		log.Printf("walk of %.12s in %s: %.0f s, error: %v", merge.Commit, dir, time.Since(start).Seconds(), err)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.making = ""
		if err != nil && !errors.Is(err, errStopped) {
			m.failed[merge.Commit] = err.Error()
		}
	}()
	return nil
}

// Stop ends the run that writes the walk of a merge.
func (m *Maker) Stop(commit string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if commit != "" && m.making == commit {
		m.stop(errStopped)
	}
}

// Close ends the run and waits for it.
func (m *Maker) Close() {
	m.mu.Lock()
	m.closed = true
	if m.making != "" {
		m.stop(errStopped)
	}
	m.mu.Unlock()
	m.runs.Wait()
}

func (m *Maker) now(doing Doing, beats int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.doing, m.beats = doing, beats
}

var (
	//go:embed prompt/make.md
	makeText string
	//go:embed prompt/example.jsonl
	exampleText string
	//go:embed prompt/hear.md
	hearText string
	//go:embed prompt/correct.md
	correctText string
	//go:embed prompt/fix.md
	fixText string

	makePrompt    = template.Must(template.New("make").Parse(makeText))
	hearPrompt    = template.Must(template.New("hear").Parse(hearText))
	correctPrompt = template.Must(template.New("correct").Parse(correctText))
)

func fill(t *template.Template, with any) string {
	var b strings.Builder
	if err := t.Execute(&b, with); err != nil {
		panic(err)
	}
	return b.String()
}

func (m *Maker) make(ctx context.Context, dir string, merge Merge, said func(context.Context, Walk)) error {
	if err := os.MkdirAll(m.opts.Folder, 0o700); err != nil {
		return err
	}
	folder, err := os.MkdirTemp(m.opts.Folder, workPrefix)
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	record := ""
	if m.opts.Record != nil && merge.Branch != "" {
		record = m.opts.Record(ctx, dir, merge.Branch)
	}
	if err := layOut(dir, folder, merge, record); err != nil {
		return err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer root.Close()
	d, err := m.write(ctx, folder, merge.Title, textIn(root))
	if err != nil {
		return err
	}
	d.mend(textIn(root))
	w := d.walk(textIn(root))
	if len(w.Parts) == 0 {
		return errors.New("Claude Code wrote no walk")
	}
	file, ok := m.file(merge.Commit)
	if !ok {
		return ErrNone
	}
	if err := jsonfile.Write(file, w); err != nil {
		return err
	}
	if said != nil {
		m.now(Saying, d.beatCount())
		said(ctx, w)
	}
	return nil
}

// textIn reads the code that a walk may show: the two trees, and nothing beside them.
func textIn(root *os.Root) func(path string) (string, bool) {
	return func(path string) (string, bool) {
		if !strings.HasPrefix(path, beforeDir+"/") && !strings.HasPrefix(path, afterDir+"/") {
			return "", false
		}
		b, err := root.ReadFile(path)
		return string(b), err == nil
	}
}

func (m *Maker) write(ctx context.Context, folder, title string, text func(string) (string, bool)) (*draft, error) {
	talk, err := headless.StartTalk(ctx, m.opts.Program, folder, m.opts.Env,
		headless.FileArgs(headless.Choice{Model: choiceModel, Effort: choiceEffort}, "--no-session-persistence"))
	if err != nil {
		return nil, err
	}
	defer talk.Close()
	d := &draft{}
	answer, err := talk.Say(fill(makePrompt, map[string]string{"Example": strings.TrimSpace(exampleText), "Title": title}), func(soFar string) {
		if n := strings.Count(soFar, `"step"`); n > 0 {
			m.now(Writing, n)
		}
	})
	if err != nil {
		return nil, err
	}
	lost := d.take(answer)
	m.now(Hearing, d.beatCount())
	answer, err = talk.Say(fill(hearPrompt, map[string]string{"Told": told(d.parts()), "Fix": fixText}), func(string) {})
	if err != nil {
		return nil, err
	}
	lost = append(lost, d.take(answer)...)
	for range corrections {
		faults := d.faults(text)
		for _, l := range lost {
			faults = append(faults, "this line cannot be read: "+l)
		}
		if len(faults) == 0 {
			break
		}
		m.now(Correcting, d.beatCount())
		if answer, err = talk.Say(fill(correctPrompt, map[string]any{"Faults": faults, "Fix": fixText}), func(string) {}); err != nil {
			return nil, err
		}
		lost = d.take(answer)
	}
	if left := d.faults(text); len(left) > 0 {
		log.Printf("walk: %d faults are left: %s", len(left), strings.Join(left, "; "))
	}
	return d, nil
}

// told is what the voice says, as the run hears it.
func told(parts []Part) string {
	var out strings.Builder
	for _, p := range parts {
		name := p.Scene
		if p.Breaks {
			name += ", " + p.Name
		}
		fmt.Fprintf(&out, "[%s]\n", name)
		for i, b := range p.Beats {
			fmt.Fprintf(&out, "%d. %s\n", i+1, b.Say)
		}
		out.WriteByte('\n')
	}
	return strings.TrimSpace(out.String())
}
