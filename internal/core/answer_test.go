package core

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/session"
)

func TestOnlyTheWindowGivesAnAnswer(t *testing.T) {
	p, srv, _ := startCore(t)
	c := NewClient(p)
	id := createIn(t, srv, session.KindClaude, t.TempDir()).ID
	path := "/api/sessions/" + id + "/answer"
	finished := func(text string) {
		t.Helper()
		if err := c.Report(t.Context(), id, agentstate.Report{Event: agentstate.Finished, Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	question := func() map[string]any {
		t.Helper()
		list, err := c.List()
		if err != nil || len(list) != 1 {
			t.Fatalf("%+v, %v", list, err)
		}
		return map[string]any{"text": list[0].Shown.Question, "asked": list[0].Shown.Since}
	}
	finished("Merge it?")
	merge := question()
	time.Sleep(1200 * time.Millisecond)
	if code := call(t, p, "POST", path, map[string]any{"text": "yes", "question": merge}, nil); code != http.StatusForbidden {
		t.Errorf("an agent answers: %d, want 403", code)
	}
	for name, body := range map[string]map[string]any{"no words": {"text": " \n", "question": merge}, "no question": {"text": "yes"}} {
		if code := callAsWindow(t, p, "POST", path, body, nil); code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", name, code)
		}
	}
	if code := callAsWindow(t, p, "POST", path, map[string]any{"text": "yes, both", "question": merge}, nil); code != http.StatusOK {
		t.Errorf("the window answers: %d", code)
	}
	if snap := screen(t, srv, id, "yes, both"); strings.Contains(snap, "Sent by") {
		t.Errorf("the answer is not as it was typed: %q", snap)
	}
	if err := c.Report(t.Context(), id, agentstate.Report{Event: agentstate.Prompted}); err != nil {
		t.Fatal(err)
	}
	finished("Delete the branch?")
	if code := callAsWindow(t, p, "POST", path, map[string]any{"text": "yes", "question": merge}, nil); code != http.StatusConflict {
		t.Errorf("an answer to the question before: %d, want 409", code)
	}
}

func TestAPromptOfAnAgentNamesItsSender(t *testing.T) {
	p, srv, _ := startCore(t)
	c := NewClient(p)
	worker, err := c.Create(session.Spec{Kind: session.KindClaude, Dir: t.TempDir(), KalfaAgent: "harbor", KalfaRole: "worker"})
	if err != nil {
		t.Fatal(err)
	}
	to, err := c.Create(session.Spec{Kind: "paste", Dir: t.TempDir(), Prompt: "Mend the pier", StartedBy: worker.ID})
	if err != nil {
		t.Fatal(err)
	}
	line := "Sent by an agent, not by the user in booster's window: worker of harbor, session " + worker.ID + "."
	if snap := screen(t, srv, to.ID, worker.ID); !strings.Contains(unwrapped(snap), "Mend the pier") || !strings.Contains(unwrapped(snap), line) {
		t.Errorf("the first prompt: %q", snap)
	}
	for _, sent := range []struct{ from, text, want string }{
		{worker.ID, "The rope is new", "The rope is new\n\n" + line},
		{"", "yes", "yes\n\nSent by a program outside booster's sessions, not by the user in booster's window."},
		{"gone", "yes", "yes\n\nSent by a program outside booster's sessions, not by the user in booster's window."},
		{worker.ID, " /clear", " /clear"},
		{worker.ID, "/clear yes", "/clear yes\n\n" + line},
	} {
		if got := sent.text + srv.signatureOf(sent.from, sent.text); got != sent.want {
			t.Errorf("%q from %q: %q", sent.text, sent.from, got)
		}
	}
	if _, err := c.Prompt(to.ID, session.Prompt{Text: "The tide turns", Submit: true, From: worker.ID}); err != nil {
		t.Fatal(err)
	}
	screen(t, srv, to.ID, "The tide turns")
	if code := callAsWindow(t, p, "POST", "/api/sessions/"+to.ID+"/prompt", session.Prompt{Text: "My own word", Submit: true}, nil); code != http.StatusOK {
		t.Fatal(code)
	}
	snap := unwrapped(screen(t, srv, to.ID, "My own word"))
	if at := strings.Index(snap, "The tide turns"); !strings.Contains(snap[at:], line) {
		t.Errorf("the agent's prompt has no sender: %q", snap[at:])
	}
	if at := strings.Index(snap, "My own word"); strings.Contains(snap[at:], "Sent by") {
		t.Errorf("the Operator's prompt has a sender: %q", snap[at:])
	}

	shell := createIn(t, srv, session.KindShell, t.TempDir()).ID
	if _, err := c.Prompt(shell, session.Prompt{Text: "echo tide", Submit: true, From: worker.ID}); err != nil {
		t.Fatal(err)
	}
	if snap := screen(t, srv, shell, "echo tide"); strings.Contains(snap, "Sent by") {
		t.Errorf("a shell would run the line as a command: %q", snap)
	}
}

// takesPastes is in the screen of a program that takes a prompt of several lines.
const takesPastes = "\x1b[?2004h"

func unwrapped(screen string) string {
	return strings.NewReplacer("\r\n", "", "\n", "").Replace(screen)
}

func TestNoAgentGivesATerminalKeys(t *testing.T) {
	p, srv, _ := startCore(t)
	c := NewClient(p)
	id := createIn(t, srv, "echo", t.TempDir()).ID
	screen(t, srv, id, "ready")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws://core/api/sessions/"+id+"/attach", &websocket.DialOptions{HTTPClient: &http.Client{Transport: c.http.Transport}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	for range 2 {
		if _, _, err := ws.Read(ctx); err != nil {
			t.Fatalf("an agent sees the screen: %v", err)
		}
	}
	if err := ws.Write(ctx, websocket.MessageBinary, []byte("1\r")); err != nil {
		t.Fatal(err)
	}
	for err == nil {
		_, _, err = ws.Read(ctx)
	}
	if websocket.CloseStatus(err) != websocket.StatusPolicyViolation || !strings.Contains(err.Error(), errOperator.Error()) {
		t.Errorf("the keys are refused with %v", err)
	}
	if snap := screen(t, srv, id, "ready"); strings.Contains(snap, "echo:1") {
		t.Errorf("the program got the keys: %q", snap)
	}
}
