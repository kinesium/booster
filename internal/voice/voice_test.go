package voice

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// tone is a sound: a length in ms with something to hear, then one of quiet, and so on.
func tone(lengths ...int) []int16 {
	var s []int16
	for i, ms := range lengths {
		for range ms * rate / 1000 {
			s = append(s, int16(8000*(1-i%2)))
		}
	}
	return s
}

func TestBreatheFollowsWhatWasHeard(t *testing.T) {
	lines := []string{"You close the window right now.", "So is the agent dead too?", "It is not, and that is the trick here."}
	sound := tone(1500, 200, 1500, 200, 2000)
	heard := []word{{"You", 0, 200}, {"close", 200, 500}, {"window", 700, 1100}, {"So", 1690, 1800}, {"is", 1800, 1900}, {"dead", 2600, 2800}, {"It", 3410, 3500}, {"trick", 4600, 4900}}
	out, begins, err := breathe(sound, lines, heard)
	if err != nil {
		t.Fatal(err)
	}
	if len(begins) != 4 || begins[0] != 0 || begins[3] != len(out)/(rate/1000) {
		t.Fatalf("begins %v of %d ms", begins, len(out)/(rate/1000))
	}
	before, after := begins[1]-1500+lead, begins[2]-begins[1]-1500
	if before < 330 || before > 480 {
		t.Errorf("the rest before a so is %d ms", before)
	}
	if after < 570 || after > 760 {
		t.Errorf("the rest after a question is %d ms", after)
	}
}

func TestBreatheWithNothingHeard(t *testing.T) {
	_, begins, err := breathe(tone(1000, 200, 1000), []string{"One two three four.", "Five six seven eight."}, nil)
	if err != nil || len(begins) != 3 || begins[1] < 1000 || begins[1] > begins[2] {
		t.Errorf("begins %v, %v", begins, err)
	}
	if _, _, err := breathe(make([]int16, rate), []string{"One."}, nil); err == nil {
		t.Error("quiet is taken for a voice")
	}
}

