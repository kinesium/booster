package core

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/icon"
	"github.com/stevetosak/booster/internal/project"
)

const drawingClaude = `#!/bin/sh
while read -r line; do
printf '%s\n' '{"type":"stream_event","parent_tool_use_id":null,"event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"<svg viewBox=\"0 0 16 16\"><title>a ball</title><circle fill=\"ink\" cx=\"8\" cy=\"8\" r=\"5\"/></svg>"}}}'
printf '%s\n' '{"type":"result","subtype":"success"}'
done
`

const boxSVG = `<svg viewBox="0 0 16 16"><title>a box</title><rect fill="ink" x="4" y="3" width="8" height="12"/></svg>`

func workedOn(t *testing.T, dir string) string {
	t.Helper()
	gittest.Repo(t, dir)
	for n := range project.EstablishedCommits {
		t.Setenv("GIT_AUTHOR_DATE", fmt.Sprintf("2026-03-%02dT12:00:00Z", 1+n%project.EstablishedDays))
		gittest.Run(t, dir, "commit", "-q", "--allow-empty", "-m", "more")
	}
	return dir
}

func TestTheIconOfAProject(t *testing.T) {
	gittest.Isolate(t)
	root := gittest.Dir(t)
	program := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(program, []byte(drawingClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	p, _, info := startCoreAt(t, coreDir(t), func(any, string) {}, func(c *Config) {
		c.Icons = icon.NewMaker(icon.Options{Folder: t.TempDir(), Program: program, Env: os.Environ()})
	})
	agent := NewClient(p)
	for _, dir := range []string{workedOn(t, filepath.Join(root, "harbor")), gittest.Repo(t, filepath.Join(root, "sprout"))} {
		if _, err := agent.AddProject(dir, ""); err != nil {
			t.Fatal(err)
		}
	}
	window := func(method, path, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, "http://"+info.Addr+"/api/projects/"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+info.Token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	shows := func(name string) string {
		t.Helper()
		d, err := agent.Project(name)
		if err != nil {
			t.Fatal(err)
		}
		if d.Icon == nil {
			return "letters"
		}
		return d.Icon.Shows
	}

	if code, body := window("POST", "sprout/icon", `{}`); code != http.StatusConflict || !strings.Contains(body, "it keeps its letters") {
		t.Errorf("a new Project: %d %s", code, body)
	}
	if err := agent.HandIcon("sprout", boxSVG); err == nil || !strings.Contains(err.Error(), "keeps its letters") || shows("sprout") != "letters" {
		t.Errorf("an icon for a new Project: %v", err)
	}
	if err := agent.HandIcon("harbor", strings.Replace(boxSVG, "<rect", `<rect onclick="x()"`, 1)); err == nil || !strings.Contains(err.Error(), "takes no onclick") || shows("harbor") != "letters" {
		t.Errorf("one that does not pass: %v", err)
	}
	if err := agent.HandIcon("harbor", boxSVG); err != nil || shows("harbor") != "a box" {
		t.Errorf("one that passes: %v, it shows %s", err, shows("harbor"))
	}

	if code, body := window("POST", "harbor/icon/look", `{"look":"letters"}`); code != http.StatusOK || shows("harbor") != "letters" {
		t.Errorf("back to the letters: %d %s", code, body)
	}
	if err := agent.HandIcon("harbor", boxSVG); err == nil || !strings.Contains(err.Error(), "only they can ask") || shows("harbor") != "letters" {
		t.Errorf("an agent after that: %v", err)
	}
	for _, path := range []string{"/icon", "/icon/look"} {
		if err := agent.do(http.MethodPost, "/api/projects/harbor"+path, map[string]string{"look": "icon"}, nil); err == nil || !strings.Contains(err.Error(), errOperator.Error()) {
			t.Errorf("an agent at %s: %v", path, err)
		}
	}

	if code, body := window("POST", "harbor/icon", `{"words":"a ball"}`); code != http.StatusOK {
		t.Fatalf("draw: %d %s", code, body)
	}
	for end := time.Now().Add(20 * time.Second); shows("harbor") != "a ball" && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
	}
	_, body := window("GET", "harbor/icon", "")
	var v IconView
	if err := json.Unmarshal([]byte(body), &v); err != nil || v.Icon == nil || v.Icon.Shows != "a ball" || v.Before == nil || v.Before.Shows != "a box" || v.Letters || !v.Established || v.Commits != project.EstablishedCommits+1 {
		t.Errorf("after the run: %v %s", err, body)
	}
	if code, body := window("POST", "harbor/icon/look", `{"look":"before"}`); code != http.StatusOK || shows("harbor") != "a box" {
		t.Errorf("the one before: %d %s", code, body)
	}
	if code, body := window("POST", "harbor/icon/look", `{"look":"gold"}`); code != http.StatusBadRequest {
		t.Errorf("no such look: %d %s", code, body)
	}
}
