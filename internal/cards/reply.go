package cards

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/kalfa"
)

type Reply struct {
	Is      string    `json:"is"`
	Task    string    `json:"task"`
	Text    string    `json:"text,omitempty"`
	Written time.Time `json:"written,omitzero"`
}

func (c Card) HasWork() bool { return c.Task != nil && c.Reply == nil }

func (c *Card) unmark() { c.Mode, c.Reply, c.Asks = nil, nil, "" }

func (s *Store) Reply(id, is, text string, of Task) (Card, error) {
	text = strings.TrimSpace(text)
	switch {
	case is != kalfa.ReplyGoOn && is != kalfa.ReplyUndo:
		return Card{}, fmt.Errorf("%w: an answer is %q or %q", ErrInvalid, kalfa.ReplyGoOn, kalfa.ReplyUndo)
	case is == kalfa.ReplyGoOn && text == "":
		return Card{}, fmt.Errorf("%w: the answer has no words", ErrInvalid)
	}
	return s.changeOne(Operator, id, func(st *state) error {
		c, err := st.open(id)
		switch {
		case err != nil:
			return err
		case !st.where.isNote(st.folderOf(*c)):
			return fmt.Errorf("%w: kalfa does not keep the cards of %s as Notes here, so none takes an answer", ErrInvalid, c.Project)
		case c.Task == nil || *c.Task != of:
			return fmt.Errorf("%w: its Task is another one now", ErrInvalid)
		}
		now := s.clock()
		c.Mode = &Mode{At: now, Changed: now, Machine: st.machine}
		c.Reply = &Reply{Is: is, Task: of.ID, Text: text, Written: now}
		return nil
	})
}

func (s *Store) Answered(project, task string) (last time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, list := range [][]Card{s.state.board, s.state.archive} {
		for _, c := range list {
			if at := c.answered(project, task); at.After(last) {
				last = at
			}
		}
	}
	return last
}

func (c Card) answered(project, task string) (last time.Time) {
	of := c.Project
	if c.Task != nil {
		of = c.Task.Project
	}
	if !strings.EqualFold(of, project) {
		return last
	}
	if c.Closed != nil && c.Closed.How == Accepted && c.Task != nil && c.Task.ID == task {
		last = c.Closed.At
	}
	for _, n := range c.Notes {
		if kalfa.IsReplyTo(n.First, task) && n.Written.After(last) {
			last = n.Written
		}
	}
	return last
}

func (s *Store) Guide(id string) (Card, error) {
	return s.changeOne(Operator, id, func(st *state) error {
		c, err := st.open(id)
		if err == nil {
			c.unmark()
			c.Freed = true
		}
		return err
	})
}

func (s *Store) Leave(id string) (Card, error) {
	return s.changeOne(Operator, id, func(st *state) error {
		c, err := st.open(id)
		if err != nil {
			return err
		}
		c.unmark()
		c.Task, c.SentBack = nil, nil
		return c.putIn(Inbox, s.clock(), st.machine)
	})
}

func (c Card) own() []int {
	var out []int
	for i, n := range c.Notes {
		if n.First == "" {
			out = append(out, i)
		}
	}
	return out
}

func (c *Card) plainWords() {
	notes := slices.DeleteFunc(slices.Clone(c.Notes), func(n Note) bool { return n.First != "" && n.Text == "" })
	for i := range notes {
		notes[i].First = ""
	}
	c.Notes = notes
}

func setReply(set object) {
	reply, is := set["reply"]
	switch {
	case !is:
	case reply == nil:
		delete(set, "reply")
	default:
		answer := object{}
		copyTo(answer, reply.(object), "is", "text")
		set["reply"] = answer
		delete(set, "mode")
		delete(set, "words")
	}
}

func replyOf(of object) any {
	reply := sub(of, "reply")
	if reply == nil {
		return nil
	}
	out := object{}
	copyTo(out, reply, "is", "task", "text")
	return out
}
