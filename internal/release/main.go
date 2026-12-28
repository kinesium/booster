// Command release says which number the next release of booster has. The entry on
// top of CHANGELOG.md gives the major and the minor, which a change raises on
// purpose, and the tags of the releases give the patch, which goes up by itself. The
// pipeline runs it (.github/workflows/release.yml).
//
//	git tag | go run ./internal/release          # the number
//	git tag | go run ./internal/release -notes   # what is new in it, in the entry's words
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/stevetosak/booster/internal/versions"
)

func main() {
	log.SetFlags(0)
	notes := flag.Bool("notes", false, "print what is new instead of the number; nothing for a patch")
	changelog := flag.String("changelog", "CHANGELOG.md", "the file with the entries")
	flag.Parse()
	tags, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	text, err := os.ReadFile(*changelog)
	if err != nil {
		log.Fatal(err)
	}
	next, words, err := nextRelease(string(text), strings.Fields(string(tags)))
	if err != nil {
		log.Fatal(err)
	}
	if !*notes {
		fmt.Println(next)
	} else if next.Patch == 0 {
		fmt.Println(words)
	}
}

// heading begins an entry, as "## 0.2".
var heading = regexp.MustCompile(`(?m)^## (.*)$`)

// nextRelease is the number of the next release, and the words of its entry.
func nextRelease(changelog string, tags []string) (next versions.Number, words string, err error) {
	entries := heading.FindAllStringSubmatchIndex(changelog, 2)
	if len(entries) == 0 {
		return next, "", errors.New("the changelog has no entry, as ## 0.1")
	}
	top := changelog[entries[0][2]:entries[0][3]]
	if next, err = versions.ParseNumber(top + ".0"); err != nil {
		return next, "", fmt.Errorf("the entry on top of the changelog is %q, not a major and a minor, as 0.1", top)
	}
	end := len(changelog)
	if len(entries) > 1 {
		end = entries[1][0]
	}
	if words = strings.TrimSpace(changelog[entries[0][1]:end]); words == "" {
		return next, "", fmt.Errorf("the entry %s of the changelog does not say what is new", top)
	}
	last, any := latest(tags)
	switch {
	case !any || last.Compare(next) < 0:
		return next, words, nil
	case last.Major != next.Major || last.Minor != next.Minor:
		return next, "", fmt.Errorf("the entry on top of the changelog is %s, and %v is out already", top, last)
	}
	next.Patch = last.Patch + 1
	return next, words, nil
}

// latest is the highest number among the tags; a tag that names no release is left
// out.
func latest(tags []string) (last versions.Number, any bool) {
	for _, tag := range tags {
		text, ok := strings.CutPrefix(tag, "v")
		if !ok {
			continue
		}
		if n, err := versions.ParseNumber(text); err == nil && (!any || n.Compare(last) > 0) {
			last, any = n, true
		}
	}
	return last, any
}
