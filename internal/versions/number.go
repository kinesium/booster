package versions

import (
	"cmp"
	"fmt"
	"runtime/debug"
)

// Number is the number of a release, major.minor.patch.
type Number struct{ Major, Minor, Patch int }

// ParseNumber reads a number as String writes it.
func ParseNumber(text string) (Number, error) {
	var n Number
	if _, err := fmt.Sscanf(text, "%d.%d.%d", &n.Major, &n.Minor, &n.Patch); err != nil || n.String() != text || min(n.Major, n.Minor, n.Patch) < 0 {
		return Number{}, fmt.Errorf("%q is no number of a release, as 1.2.3", text)
	}
	return n, nil
}

func (n Number) String() string { return fmt.Sprintf("%d.%d.%d", n.Major, n.Minor, n.Patch) }

// Compare is below zero when n came before other, and above it when n came after.
func (n Number) Compare(other Number) int {
	return cmp.Or(cmp.Compare(n.Major, other.Major), cmp.Compare(n.Minor, other.Minor), cmp.Compare(n.Patch, other.Patch))
}

// number is set by the pipeline that makes a release, with -ldflags -X. A local
// build has none.
var number string

// Build says which version a program is.
type Build struct {
	Number  string // the release's number; "" for a local build
	Commit  string // "" when the build does not say
	Changed bool   // it was built with changes that are in no commit
}

// Self is the version of the program that asks.
func Self() Build {
	info, _ := debug.ReadBuildInfo()
	b := buildOf(info)
	b.Number = number
	return b
}

// Before says whether that release is newer. Every release is, to a local build,
// which has no number to compare.
func (b Build) Before(release Number) bool {
	own, err := ParseNumber(b.Number)
	return err != nil || own.Compare(release) < 0
}

func buildOf(info *debug.BuildInfo) Build {
	var b Build
	if info == nil {
		return b
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			b.Commit = s.Value
		case "vcs.modified":
			b.Changed = s.Value == "true"
		}
	}
	return b
}

func (b Build) String() string {
	text := cmp.Or(b.Number, "local build")
	if b.Commit != "" {
		text += " of commit " + b.Commit[:min(len(b.Commit), 12)]
	}
	if b.Changed {
		text += ", with changes"
	}
	return text
}
