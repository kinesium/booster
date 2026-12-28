package versions

import (
	"runtime/debug"
	"testing"
)

func TestANumberIsReadAsItIsWritten(t *testing.T) {
	if n, err := ParseNumber("1.20.3"); err != nil || n != (Number{1, 20, 3}) {
		t.Errorf("1.20.3 is %v, %v", n, err)
	}
	for _, text := range []string{"", "1.2", "1.2.3.4", "1.2.3-rc1", "v1.2.3", "01.2.3", "1.2.-3", " 1.2.3", "1.2.3\n"} {
		if n, err := ParseNumber(text); err == nil {
			t.Errorf("%q is read as %v", text, n)
		}
	}
}

func TestNumbersAreInOrder(t *testing.T) {
	up := []Number{{0, 1, 0}, {0, 1, 9}, {0, 1, 10}, {0, 2, 0}, {0, 10, 0}, {1, 0, 0}}
	for i, a := range up {
		for j, b := range up {
			if got := a.Compare(b); got < 0 != (i < j) || got > 0 != (i > j) {
				t.Errorf("%v against %v is %d", a, b, got)
			}
		}
	}
}

func TestABuildIsBeforeANewerRelease(t *testing.T) {
	for number, want := range map[string]bool{"": true, "0.9.9": true, "0.10.0": false, "0.10.1": false, "1.0.0": false} {
		if got := (Build{Number: number}).Before(Number{0, 10, 0}); got != want {
			t.Errorf("%q before 0.10.0 is %v", number, got)
		}
	}
}

func TestABuildSaysWhatItIs(t *testing.T) {
	const commit = "60022a6d0c5b0b7a9d9b2f4b7c3a1e5f60718293"
	settings := func(changed string) *debug.BuildInfo {
		return &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: commit}, {Key: "vcs.modified", Value: changed}}}
	}
	release := buildOf(settings("false"))
	release.Number = "0.1.2"
	for want, b := range map[string]Build{
		"0.1.2 of commit 60022a6d0c5b":                     release,
		"local build of commit 60022a6d0c5b":               buildOf(settings("false")),
		"local build of commit 60022a6d0c5b, with changes": buildOf(settings("true")),
		"local build": buildOf(nil),
	} {
		if got := b.String(); got != want {
			t.Errorf("%+v says %q, want %q", b, got, want)
		}
	}
}
