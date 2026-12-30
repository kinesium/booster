// Package walk makes a walkthrough of the last merged work of a repository: a
// read-only run of Claude Code writes what a voice says, what moves on the stage
// meanwhile and which lines of code light up, and a program checks it. A walk is
// kept by the commit of its merge, with the code as it was there.
package walk

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/gitcli"
	"github.com/stevetosak/booster/internal/project"
)

// Merge is work that came into the main line: a merge commit, or a single one
// where the repository squashes its merges.
type Merge struct {
	Commit string    `json:"commit"`
	Title  string    `json:"title"`
	Branch string    `json:"branch,omitempty"`
	When   time.Time `json:"when"`
	Files  int       `json:"files"`
	// Added and Removed count the lines of the code files.
	Added   int `json:"added"`
	Removed int `json:"removed"`

	parent string
	words  string
	paths  []string
}

// ErrNoWork means that the main line has no recent merge that changes code.
var ErrNoWork = errors.New("no merged work with code in it")

// recent is how many commits of the main line are looked at for one with code.
const recent = 40

// mergeFormat has git write what parseMerge reads.
const mergeFormat = "--format=%H%x00%P%x00%cI%x00%B%x01"

// Last is the newest work on the main line of the repository around dir that
// changes code.
func Last(dir string) (Merge, error) {
	line := project.MainLine(dir)
	if line == "" {
		return Merge{}, ErrNoWork
	}
	out, err := gitcli.Run(dir, nil, "log", "--first-parent", "-n", strconv.Itoa(recent), mergeFormat, line)
	if err != nil {
		return Merge{}, err
	}
	for entry := range strings.SplitSeq(string(out), "\x01") {
		m, ok := parseMerge(strings.TrimPrefix(entry, "\n"))
		if !ok {
			continue
		}
		if err := m.count(dir); err != nil {
			return Merge{}, err
		}
		if m.Files > 0 {
			return m, nil
		}
	}
	return Merge{}, ErrNoWork
}

func parseMerge(entry string) (Merge, bool) {
	f := strings.SplitN(entry, "\x00", 4)
	if len(f) != 4 {
		return Merge{}, false
	}
	parent, _, _ := strings.Cut(f[1], " ")
	if parent == "" {
		return Merge{}, false
	}
	when, _ := time.Parse(time.RFC3339, f[2])
	m := Merge{Commit: f[0], parent: parent, When: when, words: strings.TrimSpace(f[3])}
	m.Title, m.Branch = titleOf(m.words)
	return m, true
}

// titleOf is what a merge is called and the branch that it came from. GitHub puts
// the pull request's title in the body, below a line of its own.
func titleOf(message string) (title, branch string) {
	title, body, _ := strings.Cut(message, "\n")
	if rest, ok := strings.CutPrefix(title, "Merge pull request #"); ok {
		if _, from, ok := strings.Cut(rest, " from "); ok {
			_, branch, _ = strings.Cut(from, "/")
		}
		if own, _, _ := strings.Cut(strings.TrimSpace(body), "\n"); own != "" {
			title = own
		}
	} else if rest, ok := strings.CutPrefix(title, "Merge branch '"); ok {
		branch, _, _ = strings.Cut(rest, "'")
	}
	if before, after, ok := strings.Cut(title, " | "); ok && !strings.Contains(before, " ") {
		title = after
	}
	return strings.TrimSpace(title), branch
}

func (m *Merge) count(dir string) error {
	out, err := gitcli.Run(dir, nil, "diff", "--numstat", "--no-renames", "-z", m.parent, m.Commit)
	if err != nil {
		return err
	}
	for entry := range strings.SplitSeq(string(out), "\x00") {
		f := strings.SplitN(entry, "\t", 3)
		if len(f) != 3 || f[0] == "-" || !isCode(f[2]) {
			continue
		}
		added, err1 := strconv.Atoi(f[0])
		removed, err2 := strconv.Atoi(f[1])
		if err := errors.Join(err1, err2); err != nil {
			return fmt.Errorf("git diff --numstat: %w", err)
		}
		m.Files, m.Added, m.Removed = m.Files+1, m.Added+added, m.Removed+removed
		m.paths = append(m.paths, f[2])
	}
	return nil
}

var (
	noCode  = []string{".md", ".mdx", ".txt", ".rst", ".adoc", ".lock", ".sum", ".snap", ".svg", ".map", ".csv"}
	noCodes = []string{"package-lock.json", "pnpm-lock.yaml", "npm-shrinkwrap.json", "LICENSE", ".gitignore"}
	prose   = []string{"doc", "docs", "design"}
)

// isCode says that a file is worth a walk: no prose, no drawing, and nothing that a
// tool wrote.
func isCode(name string) bool {
	base := path.Base(name)
	top, _, _ := strings.Cut(name, "/")
	return !slices.Contains(noCode, path.Ext(base)) && !slices.Contains(noCodes, base) && !slices.Contains(prose, top)
}

func isTest(name string) bool {
	base := path.Base(name)
	return strings.HasSuffix(base, "_test.go") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.")
}
