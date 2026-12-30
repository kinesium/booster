// Package devbuild makes the builds of the machines that follow develop. It finds the
// newest commit of develop whose CI is good, and builds it on this machine from a copy of
// the source in which nobody works.
package devbuild

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// remote is the repository, which git reads with no login. A rehearsal stamps a stand-in
// with -ldflags -X.
var remote = "https://github.com/kinesium/booster"

const (
	branch = "develop"
	// develop is where the copy keeps it.
	develop = "refs/remotes/origin/" + branch
	// most is how many merges a look goes back. A machine that is further behind gets
	// the newest of these.
	most = 60
)

// Own is the version that runs.
type Own struct {
	Commit string // "" when it does not say one
	Built  time.Time
	// Try says that it is the try of a branch. It stays until develop has its commit.
	Try bool
}

// State is how the CI of a commit stands.
type State string

const (
	Good State = "good"
	Runs State = "runs" // it has not ended, or not begun
	Red  State = "red"
)

// Commit is one of develop.
type Commit struct {
	Hash  string
	Title string // what its pull request says that it does
}

// Found is what a look found.
type Found struct {
	// New is the newest good commit with another program than the one that runs; nil for
	// none.
	New *Commit
	// Waits is a newer one that is not good, and Is says why; nil for none.
	Waits *Commit
	Is    State
	// InDevelop says that develop has the commit of the version that runs.
	InDevelop bool
}

// Source finds and builds the commits. One look or build goes on at a time, also beside
// another process.
type Source struct {
	Remote string
	Env    []string
	// Every is how often somebody looks.
	Every time.Duration

	dir string // holds the copy, its lock and the times of the questions
	ci  *ci

	mu   sync.Mutex
	seen seen
	got  string // the version that runs, once the copy asked for its commit
}

// seen is what the last look saw: with the same develop and the same version nothing can
// be new but the CI.
type seen struct {
	tip     string
	since   time.Time // when the tip came
	commits []commit
}

// New is the source in the folder dir.
func New(dir string, env []string, every time.Duration) *Source {
	return &Source{Remote: remote, Env: env, Every: every, dir: dir, ci: newCI(filepath.Join(dir, "asked.json"))}
}

// commit is one of the first line of develop.
type commit struct {
	hash, parent, tree string
	at                 time.Time
}

// Newest looks at develop for a version that is newer than the one that runs.
func (s *Source) Newest(ctx context.Context, own Own) (Found, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tip, err := s.tip(ctx)
	if err != nil {
		return Found{}, err
	}
	free, err := s.lock(ctx)
	if err != nil {
		return Found{}, err
	}
	defer free()
	if tip != s.seen.tip {
		if err := s.fetch(ctx, branch); err != nil {
			return Found{}, err
		}
		commits, err := s.line(ctx)
		if err != nil {
			return Found{}, err
		}
		s.seen = seen{tip: tip, since: time.Now(), commits: commits}
	}
	if own.Commit != s.got && isHash(own.Commit) && !s.has(ctx, own.Commit) {
		// A release is a commit of main. That of a local build may be on this machine alone.
		_, _ = s.git(ctx, s.copy(), "fetch", "--quiet", "--no-tags", "--", s.Remote, own.Commit)
	}
	s.got = own.Commit
	found, open, err := s.walk(ctx, own)
	if err != nil || !open || !s.ci.mayAsk(s.seen.since, s.Every) {
		return found, err
	}
	if err := s.ci.ask(ctx); err != nil {
		return found, err
	}
	found, _, err = s.walk(ctx, own)
	return found, err
}

// walk goes from the newest commit down to the version that runs. open says that an answer
// of the CI could change what it found.
func (s *Source) walk(ctx context.Context, own Own) (found Found, open bool, err error) {
	known := own.Commit != "" && s.has(ctx, own.Commit)
	found.InDevelop = known && s.contains(ctx, develop, own.Commit)
	if own.Try && !found.InDevelop {
		return found, false, nil
	}
	for i, c := range s.seen.commits {
		if known && s.contains(ctx, own.Commit, c.hash) || !known && !c.at.After(own.Built) {
			break
		}
		if found.InDevelop && !s.contains(ctx, c.hash, own.Commit) {
			break // it came into develop above this one
		}
		changed, err := s.changed(ctx, c.parent, c.hash)
		if err != nil {
			return Found{}, false, err
		}
		if !changes(changed) {
			continue
		}
		if known {
			since, err := s.changed(ctx, own.Commit, c.hash)
			if err != nil {
				return Found{}, false, err
			}
			if !changes(since) {
				break // what came in between was taken out again
			}
		}
		is, err := s.judge(ctx, i)
		if err != nil {
			return Found{}, false, err
		}
		this := &Commit{Hash: c.hash, Title: s.title(ctx, c.hash)}
		if is == Good {
			found.New = this
			return found, open, nil
		}
		open = true
		if found.Waits == nil {
			found.Waits, found.Is = this, is
		}
	}
	return found, open, nil
}

// judge says how the CI of a commit stands. One that changes only what starts no run is as
// good as the one below it.
func (s *Source) judge(ctx context.Context, at int) (State, error) {
	for i := at; i < len(s.seen.commits); i++ {
		c := s.seen.commits[i]
		if is, known := s.ci.of(c); known {
			return is, nil
		}
		changed, err := s.changed(ctx, c.parent, c.hash)
		if err != nil {
			return "", err
		}
		if !startsNoRun(changed) {
			break
		}
	}
	return Runs, nil
}

