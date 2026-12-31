package cards

import (
	"slices"
	"testing"

	"github.com/stevetosak/booster/internal/kalfa"
)

func TestTheProjectsOfTheNotesThatAChangeIsOf(t *testing.T) {
	w := where{Layout: Layout{Homes: []Home{
		{Project: "pier", Key: "o/harbor"}, {Project: "coins", Key: "o/ledger"},
		{Project: "left", Key: "o/twin"}, {Project: "right", Key: "o/twin"},
	}}}
	note := func(key string, mode any, task, block object) kalfa.Note {
		return kalfa.Note{NotePlace: kalfa.NotePlace{Layer: kalfa.LayerProject, Key: key}, Fields: kalfa.Fields{"mode": mode, "task": task, "booster": block}}
	}
	marked := object{"is": kalfa.ModeAutonomous}
	d := disk{kalfa: inKalfa{notes: map[string]kalfa.Note{
		"own":       note("o/harbor", marked, object{"id": "paint"}, nil),
		"again":     note("o/harbor", marked, object{"id": "scrape"}, nil),
		"linked":    note("o/harbor", marked, object{"id": "paint", "key": "o/ledger"}, nil),
		"twin":      note("o/twin", marked, object{"id": "paint"}, object{"project": "right"}),
		"to-twin":   note("o/harbor", marked, object{"id": "paint", "key": "o/twin"}, object{"taskProject": "left"}),
		"elsewhere": note("o/far", marked, object{"id": "paint"}, nil),
		"guided":    note("o/ledger", nil, object{"id": "paint"}, nil),
		"idle":      note("o/ledger", marked, nil, nil),
	}}}
	for _, one := range []struct {
		of, want []string
	}{
		{[]string{"own"}, []string{"pier"}},
		{[]string{"own", "again", "guided", "idle", "gone"}, []string{"pier"}},
		{[]string{"linked"}, []string{"coins"}},
		{[]string{"own", "linked"}, []string{"pier", "coins"}},
		{[]string{"twin"}, []string{"right"}},
		{[]string{"to-twin"}, []string{"left"}},
		{[]string{"elsewhere"}, []string{"o/far"}},
		{[]string{"guided"}, nil},
	} {
		var doc []kalfa.Change
		for _, name := range one.of {
			doc = append(doc, kalfa.Change{"change": name})
		}
		if got := d.markedIn(doc, w); !slices.Equal(got, one.want) {
			t.Errorf("a change of %q is of the Projects %q, want %q", one.of, got, one.want)
		}
	}
}
