// Package voice says the lines of a walk with Pocket TTS, from the files of a folder
// on this machine. The program and the recogniser run with no network, so that no
// word about the code leaves the machine. The recogniser finds when each beat begins
// in the sound, and the pauses are set by what is said.
package voice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/priority"
)

// ErrNone means that this machine has no such voice.
var ErrNone = errors.New("no such voice")

// Options configure a Voice.
type Options struct {
	// Home is the folder with the program pocket-tts, its model.safetensors,
	// english.yaml and tokenizer.json, the voices in voices/, and hear, the recogniser.
	Home string
	// Sounds is the folder that keeps what was said.
	Sounds string
	// Boxed is what a program is started through so that it has no network; nil for
	// the way of this system.
	Boxed []string
}

// Voice says lines.
type Voice struct {
	opts  Options
	turn  chan struct{}
	ended context.Context
	end   context.CancelFunc
	close sync.Once

	mu   sync.Mutex
	busy map[string]*sync.Mutex
}

// Said is a sound and the moments in it, in ms.
type Said struct {
	// Begins has when each beat begins, and at last how long the sound is.
	Begins []int `json:"begins"`
	// File is the sound, a WAV file.
	File string `json:"-"`
}

const (
	// form changes when the same lines would sound otherwise.
	form     = 1
	patience = 2 * time.Minute
	// sides is how many sounds are made at once.
	sides = 2
	// kept is how many sounds stay: some ten walks.
	kept = 120
)

// New is the voice of a folder.
func New(opts Options) *Voice {
	if opts.Boxed == nil {
		opts.Boxed = noNetwork
	}
	ended, end := context.WithCancel(context.Background())
	return &Voice{opts: opts, turn: make(chan struct{}, sides), ended: ended, end: end, busy: map[string]*sync.Mutex{}}
}

// Close ends what is being said, and waits for its programs. It says nothing new after it.
func (v *Voice) Close() {
	v.close.Do(func() {
		v.end()
		for range sides {
			v.turn <- struct{}{}
		}
	})
}

func (v *Voice) home(name string) string { return filepath.Join(v.opts.Home, name) }

// first is the order of the voices that are known; others come after them.
var first = []string{"alba", "marius", "george", "anna"}

var plainName = regexp.MustCompile(`^[a-z0-9_-]+$`)

// Names are the voices of this machine, the best first; none where the folder is not
// whole, or where nothing keeps the program off the network.
func (v *Voice) Names() []string {
	names := []string{}
	if len(v.opts.Boxed) == 0 || v.opts.Home == "" {
		return names
	}
	for _, need := range []string{"pocket-tts", "model.safetensors", "english.yaml", "tokenizer.json"} {
		if _, err := os.Stat(v.home(need)); err != nil {
			return names
		}
	}
	files, _ := filepath.Glob(v.home("voices/*.safetensors"))
	for _, f := range files {
		if name := strings.TrimSuffix(filepath.Base(f), ".safetensors"); plainName.MatchString(name) {
			names = append(names, name)
		}
	}
	slices.SortStableFunc(names, func(a, b string) int { return place(a) - place(b) })
	return names
}

func place(name string) int {
	if i := slices.Index(first, name); i >= 0 {
		return i
	}
	return len(first)
}

// Say has the voice say the beats in one breath. What was said once comes at once.
func (v *Voice) Say(ctx context.Context, name string, beats []string) (Said, error) {
	if !slices.Contains(v.Names(), name) {
		return Said{}, fmt.Errorf("%w: %q", ErrNone, name)
	}
	key := keyOf(name, beats)
	path := filepath.Join(v.opts.Sounds, key)
	mine := v.own(key)
	mine.Lock()
	defer mine.Unlock()
	said := Said{File: path + ".wav"}
	if found, err := jsonfile.Read(path+".json", &said); err == nil && found && len(said.Begins) == len(beats)+1 {
		if _, err := os.Stat(said.File); err == nil {
			_ = os.Chtimes(said.File, time.Time{}, time.Now())
			return said, nil
		}
	}
	select {
	case v.turn <- struct{}{}:
		defer func() { <-v.turn }()
	case <-ctx.Done():
		return Said{}, ctx.Err()
	case <-v.ended.Done():
		return Said{}, v.ended.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	defer context.AfterFunc(v.ended, cancel)()
	sound, begins, err := v.make(ctx, name, beats)
	if err != nil {
		if !errors.Is(ctx.Err(), context.Canceled) {
			log.Printf("voice: %s says nothing: %v", name, err)
		}
		return Said{}, err
	}
	if err := os.MkdirAll(v.opts.Sounds, 0o700); err != nil {
		return Said{}, err
	}
	if err := jsonfile.WriteBytes(said.File, wavOf(sound)); err != nil {
		return Said{}, err
	}
	said.Begins = begins
	if err := jsonfile.Write(path+".json", said); err != nil {
		return Said{}, err
	}
	v.forget()
	return said, nil
}

func keyOf(name string, beats []string) string {
	b, _ := json.Marshal([]any{form, name, beats})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:12])
}

