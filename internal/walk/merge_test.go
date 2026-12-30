package walk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/gittest"
)

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	file := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, dir, "add", name)
}

// mergedWork is a repository whose last code came in by a pull request, with a merge
// of docs after it.
func mergedWork(t *testing.T) string {
	t.Helper()
	gittest.Isolate(t)
	dir := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	write(t, dir, "door.go", "package app\n\nfunc open() bool {\n\treturn true\n}\n")
	gittest.Run(t, dir, "commit", "-q", "-m", "a door")
	gittest.Run(t, dir, "switch", "-q", "-c", "feat/lock")
	write(t, dir, "door.go", "package app\n\nfunc open(key string) bool {\n\treturn key == \"1234\"\n}\n")
	write(t, dir, "door_test.go", "package app\n")
	gittest.Run(t, dir, "commit", "-q", "-m", "feat/lock | a lock, since anyone could walk in")
	gittest.Run(t, dir, "switch", "-q", "main")
	gittest.Run(t, dir, "merge", "-q", "--no-ff", "feat/lock", "-m", "Merge pull request #7 from crew/feat/lock\n\nfeat/lock | a lock on the door")
	gittest.Run(t, dir, "switch", "-q", "-c", "docs/door")
	write(t, dir, "docs/door.html", "<p>The door</p>\n")
	write(t, dir, "README.md", "# The door\n")
	gittest.Run(t, dir, "commit", "-q", "-m", "docs/door | the door")
	gittest.Run(t, dir, "switch", "-q", "main")
	gittest.Run(t, dir, "merge", "-q", "--no-ff", "docs/door", "-m", "Merge pull request #8 from crew/docs/door\n\nthe door")
	return dir
}

func TestLastIsTheNewestMergeWithCode(t *testing.T) {
	m, err := Last(mergedWork(t))
	if err != nil {
		t.Fatal(err)
	}
	if m.Title != "a lock on the door" || m.Branch != "feat/lock" || m.Files != 2 || m.Added != 3 || m.Removed != 2 {
		t.Errorf("Last: %+v", m)
	}
}

func TestLastWithNoCode(t *testing.T) {
	gittest.Isolate(t)
	if _, err := Last(gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))); !errors.Is(err, ErrNoWork) {
		t.Errorf("Last: %v, want %v", err, ErrNoWork)
	}
}

func TestTitleOf(t *testing.T) {
	for message, want := range map[string][2]string{
		"Merge pull request #7 from crew/feat/lock\n\nfeat/lock | a lock": {"a lock", "feat/lock"},
		"Merge pull request #7 from crew/feat/lock":                       {"Merge pull request #7 from crew/feat/lock", "feat/lock"},
		"Merge branch 'feat/lock' into main":                              {"Merge branch 'feat/lock' into main", "feat/lock"},
		"a lock (#7)\n\nmore":                                             {"a lock (#7)", ""},
		"grep | sort in one line":                                         {"sort in one line", ""},
		"use a | b here":                                                  {"use a | b here", ""},
	} {
		if title, branch := titleOf(message); title != want[0] || branch != want[1] {
			t.Errorf("titleOf(%q) = %q, %q", message, title, branch)
		}
	}
}

// TestLayOut: the run finds the code as it was at the merge, whatever the checkout
// holds now, and never what a link leads to.
func TestLayOut(t *testing.T) {
	dir := mergedWork(t)
	if err := os.Symlink("/etc/hosts", filepath.Join(dir, "hosts")); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, dir, "add", "hosts")
	write(t, dir, "wall.bin", "a\x00b")
	write(t, dir, "door.go", "package app\n\nfunc open() bool { return false }\n")
	gittest.Run(t, dir, "commit", "-q", "-m", "Shut it")
	write(t, dir, "door.go", "not saved in git yet\n")
	m, err := Last(dir)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := layOut(dir, folder, m, "They asked for a lock."); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(folder, name))
		return string(b)
	}
	if got := read("after/door.go"); !strings.Contains(got, "return false") {
		t.Errorf("after/door.go: %s", got)
	}
	if got := read("before/door.go"); !strings.Contains(got, "1234") {
		t.Errorf("before/door.go: %s", got)
	}
	for _, name := range []string{"after/hosts", "after/wall.bin", "before/README.md"} {
		if _, err := os.Lstat(filepath.Join(folder, name)); err == nil {
			t.Errorf("%s is there", name)
		}
	}
	if got := read(changeFile); !strings.Contains(got, "   3      -func open(key string) bool {") || !strings.Contains(got, "        3 +func open() bool { return false }") {
		t.Errorf("the change: %s", got)
	}
	if got := read(workFile); !strings.Contains(got, "Shut it") || !strings.Contains(got, "They asked for a lock.") {
		t.Errorf("the work: %s", got)
	}
}
