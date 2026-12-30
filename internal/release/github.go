package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/stevetosak/booster/internal/gitcli"
)

const (
	repository = "kinesium/booster"
	source     = "https://github.com/" + repository + ".git"
)

type github interface {
	get(ctx context.Context, path string, into any) (found bool, err error)
	post(ctx context.Context, path string, body any) error
}

// ghProgram is GitHub through the gh of the machine, with its login.
type ghProgram struct{}

var errNotThere = errors.New("GitHub has nothing there")

func (ghProgram) get(ctx context.Context, path string, into any) (bool, error) {
	out, err := callGitHub(ctx, nil, path)
	if errors.Is(err, errNotThere) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(out, into)
}

func (ghProgram) post(ctx context.Context, path string, body any) error {
	text, err := json.Marshal(body)
	if err != nil {
		return err
	}
	_, err = callGitHub(ctx, text, "--method", "POST", "--input", "-", path)
	return err
}

func callGitHub(ctx context.Context, input []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", append([]string{"api"}, args...)...)
	cmd.Stdin = bytes.NewReader(input)
	out, err := cmd.Output()
	path := args[len(args)-1]
	var exit *exec.ExitError
	switch {
	case !errors.As(err, &exit):
		return out, err
	case strings.Contains(string(exit.Stderr), "(HTTP 404)"):
		return nil, fmt.Errorf("%w: %s", errNotThere, path)
	}
	return nil, fmt.Errorf("GitHub refused %s: %s", path, strings.TrimSpace(string(exit.Stderr)))
}

// refsOf is what the branches and tags of the repository at from stand on now. A
// checkout can be behind.
func refsOf(ctx context.Context, from string) (map[string]string, error) {
	out, err := git(ctx, ".", "ls-remote", "--heads", "--tags", "--refs", from)
	if err != nil {
		return nil, err
	}
	refs := map[string]string{}
	for line := range strings.Lines(out) {
		if commit, ref, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			refs[ref] = commit
		}
	}
	return refs, nil
}

func tagsIn(refs map[string]string) []string {
	var tags []string
	for ref := range refs {
		if tag, ok := strings.CutPrefix(ref, "refs/tags/"); ok {
			tags = append(tags, tag)
		}
	}
	return tags
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = gitcli.WithoutRepoEnv(os.Environ())
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
	}
	return strings.TrimSpace(string(out)), err
}
