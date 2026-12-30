package transcript

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// pi reads the session files of pi (its docs/session-format.md, version 3):
// <time>_<session id>.jsonl, in a folder per working folder, or all in one
// folder of the Operator's own.
type pi struct {
	sessions string
	own      string // in place of sessions; "" for none
}

func (f pi) files(id string) []string {
	dirs := []string{f.own}
	if f.own == "" {
		dirs = folders(f.sessions)
	}
	var out []string
	for _, dir := range dirs {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), "_"+id+".jsonl") {
				out = append(out, filepath.Join(dir, e.Name()))
			}
		}
	}
	return out
}

var (
	messageType = []byte(`"type":"message"`)
	sessionType = []byte(`"type":"session"`)
	resultRole  = []byte(`"role":"toolResult"`)
	handoffType = []byte(`"customType":"` + castroHandoff + `"`)
)

// castroHandoff is the message that begins a conversation to which castro moved
// a session. Copies of the last prompt and the last answer follow it.
const castroHandoff = "castro-handoff"

func (pi) mayTell(line []byte) bool {
	if !bytes.Contains(line, anyType) {
		return true
	}
	return bytes.Contains(line, handoffType) || (bytes.Contains(line, messageType) || bytes.Contains(line, sessionType)) && !bytes.Contains(line, resultRole)
}

func (pi) take(c *conversation, line []byte) {
	var e struct {
		Type    string `json:"type"`
		Time    string `json:"timestamp"`
		Dir     string `json:"cwd"` // of the first line, the session's
		Custom  string `json:"customType"`
		Details struct {
			From string `json:"from"`
		} `json:"details"`
		Message struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
			Usage   *struct {
				Total int `json:"totalTokens"`
			} `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &e) != nil {
		return
	}
	if e.Type == "session" {
		c.dir = e.Dir
	}
	if e.Type == "custom_message" && e.Custom == castroHandoff {
		c.from, c.copies = e.Details.From, true
	}
	if e.Type != "message" {
		return
	}
	isText := bytes.HasPrefix(e.Message.Content, []byte(`"`))
	isFree := e.Message.Usage != nil && e.Message.Usage.Total == 0
	if c.copies && (e.Message.Role == "user" && isText || e.Message.Role == "assistant" && isFree) {
		return
	}
	c.copies = false
	at := moment(e.Time)
	switch e.Message.Role {
	case "user":
		for _, b := range blocks(e.Message.Content) {
			if b.Type == "text" {
				c.say(You, b.Text, at)
			}
		}
	case "assistant":
		c.answered(e.Message.Content, at)
	}
}
