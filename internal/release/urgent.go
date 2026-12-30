package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"golang.org/x/term"
)

type terminal struct {
	in  io.Reader
	out io.Writer
	is  bool
}

func terminalOf(in, out *os.File) terminal {
	return terminal{in, out, term.IsTerminal(int(in.Fd())) && term.IsTerminal(int(out.Fd()))}
}

const byAPerson = "an urgent result is for a maintainer, who runs this command in their own terminal"

// writeUrgent writes a good result with no run and no review, once a person has typed
// the number of the release.
func writeUrgent(ctx context.Context, s surroundings, commit, result, reason string) error {
	if err := checkCommit(commit); err != nil {
		return err
	}
	sentence, err := urgentSentence(reason)
	if err != nil {
		return err
	}
	if !s.person.is {
		return errors.New("there is no terminal to ask at: " + byAPerson)
	}
	next, err := releaseAt(ctx, s.hub, s.source, commit)
	if err != nil {
		return err
	}
	now, err := resultsOn(ctx, s.hub, repository, commit)
	if err != nil {
		return err
	}
	ci, err := ciOn(ctx, s.hub, commit)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.person.out, "booster %v, commit %s, has now:\n", next.number, commit)
	for _, name := range resultNames {
		is, ok := now[name]
		if !ok {
			is = status{State: "no result"}
		}
		fmt.Fprintf(s.person.out, "  %s: %s %s\n", name, inWords(is.State), printable(is.Description))
	}
	fmt.Fprintf(s.person.out, "  the CI on Linux: %s\n", ci)
	fmt.Fprintf(s.person.out, "This writes %s as good, with %q.\nType the number of the release to write it: ", result, sentence)
	answer, err := bufio.NewReader(s.person.in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if strings.TrimSpace(answer) != next.number.String() {
		return fmt.Errorf("the answer is not %v: %s", next.number, byAPerson)
	}
	return writeResult(ctx, s.hub, s.out, commit, status{good, result, sentence})
}

func printable(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, text)
}
