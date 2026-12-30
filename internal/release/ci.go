package main

import (
	"context"
	"fmt"
	"time"
)

const (
	workflow = "repos/" + repository + "/actions/workflows/ci.yml"

	onPush = "push"
	byHand = "workflow_dispatch"
)

type ciState string

const (
	ciNone     ciState = "it has not run"
	ciRuns     ciState = "it still runs"
	ciGreen    ciState = "green"
	ciRed      ciState = "red"
	ciNoAnswer ciState = "it was stopped before its end"
)

type ciRun struct {
	Event      string `json:"event"`
	HeadSHA    string `json:"head_sha"`
	Number     int    `json:"run_number"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

// ciOn is how the newest run of each kind ended on the commit. A run of a pull request
// tests the merge with its base, so it alone does not say that the commit was tested.
func ciOn(ctx context.Context, hub github, commit string) (ciState, error) {
	var all struct {
		Runs []ciRun `json:"workflow_runs"`
	}
	if _, err := hub.get(ctx, workflow+"/runs?head_sha="+commit+"&per_page=100", &all); err != nil {
		return "", err
	}
	newest := map[string]ciRun{}
	for _, run := range all.Runs {
		if known, ok := newest[run.Event]; run.HeadSHA == commit && (!ok || run.Number > known.Number) {
			newest[run.Event] = run
		}
	}
	has := map[ciState]bool{}
	for _, run := range newest {
		has[run.state()] = true
	}
	_, pushed := newest[onPush]
	_, started := newest[byHand]
	switch {
	case has[ciRed]:
		return ciRed, nil
	case !pushed && !started:
		return ciNone, nil
	case has[ciRuns]:
		return ciRuns, nil
	case has[ciNoAnswer]:
		return ciNoAnswer, nil
	}
	return ciGreen, nil
}

func (run ciRun) state() ciState {
	switch {
	case run.Status != "completed":
		return ciRuns
	case run.Conclusion == "success":
		return ciGreen
	case run.Conclusion == "failure":
		return ciRed
	}
	return ciNoAnswer
}

func startCI(ctx context.Context, hub github, branch string) error {
	return hub.post(ctx, workflow+"/dispatches", map[string]string{"ref": branch})
}

// endOfCI waits until the CI has ended, and looks at it so many times at most.
func endOfCI(ctx context.Context, hub github, commit string, pause time.Duration, looks int) (ciState, error) {
	for {
		state, err := ciOn(ctx, hub, commit)
		if looks--; err != nil || state != ciNone && state != ciRuns || looks <= 0 {
			return state, err
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("stopped: %w", ctx.Err())
		case <-time.After(pause):
		}
	}
}
