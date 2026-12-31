package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/transcript"
)

func TestTheEndOfATalkAsPlainText(t *testing.T) {
	at := time.Date(2026, 12, 31, 14, 2, 0, 0, time.Local)
	var out strings.Builder
	if err := printTalk(&out, []transcript.Turn{
		{Who: transcript.You, Text: "Plan the tide table.\n\nStart with\tMay.", At: at},
		{Who: transcript.Agent, Tools: []transcript.Tool{{Name: "Bash", Detail: "ls"}}, At: at},
		{Who: transcript.Agent, Text: "\x1b[31mIt\x1b[0m stands.\x07\n"},
	}); err != nil {
		t.Fatal(err)
	}
	want := "To the agent, 31 Dec 14:02:\nPlan the tide table.\n\nStart with\tMay.\n\nThe agent:\n[31mIt[0m stands.\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestOnlyTheEndOfALongTalk(t *testing.T) {
	var turns []transcript.Turn
	for range talkTurns + 5 {
		turns = append(turns, transcript.Turn{Who: transcript.Agent, Text: "ш"})
	}
	if said := lastSaid(turns); len(said) != talkTurns {
		t.Errorf("%d turns, want %d", len(said), talkTurns)
	}
	long := lastSaid([]transcript.Turn{{Who: transcript.You, Text: "before"}, {Who: transcript.Agent, Text: strings.Repeat("ш", talkRunes) + "end"}})
	if len(long) != 1 || !strings.HasPrefix(long[0], "The agent:\n… ш") || !strings.HasSuffix(long[0], "шend") {
		t.Errorf("%d turns of a long talk", len(long))
	}
}

func TestTranscriptOfNoSession(t *testing.T) {
	socket, _ := promptCore(t, nil)
	if status, stdout, stderr := booster(t, socket, "transcript", "gone"); status != 1 || stdout != "" || !strings.Contains(stderr, "no such session") {
		t.Errorf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	if status, _, _ := booster(t, socket, "transcript"); status != 2 {
		t.Errorf("with no id: status %d, want 2", status)
	}
}
