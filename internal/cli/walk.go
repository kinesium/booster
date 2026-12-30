package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/stevetosak/booster/internal/kalfa"
)

const walksDir = "walks"

// voiceHome is the folder with the voice of the walkthrough. All the instances of a
// machine read the same one, and none writes there.
func voiceHome() string {
	base := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "booster", "voice")
}

// recordOf reads what kalfa has on the work of a branch: the record of its Task.
func recordOf(client *kalfa.Client) func(ctx context.Context, dir, branch string) string {
	return func(ctx context.Context, dir, branch string) string {
		tasks, err := client.Tasks(ctx, dir)
		if err != nil {
			return ""
		}
		for _, t := range tasks {
			if t.Record == "" || t.Branch != branch && t.ID != strings.ReplaceAll(branch, "/", "-") {
				continue
			}
			if b, err := os.ReadFile(t.Record); err == nil {
				return string(b)
			}
		}
		return ""
	}
}
