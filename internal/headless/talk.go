package headless

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// Talk is a run that takes one message after another in one conversation.
type Talk struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *os.File
	br  *bufio.Reader
}

// StartTalk starts a run with those arguments (Args, FileArgs or TextArgs). It ends
// with ctx, or by Close.
func StartTalk(ctx context.Context, program, dir string, env, args []string) (*Talk, error) {
	cmd := Command(ctx, program, dir, env, append(slices.Clip(args),
		"--input-format", "stream-json", "--output-format", "stream-json", "--include-partial-messages", "--verbose"))
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stdout = w
	err = cmd.Start()
	_ = w.Close()
	if err != nil {
		_ = out.Close()
		return nil, fmt.Errorf("Claude Code did not start: %w", err)
	}
	return &Talk{cmd: cmd, in: in, out: out, br: bufio.NewReaderSize(out, 64<<10)}, nil
}

type talkLine struct {
	Type    string  `json:"type"`
	Subtype string  `json:"subtype"`
	Parent  *string `json:"parent_tool_use_id"`
	Event   struct {
		Type  string `json:"type"`
		Delta struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"event"`
	IsError bool            `json:"is_error"`
	Result  json.RawMessage `json:"result"`
}

// Say gives the run a message and returns all that it writes as its answer, each
// block of text on a line of its own. grows gets the answer so far as it comes.
func (t *Talk) Say(message string, grows func(soFar string)) (string, error) {
	line, err := json.Marshal(map[string]any{"type": "user", "message": map[string]string{"role": "user", "content": message}})
	if err != nil {
		return "", err
	}
	if _, err := t.in.Write(append(line, '\n')); err != nil {
		return "", errors.New("Claude Code ended before it was asked")
	}
	var answer strings.Builder
	for {
		raw, err := t.br.ReadBytes('\n')
		if err != nil {
			return "", errors.New("Claude Code ended before it answered")
		}
		var l talkLine
		if json.Unmarshal(raw, &l) != nil || l.Parent != nil && *l.Parent != "" {
			continue
		}
		switch {
		case l.Type == "stream_event" && l.Event.Type == "content_block_delta" && l.Event.Delta.Type == "text_delta":
			answer.WriteString(l.Event.Delta.Text)
			grows(answer.String())
		case l.Type == "stream_event" && l.Event.Type == "content_block_stop" && answer.Len() > 0:
			answer.WriteByte('\n')
		case l.Type == "result":
			if !l.IsError && l.Subtype == "success" {
				return answer.String(), nil
			}
			var why string
			if json.Unmarshal(l.Result, &why) != nil || why == "" {
				why = l.Subtype
			}
			return "", fmt.Errorf("Claude Code failed: %s", why)
		}
	}
}

// Close ends the run and what it started, and waits for it.
func (t *Talk) Close() {
	_ = t.in.Close()
	_ = Kill(t.cmd)
	_ = t.cmd.Wait()
	_ = t.out.Close()
}
