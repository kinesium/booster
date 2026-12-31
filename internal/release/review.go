package main

import (
	"context"
	"errors"
)

const reviewUsage = `usage: go run ./internal/release review <full commit id> good|bad "<one public sentence>"
       go run ./internal/release review <full commit id> --urgent "<reason>"`

func review(ctx context.Context, args []string, s surroundings) error {
	if len(args) != 3 {
		return errors.New(reviewUsage)
	}
	commit, verdict, text := args[0], args[1], args[2]
	state := map[string]string{"good": good, "bad": bad}[verdict]
	switch {
	case verdict == "--urgent":
		return writeUrgent(ctx, s, commit, reviewResult, text)
	case state == "":
		return errors.New(reviewUsage)
	}
	if err := checkCommit(commit); err != nil {
		return err
	}
	sentence, err := publicSentence(text)
	if err != nil {
		return err
	}
	return writeResult(ctx, s.hub, s.out, commit, status{state, reviewResult, sentence})
}
