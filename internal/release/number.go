package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/stevetosak/booster/internal/versions"
)

// release is the next one. The entry on top of CHANGELOG.md gives the major and the
// minor of its number, which a change raises on purpose, and the tags of the releases
// give the patch, which goes up by itself.
type release struct {
	number versions.Number
	before string // the tag of the release before it; "" for the first one
	words  string // what is new, in the words of the entry; "" for a patch
}

func (r release) tag() string    { return "v" + r.number.String() }
func (r release) branch() string { return branchPrefix + r.number.String() }

const branchPrefix = "release/"

var heading = regexp.MustCompile(`(?m)^## (.*)$`)

func nextRelease(changelog string, tags []string) (release, error) {
	entries := heading.FindAllStringSubmatchIndex(changelog, 2)
	if len(entries) == 0 {
		return release{}, errors.New("the changelog has no entry, as ## 0.1")
	}
	top := changelog[entries[0][2]:entries[0][3]]
	number, err := versions.ParseNumber(top + ".0")
	if err != nil {
		return release{}, fmt.Errorf("the entry on top of the changelog is %q, not a major and a minor, as 0.1", top)
	}
	end := len(changelog)
	if len(entries) > 1 {
		end = entries[1][0]
	}
	words := strings.TrimSpace(changelog[entries[0][1]:end])
	if words == "" {
		return release{}, fmt.Errorf("the entry %s of the changelog does not say what is new", top)
	}
	last, any := latest(tags)
	switch {
	case !any:
		return release{number: number, words: words}, nil
	case last.Compare(number) < 0:
		return release{number, "v" + last.String(), words}, nil
	case last.Major != number.Major || last.Minor != number.Minor:
		return release{}, fmt.Errorf("the entry on top of the changelog is %s, and %v is out already", top, last)
	}
	number.Patch = last.Patch + 1
	return release{number: number, before: "v" + last.String()}, nil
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
