package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const (
	releaseCommit = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	mergeCommit   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	otherCommit   = "cccccccccccccccccccccccccccccccccccccccc"
)

// standIn answers as GitHub does, for the paths that a release asks for.
type standIn struct {
	pulls     []pull
	files     map[string]string // the tree of each commit
	published []string
	results   map[string][]status // of each commit, the newest first
	runs      []ciRun
	changelog map[string]string // of each commit

	started []string // the branches on which the CI was started
	onStart func(branch string)
}

func goodResults() []status {
	return []status{{good, reviewResult, "fine"}, {good, checksResult, "fine"}}
}

// aRelease is GitHub after the merge of release/0.2.1 with two good results.
func aRelease() *standIn {
	p := pull{MergedAt: "2026-12-30T18:15:58Z", MergeCommitSHA: mergeCommit}
	p.Base.Ref, p.Head.Ref, p.Head.SHA, p.Head.Repo.FullName = "main", "release/0.2.1", releaseCommit, repository
	return &standIn{
		pulls:   []pull{p},
		files:   map[string]string{mergeCommit: "the files", releaseCommit: "the files"},
		results: map[string][]status{releaseCommit: goodResults()},
	}
}

func (s *standIn) get(_ context.Context, path string, into any) (bool, error) {
	path, query, _ := strings.Cut(strings.TrimPrefix(path, "repos/"+repository+"/"), "?")
	first, last := path[:strings.LastIndex(path, "/")+1], path[strings.LastIndex(path, "/")+1:]
	var answer any
	switch {
	case path == "pulls":
		answer = s.pulls
	case first == "git/commits/":
		if files, ok := s.files[last]; ok {
			answer = map[string]any{"tree": map[string]string{"sha": files}}
		}
	case first == "releases/tags/":
		if slices.Contains(s.published, last) {
			answer = map[string]int{"id": 1}
		}
	case strings.HasPrefix(path, "commits/") && last == "status":
		newest := []status{}
		for _, one := range s.results[strings.Split(path, "/")[1]] {
			if !slices.ContainsFunc(newest, func(n status) bool { return n.Context == one.Context }) {
				newest = append(newest, one)
			}
		}
		answer = map[string]any{"statuses": newest}
	case path == "actions/workflows/ci.yml/runs":
		answer = map[string]any{"workflow_runs": s.runs}
	case path == "contents/CHANGELOG.md":
		if text, ok := s.changelog[strings.TrimPrefix(query, "ref=")]; ok {
			answer = map[string]string{"content": base64.StdEncoding.EncodeToString([]byte(text)) + "\n"}
		}
	default:
		return false, fmt.Errorf("the stand-in does not know %s", path)
	}
	if answer == nil {
		return false, nil
	}
	text, err := json.Marshal(answer)
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(text, into)
}

func (s *standIn) post(_ context.Context, path string, body any) error {
	path = strings.TrimPrefix(path, "repos/"+repository+"/")
	if commit, ok := strings.CutPrefix(path, "statuses/"); ok {
		if s.results == nil {
			s.results = map[string][]status{}
		}
		s.results[commit] = append([]status{body.(status)}, s.results[commit]...)
		return nil
	}
	if path == "actions/workflows/ci.yml/dispatches" {
		branch := body.(map[string]string)["ref"]
		s.started = append(s.started, branch)
		if s.onStart != nil {
			s.onStart(branch)
		}
		return nil
	}
	return fmt.Errorf("the stand-in does not know %s", path)
}

func wantText(t *testing.T, what, got string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(got, part) {
			t.Errorf("%s: %q is not in %q", what, part, got)
		}
	}
}
