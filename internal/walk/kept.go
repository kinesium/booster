package walk

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/gitcli"
	"github.com/stevetosak/booster/internal/jsonfile"
)

// Kept is a walk that was written, by the commit of its merge.
type Kept struct {
	Commit string `json:"commit"`
	// Title is the walk's own, and Work what the merge is called.
	Title string    `json:"title"`
	Work  string    `json:"work"`
	When  time.Time `json:"when"`
}

// Kept are the walks through merges that the repository around dir has, the newest
// merge first. The folder holds the walks of every repository.
func (m *Maker) Kept(dir string) ([]Kept, error) {
	entries, err := os.ReadDir(m.opts.Folder)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var commits []string
	for _, e := range entries {
		if commit, ok := strings.CutSuffix(e.Name(), ".json"); ok && commitID.MatchString(commit) {
			commits = append(commits, commit)
		}
	}
	kept := []Kept{}
	if len(commits) == 0 {
		return kept, nil
	}
	out, err := gitcli.Run(dir, strings.NewReader(strings.Join(commits, "\n")+"\n"), "log", "--no-walk=sorted", "--ignore-missing", "--stdin", mergeFormat)
	if err != nil {
		return nil, err
	}
	for entry := range strings.SplitSeq(string(out), "\x01") {
		merge, ok := parseMerge(strings.TrimPrefix(entry, "\n"))
		if !ok {
			continue
		}
		file, _ := m.file(merge.Commit)
		var w struct {
			Title string `json:"title"`
		}
		if found, err := jsonfile.Read(file, &w); err != nil {
			log.Printf("walk of %.12s: %v", merge.Commit, err)
		} else if found {
			kept = append(kept, Kept{Commit: merge.Commit, Title: w.Title, Work: merge.Title, When: merge.When})
		}
	}
	return kept, nil
}
