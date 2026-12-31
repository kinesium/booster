package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/stevetosak/booster/internal/transcript"
)

const (
	talkTurns = 20
	talkRunes = 20000
)

func runTranscript(e env, args []string) error {
	flags := flag.NewFlagSet("transcript", flag.ContinueOnError)
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 || flags.Arg(0) == "" {
		return usageError("usage: booster transcript <id>")
	}
	turns, err := e.client().TalkEnd(flags.Arg(0))
	if err != nil {
		return err
	}
	return printTalk(os.Stdout, turns)
}

func printTalk(w io.Writer, turns []transcript.Turn) error {
	said := lastSaid(turns)
	for i, t := range said {
		if i > 0 {
			t = "\n" + t
		}
		if _, err := fmt.Fprintln(w, t); err != nil {
			return err
		}
	}
	return nil
}

func lastSaid(turns []transcript.Turn) []string {
	var said []string
	for left := talkRunes; len(turns) > 0 && len(said) < talkTurns && left > 0; turns = turns[:len(turns)-1] {
		t := turns[len(turns)-1]
		text := []rune(printable(t.Text))
		if len(text) == 0 {
			continue
		}
		if len(text) > left {
			text = append([]rune("… "), text[len(text)-left:]...)
		}
		left -= len(text)
		said = append([]string{headOf(t) + "\n" + string(text)}, said...)
	}
	return said
}

func headOf(t transcript.Turn) string {
	who := "To the agent"
	if t.Who == transcript.Agent {
		who = "The agent"
	}
	if t.At.IsZero() {
		return who + ":"
	}
	return who + ", " + t.At.Local().Format("2 Jan 15:04") + ":"
}

func printable(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || unicode.IsPrint(r) {
			return r
		}
		return -1
	}, text))
}
