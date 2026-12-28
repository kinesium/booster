package jsonfile

import "testing"

func TestAFormAndEachOlderOneAreRead(t *testing.T) {
	f := Form{Reads: 3, Writes: 2}
	for form, ok := range map[int]bool{-1: false, 0: false, 1: true, 2: true, 3: true, 4: false} {
		if err := f.Check("list.json", form); (err == nil) != ok {
			t.Errorf("the form %d: %v", form, err)
		}
	}
}
