package main

import (
	"maps"
	"strings"
	"testing"
)

var (
	atMain   = start{repository, "push", "refs/heads/main", mergeCommit}
	released = map[string]string{"refs/tags/v0.1.4": otherCommit, "refs/tags/v0.2.0": otherCommit, "refs/heads/main": mergeCommit}
)

func refusalsOf(t *testing.T, hub github, s start, refs map[string]string) (release, []string) {
	t.Helper()
	r, refusals, err := gate(t.Context(), hub, s, entries, refs)
	if err != nil {
		t.Fatal(err)
	}
	return r, refusals
}

func with(refs map[string]string, ref, commit string) map[string]string {
	refs = maps.Clone(refs)
	refs[ref] = commit
	return refs
}

func TestAReleaseWithGoodResultsMayGoOut(t *testing.T) {
	for name, refs := range map[string]map[string]string{
		"the first run":                         released,
		"a repeated run, after it made the tag": with(released, "refs/tags/v0.2.1", mergeCommit),
	} {
		r, refusals := refusalsOf(t, aRelease(), atMain, refs)
		if len(refusals) > 0 || r.number.String() != "0.2.1" || r.before != "v0.2.0" || r.words != "" {
			t.Errorf("%s: %+v, refused: %q", name, r, refusals)
		}
	}
	hub := aRelease()
	hub.pulls[0].Head.Ref = "release/0.2.0"
	r, refusals := refusalsOf(t, hub, atMain, map[string]string{"refs/tags/v0.1.4": otherCommit, "refs/tags/v0.2.0": mergeCommit})
	if len(refusals) > 0 || r.words != "- Agents fly." || r.before != "v0.1.4" {
		t.Errorf("a minor in a repeated run: %+v, refused: %q", r, refusals)
	}
}

func TestWhatTheGateRefuses(t *testing.T) {
	noMerge := []string{mergeCommit + " is not the merge of a pull request from release/<number> into main"}
	for name, c := range map[string]struct {
		change func(*standIn)
		refs   map[string]string
		want   []string
	}{
		"no result": {
			func(s *standIn) { s.results = nil }, released,
			[]string{"release/checks has no result on the release commit " + releaseCommit, "release/review has no result"},
		},
		"one result alone": {
			func(s *standIn) { s.results[releaseCommit] = goodResults()[:1] }, released,
			[]string{"release/checks has no result"},
		},
		"a bad result after a good one": {
			func(s *standIn) {
				s.results[releaseCommit] = append([]status{{bad, reviewResult, "a card is lost"}}, goodResults()...)
			}, released,
			[]string{"release/review is failure on the release commit"},
		},
		"a result that is still open": {
			func(s *standIn) { s.results[releaseCommit][1].State = "pending" }, released,
			[]string{"release/checks is pending"},
		},
		"results on another commit": {
			func(s *standIn) {
				s.results = map[string][]status{otherCommit: goodResults(), mergeCommit: goodResults()}
			}, released,
			[]string{"release/checks has no result", "release/review has no result"},
		},
		"other files on main": {
			func(s *standIn) { s.files[mergeCommit] = "other files" }, released,
			[]string{"main has other files than the release commit " + releaseCommit},
		},
		"a number with a tag on another commit": {
			func(*standIn) {}, with(released, "refs/tags/v0.2.1", otherCommit),
			[]string{"the number 0.2.1 has a tag already, on " + otherCommit},
		},
		"a tag on the release commit and not on main": {
			func(*standIn) {}, with(released, "refs/tags/v0.2.1", releaseCommit),
			[]string{"the number 0.2.1 has a tag already, on " + releaseCommit},
		},
		"a release that is out": {
			func(s *standIn) { s.published = []string{"v0.2.1"} }, with(released, "refs/tags/v0.2.1", mergeCommit),
			[]string{"v0.2.1 is published already"},
		},
		"a number that leaves one out": {
			func(s *standIn) { s.pulls[0].Head.Ref = "release/0.2.2" }, released,
			[]string{"the next number is 0.2.1, and not 0.2.2"},
		},
		"a number below the newest release": {
			func(*standIn) {}, with(released, "refs/tags/v0.2.7", otherCommit),
			[]string{"the next number is 0.2.8, and not 0.2.1"},
		},
		"a pull request from another branch": {
			func(s *standIn) { s.pulls[0].Head.Ref = "fix/one" }, released, noMerge,
		},
		"a branch that is only a number": {
			func(s *standIn) { s.pulls[0].Head.Ref = "0.2.1" }, released, noMerge,
		},
		"a branch with no number of a release": {
			func(s *standIn) { s.pulls[0].Head.Ref = "release/0.2.1-try" }, released, noMerge,
		},
		"a pull request into another branch": {
			func(s *standIn) { s.pulls[0].Base.Ref = "develop" }, released, noMerge,
		},
		"a pull request of a fork": {
			func(s *standIn) { s.pulls[0].Head.Repo.FullName = "someone/booster" }, released, noMerge,
		},
		"a pull request that another commit merged": {
			func(s *standIn) { s.pulls[0].MergeCommitSHA = otherCommit }, released, noMerge,
		},
		"a pull request that was closed and not merged": {
			func(s *standIn) { s.pulls[0].MergedAt = "" }, released, noMerge,
		},
		"a push with no pull request": {
			func(s *standIn) { s.pulls = nil }, released, noMerge,
		},
	} {
		hub := aRelease()
		c.change(hub)
		_, refusals := refusalsOf(t, hub, atMain, c.refs)
		if len(refusals) != len(c.want) {
			t.Errorf("%s: refused with %q, want %q", name, refusals, c.want)
			continue
		}
		for i, want := range c.want {
			if !strings.HasPrefix(refusals[i], want) {
				t.Errorf("%s: refused with %q, want %q", name, refusals[i], want)
			}
		}
	}
}

func TestOnlyAMergeIntoMainStartsARelease(t *testing.T) {
	for _, s := range []start{
		{repository, "workflow_dispatch", "refs/heads/main", mergeCommit},
		{repository, "push", "refs/heads/develop", mergeCommit},
		{repository, "push", "refs/tags/v0.2.1", mergeCommit},
		{repository, "pull_request", "refs/pull/1/merge", mergeCommit},
		{},
	} {
		_, refusals := refusalsOf(t, aRelease(), s, released)
		if len(refusals) != 1 || !strings.HasPrefix(refusals[0], "a release starts at a merge into main, and this is ") {
			t.Errorf("%+v: refused with %q", s, refusals)
		}
	}
}

func TestAGateThatGitHubDoesNotAnswerLetsNothingThrough(t *testing.T) {
	hub := aRelease()
	delete(hub.files, releaseCommit)
	if _, _, err := gate(t.Context(), hub, atMain, entries, released); err == nil {
		t.Error("the files of the release commit are not known, and there is no error")
	}
}
