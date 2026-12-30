package core

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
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
	home := t.TempDir()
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
