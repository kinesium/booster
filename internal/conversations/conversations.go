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

	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/realpath"
)

const (
	maxSubject = 48
	maxSame    = 1000
	noSubject  = "conversation"
)

type Place struct{ Dir string }

func (p Place) Make(prompt string, day time.Time) (string, error) {
	if err := outsideRepositories(p.Dir); err != nil {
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
