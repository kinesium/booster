// Package packaging has the files that booster brings beside its program.
package packaging

import (
	"bytes"
	_ "embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	//go:embed booster.desktop
	entry string
	//go:embed booster.svg
	icon []byte
	//go:embed booster-small.svg
	smallIcon []byte
)

// InstallEntry puts booster's desktop entry and its icons into the share folder
// beside the bin folder that the program is in; a program in another folder gets
// none. The windows and the notifications of the main instance belong to the entry
// by its name.
func InstallEntry(program string) error {
	bin := filepath.Dir(program)
	if filepath.Base(bin) != "bin" {
		return nil
	}
	share := filepath.Join(filepath.Dir(bin), "share")
	icons := filepath.Join(share, "icons", "hicolor")
	files := map[string][]byte{filepath.Join(icons, "scalable", "apps", "booster.svg"): icon}
	for _, size := range []string{"16x16", "24x24", "32x32"} {
		files[filepath.Join(icons, size, "apps", "booster.svg")] = smallIcon
	}
	drawn := false
	for path, content := range files {
		changed, err := write(path, content)
		if err != nil {
			return err
		}
		drawn = drawn || changed
	}
	if drawn {
		// A desktop that runs looks for changed icons only when the folder of their
		// theme is newer than the last time.
		now := time.Now()
		if err := os.Chtimes(icons, now, now); err != nil {
			return err
		}
	}
	_, err := write(filepath.Join(share, "applications", "booster.desktop"), []byte(strings.ReplaceAll(entry, "@BIN@", program)))
	return err
}

// write leaves a file with that content as it is, so an update that changes nothing
// here does not have the desktop read its entries again.
func write(path string, content []byte) (changed bool, err error) {
	was, err := os.ReadFile(path)
	if err == nil && bytes.Equal(was, content) {
		return false, nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, content, 0o644)
}
