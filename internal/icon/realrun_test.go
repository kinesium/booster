package icon

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// BOOSTER_TEST_DRAW=<folder of repositories> has the real Claude Code draw an icon for
// each of them, and leaves <name>.svg and <name>.png there.
func TestARealRunDraws(t *testing.T) {
	root := os.Getenv("BOOSTER_TEST_DRAW")
	if root == "" {
		t.Skip("BOOSTER_TEST_DRAW names no folder")
	}
	folders, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range folders {
		if at, err := os.Stat(filepath.Join(root, f.Name())); err != nil || !at.IsDir() {
			continue
		}
		t.Run(f.Name(), func(t *testing.T) {
			t.Parallel()
			m := NewMaker(Options{Folder: t.TempDir(), Env: os.Environ()})
			start := time.Now()
			kept := false
			err := m.Draw(Order{Project: f.Name(), Dir: filepath.Join(root, f.Name()), Keep: func(i Icon) error {
				kept = true
				picture, err := i.Picture()
				if err != nil {
					return err
				}
				t.Logf("%s: %s, %.0f s", f.Name(), i.Shows, time.Since(start).Seconds())
				if err := os.WriteFile(filepath.Join(root, f.Name()+".svg"), []byte(i.SVG()), 0o600); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(root, f.Name()+".png"), picture, 0o600)
			}})
			if err != nil {
				t.Fatal(err)
			}
			m.runs.Wait()
			if !kept {
				t.Error(m.Of(f.Name()).Error)
			}
		})
	}
}
