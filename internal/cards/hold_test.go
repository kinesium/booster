package cards

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/stevetosak/booster/internal/jsonfile"
)

func fieldsIn(t *testing.T, path string) map[string]json.RawMessage {
	t.Helper()
	fields := map[string]json.RawMessage{}
	if _, err := jsonfile.Read(path, &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}

func writeFields(t *testing.T, path string, fields map[string]json.RawMessage) {
	t.Helper()
	if err := jsonfile.Write(path, fields); err != nil {
		t.Fatal(err)
	}
}

func startsWrittenBy050(t *testing.T, s *Store) {
	t.Helper()
	path := s.disk.path(startsName)
	fields := fieldsIn(t, path)
	maps.DeleteFunc(fields, func(name string, _ json.RawMessage) bool {
		return !slices.Contains([]string{"given", "waits", "from"}, name)
	})
	writeFields(t, path, fields)
}

func holdsMovedToTheOldPlace(t *testing.T, s *Store) {
	t.Helper()
	starts, holds := s.disk.path(startsName), s.disk.path(holdsName)
	fields := fieldsIn(t, starts)
	maps.Copy(fields, fieldsIn(t, holds))
	writeFields(t, starts, fields)
	if err := os.Remove(holds); err != nil {
		t.Fatal(err)
	}
}

func pausedStore(t *testing.T) (s *Store, held Card, holds holdsFile) {
	t.Helper()
	s, _ = newStore(t)
	now, atWork := ready(t, s, "open the gate"), add(t, s, "paint the gate")
	held = ready(t, s, "coil the rope")
	must(t)(s.Link(atWork.ID, Links{Task: &Task{Project: "harbor", ID: "paint"}}))
	if err := s.changeHere(func(st *state) error { put(&st.starts.Counted, atWork.ID, true); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := s.Pause(true); err != nil {
		t.Fatal(err)
	}
	must(t)(s.StartNow(now.ID))
	holds = holdsOf(s)
	if holds.Paused == nil || len(holds.Now) != 1 || len(holds.Counted) != 1 || len(holds.Ties) != 1 {
		t.Fatalf("what holds the starts: %+v", holds)
	}
	return s, held, holds
}

func holdsOf(s *Store) holdsFile {
	_, starts := s.Board()
	return holdsFile{Paused: starts.Paused, Now: starts.Now, Counted: starts.Counted, Ties: starts.Ties}
}

func sameHolds(t *testing.T, when string, s *Store, want holdsFile) {
	t.Helper()
	if got, want := jsonOf(t, holdsOf(s)), jsonOf(t, want); got != want {
		t.Errorf("%s: %s, want %s", when, got, want)
	}
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWhatHoldsTheStartsOutlivesTheWayBack(t *testing.T) {
	s, held, holds := pausedStore(t)
	startsWrittenBy050(t, s)
	s = again(t, s)
	sameHolds(t, "after the way forward", s, holds)
	if _, err := s.Give(held.ID, *held.Approved, Session{ID: "m1"}); !errors.Is(err, ErrNotReady) {
		t.Errorf("a card of Ready starts in the pause: %v", err)
	}
}

func TestWhatHoldsTheStartsLeavesItsOldPlaceOnce(t *testing.T) {
	s, _, holds := pausedStore(t)
	holdsMovedToTheOldPlace(t, s)
	s = again(t, s)
	sameHolds(t, "from the old place", s, holds)
	if err := s.Pause(false); err != nil {
		t.Fatal(err)
	}
	if s = again(t, s); s.PausedSince() != nil {
		t.Error("the pause of the old place is back after Go on")
	}

	s, _, holds = pausedStore(t)
	holdsMovedToTheOldPlace(t, s)
	s = again(t, s)
	startsWrittenBy050(t, s)
	sameHolds(t, "from the old place, then the way back", again(t, s), holds)
}

func TestAFailedWriteOfOneFileKeepsTheOther(t *testing.T) {
	s, _ := newStore(t)
	c, other := ready(t, s, "open the gate"), ready(t, s, "paint the gate")
	must(t)(s.Wait(c.ID, other.ID, "r"))
	failAfter(s, 1)
	if _, err := s.StartNow(c.ID); !errors.Is(err, errStopped) {
		t.Fatalf("StartNow with a full disk: %v", err)
	}
	_, shown := s.Board()
	s = again(t, s)
	if _, starts := s.Board(); jsonOf(t, starts) != jsonOf(t, shown) || starts.Waits[c.ID].For != other.ID {
		t.Errorf("the next core has %s, this one had %s", jsonOf(t, starts), jsonOf(t, shown))
	}
	must(t)(s.StartNow(c.ID))
	if _, starts := s.Board(); len(starts.Waits) != 0 || !starts.StartsNow(c) {
		t.Errorf("a second Start now: %+v", starts)
	}
}
