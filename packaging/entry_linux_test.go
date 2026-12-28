package packaging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheEntryIsBesideTheProgram(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "bin", "booster")
	entry := filepath.Join(dir, "share", "applications", "booster.desktop")
	theme := filepath.Join(dir, "share", "icons", "hicolor")
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	at := func(path string) time.Time {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return info.ModTime()
	}
	install := func() {
		t.Helper()
		if err := InstallEntry(program); err != nil {
			t.Fatal(err)
		}
	}

	install()
	if b, err := os.ReadFile(entry); err != nil || !strings.Contains(string(b), "\nExec="+program+"\n") {
		t.Errorf("the entry is %q, %v", b, err)
	}
	for _, size := range []string{"scalable", "16x16", "24x24", "32x32"} {
		if b, err := os.ReadFile(filepath.Join(theme, size, "apps", "booster.svg")); err != nil || !strings.Contains(string(b), "<svg") {
			t.Errorf("the icon %s is %.20q, %v", size, b, err)
		}
	}

	for _, path := range []string{entry, theme} {
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	install()
	if !at(entry).Equal(old) || !at(theme).Equal(old) {
		t.Error("an install that changes nothing has the desktop read its files again")
	}

	small := filepath.Join(theme, "16x16", "apps", "booster.svg")
	if err := os.WriteFile(small, []byte("an older drawing"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(theme, old, old); err != nil {
		t.Fatal(err)
	}
	install()
	if !at(theme).After(old) {
		t.Error("the desktop does not learn of a changed icon")
	}
}

func TestAProgramInAnotherFolderHasNoEntry(t *testing.T) {
	dir := t.TempDir()
	if err := InstallEntry(filepath.Join(dir, "elsewhere", "booster")); err != nil {
		t.Fatal(err)
	}
	if there, err := os.ReadDir(dir); err != nil || len(there) != 0 {
		t.Errorf("it left %v, %v", there, err)
	}
}
