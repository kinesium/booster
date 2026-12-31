package kalfa

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/stevetosak/booster/internal/ownstart"
	"github.com/stevetosak/booster/internal/shellenv"
)

const ModeGuided = "guided"

var OwnerRoles = []string{RoleWorker, RoleOrchestrator}

type OwnerStart struct {
	Note    string
	Role    string
	Branch  string
	Name    string
	Starter string
	Text    string
	Key     string
}

type StartedOwner struct {
	Note    string      `json:"note"`
	Task    string      `json:"task"`
	ShortID string      `json:"shortId,omitempty"`
	Role    string      `json:"role"`
	How     string      `json:"how"`
	Session HostSession `json:"session"`
	Notes   []string    `json:"notes"`
}

const (
	RefusedNameTaken = "name-taken"
	RefusedHasTask   = "has-task"
)

var passing = []string{"changed", "busy", "no-host", "not-started"}

func (r *Refusal) Passes() bool { return slices.Contains(passing, r.Reason) }

const ownerTimeout = 2 * time.Minute

const envSocket = "BOOSTER_SOCKET"

func (c *Client) StartOwner(ctx context.Context, socket string, s OwnerStart) (StartedOwner, error) {
	args := []string{"agents", s.Role, "--note", s.Note}
	for _, option := range [][2]string{{"--branch", s.Branch}, {"--name", s.Name}, {"--starter", s.Starter}} {
		if option[1] != "" {
			args = append(args, option[0], option[1])
		}
	}
	stdout, err := c.ofNoSession(socket).forStart(s.Key).runFor(ctx, ownerTimeout, outside, []byte(s.Text), append(args, "--json")...)
	var ended *exitError
	if errors.As(err, &ended) && ended.code == refusedCode {
		var doc struct {
			Refused *Refusal `json:"refused"`
		}
		if read(ended.stdout, &doc, ended.what) == nil && doc.Refused != nil {
			return StartedOwner{}, doc.Refused
		}
	}
	if err != nil {
		return StartedOwner{}, err
	}
	var out StartedOwner
	if err := read(stdout, &out, "agents "+s.Role); err != nil {
		return StartedOwner{}, err
	}
	if out.Task == "" || out.Session.ID == "" {
		return StartedOwner{}, fmt.Errorf("kalfa agents %s did not say which session has the card", s.Role)
	}
	return out, nil
}

func (c *Client) ofNoSession(socket string) *Client {
	environ := c.Env
	if environ == nil {
		environ = os.Environ()
	}
	return &Client{Command: c.Command, Timeout: c.Timeout, Env: append(shellenv.WithoutIdentity(environ), envSocket+"="+socket)}
}

func (c *Client) forStart(key string) *Client {
	environ := c.Env
	if environ == nil {
		environ = os.Environ()
	}
	return &Client{Command: c.Command, Timeout: c.Timeout, Env: append(slices.Clone(environ), ownstart.EnvKey+"="+key)}
}
