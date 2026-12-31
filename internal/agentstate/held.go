package agentstate

import "time"

// Held is all that a Tracker knows, for the core that takes the place of this
// one while the agent's program runs on: no report comes twice, so what is lost
// here stays unknown.
type Held struct {
	Launched   time.Time `json:"launched"`
	Heard      bool      `json:"heard,omitempty"`
	Glyph      string    `json:"glyph,omitempty"`
	Program    string    `json:"program,omitempty"`
	Asking     string    `json:"asking,omitempty"` // what a blocked program asks
	Turn       bool      `json:"turn,omitempty"`
	TurnAt     time.Time `json:"turnAt,omitzero"`
	Asks       int       `json:"asks,omitempty"`
	Detail     string    `json:"detail,omitempty"`
	Background int       `json:"background,omitempty"`
	Wakeups    int       `json:"wakeups,omitempty"`
	Planned    int       `json:"planned,omitempty"`
	Down       string    `json:"down,omitempty"`
	Status     Status    `json:"status"`
	Begun      uint64    `json:"begun,omitempty"`
	Last       time.Time `json:"last"`
	Question   Question  `json:"question,omitzero"`
	Settled    bool      `json:"settled,omitempty"`
	Dialog     Question  `json:"dialog,omitzero"`
	Programs   int       `json:"programs,omitempty"`
	Ended      int       `json:"ended,omitempty"`
	Typed      int       `json:"typed,omitempty"`
	TypedAt    time.Time `json:"typedAt,omitzero"`
}

// Held gives what the Tracker knows.
func (t *Tracker) Held() Held {
	t.mu.Lock()
	defer t.mu.Unlock()
	return Held{
		Launched: t.launched, Heard: t.heard, Glyph: string(t.glyph),
		Program: string(t.program.state), Asking: t.program.detail,
		Turn: t.turn, TurnAt: t.turnAt, Asks: t.asks, Detail: t.detail,
		Background: t.background, Wakeups: t.wakeups, Planned: t.planned, Down: t.down,
		Status: t.status, Begun: t.begun, Last: t.last,
		Question: t.question, Settled: t.settled, Dialog: t.dialog,
		Programs: t.programs, Ended: t.ended, Typed: t.typed, TypedAt: t.typedAt,
	}
}

// GoOn makes a new Tracker know what the one before it knew.
func (t *Tracker) GoOn(h Held) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.launched, t.heard, t.glyph = h.Launched, h.Heard, glyph(h.Glyph)
	t.program = programStatus{state: programState(h.Program), detail: h.Asking}
	t.turn, t.turnAt, t.asks, t.detail = h.Turn, h.TurnAt, h.Asks, h.Detail
	t.background, t.wakeups, t.planned, t.down = h.Background, h.Wakeups, h.Planned, h.Down
	t.status, t.begun, t.last = h.Status, h.Begun, h.Last
	t.question, t.settled, t.dialog = h.Question, h.Settled, h.Dialog
	t.programs, t.ended, t.typed, t.typedAt = h.Programs, h.Ended, h.Typed, h.TypedAt
	t.update()
}
