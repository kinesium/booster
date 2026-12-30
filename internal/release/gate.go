package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/stevetosak/booster/internal/versions"
)

// start is what started the pipeline.
type start struct{ repository, event, ref, commit string }

type pull struct {
	MergedAt       string `json:"merged_at"`
	MergeCommitSHA string `json:"merge_commit_sha"`
	Base           struct{ Ref string }
	Head           struct {
		Ref, SHA string
		Repo     struct {
			FullName string `json:"full_name"`
		}
	}
}

// gate says which release this start makes, or each reason why it makes none. The
// release commit is the head of the merged pull request, which GitHub keeps there also
// when the branch is gone.
//
// The number is proved without the release's own tag, so a run that is repeated after
// it made the tag goes on.
func gate(ctx context.Context, hub github, s start, changelog string, refs map[string]string) (r release, refusals []string, err error) {
	refuse := func(reason string, args ...any) { refusals = append(refusals, fmt.Sprintf(reason, args...)) }
	if s.event != "push" || s.ref != "refs/heads/main" {
		refuse("a release starts at a merge into main, and this is %s at %s", s.event, s.ref)
		return r, refusals, nil
	}

	merged, err := mergedBy(ctx, hub, s)
	if err != nil {
		return r, nil, err
	}
	number, err := versions.ParseNumber(strings.TrimPrefix(merged.Head.Ref, branchPrefix))
	if err != nil || !strings.HasPrefix(merged.Head.Ref, branchPrefix) {
		refuse("%s is not the merge of a pull request from release/<number> into main", s.commit)
		return r, refusals, nil
	}

	own := "v" + number.String()
	if at := refs["refs/tags/"+own]; at != "" && at != s.commit {
		refuse("the number %v has a tag already, on %s", number, at)
	}
	var out struct{ ID int64 }
	if published, err := hub.get(ctx, "repos/"+s.repository+"/releases/tags/"+own, &out); err != nil {
		return r, nil, err
	} else if published {
		refuse("%s is published already", own)
	}
	others := slices.DeleteFunc(tagsIn(refs), func(tag string) bool { return tag == own })
	if r, err = nextRelease(changelog, others); err != nil {
		refuse("%v", err)
	} else if r.number != number {
		refuse("the next number is %v, and not %v", r.number, number)
	}

	commit := merged.Head.SHA
	same, err := sameFiles(ctx, hub, s.repository, s.commit, commit)
	if err != nil {
		return r, nil, err
	}
	if !same {
		refuse("main has other files than the release commit %s", commit)
	}
	newest, err := resultsOn(ctx, hub, s.repository, commit)
	if err != nil {
		return r, nil, err
	}
	for _, name := range resultNames {
		if state := newest[name].State; state == "" {
			refuse("%s has no result on the release commit %s", name, commit)
		} else if state != good {
			refuse("%s is %s on the release commit %s", name, state, commit)
		}
	}
	return r, refusals, nil
}

// mergedBy is the pull request whose merge into main made the commit. GitHub's own
// list of a commit's pull requests knows the merges of the default branch alone.
func mergedBy(ctx context.Context, hub github, s start) (pull, error) {
	var pulls []pull
	_, err := hub.get(ctx, "repos/"+s.repository+"/pulls?state=closed&base=main&sort=updated&direction=desc&per_page=100", &pulls)
	for _, p := range pulls {
		if p.MergedAt != "" && p.MergeCommitSHA == s.commit && p.Base.Ref == "main" && p.Head.Repo.FullName == s.repository {
			return p, err
		}
	}
	return pull{}, err
}

func sameFiles(ctx context.Context, hub github, repository, one, other string) (bool, error) {
	var trees [2]string
	for i, commit := range []string{one, other} {
		var c struct{ Tree struct{ SHA string } }
		found, err := hub.get(ctx, "repos/"+repository+"/git/commits/"+commit, &c)
		if err != nil {
			return false, err
		}
		if !found || c.Tree.SHA == "" {
			return false, fmt.Errorf("GitHub does not say which files %s has", commit)
		}
		trees[i] = c.Tree.SHA
	}
	return trees[0] == trees[1], nil
}