func TestAloud(t *testing.T) {
	for line, want := range map[string]string{
		"It asks `ptyhost.Create` in /api/projects…": "It asks ptyhost dot Create in slash api slash projects...",
		"The keyOf is a 404, not 4040.":              "The key Of is a 4 0 4, not 4040.",
		"a snake_case name":                          "a snake case name",
	} {
		if got := aloud(line); got != want {
			t.Errorf("aloud(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestSamplesOf(t *testing.T) {
	want := []int16{0, 5, -5, 32767}
	if got, err := samplesOf(wavOf(want)); err != nil || !slices.Equal(got, want) {
		t.Errorf("samplesOf: %v, %v", got, err)
	}
	for _, bad := range [][]byte{nil, []byte("RIFF"), []byte("RIFF....WAVEdata\xff\xff\xff\x7f"), wavOf(want)[:30]} {
		if _, err := samplesOf(bad); !errors.Is(err, errSound) {
			t.Errorf("samplesOf(%q): %v", bad, err)
		}
	}
}

// standIn is a folder with a voice whose program writes the same sound for every line
// and counts how often it ran.
func standIn(t *testing.T) (home, runs string) {
	t.Helper()
	home = t.TempDir()
	runs = filepath.Join(home, "runs")
	put := func(name, text string, mode os.FileMode) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(home, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, name), []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	put("sound.wav", string(wavOf(tone(1000, 200, 1000))), 0o644)
	put("pocket-tts", "#!/bin/sh\ncat > '"+home+"/said'\necho x >> '"+runs+"'\nfor last; do :; done\ncp '"+home+"/sound.wav' \"$last\"\n", 0o755)
	put("hear", "#!/bin/sh\necho '{\"words\":[[\"One\",0,200],[\"Two\",1200,1400]]}'\n", 0o755)
	for _, name := range []string{"model.safetensors", "english.yaml", "tokenizer.json", "voices/zoe.safetensors", "voices/alba.safetensors", "voices/no name.safetensors"} {
		put(name, "", 0o644)
	}
	return home, runs
}

func TestSay(t *testing.T) {
	home, runs := standIn(t)
	v := New(Options{Home: home, Sounds: filepath.Join(t.TempDir(), "sounds"), Boxed: []string{"/usr/bin/env"}})
	if got := v.Names(); !slices.Equal(got, []string{"alba", "zoe"}) {
		t.Errorf("Names: %q", got)
	}
	for range 2 {
		said, err := v.Say(context.Background(), "alba", []string{"One.", "Two."})
		if err != nil || len(said.Begins) != 3 {
			t.Fatalf("Say: %+v, %v", said, err)
		}
		if _, err := os.Stat(said.File); err != nil {
			t.Error(err)
		}
	}
	if b, _ := os.ReadFile(runs); string(b) != "x\n" {
		t.Errorf("the voice ran %d times", len(b)/2)
	}
	if b, _ := os.ReadFile(filepath.Join(home, "said")); string(b) != "One. Two." {
		t.Errorf("it was given %q", b)
	}
	for _, name := range []string{"../alba", "bob", ""} {
		if _, err := v.Say(context.Background(), name, []string{"One."}); !errors.Is(err, ErrNone) {
			t.Errorf("Say by %q: %v", name, err)
		}
	}
}

func TestTheModelIsThatOfTheFolder(t *testing.T) {
	home, _ := standIn(t)
	put := func(name, text string) {
		if err := os.WriteFile(filepath.Join(home, name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	put("english.yaml", "weights_path: /gone/model.safetensors\nflow_lm:\n  lookup_table:\n    tokenizer_path: hf://kyutai/tokenizer.json\n  #weights_path: final.safetensors\n")
	put("pocket-tts", "#!/bin/sh\nwhile [ \"$1\" != --config ]; do shift; done\ncp \"$2\" '"+home+"/config'\nfor last; do :; done\ncp '"+home+"/sound.wav' \"$last\"\n")
	v := New(Options{Home: home, Sounds: t.TempDir(), Boxed: []string{"/usr/bin/env"}})
	if _, err := v.Say(context.Background(), "alba", []string{"One."}); err != nil {
		t.Fatal(err)
	}
	want := "weights_path: \"" + home + "/model.safetensors\"\nflow_lm:\n  lookup_table:\n    tokenizer_path: \"" + home + "/tokenizer.json\"\n  #weights_path: final.safetensors\n"
	if got, _ := os.ReadFile(filepath.Join(home, "config")); string(got) != want {
		t.Errorf("the voice was given\n%s\nwant\n%s", got, want)
	}
}

func TestSayTellsWhyItCannot(t *testing.T) {
	home, _ := standIn(t)
	v := New(Options{Home: home, Sounds: t.TempDir(), Boxed: []string{"/usr/bin/env"}})
	for script, want := range map[string]string{
		"echo 'ERROR: cannot load the model' >&2; echo more >&2; exit 1": "pocket-tts: cannot load the model",
		"exit 3": "pocket-tts: exit status 3",
	} {
		if err := os.WriteFile(filepath.Join(home, "pocket-tts"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := v.Say(context.Background(), "alba", []string{"One."}); err == nil || err.Error() != want {
			t.Errorf("after %q: %v, want %q", script, err, want)
		}
	}
}

func TestALeftSoundMakesRoomForTheNext(t *testing.T) {
	home, runs := standIn(t)
	program := filepath.Join(home, "pocket-tts")
	good, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(program, []byte("#!/bin/sh\necho x >> '"+runs+"'\nexec sleep 60\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	v := New(Options{Home: home, Sounds: t.TempDir(), Boxed: []string{"/usr/bin/env"}})
	t.Cleanup(v.Close)
	ctx, leave := context.WithCancel(context.Background())
	left := make(chan error, sides)
	for i := range sides {
		go func() {
			_, err := v.Say(ctx, []string{"alba", "zoe"}[i], []string{"One."})
			left <- err
		}()
	}
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if b, _ := os.ReadFile(runs); len(b) == 2*sides {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the voices did not start")
		}
	}
	if err := os.WriteFile(program, good, 0o755); err != nil {
		t.Fatal(err)
	}
	leave()
	ctx, done := context.WithTimeout(context.Background(), 20*time.Second)
	defer done()
	if _, err := v.Say(ctx, "alba", []string{"Two."}); err != nil {
		t.Errorf("the next one: %v", err)
	}
	for range sides {
		if err := <-left; err == nil {
			t.Error("a sound that was left was said to its end")
		}
	}
}

func TestCloseEndsWhatIsSaid(t *testing.T) {
	home, runs := standIn(t)
	if err := os.WriteFile(filepath.Join(home, "pocket-tts"), []byte("#!/bin/sh\necho x >> '"+runs+"'\nexec sleep 60\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	v := New(Options{Home: home, Sounds: t.TempDir(), Boxed: []string{"/usr/bin/env"}})
	said := make(chan error, 1)
	go func() {
		_, err := v.Say(context.Background(), "alba", []string{"One."})
		said <- err
	}()
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(runs); err == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the voice did not start")
		}
	}
	v.Close()
	v.Close()
	if err := <-said; err == nil {
		t.Error("it was said to its end")
	}
	if _, err := v.Say(context.Background(), "alba", []string{"One."}); err == nil {
		t.Error("it says something new")
	}
}

func TestNoVoiceWithoutItsFilesOrItsBox(t *testing.T) {
	home, _ := standIn(t)
	if got := New(Options{Home: home, Boxed: []string{}}).Names(); len(got) > 0 {
		t.Errorf("with nothing that keeps it off the network: %q", got)
	}
	if err := os.Remove(filepath.Join(home, "model.safetensors")); err != nil {
		t.Fatal(err)
	}
	if got := New(Options{Home: home, Boxed: []string{"/usr/bin/env"}}).Names(); len(got) > 0 {
		t.Errorf("without the model: %q", got)
	}
}
