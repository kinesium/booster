package conversations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var day = time.Date(2026, 12, 29, 23, 0, 0, 0, time.UTC)

func TestAFolderIsNamedByTheDayAndTheSubject(t *testing.T) {
	place := Place{Dir: filepath.Join(t.TempDir(), "Conversations")}
	for prompt, want := range map[string]string{
		"Why does the fan run at night?":       "why-does-the-fan-run-at-night",
		"  ../../etc/passwd\n; rm -rf ~ $(id)": "etc-passwd-rm-rf-id",
		"Зошто работи вентилаторот?":           "зошто-работи-вентилаторот",
		"?!":                                 "conversation",
		"a\x00b\xff/c":                       "a-b-c",
		strings.Repeat("x", 300):             strings.Repeat("x", 48),
		"one " + strings.Repeat("word ", 40): "one-word-word-word-word-word-word-word-word-word",
		"CON.. .hidden -flag":                "con-hidden-flag",
	} {
		dir, err := place.Make(prompt, day)
		if err != nil {
			t.Fatal(err)
		}
		if got := filepath.Base(dir); got != "2026-12-29-"+want {
			t.Errorf("%q gives %s, want %s", prompt, got, want)
		}
		if st, err := os.Stat(dir); err != nil || !st.IsDir() || st.Mode().Perm() != 0o700 {
			t.Errorf("%s: %v, %v", dir, st, err)
		}
	}
}

func TestAFolderIsNeverUsedAgain(t *testing.T) {
	place := Place{Dir: t.TempDir()}
	for _, want := range []string{"2026-12-29-fan", "2026-12-29-fan-2", "2026-12-29-fan-3"} {
		dir, err := place.Make("fan", day)
		if err != nil || filepath.Base(dir) != want {
			t.Fatalf("%s, %v, want %s", dir, err, want)
		}
	}
}

func TestAPlaceInARepositoryIsRefused(t *testing.T) {
	repository := t.TempDir()
	if err := os.Mkdir(filepath.Join(repository, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(repository, link); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(repository, "talks")
	if _, err := (Place{Dir: inside}).Make("x", day); err == nil || !strings.Contains(err.Error(), "git repository") {
		t.Errorf("inside: %v", err)
	}
	if _, err := os.Stat(inside); !os.IsNotExist(err) {
		t.Errorf("the refused place was made: %v", err)
	}
	if err := os.Mkdir(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	direct := filepath.Join(t.TempDir(), "direct")
	if err := os.Symlink(inside, direct); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(link, "talks"), direct} {
		if _, err := (Place{Dir: dir}).Make("x", day); err == nil || !strings.Contains(err.Error(), "git repository") {
			t.Errorf("through the link %s: %v", dir, err)
		}
	}
}

func TestWhichPlacesCanHoldTheConversations(t *testing.T) {
	home := t.TempDir()
	file, closed := filepath.Join(home, "notes.txt"), filepath.Join(home, "closed")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(closed, 0o500); err != nil {
		t.Fatal(err)
	}
	repository := filepath.Join(home, "ferry-web")
	if err := os.MkdirAll(filepath.Join(repository, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repository, filepath.Join(home, "link")); err != nil {
		t.Fatal(err)
	}
	for text, fault := range map[string]string{
		"~/Talks":              "",
		"~/a/b/../c":           "",
		home + "/Talks/":       "",
		"Talks":                "starts with",
		"":                     "starts with",
		"~/notes.txt":          "is a file",
		"~/notes.txt/talks":    "cannot be in",
		"~/closed/talks":       "you may not write",
		"~/ferry-web/talks":    "git repository",
		"~/link/not/there/yet": "git repository",
	} {
		if fault == "you may not write" && os.Getuid() == 0 {
			continue
		}
		err := At(text, home).Check()
		if fault == "" && err != nil || fault != "" && (err == nil || !strings.Contains(err.Error(), fault)) {
			t.Errorf("%q: %v, want %q", text, err, fault)
		}
	}
	if left, err := os.ReadDir(home); err != nil || len(left) != 4 {
		t.Errorf("a check makes nothing, and there is %v, %v", left, err)
	}
	if got := At("~/Talks", home).Dir; got != filepath.Join(home, "Talks") {
		t.Errorf("~ is %s", got)
	}
}
