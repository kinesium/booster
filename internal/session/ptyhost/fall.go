package ptyhost

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
)

type rawFields map[string]json.RawMessage

var (
	savedSinceGiven = []string{"agent", "name", "first"}
	knownOfAgent    = []string{"agentState", "tools", "tasks"}
)

func UpToDate(given json.RawMessage, savedList string) (json.RawMessage, error) {
	var list struct {
		Version  int         `json:"version"`
		Sessions []rawFields `json:"sessions"`
	}
	if ok, err := jsonfile.Read(savedList, &list); err != nil || !ok {
		return given, err
	}
	if err := stateForm.Check(savedList, list.Version); err != nil {
		return given, err
	}
	saved := map[string]rawFields{}
	for _, s := range list.Sessions {
		saved[string(s["id"])] = s
	}
	var host rawFields
	if err := json.Unmarshal(given, &host); err != nil {
		return given, err
	}
	sessions, err := host.list("sessions")
	if err != nil {
		return given, err
	}
	due, err := host.list("due")
	if err != nil {
		return given, err
	}
	sessions = slices.DeleteFunc(sessions, func(s rawFields) bool { return saved[string(s["id"])] == nil && !s.programRuns() })
	due = slices.DeleteFunc(due, func(s rawFields) bool { return saved[string(s["id"])] == nil })
	for _, s := range sessions {
		if now := saved[string(s["id"])]; now != nil {
			if err := s.goOnAs(now); err != nil {
				return given, err
			}
		}
	}
	if err := host.set("sessions", sessions); err != nil {
		return given, err
	}
	if err := host.set("due", due); err != nil {
		return given, err
	}
	b, err := json.Marshal(host)
	if err != nil {
		return given, err
	}
	return b, nil
}

func (h *Host) WithAgentsNow(given json.RawMessage, limit time.Duration) (json.RawMessage, error) {
	agents, inTime := h.agentsNow(limit)
	var host rawFields
	if err := json.Unmarshal(given, &host); err != nil {
		return given, err
	}
	sessions, err := host.list("sessions")
	if err != nil {
		return given, err
	}
	for _, s := range sessions {
		if now, known := agents[string(s["id"])]; known && s.programIs(now.PID) {
			if err := s.does(now); err != nil {
				return given, err
			}
		}
	}
	if err := host.set("sessions", sessions); err != nil {
		return given, err
	}
	b, err := json.Marshal(host)
	if err != nil {
		return given, err
	}
	if !inTime {
		return b, fmt.Errorf("not each session said within %v what its agent does", limit)
	}
	return b, nil
}

func (h *Host) agentsNow(limit time.Duration) (agents map[string]heldAgent, inTime bool) {
	var mu sync.Mutex
	said := map[string]heldAgent{}
	inTime = within(limit, func() {
		var all sync.WaitGroup
		for _, s := range h.all() {
			if s.agent == nil {
				continue
			}
			all.Go(func() {
				now := s.agentNow()
				mu.Lock()
				defer mu.Unlock()
				said[strconv.Quote(s.info.ID)] = now
			})
		}
		all.Wait()
	})
	mu.Lock()
	defer mu.Unlock()
	return maps.Clone(said), inTime
}

func (f rawFields) list(name string) (all []rawFields, err error) {
	if f[name] != nil {
		err = json.Unmarshal(f[name], &all)
	}
	return all, err
}

func (f rawFields) set(name string, all []rawFields) error {
	if len(all) == 0 {
		delete(f, name)
		return nil
	}
	b, err := json.Marshal(all)
	f[name] = b
	return err
}

func (f rawFields) programRuns() bool {
	pid := f.pid()
	return pid > 0 && syscall.Kill(pid, 0) == nil
}

func (f rawFields) programIs(pid int) bool { return pid > 0 && f.pid() == pid }

func (f rawFields) pid() (pid int) {
	if json.Unmarshal(f["pid"], &pid) != nil {
		return 0
	}
	return pid
}

func (f rawFields) does(now heldAgent) error {
	b, err := json.Marshal(now)
	if err != nil {
		return err
	}
	var fields rawFields
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	f.takes(knownOfAgent, fields)
	return nil
}

func (f rawFields) takes(names []string, now rawFields) {
	for _, name := range names {
		if now[name] == nil {
			delete(f, name)
			continue
		}
		f[name] = now[name]
	}
}

func (f rawFields) goOnAs(now rawFields) error {
	f.takes(savedSinceGiven, now)
	line, err := now.list("prompts")
	if err != nil {
		return err
	}
	before, err := f.list("line")
	if err != nil {
		return err
	}
	closes := slices.DeleteFunc(before, func(p rawFields) bool { return p["close"] == nil })
	return f.set("line", append(line, closes...))
}
