package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	checksResult = "release/checks"
	reviewResult = "release/review"
	good         = "success"
	bad          = "failure"
)

var resultNames = []string{checksResult, reviewResult}

// status is a result as GitHub keeps it, on one commit.
type status struct {
	State       string `json:"state"`
	Context     string `json:"context"`
	Description string `json:"description"`
}

// resultsOn has the newest result of each name on the commit.
func resultsOn(ctx context.Context, hub github, repository, commit string) (map[string]status, error) {
	var all struct{ Statuses []status }
	if _, err := hub.get(ctx, "repos/"+repository+"/commits/"+commit+"/status?per_page=100", &all); err != nil {
		return nil, err
	}
	newest := map[string]status{}
	for _, s := range all.Statuses {
		newest[s.Context] = s
	}
	return newest, nil
}

func writeResult(ctx context.Context, hub github, out io.Writer, commit string, s status) error {
	if err := hub.post(ctx, "repos/"+repository+"/statuses/"+commit, s); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is %s on %s: %s\n", s.Context, inWords(s.State), commit, s.Description)
	return nil
}

func inWords(state string) string {
	switch state {
	case good:
		return "good"
	case bad:
		return "bad"
	}
	return state
}

var fullCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)

func checkCommit(text string) error {
	if !fullCommit.MatchString(text) {
		return fmt.Errorf("%q is no full commit id, 40 hexadecimal digits", text)
	}
	return nil
}

const (
	longest      = 140 // what GitHub takes
	byMaintainer = "urgent"
)

func publicSentence(text string) (string, error) {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), byMaintainer) {
		return "", errors.New(`"urgent" stands for a result by hand: --urgent "<reason>"`)
	}
	return oneSentence(text)
}

func urgentSentence(reason string) (string, error) {
	if _, err := oneSentence(reason); err != nil {
		return "", err
	}
	return oneSentence(byMaintainer + ": " + reason)
}

func oneSentence(text string) (string, error) {
	switch {
	case !utf8.ValidString(text) || strings.ContainsFunc(text, func(r rune) bool { return !unicode.IsPrint(r) }):
		return "", errors.New("the sentence has to be one line of plain text")
	case !strings.ContainsFunc(text, unicode.IsLetter):
		return "", errors.New("the sentence is missing")
	case utf8.RuneCountInString(text) > longest:
		return "", fmt.Errorf("the sentence has %d characters, and GitHub takes %d", utf8.RuneCountInString(text), longest)
	}
	return text, nil
}

// releaseAt is the release that the commit is proposed as: its branch stands on the
// commit, and has the number that the pipeline will ask for.
func releaseAt(ctx context.Context, hub github, from, commit string) (release, error) {
	refs, err := refsOf(ctx, from)
	if err != nil {
		return release{}, err
	}
	var file struct{ Content string }
	found, err := hub.get(ctx, "repos/"+repository+"/contents/CHANGELOG.md?ref="+commit, &file)
	if err != nil {
		return release{}, err
	}
	if !found {
		return release{}, fmt.Errorf("GitHub has no CHANGELOG.md on %s", commit)
	}
	changelog, err := base64.StdEncoding.DecodeString(file.Content)
	if err != nil {
		return release{}, err
	}
	next, err := nextRelease(string(changelog), tagsIn(refs))
	if err != nil {
		return release{}, err
	}
	if at := refs["refs/heads/"+next.branch()]; at != commit {
		return release{}, fmt.Errorf("the next number is %v, and the branch %s does not stand on %s", next.number, next.branch(), commit)
	}
	return next, nil
}