func (v *Voice) own(key string) *sync.Mutex {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.busy[key] == nil {
		v.busy[key] = &sync.Mutex{}
	}
	return v.busy[key]
}

func (v *Voice) forget() {
	files, _ := filepath.Glob(filepath.Join(v.opts.Sounds, "*.wav"))
	if len(files) <= kept {
		return
	}
	used := map[string]time.Time{}
	for _, f := range files {
		if info, err := os.Stat(f); err == nil {
			used[f] = info.ModTime()
		}
	}
	slices.SortFunc(files, func(a, b string) int { return used[a].Compare(used[b]) })
	for _, f := range files[:len(files)-kept] {
		for _, name := range []string{f, strings.TrimSuffix(f, ".wav") + ".json"} {
			if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
				log.Printf("voice: %v", err)
			}
		}
	}
}

func (v *Voice) make(ctx context.Context, name string, beats []string) ([]int16, []int, error) {
	dir, err := os.MkdirTemp("", "booster-voice-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	config, err := v.config(dir)
	if err != nil {
		return nil, nil, err
	}
	lines := make([]string, len(beats))
	for i, b := range beats {
		lines[i] = aloud(b)
	}
	out := filepath.Join(dir, "line.wav")
	if _, err := v.run(ctx, dir, strings.Join(lines, " "), "pocket-tts", "generate", "--quiet", "--temperature", "0.6",
		"--config", config, "--voice", v.home("voices/"+name+".safetensors"),
		"--max-tokens", "100", "--text", "-", "--output-path", out); err != nil {
		return nil, nil, err
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		return nil, nil, err
	}
	sound, err := samplesOf(raw)
	if err != nil {
		return nil, nil, err
	}
	var heard []word
	if len(lines) > 1 {
		if heard, err = v.hear(ctx, dir, out); err != nil {
			log.Printf("voice: the times of the words are guessed: %v", err)
		}
	}
	paced, begins, err := breathe(sound, lines, heard)
	return paced, begins, err
}

// fileOf finds the lines of english.yaml that name a file.
var fileOf = regexp.MustCompile(`(?m)^([ \t]*)(weights_path|tokenizer_path):.*$`)

// config writes english.yaml into dir with the model and the tokenizer of this folder,
// wherever the folder stood when the file was made.
func (v *Voice) config(dir string) (string, error) {
	b, err := os.ReadFile(v.home("english.yaml"))
	if err != nil {
		return "", err
	}
	files := map[string]string{"weights_path": "model.safetensors", "tokenizer_path": "tokenizer.json"}
	own := fileOf.ReplaceAllStringFunc(string(b), func(line string) string {
		m := fileOf.FindStringSubmatch(line)
		path, _ := json.Marshal(v.home(files[m[2]]))
		return m[1] + m[2] + ": " + string(path)
	})
	path := filepath.Join(dir, "english.yaml")
	return path, os.WriteFile(path, []byte(own), 0o600)
}

func (v *Voice) hear(ctx context.Context, dir, file string) ([]word, error) {
	out, err := v.run(ctx, dir, "", "hear", file)
	if err != nil {
		return nil, err
	}
	var got struct {
		Words []word `json:"words"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		return nil, err
	}
	if got.Error != "" {
		return nil, errors.New(got.Error)
	}
	return got.Words, nil
}

func (v *Voice) run(ctx context.Context, dir, input, program string, args ...string) ([]byte, error) {
	boxed := slices.Concat(v.opts.Boxed, []string{v.home(program)}, args)
	cmd := exec.CommandContext(ctx, boxed[0], boxed[1:]...)
	priority.Lower(cmd)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir}
	cmd.Stdin = strings.NewReader(input)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out, nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("%s did not end within %s", program, patience)
	case errors.As(err, &exit):
		if says := firstLine(exit.Stderr); says != "" {
			return nil, fmt.Errorf("%s: %s", program, says)
		}
	}
	return nil, fmt.Errorf("%s: %w", program, err)
}

func firstLine(says []byte) string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(says)), "\n")
	line = strings.TrimPrefix(line, "ERROR: ")
	if r := []rune(line); len(r) > 300 {
		return string(r[:299]) + "…"
	}
	return line
}
