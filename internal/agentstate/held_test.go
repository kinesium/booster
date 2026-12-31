package agentstate

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

// TestGoOnKnowsAll sets every field of a Tracker that is no part of how it was
// made, so that a new field has to be given on too.
func TestGoOnKnowsAll(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	question := Question{Text: "Which one?", Asked: now.Add(-time.Hour)}
	before := newTracker(Titles, nil, func() time.Time { return now })
	before.launched, before.heard, before.glyph = now.Add(-2*time.Hour), true, still
	before.program = programStatus{state: programBlocked, detail: "a permission"}
	before.turn, before.turnAt, before.asks, before.detail = true, now.Add(-2*time.Minute), 2, "Bash"
	before.background, before.wakeups, before.planned, before.down = 3, 4, 5, "it ended"
	before.begun, before.last = 5, now.Add(-time.Minute)
	before.question, before.settled, before.dialog = question, true, Question{Text: "Go on?", Asked: now}
	before.programs, before.ended, before.typed, before.typedAt = 3, 1, 6, now.Add(-time.Second)
	before.status = Status{State: Waiting, Since: now.Add(-30 * time.Minute), Detail: "it ended"}
	before.update()

	made := map[string]bool{"source": true, "onChange": true, "now": true, "mu": true}
	fields := reflect.TypeFor[Tracker]()
	for i := range fields.NumField() {
		if name := fields.Field(i).Name; !made[name] && reflect.ValueOf(before).Elem().Field(i).IsZero() {
			t.Errorf("the test gives %s no value", name)
		}
	}

	b, err := json.Marshal(before.Held())
	if err != nil {
		t.Fatal(err)
	}
	var held Held
	if err := json.Unmarshal(b, &held); err != nil {
		t.Fatal(err)
	}
	after := newTracker(Titles, nil, func() time.Time { return now })
	after.GoOn(held)
	before.onChange, before.now, after.now = nil, nil, nil
	if !reflect.DeepEqual(before, after) {
		t.Errorf("before %+v\nafter  %+v", before, after)
	}
}
