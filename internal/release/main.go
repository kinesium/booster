// Command release is the work of a release that is not a person's: its number, the gate
// of the pipeline (.github/workflows/release.yml) and the two results that a release
// waits for. docs/releases.md says who runs what, and when.
//
//	go run ./internal/release next                  # the number of the next release
//	go run ./internal/release gate <file>           # in the pipeline: may this be released?
//	go run ./internal/release checks <commit>       # the full checks, and release/checks
//	go run ./internal/release review <commit> good|bad "<one public sentence>"
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const usage = "usage: go run ./internal/release next | gate <file for the notes> | checks <commit> | review <commit> good|bad <sentence>"

// What the program ends with. go run makes a 1 of each but the first, and prints it.
const (
	fine    = 0
	isBad   = 1
	nothing = 2
)

func main() {
	log.SetFlags(0)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:]))
}

func run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		args = []string{""}
	}
	outside := surroundings{
		hub: ghProgram{}, source: source, out: os.Stdout, person: terminalOf(os.Stdin, os.Stdout),
		lock: "/tmp/agents-full-suite.lock", holdMac: holdMac, pause: 15 * time.Second, looks: 120,
	}
	switch args[0] {
	case "next":
		return ended(next(ctx))
	case "gate":
		return ended(runGate(ctx, args[1:]))
	case "checks":
		passed, err := checks(ctx, args[1:], outside)
		if err == nil && !passed {
			return isBad
		}
		return written(err)
	case "review":
		return written(review(ctx, args[1:], outside))
	}
	return ended(errors.New(usage))
}

func written(err error) int {
	if err != nil {
		log.Printf("no result is written: %v", err)
		return nothing
	}
	return fine
}

func ended(err error) int {
	if err != nil {
		log.Print(err)
		return isBad
	}
	return fine
}

const changelogFile = "CHANGELOG.md"

func next(ctx context.Context) error {
	text, err := os.ReadFile(changelogFile)
	if err != nil {
		return err
	}
	refs, err := refsOf(ctx, "origin")
	if err != nil {
		return err
	}
	r, err := nextRelease(string(text), tagsIn(refs))
	if err == nil {
		fmt.Println(r.number)
	}
	return err
}

// runGate prints what the later jobs need, in the form of GitHub's outputs, and writes
// what is new into the file.
func runGate(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New(usage)
	}
	text, err := os.ReadFile(changelogFile)
	if err != nil {
		return err
	}
	refs, err := refsOf(ctx, "origin")
	if err != nil {
		return err
	}
	s := start{os.Getenv("GITHUB_REPOSITORY"), os.Getenv("GITHUB_EVENT_NAME"), os.Getenv("GITHUB_REF"), os.Getenv("GITHUB_SHA")}
	r, refusals, err := gate(ctx, ghProgram{}, s, string(text), refs)
	if err != nil {
		return err
	}
	for _, refusal := range refusals {
		log.Printf("::error::%s", refusal)
	}
	if len(refusals) > 0 {
		return errors.New("nothing is released")
	}
	if err := os.WriteFile(args[0], []byte(r.words+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("number=%v\nbefore=%s\n", r.number, r.before)
	return nil
}
