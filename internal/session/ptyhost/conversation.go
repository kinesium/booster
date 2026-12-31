package ptyhost

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/session"
)

const sleepNotice = "\r\n\x1b[0m\x1b[2mbooster: this %s sleeps. A prompt or Enter wakes it.\x1b[0m\r\n"

var whyAwake = map[session.WaitReason]string{
	session.WaitTurn:       "its agent works",
	session.WaitQuestion:   "its agent asks a question",
	session.WaitDraft:      "text that is not sent stands in its input",
	session.WaitPanel:      "a menu or another panel is open in it",
	session.WaitQuiet:      "it did something a moment ago",
	session.WaitQueue:      "a prompt or a close waits in it",
	session.WaitBackground: "background tasks run in it",
	session.WaitWakeup:     "its agent planned to wake itself",
}

func (s *ptySession) isAsleep() bool {
	stopped := s.stopped.Load()
	return stopped != nil && stopped.Asleep
}

func (h *Host) conversationFolder(spec session.Spec) (string, error) {
	switch {
	case spec.Dir != "":
		return "", fmt.Errorf("%w: it gets a folder of its own and takes no other one", session.ErrBadConversation)
	case strings.TrimSpace(spec.Prompt) == "":
		return "", fmt.Errorf("%w: it begins with a first prompt", session.ErrBadConversation)
	case h.opts.ConversationFolder == nil:
		return "", fmt.Errorf("%w: there is no place for its folder", session.ErrBadConversation)
	}
	return h.opts.ConversationFolder(spec.Prompt)
}

func (h *Host) Sleep(id string) error {
	return h.on(id, func(s *ptySession) error {
		if !s.info.IsConversation() && !s.info.IsThread() {
			return fmt.Errorf("%w: only a conversation or a thread sleeps, and session %s is neither", session.ErrBadConversation, id)
		}
		return h.layToSleep(s)
	})
}

func (h *Host) layToSleep(s *ptySession) error {
	s.delivery.typing.Lock()
	defer s.delivery.typing.Unlock()
	if err := s.delivery.takes(); err != nil {
		return err
	}
	if s.isAsleep() {
		return nil
	}
	if err := s.mayFallAsleep(time.Now()); err != nil {
		return err
	}
	if s.down.Load() {
		h.fallAsleep(s)
		return nil
	}
	return s.endToSleep()
}

func (s *ptySession) mayFallAsleep(now time.Time) error {
	holds := s.holdsRestart(now)
	if holds == "" && s.queued() > 0 {
		holds = session.WaitQueue
	}
	switch {
	case holds != "":
		return fmt.Errorf("%w: %s", session.ErrAwake, whyAwake[holds])
	case !s.talks.Load():
		return fmt.Errorf("%w: it has had no prompt yet, so there is no talk to go on with", session.ErrAwake)
	case s.hasEnded() && !s.down.Load():
		return fmt.Errorf("%w: its program ends now", session.ErrAwake)
	}
	return nil
}

func (s *ptySession) endToSleep() error {
	s.sleeps.Store(true)
	if err := s.end(); err != nil {
		s.sleeps.Store(false)
		return err
	}
	select {
	case <-s.left:
	case <-time.After(3 * time.Second):
	}
	if !s.isAsleep() {
		return errors.New("its program does not end")
	}
	return nil
}

func (h *Host) fallAsleep(s *ptySession) {
	log.Printf("session %s: it sleeps", s.info.ID)
	s.rests(time.Now())
	h.save()
	h.opts.OnChange()
}

func (s *ptySession) rests(since time.Time) {
	what := "session"
	switch {
	case s.info.IsConversation():
		what = "conversation"
	case s.info.IsThread():
		what = "thread"
	}
	s.mu.Lock()
	s.scr.write(fmt.Appendf(nil, sleepNotice, what))
	s.mu.Unlock()
	s.wanted.Store(nil)
	s.again.Store(false)
	s.stopped.Store(&session.Stop{At: since, Asleep: true})
	s.down.Store(true)
	s.agent.Rests()
}

func (h *Host) deliver(s *ptySession, p session.Prompt) (session.Delivery, error) {
	s.delivery.typing.Lock()
	defer s.delivery.typing.Unlock()
	if err := s.delivery.takes(); err != nil {
		return session.Delivery{}, err
	}
	if !p.Answers.IsNone() && !s.stillAsks(p.Answers) {
		return session.Delivery{}, session.ErrOtherQuestion
	}
	if s.isAsleep() || s.down.Load() && s.info.IsConversation() {
		return h.wake(s, p)
	}
	return s.deliver(p)
}

func (h *Host) wake(s *ptySession, p session.Prompt) (session.Delivery, error) {
	line := s.delivery.line()
	switch {
	case p.IfReady:
		return session.Delivery{NotReady: session.WaitAsleep}, nil
	case !p.WhenIdle && p.Key == "":
		return session.Delivery{}, fmt.Errorf("%w: its program does not run, and a prompt for its next turn starts it", session.ErrNoInput)
	case len(line) >= maxWaiting:
		return session.Delivery{}, session.ErrQueueFull
	}
	s.again.Store(true)
	if err := h.replace(s, true, append(line, waitingOf(p))); err != nil {
		s.again.Store(false)
		return session.Delivery{}, fmt.Errorf("the session does not wake: %w", err)
	}
	log.Printf("session %s: a prompt wakes it", s.info.ID)
	return session.Delivery{Queued: true}, nil
}

func (h *Host) staysAsleep(r record) bool {
	return !r.Asleep.IsZero() && len(r.Prompts) == 0 && h.opts.Programs[r.Kind].hasSession()
}

func (h *Host) layDown(r record) session.Info {
	s := h.newSession(r, h.opts.Programs[r.Kind], true)
	s.work = agentwork.NewLog(r.Work)
	s.agent.SetQuestion(r.Question)
	s.talks.Store(true)
	s.ended = true
	close(s.done)
	close(s.left)
	s.rests(r.Asleep)
	h.serve(s)
	return s.snapshotInfo()
}
