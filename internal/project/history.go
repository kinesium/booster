package project

import (
	"slices"
	"strconv"
	"strings"
)

// History is how much work a repository has had, up to a count that is plenty.
type History struct {
	Commits int `json:"commits"`
	Days    int `json:"days"`
}

const (
	EstablishedCommits = 20
	EstablishedDays    = 5

	plenty = 2000
)

func (h History) Established() bool {
	return h.Commits >= EstablishedCommits && h.Days >= EstablishedDays
}

func HistoryOf(dir string) (History, error) {
	out, err := git(dir, "log", "--max-count="+strconv.Itoa(plenty), "--date=short", "--format=%ad", "HEAD", "--")
	if err != nil {
		return History{}, err
	}
	days := strings.Fields(out)
	h := History{Commits: len(days)}
	slices.Sort(days)
	h.Days = len(slices.Compact(days))
	return h, nil
}
