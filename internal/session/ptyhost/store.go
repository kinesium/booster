package ptyhost

import (
	"fmt"
	"log"
	"maps"
	"slices"
	"time"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/jsonfile"
	"github.com/stevetosak/booster/internal/session"
)

// stateForm is the form of the session list.
var stateForm = jsonfile.Form{Reads: 1, Writes: 1}

// stateFile is the session list the host keeps for the next core.
type stateFile struct {
	Version  int      `json:"version"`
	Sessions []record `json:"sessions"`
	// Limits are the account's, since the resumed agents know them only after
	// their next answer.
	Limits *agentwork.Limits `json:"limits,omitempty"`
}

// record is what the host keeps of a session to start it again after a
// core restart.
type record struct {
	ID    string       `json:"id"`
	Kind  session.Kind `json:"kind"`
	Dir   string       `json:"dir"`
	Agent string       `json:"agent,omitempty"`
	Name  string       `json:"name,omitempty"`
	// WorkName and Brief are the last ones, so a restart changes neither.
	WorkName  string         `json:"workName,omitempty"`
	WorkTitle string         `json:"workTitle,omitempty"`
	Brief     *session.Brief `json:"brief,omitempty"`
	Size      session.Size   `json:"size"`
	Started   time.Time      `json:"started"`
	// The kalfa Agent and role, so a restored session keeps them.
	KalfaAgent string `json:"kalfaAgent,omitempty"`
	KalfaRole  string `json:"kalfaRole,omitempty"`
	KalfaPlace string `json:"kalfaPlace,omitempty"`
	StartedBy  string `json:"startedBy,omitempty"`
	// First is the first prompt of a tab of the Desk or a thread until its agent takes it. Until
	// then there is no talk to resume.
	First string `json:"first,omitempty"`
	// Signature is the line below First (session.Spec).
	Signature string `json:"signature,omitempty"`
	// Asleep is since when a conversation sleeps. A booster from before it starts
	// the program again.
	Asleep time.Time `json:"asleep,omitzero"`
	// Work is the agent's, of the conversation that the next core resumes.
	Work *agentwork.Saved `json:"work,omitempty"`
	// Prompts wait for the agent's next turn; the resumed agent gets them.
	Prompts []savedPrompt `json:"prompts,omitempty"`
	// Question is what the agent's last text or its open dialog asks, which
	// stays open.
	Question agentstate.Question `json:"question,omitzero"`
	// Temporary is the Spec's.
	Temporary bool `json:"temporary,omitempty"`
	Tab       int  `json:"tab,omitempty"`
	Desk      bool `json:"desk,omitempty"`
}

type savedPrompt struct {
	Text     string `json:"text"`
	Submit   bool   `json:"submit"`
	Key      string `json:"key,omitempty"`
	Operator bool   `json:"operator,omitempty"`

	Answers agentstate.Question `json:"answers,omitzero"`
	Words   bool                `json:"words,omitempty"`
}

func recordOf(i session.Info) record {
	var asleep time.Time
	if i.IsAsleep() {
		asleep = i.Stopped.At
	}
	return record{Asleep: asleep, KalfaPlace: i.KalfaPlace, ID: i.ID, Kind: i.Kind, Dir: i.Dir, Agent: i.Agent, Name: i.Name, WorkName: i.WorkName, WorkTitle: i.WorkTitle, Brief: i.Brief, Size: i.Size, Started: i.Started, KalfaAgent: i.KalfaAgent, KalfaRole: i.KalfaRole, StartedBy: i.StartedBy, Temporary: i.Temporary, Tab: i.Tab, Desk: i.Desk}
}

func (r record) info() session.Info {
	return session.Info{
		KalfaPlace: r.KalfaPlace,
		ID:         r.ID,
		Kind:       r.Kind,
		Dir:        r.Dir,
		Agent:      r.Agent,
		Name:       r.Name,
		WorkName:   r.WorkName,
		WorkTitle:  r.WorkTitle,
		Brief:      r.Brief,
		Size:       r.Size,
		Started:    r.Started,
		KalfaAgent: r.KalfaAgent,
		KalfaRole:  r.KalfaRole,
		StartedBy:  r.StartedBy,
		Temporary:  r.Temporary,
		Tab:        r.Tab,
		Desk:       r.Desk,
	}
}

// save writes the live sessions and the due threads to the state file. While
// the host shuts down the file keeps the list as it was, for the next core.
func (h *Host) save() {
	if h.opts.StateFile == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopping {
		return
	}
	list := slices.AppendSeq(make([]record, 0, len(h.sessions)+len(h.due)), maps.Values(h.due))
	for _, s := range h.sessions {
		list = append(list, s.record())
	}
	slices.SortFunc(list, func(a, b record) int { return a.Started.Compare(b.Started) })
	if err := jsonfile.Write(h.opts.StateFile, stateFile{Version: stateForm.Writes, Sessions: list, Limits: h.limits.At(time.Now())}); err != nil {
		log.Printf("save the session list: %v", err)
	}
}

// load reads what the last core left; nothing when there is no file. A list that
// cannot be read is set aside.
func (h *Host) load() (stateFile, error) {
	if h.opts.StateFile == "" {
		return stateFile{}, nil
	}
	var f stateFile
	ok, err := jsonfile.Read(h.opts.StateFile, &f)
	if err == nil && !ok {
		return f, nil
	}
	form := stateForm.Check(h.opts.StateFile, f.Version)
	if err == nil && form == nil {
		return f, nil
	}
	// A newer list can have a field of a type that does not fit here; its version
	// then says more than that fault.
	if err == nil || f.Version > stateForm.Reads {
		err = form
	}
	return stateFile{}, h.setAside(err)
}

// setAside keeps the session list, which cannot be read, from the next save: its
// ids are the only way back to the conversations. A list that cannot be moved
// stays where it is, and this host saves none. It returns why with where the list
// is.
func (h *Host) setAside(why error) error {
	aside, err := jsonfile.SetAside(h.opts.StateFile)
	if err != nil {
		h.opts.StateFile = ""
		why = fmt.Errorf("%w; the list stays there, and no session of now is saved: %w", why, err)
	} else {
		why = fmt.Errorf("%w; the list is kept as %s", why, aside)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.notRestored = why.Error()
	return why
}

// NotRestored says why Restore started no session of the last core, and where
// their list is; "" when it could read the list.
func (h *Host) NotRestored() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.notRestored
}

// CanRead says whether this booster can read the session list that another one keeps
// in Options.StateFile.
func CanRead(path string) error {
	var f stateFile
	return stateForm.CanRead(path, &f, &f.Version)
}
