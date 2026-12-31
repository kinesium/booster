package ownstart

import "testing"

func TestAKeyHoldsAsLongAsItsRun(t *testing.T) {
	s := New()
	card, endCard := s.Begin(Cause{Act: Readied, Card: "5876ef58"})
	away, endAway := s.Begin(Cause{Act: Continued})
	if card == away || card == "" {
		t.Fatalf("two runs have the keys %q and %q", card, away)
	}
	if got, ok := s.Cause(card); !ok || got != (Cause{Act: Readied, Card: "5876ef58"}) {
		t.Errorf("the card's: %+v, %v", got, ok)
	}
	endCard()
	for what, key := range map[string]string{"one whose run ended": card, "none": "", "a made-up one": "ready"} {
		if got, ok := s.Cause(key); ok {
			t.Errorf("%s: %+v", what, got)
		}
	}
	if got, ok := s.Cause(away); !ok || got.Act != Continued {
		t.Errorf("the other run's: %+v, %v", got, ok)
	}
	endAway()
}
