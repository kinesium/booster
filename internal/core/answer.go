package core

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/ownstart"
	"github.com/stevetosak/booster/internal/session"
)

var errNoAnswer = errors.New("an answer has words, and names its question")

type answerRequest struct {
	Text     string              `json:"text"`
	Question agentstate.Question `json:"question"`
}

func (s *Server) handleAnswer(w http.ResponseWriter, r *http.Request) {
	var req answerRequest
	if !decode(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Text) == "" || req.Question.IsNone() {
		s.reply(w, errNoAnswer, nil)
		return
	}
	id := r.PathValue("id")
	delivery, err := s.backend.Prompt(id, session.Prompt{Text: req.Text, Submit: true, WhenIdle: true, KeepOpen: true, Operator: true, Answers: req.Question})
	log.Printf("session %s: the window gives an answer of %d bytes: %+v, %v", id, len(req.Text), delivery, err)
	s.reply(w, err, delivery)
}

func (s *Server) runsAgent(id string) bool {
	info, err := s.session(id)
	return err == nil && info.Status != nil
}

// loneCommand is a command of the agent's program, such as /clear, which takes no
// text below it and gives the agent no word of its sender.
var loneCommand = regexp.MustCompile(`^\s*/[A-Za-z][\w:.-]*\s*$`)

// signatureOf is the line below a prompt that says which session sent it. It has no
// text that an agent can choose, such as a session's name: what stands in a prompt
// may count as the user's word.
func (s *Server) signatureOf(from, text string) string {
	if loneCommand.MatchString(text) {
		return ""
	}
	return "\n\n" + s.senderLine(from)
}

func (s *Server) signatureOfFirst(spec session.Spec) string {
	if cause, ok := s.starts.Cause(spec.Start); ok {
		return "\n\n" + ownLine(cause)
	}
	return s.signatureOf(spec.StartedBy, spec.Prompt)
}

var cardID = regexp.MustCompile(`^[0-9a-f]{8}$`)

func ownLine(c ownstart.Cause) string {
	card := "a card"
	if cardID.MatchString(c.Card) {
		card = "the card " + c.Card
	}
	switch c.Act {
	case ownstart.Readied:
		return "Sent by booster, for " + card + " that the user moved to Ready."
	case ownstart.Marked:
		return "Sent by booster, for " + card + " that the user marked as autonomous."
	}
	return "Sent by booster: the user chose in its window to go on with this work here."
}

func (s *Server) senderLine(from string) string {
	const notTheirs = "not by the user in booster's window"
	info, err := s.session(from)
	switch {
	case from == "" || err != nil:
		return "Sent by a program outside booster's sessions, " + notTheirs + "."
	case info.Status == nil:
		return fmt.Sprintf("Sent by a program in the shell of session %s, %s.", info.ID, notTheirs)
	}
	return fmt.Sprintf("Sent by an agent, %s: %s.", notTheirs, whoIs(s.feed.Named([]session.Info{info})[0]))
}

func whoIs(s session.Info) string {
	if s.IsConversation() {
		return "the talk of session " + s.ID
	}
	if s.KalfaAgent == "" {
		return "session " + s.ID
	}
	role := s.KalfaRole
	if role == kalfa.RoleMain || role == kalfa.RoleRequest {
		role += " session"
	}
	return strings.Join(strings.Fields(fmt.Sprintf("%s %s of %s, session %s", role, s.ShortID, s.KalfaAgent, s.ID)), " ")
}
