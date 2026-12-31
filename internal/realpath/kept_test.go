package realpath

import (
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestAKeptPathIsAskedAgainAfterItsTime(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	one, two, link := filepath.Join(root, "one"), filepath.Join(root, "two"), filepath.Join(root, "link")
	do := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	do(os.Mkdir(one, 0o700))
	do(os.Mkdir(two, 0o700))
	synctest.Test(t, func(t *testing.T) {
		k := Kept{For: time.Second}
		is := func(what, want string) {
			t.Helper()
			if got := k.Or(link); got != want {
				t.Errorf("%s: %s, want %s", what, got, want)
			}
		}
		is("a folder that is not there", link)
		do(os.Symlink(one, link))
		is("one that came", one)
		do(os.Remove(link))
		do(os.Symlink(two, link))
		is("another one in its place, at once", one)
		time.Sleep(time.Second)
		is("another one in its place, after its time", two)
	})
}
