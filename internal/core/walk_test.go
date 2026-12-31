package core

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/voice"
	"github.com/stevetosak/booster/internal/walk"
)

const walkingClaude = `#!/bin/sh
read -r line
cat <<'EOF'
{"type":"stream_event","parent_tool_use_id":null,"event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"{\"scene\":\"whole\",\"name\":\"The whole\",\"boxes\":[{\"id\":\"door\",\"name\":\"Door\",\"kind\":\"part\",\"at\":[0,0]}]}\n{\"scene\":\"whole\",\"step\":{\"say\":\"A door.\",\"at\":\"door\",\"do\":[{\"do\":\"show\",\"what\":[\"door\"]}],\"code\":{\"path\":\"after/door.go\",\"from\":1,\"to\":1}}}\n"}}}
EOF
echo '{"type":"result","subtype":"success"}'
while read -r line; do echo '{"type":"result","subtype":"success"}'; done
`

// standInVoice is a voice named zoe that says half a second of the same tone each time.
func standInVoice(t *testing.T, sounds string) *voice.Voice {
	t.Helper()
	return standInVoiceIn(t, t.TempDir(), sounds)
}

func standInVoiceIn(t *testing.T, home, sounds string) *voice.Voice {
	t.Helper()
	tone := make([]byte, 24000)
	for i := 0; i < len(tone); i += 2 {
		binary.LittleEndian.PutUint16(tone[i:], 8000)
	}
	wav := append([]byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\xc0\x5d\x00\x00\x80\xbb\x00\x00\x02\x00\x10\x00data"), binary.LittleEndian.AppendUint32(nil, uint32(len(tone)))...)
	if err := os.Mkdir(filepath.Join(home, "voices"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"model.safetensors": "", "english.yaml": "", "tokenizer.json": "", "voices/zoe.safetensors": "",
		"sound.wav":  string(wav) + string(tone),
		"pocket-tts": "#!/bin/sh\nfor last; do :; done\ncp '" + home + "/sound.wav' \"$last\"\n",
	} {
		if err := os.WriteFile(filepath.Join(home, name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return voice.New(voice.Options{Home: home, Sounds: sounds, Boxed: []string{"/usr/bin/env"}})
}

func waitFor(t *testing.T, what string, holds func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !holds(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not within 20 s: %s", what)
		}
	}
}

func TestAVoiceThatIsLeftSaysNoMore(t *testing.T) {
	home, sounds := t.TempDir(), t.TempDir()
	s := &Server{voice: standInVoiceIn(t, home, sounds)}
	t.Cleanup(s.voice.Close)
	mux := http.NewServeMux()
	s.walkRoutes(mux)
	choose := func(name string) {
		t.Helper()
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, httptest.NewRequest("PUT", "/api/walks/voice", strings.NewReader(`{"voice":"`+name+`"}`)))
		if res.Code != http.StatusOK {
			t.Fatalf("the voice %q: %d %s", name, res.Code, res.Body)
		}
	}
	said := func() int {
		files, _ := filepath.Glob(filepath.Join(sounds, "*.wav"))
		return len(files)
	}
	part := func(line string) walk.Part { return walk.Part{Beats: []walk.Beat{{Say: line}}} }
	w := walk.Walk{Parts: []walk.Part{part("One."), part("Two."), part("Three.")}, End: "The end."}

	choose("zoe")
	choose("")
	s.sayAhead(t.Context(), w)
	if said() != 0 {
		t.Fatal("a voice that was left while the walk was written says it")
	}

	program, begun := filepath.Join(home, "pocket-tts"), filepath.Join(home, "begun")
	quick, err := os.ReadFile(program)
	if err != nil {
		t.Fatal(err)
	}
	slow := "#!/bin/sh\nread -r line\ncase $line in One*) for last; do :; done; exec cp '" + home + "/sound.wav' \"$last\";; esac\ntouch '" + begun + "'\nexec sleep 60\n"
	if err := os.WriteFile(program, []byte(slow), 0o755); err != nil {
		t.Fatal(err)
	}
	choose("zoe")
	s.sayAhead(t.Context(), w)
	if said() != 1 {
		t.Fatalf("%d sounds before the walk is ready, want its first part", said())
	}
	waitFor(t, "the second part begins", func() bool { _, err := os.Stat(begun); return err == nil })
	choose("zoe")
	if err := os.WriteFile(program, quick, 0o755); err != nil {
		t.Fatal(err)
	}
	choose("")
	ctx, done := context.WithTimeout(t.Context(), 20*time.Second)
	defer done()
	if _, err := s.voice.Say(ctx, "zoe", []string{"Two."}); err != nil {
		t.Fatalf("the second part is still made for the voice that was left: %v", err)
	}
	time.Sleep(500 * time.Millisecond)
	if said() != 2 {
		t.Errorf("%d sounds, want the first part and the one that was asked for", said())
	}
}

// TestWalkThroughTheLastWork has the walk of a checkout's last merged work written, said
// and read, as the page does, and checks what the API refuses.
func TestWalkThroughTheLastWork(t *testing.T) {
	gittest.Isolate(t)
	app := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	if err := os.WriteFile(filepath.Join(app, "door.go"), []byte("package app\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, app, "add", "door.go")
	gittest.Run(t, app, "commit", "-q", "-m", "a door")
	program := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(program, []byte(walkingClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	sounds := t.TempDir()
	said := func() int {
		files, _ := filepath.Glob(filepath.Join(sounds, "*.wav"))
		return len(files)
	}
	p, _, info := startCoreAt(t, coreDir(t), func(any, string) {}, func(c *Config) {
		c.Walks = walk.New(walk.Options{Folder: t.TempDir(), Program: program, Env: os.Environ()})
		c.Voice = standInVoice(t, sounds)
	})
	if _, err := NewClient(p).AddProject(app, ""); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, "http://"+info.Addr+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", testOrigin)
		req.Header.Set("Authorization", "Bearer "+info.Token)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	at := "/api/projects/app/walk?" + url.Values{"dir": {app}}.Encode()
	var view walkView
	look := func() {
		t.Helper()
		view = walkView{}
		if code, body := call("GET", at, ""); code != http.StatusOK || json.Unmarshal([]byte(body), &view) != nil {
			t.Fatalf("the walk: %d %s", code, body)
		}
	}
	look()
	if view.Work == nil || view.Work.Title != "a door" || view.State.State != "none" || view.Voices == nil {
		t.Fatalf("before: %+v", view)
	}
	commit := view.Work.Commit
	keptAt := "/api/projects/app/walks?" + url.Values{"dir": {app}}.Encode()
	if code, body := call("GET", keptAt, ""); code != http.StatusOK || strings.TrimSpace(body) != "[]" {
		t.Errorf("the walks before the first one: %d %s", code, body)
	}
	if code, _ := call("GET", "/api/walks/"+commit, ""); code != http.StatusNotFound {
		t.Errorf("a walk that is not there: %d", code)
	}
	if code, _ := call("POST", at, `{"commit":"`+strings.Repeat("a", 40)+`"}`); code != http.StatusConflict {
		t.Errorf("the walk of other work: %d", code)
	}
	if code, body := call("POST", at, `{"commit":"`+commit+`","voice":"zoe"}`); code != http.StatusOK && code != http.StatusNoContent {
		t.Fatalf("make: %d %s", code, body)
	}
	for end := time.Now().Add(20 * time.Second); view.State.State != "ready"; look() {
		if time.Now().After(end) || view.State.State == "failed" {
			t.Fatalf("the walk: %+v", view)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if said() == 0 {
		t.Error("the walk is ready before its first part is said")
	}
	for end := time.Now().Add(20 * time.Second); said() < 2; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%d sounds were made ahead, want the part and the last line", said())
		}
	}
	var got walk.Walk
	if code, body := call("GET", "/api/walks/"+commit, ""); code != http.StatusOK || json.Unmarshal([]byte(body), &got) != nil || got.Files["after/door.go"] != "package app\n" {
		t.Errorf("the walk: %d %s", code, body)
	}
	var kept []walk.Kept
	if code, body := call("GET", keptAt, ""); code != http.StatusOK || json.Unmarshal([]byte(body), &kept) != nil || len(kept) != 1 || kept[0].Commit != commit || kept[0].Work != "a door" {
		t.Errorf("the walks: %d %s", code, body)
	}
	if code, _ := call("GET", "/api/projects/app/walks?dir=/", ""); code != http.StatusNotFound {
		t.Errorf("the walks of a folder that is no checkout of it: %d", code)
	}
	for _, path := range []string{"/parts/0?voice=alba", "/parts/9/sound?voice=alba", "/parts/x?voice=alba"} {
		if code, _ := call("GET", "/api/walks/"+commit+path, ""); code != http.StatusNotFound {
			t.Errorf("%s: %d", path, code)
		}
	}
}
