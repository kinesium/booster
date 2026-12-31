package kalfa

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	FollowsDev     = "dev"
	FollowsRelease = "release"
)

const (
	BuildNewest  = "newest"
	BuildHeld    = "held"
	BuildTrying  = "trying"
	BuildWaiting = "waiting"
	BuildOffline = "offline"
	BuildBlocked = "blocked"
)

const TakenBack = "back"

const buildOther = "other"

var (
	buildStates     = []string{BuildNewest, BuildHeld, BuildTrying, BuildWaiting, BuildOffline, BuildBlocked}
	buildBlockKinds = []string{"not-installed", "program", "settings", buildOther}
	buildSteps      = []string{"build", "empty-home", "memory", "install", TakenBack}
)

type Builds struct {
	Follows string      `json:"follows"`
	State   string      `json:"state,omitempty"`
	Reason  string      `json:"reason,omitempty"`
	Block   *BuildBlock `json:"block,omitempty"`
	Live    *LiveBuild  `json:"live,omitempty"`
	Before  *Build      `json:"before,omitempty"`
	Newest  string      `json:"newest,omitempty"`
	Looked  *time.Time  `json:"looked,omitempty"`
	Fell    *BuildFall  `json:"fell,omitempty"`
	Busy    bool        `json:"busy,omitempty"`
	Refused *Refusal    `json:"refused,omitempty"`
}

type Build struct {
	Kind    string    `json:"kind"`
	Version string    `json:"version"`
	Commit  string    `json:"commit,omitempty"`
	Branch  string    `json:"branch,omitempty"`
	Since   time.Time `json:"since"`
	Program string    `json:"program"`
}

type LiveBuild struct {
	Build
	Installed []InstalledChange `json:"installed,omitempty"`
}

type InstalledChange struct {
	Name    string   `json:"name"`
	Changes []string `json:"changes"`
}

type BuildBlock struct {
	Kind   string    `json:"kind"`
	Reason string    `json:"reason"`
	WayOut string    `json:"wayOut,omitempty"`
	Since  time.Time `json:"since"`
}

type BuildFall struct {
	Commit string    `json:"commit"`
	Branch string    `json:"branch,omitempty"`
	At     time.Time `json:"at"`
	Step   string    `json:"step"`
	Reason string    `json:"reason"`
}

func (b *LiveBuild) IsSame(other *LiveBuild) bool {
	if b == nil || other == nil {
		return b == other
	}
	return b.Program == other.Program && b.Since.Equal(other.Since)
}

const (
	updateBuildLimit = 12 * time.Minute
	backLimit        = 3 * time.Minute
)

func (c *Client) UpdateBuild(ctx context.Context, again bool) (Builds, error) {
	args := []string{"setup", "update", "--json"}
	if again {
		args = append(args, "--again")
	}
	return c.builds(ctx, updateBuildLimit, args...)
}

func (c *Client) BuildState(ctx context.Context) (Builds, error) {
	return c.builds(ctx, defaultTimeout, "setup", "update", "state", "--json")
}

func (c *Client) BackToBuild(ctx context.Context, by string) (Builds, error) {
	if by != "" {
		if !filepath.IsAbs(by) {
			return Builds{}, fmt.Errorf("%q is no whole path of a kalfa", by)
		}
		c = &Client{Command: by, Env: c.Env, Timeout: c.Timeout}
	}
	return c.builds(ctx, backLimit, "setup", "update", "back", "--json")
}

func (c *Client) builds(ctx context.Context, limit time.Duration, args ...string) (Builds, error) {
	to, err := newOutlivingFiles()
	if err != nil {
		return Builds{}, err
	}
	defer to.close()
	stdout, err := c.runSaying(ctx, limit, outside, nil, to, args...)
	if err != nil {
		return Builds{}, orOld(err)
	}
	return readBuilds(stdout)
}

func readBuilds(stdout []byte) (Builds, error) {
	const what = "setup update"
	var doc struct {
		Builds
		Block *struct {
			BuildBlock
			WayOut string `json:"way-out"`
		} `json:"block"`
	}
	if err := read(stdout, &doc, what); err != nil {
		return Builds{}, err
	}
	out := doc.Builds
	switch {
	case out.Follows != FollowsDev && out.Follows != FollowsRelease:
		return Builds{}, fmt.Errorf("kalfa %s follows %q, which this booster does not know", what, out.Follows)
	case out.Follows == FollowsDev && !slices.Contains(buildStates, out.State):
		return Builds{}, fmt.Errorf("kalfa %s says the state %q, which this booster does not know", what, out.State)
	case out.State == BuildBlocked && doc.Block == nil:
		return Builds{}, fmt.Errorf("kalfa %s says that the update is blocked, and not by what", what)
	}
	if out.State == BuildBlocked {
		block := doc.Block.BuildBlock
		block.WayOut = doc.Block.WayOut
		block.Kind = knownOr(block.Kind, buildBlockKinds)
		out.Block = &block
	}
	if out.Fell != nil {
		out.Fell.Step = knownOr(out.Fell.Step, buildSteps)
	}
	return out, nil
}

func knownOr(word string, known []string) string {
	if slices.Contains(known, word) {
		return word
	}
	return buildOther
}

type outlivingFiles struct{ out, err *os.File }

func newOutlivingFiles() (*outlivingFiles, error) {
	var files [2]*os.File
	for i := range files {
		f, err := os.CreateTemp("", "booster-kalfa-")
		if err != nil {
			return nil, err
		}
		files[i] = f
		if err := os.Remove(f.Name()); err != nil {
			return nil, err
		}
	}
	return &outlivingFiles{files[0], files[1]}, nil
}

func (f *outlivingFiles) writers() (out, err io.Writer) { return f.out, f.err }

func (f *outlivingFiles) said() (out, err []byte) { return whole(f.out), whole(f.err) }

func (f *outlivingFiles) close() {
	_ = f.out.Close()
	_ = f.err.Close()
}

func whole(f *os.File) []byte {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil
	}
	b, _ := io.ReadAll(f)
	return b
}