// changes says whether one of the files is a part of the program.
func changes(files []string) bool {
	for _, f := range files {
		if !isBeside(f) {
			return true
		}
	}
	return false
}

// isBeside says that a file is no part of the program: a page, a test, or what only GitHub
// reads. A text below internal can be a part, as what a run of an agent is asked.
func isBeside(file string) bool {
	top, _, inFolder := strings.Cut(file, "/")
	switch top {
	case "docs", "design", "spikes", ".github":
		return true
	}
	return !inFolder && strings.HasSuffix(file, ".md") || strings.HasSuffix(file, "_test.go") ||
		strings.HasSuffix(file, ".test.ts") || strings.HasSuffix(file, ".test.tsx")
}

// startsNoRun is the paths-ignore of .github/workflows/ci.yml.
func startsNoRun(files []string) bool {
	for _, f := range files {
		if !strings.HasPrefix(f, "docs/") && !strings.HasPrefix(f, "design/") && !strings.HasSuffix(f, ".md") {
			return false
		}
	}
	return true
}

// Branch gets the newest commit of a branch, for a try of it, and says whether develop has
// it already.
func (s *Source) Branch(ctx context.Context, name string) (c Commit, inDevelop bool, err error) {
	if _, err := s.git(ctx, "", "check-ref-format", "refs/heads/"+name); err != nil {
		return Commit{}, false, fmt.Errorf("%q is no name of a branch", name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	hash, err := s.at(ctx, name)
	if err != nil {
		return Commit{}, false, err
	}
	free, err := s.lock(ctx)
	if err != nil {
		return Commit{}, false, err
	}
	defer free()
	for _, b := range []string{branch, name} {
		if err := s.fetch(ctx, b); err != nil {
			return Commit{}, false, err
		}
	}
	if !s.has(ctx, hash) {
		return Commit{}, false, fmt.Errorf("%s changed just now: try it again", name)
	}
	return Commit{Hash: hash, Title: s.title(ctx, hash)}, s.contains(ctx, develop, hash), nil
}

// tip is the newest commit of develop. The question counts not against the limit of
// GitHub's API.
func (s *Source) tip(ctx context.Context) (string, error) {
	return s.at(ctx, branch)
}

// at is the newest commit of a branch.
func (s *Source) at(ctx context.Context, branch string) (string, error) {
	ctx, stop := context.WithTimeout(ctx, askTime)
	defer stop()
	out, err := s.git(ctx, "", "ls-remote", "--", s.Remote, "refs/heads/"+branch)
	if err != nil {
		return "", err
	}
	hash, _, _ := strings.Cut(out, "\t")
	if !isHash(hash) {
		return "", fmt.Errorf("%s has no branch %s", s.Remote, branch)
	}
	return hash, nil
}

func isHash(text string) bool {
	return len(text) >= 40 && strings.Trim(text, "0123456789abcdef") == ""
}

// fetch brings a branch into the copy, which it makes first where there is none.
func (s *Source) fetch(ctx context.Context, branch string) error {
	ctx, stop := context.WithTimeout(ctx, fetchTime)
	defer stop()
	if _, err := os.Stat(filepath.Join(s.copy(), ".git")); err != nil {
		if _, err := s.git(ctx, "", "init", "--quiet", s.copy()); err != nil {
			return err
		}
	}
	_, err := s.git(ctx, s.copy(), "fetch", "--quiet", "--no-tags", "--force", "--", s.Remote, "refs/heads/"+branch+":refs/remotes/origin/"+branch)
	return err
}

// line is the first line of develop, the newest commit first.
func (s *Source) line(ctx context.Context) ([]commit, error) {
	out, err := s.git(ctx, s.copy(), "log", "--first-parent", "--max-count="+strconv.Itoa(most), "--format=%H %T %ct %P", develop)
	if err != nil {
		return nil, err
	}
	var all []commit
	for l := range strings.Lines(out) {
		f := strings.Fields(l)
		if len(f) < 4 {
			break // the first commit of all has no parent
		}
		at, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("the time of %s: %w", f[0], err)
		}
		all = append(all, commit{hash: f[0], tree: f[1], at: time.Unix(at, 0), parent: f[3]})
	}
	return all, nil
}

func (s *Source) has(ctx context.Context, hash string) bool {
	_, err := s.git(ctx, s.copy(), "cat-file", "-e", hash+"^{commit}")
	return err == nil
}

// contains says that the commit in is part of the history of of.
func (s *Source) contains(ctx context.Context, of, in string) bool {
	_, err := s.git(ctx, s.copy(), "merge-base", "--is-ancestor", in, of)
	return err == nil
}

// changed are the files that differ between two commits.
func (s *Source) changed(ctx context.Context, from, to string) ([]string, error) {
	out, err := s.git(ctx, s.copy(), "diff", "--name-only", "--no-renames", "-z", from, to, "--")
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(out, func(r rune) bool { return r == 0 }), nil
}

// title is the first line that says what a commit does: a merge of a pull request has it
// below the line that GitHub writes.
func (s *Source) title(ctx context.Context, hash string) string {
	out, _ := s.git(ctx, s.copy(), "log", "-1", "--format=%B", hash)
	first, rest, _ := strings.Cut(strings.TrimSpace(out), "\n")
	if below, _, _ := strings.Cut(strings.TrimSpace(rest), "\n"); below != "" && strings.HasPrefix(first, "Merge pull request ") {
		return below
	}
	return first
}
