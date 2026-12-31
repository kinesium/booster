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
	files map[string]keptFiles
}

type keptFiles map[string]keptFile

type keptFile struct {
	info    os.FileInfo
	content string
}

type keptList struct {
	state     string
	at        time.Time
	worktrees []Worktree
}

func (k *keptWorktrees) of(dir string, now time.Time) ([]Worktree, error) {
	k.mu.Lock()
	files := k.files[dir]
	k.mu.Unlock()
	state, files, isKnown := repositoryState(dir, files)
	k.mu.Lock()
	if k.files == nil {
		k.files = map[string]keptFiles{}
	}
	k.files[dir] = files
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

func repositoryState(main string, had keptFiles) (state string, files keptFiles, isKnown bool) {
	common := filepath.Join(main, ".git")
	if info, err := os.Lstat(common); err != nil || !info.IsDir() || exists(filepath.Join(common, "reftable")) {
		return "", nil, false
	}
	linked, err := os.ReadDir(filepath.Join(common, "worktrees"))
	if err != nil && !os.IsNotExist(err) {
		return "", nil, false
	}
	files = keptFiles{}
	contentOf := func(file string) string {
		kept, isRead := readUnlessKept(file, had)
		if isRead {
			files[file] = kept
		}
		return kept.content
	}
	var s strings.Builder
	fmt.Fprintln(&s, stampOf(filepath.Join(common, "config")), stampOf(filepath.Join(common, "packed-refs")))
	writeCheckoutState(&s, common, common, contentOf)
	for _, entry := range linked {
		own := filepath.Join(common, "worktrees", entry.Name())
		checkout := contentOf(filepath.Join(own, "gitdir"))
		if !filepath.IsAbs(checkout) {
			checkout = filepath.Join(own, checkout)
		}
		fmt.Fprintf(&s, "%q %q %t %s\n", entry.Name(), checkout, exists(checkout), stampOf(filepath.Join(own, "locked")))
		writeCheckoutState(&s, common, own, contentOf)
	}
	return s.String(), files, true
}

func writeCheckoutState(s *strings.Builder, common, own string, contentOf func(string) string) {
	head := contentOf(filepath.Join(own, "HEAD"))
	branch, isOnBranch := strings.CutPrefix(head, "ref: ")
	commit := ""
	if isOnBranch {
		commit = stampOf(filepath.Join(common, filepath.FromSlash(branch)))
	}
	fmt.Fprintf(s, "%q %s %s\n", head, commit, stampOf(filepath.Join(own, "config.worktree")))
}

func readUnlessKept(file string, had keptFiles) (_ keptFile, isRead bool) {
	info, err := os.Stat(file)
	if err != nil {
		return keptFile{}, false
	}
	if last, isKept := had[file]; isKept && isUnchanged(last.info, info) {
		return last, true
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return keptFile{}, false
	}
	return keptFile{info: info, content: strings.TrimSpace(string(content))}, true
}

func isUnchanged(before, now os.FileInfo) bool {
	return os.SameFile(before, now) && before.Size() == now.Size() && before.ModTime().Equal(now.ModTime())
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
