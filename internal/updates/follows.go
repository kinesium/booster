package updates

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/stevetosak/booster/internal/jsonfile"
)

// Follows is which versions come to a machine.
type Follows string

const (
	Releases Follows = "release" // the releases, for everybody
	Dev      Follows = "dev"     // each good commit of develop, built on the machine
)

// ParseFollows reads one of the two.
func ParseFollows(text string) (Follows, error) {
	switch f := Follows(text); f {
	case Releases, Dev:
		return f, nil
	}
	return "", fmt.Errorf("a machine follows %s or %s, and not %q", Dev, Releases, text)
}

// followsFile has a file of its own in the state folder. The settings are no place for it:
// they can go from machine to machine, and an older booster uses none of them when one
// has a key that it does not know, which would close the way back to a release.
type followsFile struct {
	Follows Follows `json:"follows"`
}

func followsIn(state string) string { return filepath.Join(state, "follows.json") }

// ReadFollows is what the machine follows: the releases, unless the Operator said other.
func ReadFollows(state string) Follows {
	var f followsFile
	ok, err := jsonfile.Read(followsIn(state), &f)
	if err == nil && ok {
		f.Follows, err = ParseFollows(string(f.Follows))
	}
	if err != nil {
		log.Printf("what this machine follows: %v; so it follows the releases", err)
	}
	if err != nil || !ok {
		return Releases
	}
	return f.Follows
}

// SetFollows keeps what the machine follows from now on.
func SetFollows(state string, f Follows) error {
	return jsonfile.Write(followsIn(state), followsFile{f})
}
