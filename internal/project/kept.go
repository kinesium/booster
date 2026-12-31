package project

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const longestKept = time.Minute

type keptWorktrees struct {
	mu    sync.Mutex
	lists map[string]keptList
}

type keptList struct {
	state     string
	at        time.Time
	worktrees []Worktree
}

func (k *keptWorktrees) of(dir string, now time.Time) ([]Worktree, error) {
	state, isKnown := repositoryState(dir)
	k.mu.Lock()
	last, isKept := k.lists[dir]
	k.mu.Unlock()
	if isKnown && isKept && last.state == state && now.Sub(last.at) < longestKept {
		return slices.Clone(last.worktrees), nil
	}
	list, err := Worktrees(dir)
	if err != nil || !isKnown {
		return list, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.lists == nil {
		k.lists = map[string]keptList{}
	}
	k.lists[dir] = keptList{state: state, at: now, worktrees: slices.Clone(list)}
	return list, nil
}

func repositoryState(main string) (state string, isKnown bool) {
	common := filepath.Join(main, ".git")
	if info, err := os.Lstat(common); err != nil || !info.IsDir() || exists(filepath.Join(common, "reftable")) {
		return "", false
	}
	linked, err := os.ReadDir(filepath.Join(common, "worktrees"))
	if err != nil && !os.IsNotExist(err) {
		return "", false
	}
	var s strings.Builder
	fmt.Fprintln(&s, stampOf(filepath.Join(common, "config")), stampOf(filepath.Join(common, "packed-refs")))
	writeCheckoutState(&s, common, common)
	for _, entry := range linked {
		own := filepath.Join(common, "worktrees", entry.Name())
		checkout := contentOf(filepath.Join(own, "gitdir"))
		if !filepath.IsAbs(checkout) {
			checkout = filepath.Join(own, checkout)
		}
		fmt.Fprintf(&s, "%q %q %t %s\n", entry.Name(), checkout, exists(checkout), stampOf(filepath.Join(own, "locked")))
		writeCheckoutState(&s, common, own)
	}
	return s.String(), true
}

func writeCheckoutState(s *strings.Builder, common, own string) {
	head := contentOf(filepath.Join(own, "HEAD"))
	branch, isOnBranch := strings.CutPrefix(head, "ref: ")
	commit := ""
	if isOnBranch {
		commit = stampOf(filepath.Join(common, filepath.FromSlash(branch)))
	}
	fmt.Fprintf(s, "%q %s %s\n", head, commit, stampOf(filepath.Join(own, "config.worktree")))
}

func contentOf(file string) string {
	content, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}

func stampOf(file string) string {
	info, err := os.Lstat(file)
	if err != nil {
		return "none"
	}
	return fmt.Sprintf("%d/%d", info.ModTime().UnixNano(), info.Size())
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
