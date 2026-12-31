package ptyhost

import (
	"encoding/json"
	"slices"
	"syscall"

	"github.com/stevetosak/booster/internal/jsonfile"
)

type rawFields map[string]json.RawMessage

var savedSinceGiven = []string{"agent", "name", "first"}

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
	var pid int
	return json.Unmarshal(f["pid"], &pid) == nil && pid > 0 && syscall.Kill(pid, 0) == nil
}

func (f rawFields) goOnAs(now rawFields) error {
	for _, name := range savedSinceGiven {
		if now[name] == nil {
			delete(f, name)
			continue
		}
		f[name] = now[name]
	}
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
