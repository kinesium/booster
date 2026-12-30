package devbuild

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
)

// api is the repository in the API of GitHub. A rehearsal stamps a stand-in with
// -ldflags -X.
var api = "https://api.github.com/repos/kinesium/booster"

const (
	// anHour is what GitHub answers without a login to all programs of an address: 60 an
	// hour. This is booster's part on one machine.
	anHour = 15
	// newestRuns are enough to have the run of a pull request beside that of its merge.
	newestRuns = 50
	maxAnswer  = 8 << 20
)

// errAsked says that this hour's questions are used up.
var errAsked = errors.New("GitHub was asked for the results of the CI often enough in this hour")

// ci knows the runs of the workflow ci. One question gives the newest runs of all
// branches, so it answers for each commit at once.
type ci struct {
	api   string
	file  string
	runs  []run
	asked time.Time
}

// run is one of the workflow.
type run struct {
	Event      string `json:"event"`
	Number     int    `json:"run_number"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Commit     string `json:"head_sha"`
	Head       struct {
		Tree string `json:"tree_id"`
	} `json:"head_commit"`
}

func (r run) ended() bool { return r.Status == "completed" }

func newCI(file string) *ci { return &ci{api: api, file: file} }

// of is what the runs say of a commit; known is false for one that they say nothing of.
//
// Its own run on develop counts first. Without its end a good run on the same tree does,
// since that is the same source: a merge has the tree of its pull request where nothing
// else came into develop meanwhile. The history says nothing here, only the tree does.
func (c *ci) of(this commit) (is State, known bool) {
	var own *run
	for i, r := range c.runs {
		if r.Commit == this.hash && r.Event != "pull_request" && (own == nil || r.Number > own.Number) {
			own = &c.runs[i]
		}
	}
	if own != nil && own.ended() {
		return stateOf(*own), true
	}
	for _, r := range c.runs {
		if r.Head.Tree != this.tree {
			continue
		}
		if stateOf(r) == Good {
			return Good, true
		}
		known = true
	}
	return Runs, known || own != nil
}

func stateOf(r run) State {
	switch {
	case !r.ended():
		return Runs
	case r.Conclusion == "success":
		return Good
	}
	return Red
}

// askedFile are the times of the last questions. They outlive the core, since each new
// version is a new core.
type askedFile struct {
	Asked []time.Time `json:"asked"`
}

// lately are the questions of the last hour.
func (c *ci) lately() []time.Time {
	var f askedFile
	_, _ = jsonfile.Read(c.file, &f)
	return slices.DeleteFunc(f.Asked, func(t time.Time) bool { return time.Since(t) >= time.Hour })
}

// mayAsk says whether it is time for a question, where the newest commit came at since. A
// run takes some minutes; one that is red after that can only become good by hand.
func (c *ci) mayAsk(since time.Time, every time.Duration) bool {
	if c.asked.Before(since) {
		return true
	}
	gap := 2 * every
	if c.asked.Sub(since) > 20*every {
		gap = 15 * every
	}
	return time.Since(c.asked) >= gap
}

// ask gets the newest runs.
func (c *ci) ask(ctx context.Context) error {
	before := c.lately()
	if len(before) >= anHour {
		return errAsked
	}
	c.asked = time.Now()
	if err := jsonfile.Write(c.file, askedFile{append(before, c.asked.Round(0))}); err != nil {
		return err
	}
	ctx, stop := context.WithTimeout(ctx, askTime)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/actions/workflows/ci.yml/runs?per_page=%d", c.api, newestRuns), nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("ask GitHub for the results of the CI: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ask GitHub for the results of the CI: it answers %s", resp.Status)
	}
	var doc struct {
		Runs []run `json:"workflow_runs"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAnswer)).Decode(&doc); err != nil {
		return fmt.Errorf("the results of the CI at GitHub: %w", err)
	}
	c.runs = doc.Runs
	return nil
}
