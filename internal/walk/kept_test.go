package walk

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stevetosak/booster/internal/gittest"
)

func TestKeptAreTheWalksOfTheRepository(t *testing.T) {
	dir := mergedWork(t)
	lock, err := Last(dir)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "bell.go", "package app\n")
	t.Setenv("GIT_COMMITTER_DATE", "2031-01-02T03:04:05Z")
	gittest.Run(t, dir, "commit", "-q", "-m", "a bell")
	bell, err := Last(dir)
	if err != nil {
		t.Fatal(err)
	}

	m := New(Options{Folder: filepath.Join(t.TempDir(), "walks")})
	if kept, err := m.Kept(dir); err != nil || kept == nil || len(kept) > 0 {
		t.Errorf("before the first walk: %v, %v", kept, err)
	}
	if err := os.Mkdir(m.opts.Folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		strings.Repeat("a", 40) + ".json": `{"title":"Of another repository"}`,
		strings.Repeat("b", 64) + ".json": `{"title":"Of one with longer ids"}`,
		"main.json":                       `{"title":"No commit"}`,
		lock.Commit + ".json.tmp":         `{"title":"Half of a walk"}`,
	} {
		if err := os.WriteFile(filepath.Join(m.opts.Folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if kept, err := m.Kept(dir); err != nil || len(kept) > 0 {
		t.Errorf("with walks of others only: %v, %v", kept, err)
	}
	for commit, title := range map[string]string{lock.Commit: "Who may come in", bell.Commit: "What rings"} {
		file, _ := m.file(commit)
		if err := os.WriteFile(file, []byte(`{"title":"`+title+`","end":"That is it."}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := []Kept{{bell.Commit, "What rings", "a bell", bell.When}, {lock.Commit, "Who may come in", "a lock on the door", lock.When}}
	if kept, err := m.Kept(dir); err != nil || !reflect.DeepEqual(kept, want) {
		t.Errorf("Kept: %+v, %v, want %+v", kept, err, want)
	}

	file, _ := m.file(bell.Commit)
	if err := os.WriteFile(file, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if kept, err := m.Kept(dir); err != nil || !reflect.DeepEqual(kept, want[1:]) {
		t.Errorf("beside one that cannot be read: %+v, %v, want %+v", kept, err, want[1:])
	}
}
