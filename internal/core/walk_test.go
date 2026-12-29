package core

import (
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

// TestWalkThroughTheLastWork has the walk of a checkout's last merged work written and
// read, as the page does, and checks what the API refuses.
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
	p, _, info := startCoreAt(t, coreDir(t), func(any, string) {}, func(c *Config) {
		c.Walks = walk.New(walk.Options{Folder: t.TempDir(), Program: program, Env: os.Environ()})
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
	if code, _ := call("GET", "/api/walks/"+commit, ""); code != http.StatusNotFound {
		t.Errorf("a walk that is not there: %d", code)
	}
	if code, _ := call("POST", at, `{"commit":"`+strings.Repeat("a", 40)+`"}`); code != http.StatusConflict {
		t.Errorf("the walk of other work: %d", code)
	}
	if code, body := call("POST", at, `{"commit":"`+commit+`"}`); code != http.StatusOK && code != http.StatusNoContent {
		t.Fatalf("make: %d %s", code, body)
	}
	for end := time.Now().Add(20 * time.Second); view.State.State != "ready"; look() {
		if time.Now().After(end) || view.State.State == "failed" {
			t.Fatalf("the walk: %+v", view)
		}
		time.Sleep(50 * time.Millisecond)
	}
	var got walk.Walk
	if code, body := call("GET", "/api/walks/"+commit, ""); code != http.StatusOK || json.Unmarshal([]byte(body), &got) != nil || got.Files["after/door.go"] != "package app\n" {
		t.Errorf("the walk: %d %s", code, body)
	}
	for _, path := range []string{"/parts/0?voice=alba", "/parts/9/sound?voice=alba", "/parts/x?voice=alba"} {
		if code, _ := call("GET", "/api/walks/"+commit+path, ""); code != http.StatusNotFound {
			t.Errorf("%s: %d", path, code)
		}
	}
}
