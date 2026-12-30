// Package conversations makes the folders of the conversations: one for each,
// named by the day and by the first words of its first prompt.
package conversations

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/unix"

	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/realpath"
)

const (
	maxSubject = 48
	maxSame    = 1000
	noSubject  = "conversation"
)

type Place struct{ Dir string }

// At is the place that a text names, with "~/" for the home folder.
func At(text, home string) Place {
	if below, ok := strings.CutPrefix(text, "~/"); ok {
		return Place{Dir: filepath.Join(home, below)}
	}
	return Place{Dir: filepath.Clean(text)}
}

// Check says why no conversation can have its folder there; it makes nothing.
func (p Place) Check() error {
	if !filepath.IsAbs(p.Dir) {
		return fmt.Errorf("the place of the conversations starts with / or ~/, and %q does not", p.Dir)
	}
	there := p.Dir
	for {
		st, err := os.Stat(there)
		if err == nil && !st.IsDir() {
			return fmt.Errorf("the conversations cannot be in %s: %s is a file", p.Dir, there)
		}
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("the conversations cannot be in %s: %w", p.Dir, err)
		}
		there = filepath.Dir(there)
	}
	if err := unix.Access(there, unix.W_OK|unix.X_OK); err != nil {
		return fmt.Errorf("the conversations cannot be in %s: you may not write in %s", p.Dir, there)
	}
	if err := outsideRepositories(p.Dir); err != nil {
		return err
	}
	return outsideRepositories(realpath.Or(there))
}

func (p Place) Make(prompt string, day time.Time) (string, error) {
	if err := p.Check(); err != nil {
		return "", err
	}
	if err := os.MkdirAll(p.Dir, 0o700); err != nil {
		return "", fmt.Errorf("the folder of the conversations: %w", err)
	}
	place := realpath.Or(p.Dir)
	if err := outsideRepositories(place); err != nil {
		return "", err
	}
	name := day.Format(time.DateOnly) + "-" + subjectOf(prompt)
	for n := 1; n <= maxSame; n++ {
		dir := filepath.Join(place, name)
		if n > 1 {
			dir = fmt.Sprintf("%s-%d", dir, n)
		}
		err := os.Mkdir(dir, 0o700)
		if !errors.Is(err, fs.ErrExist) {
			return dir, err
		}
	}
	return "", fmt.Errorf("%s has %d folders named %s already", place, maxSame, name)
}

func outsideRepositories(dir string) error {
	if root := project.RepoRoot(dir); root != "" {
		return fmt.Errorf("the conversations cannot be in %s: it lies in the git repository %s, and kalfa would take them for sessions of it", dir, root)
	}
	return nil
}

func subjectOf(prompt string) string {
	subject := ""
	for _, word := range strings.FieldsFunc(prompt, isNoPartOfAWord) {
		longer := strings.TrimPrefix(subject+"-"+strings.ToLower(word), "-")
		if utf8.RuneCountInString(longer) > maxSubject {
			if subject == "" {
				subject = string([]rune(longer)[:maxSubject])
			}
			break
		}
		subject = longer
	}
	if subject == "" {
		return noSubject
	}
	return subject
}

func isNoPartOfAWord(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
}
