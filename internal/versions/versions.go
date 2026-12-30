// Package versions keeps the booster that is installed and the one before it. A
// new version is on trial: it has to run for a while, and when it falls before
// that, the next start puts the version before back in its place.
package versions

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/stevetosak/booster/internal/jsonfile"
)

// TrialTime is how long a new version has to run before it stays.
const TrialTime = time.Minute

var form = jsonfile.Form{Reads: 1, Writes: 1}

// ErrNoneBefore says that there is no version to go back to.
var ErrNoneBefore = errors.New("no version from before is kept on this machine")

// inApp is where the program is in the app of macOS.
const inApp = "Contents/MacOS/booster"

// Item is what an install replaces as a whole: the program, and on macOS the app
// around it.
type Item string

// ItemOf is the item that a program belongs to.
func ItemOf(program string) Item {
	if app, ok := strings.CutSuffix(program, "/"+inApp); ok && strings.HasSuffix(app, ".app") {
		return Item(app)
	}
	return Item(program)
}

// Program is the path of the program in the item.
func (i Item) Program() string {
	if strings.HasSuffix(string(i), ".app") {
		return filepath.Join(string(i), inApp)
	}
	return string(i)
}

// Commit is the commit that a program was built from; "" when it does not say.
func Commit(program string) string {
	info, err := buildinfo.ReadFile(program)
	if err != nil {
		return ""
	}
	return buildOf(info).Commit
}

// Store keeps the version before and what is known of the trial, in a folder of
// the instance's state.
type Store struct{ dir string }

// In is the store in the instance's state folder.
func In(state string) Store { return Store{filepath.Join(state, "versions")} }

type kept struct {
	Version int    `json:"version"`
	Trial   *trial `json:"trial,omitempty"`
	// News is the last change of the installed version.
	News *News `json:"news,omitempty"`
	// TakenBack are the commits that were left for the version before; none of
	// them comes again by itself.
	TakenBack []string `json:"takenBack,omitempty"`
	// Origins say of the last builds with no number where they came from.
	Origins []Origin `json:"origins,omitempty"`
}

// Kind is where a build with no number came from.
type Kind string

const (
	Local Kind = "local" // the Operator built and installed it by hand
	Dev   Kind = "dev"   // this machine built it from develop
	Try   Kind = "try"   // this machine built it from a branch, before the merge
)

// Origin is where the build of a commit came from. An older booster drops it, and then
// the build counts as a local one.
type Origin struct {
	Is     Kind   `json:"is"`
	Commit string `json:"commit"`
	Branch string `json:"branch,omitempty"` // of a try
}

// mostOrigins are more than the version that runs, the one before and the next one.
const mostOrigins = 8

// Comes says where the build that is installed next came from.
func (s Store) Comes(o Origin) error {
	return s.change(func(k *kept) {
		k.Origins = slices.DeleteFunc(k.Origins, func(old Origin) bool { return old.Commit == o.Commit })
		k.Origins = append(k.Origins, o)
		k.Origins = k.Origins[max(0, len(k.Origins)-mostOrigins):]
	})
}

// OriginOf is where the build of a commit came from.
func (s Store) OriginOf(commit string) Origin {
	k, err := s.read()
	if err != nil {
		log.Printf("where the build of %q came from: %v", commit, err)
	}
	return k.originOf(commit)
}

func (k kept) originOf(commit string) Origin {
	i := slices.IndexFunc(k.Origins, func(o Origin) bool { return o.Commit == commit })
	if commit == "" || i < 0 {
		return Origin{Is: Local, Commit: commit}
	}
	return k.Origins[i]
}

// Change is what became of the installed version.
type Change string

const (
	Came     Change = "came"
	WentBack Change = "back" // the Operator took the version before
	Fell     Change = "fell" // it did not hold, so the version before runs again
)

// News is a change of the installed version, for the Operator.
type News struct {
	Is Change `json:"is"`
	// Number is the release that fell; "" for a local build. After another change it
	// is the version that runs.
	Number string `json:"number,omitempty"`
	// Commit is that of the version that was left; "" when it does not say one.
	Commit string    `json:"commit,omitempty"`
	Why    string    `json:"why,omitempty"` // it fell
	At     time.Time `json:"at"`
}

func newsOf(is Change) *News { return &News{Is: is, At: time.Now().Round(0)} }

type trial struct {
	Item Item `json:"item"`
	// Begun is when a core of the new version started; zero until then.
	Begun time.Time `json:"begun,omitzero"`
}

func (s Store) file() string { return filepath.Join(s.dir, "versions.json") }

func (s Store) read() (kept, error) {
	k := kept{Version: form.Writes}
	if _, err := jsonfile.Read(s.file(), &k); err != nil {
		return k, err
	}
	err := form.Check(s.file(), k.Version)
	k.Version = form.Writes
	return k, err
}

// lockWait is how long a change waits for one of another process. A lock that is held
// for longer is that of a process that hangs, and the change goes on without it.
const lockWait = 5 * time.Second

// lock has the changes of several processes come one after the other: the core ends a
// trial while the command of an install or of the way back writes the same file.
func (s Store) lock() (free func(), err error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(s.dir, "versions.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(lockWait); ; time.Sleep(5 * time.Millisecond) {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) || time.Now().After(deadline) {
			log.Printf("the lock of %s: %v; the change goes on without it", s.file(), err)
			break
		}
	}
	return func() { _ = f.Close() }, nil
}

// ErrInstalls says that another process changes the installed version.
var ErrInstalls = errors.New("another version of booster is being put in place just now")

// Alone lets one process at a time change the installed version: the core does it by
// itself, and the Operator in a terminal.
func (s Store) Alone() (free func(), err error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(s.dir, "install.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	switch err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); {
	case errors.Is(err, syscall.EWOULDBLOCK):
		return nil, errors.Join(ErrInstalls, f.Close())
	case err != nil:
		return nil, errors.Join(err, f.Close())
	}
	return func() { _ = f.Close() }, nil
}

func (s Store) change(f func(*kept)) error {
	free, err := s.lock()
	if err != nil {
		return err
	}
	defer free()
	k, err := s.read()
	if err != nil {
		return err
	}
	f(&k)
	return jsonfile.WriteDurable(s.file(), k)
}

// before is where the version before lies. It has the item's name, since on macOS
// an app is only one with its ending.
func (s Store) before(item Item) Item {
	return Item(filepath.Join(s.dir, "before", filepath.Base(string(item))))
}

// Before is the version before the item, to go back to.
func (s Store) Before(item Item) (Item, error) {
	b := s.before(item)
	if _, err := os.Stat(b.Program()); err != nil {
		return "", ErrNoneBefore
	}
	return b, nil
}

// Install puts the item from in the place of the item at, keeps the one that was
// there, and begins the trial. On an empty place there is no trial, since there is
// nothing to go back to.
func (s Store) Install(from, at Item) error {
	if _, err := os.Stat(at.Program()); errors.Is(err, os.ErrNotExist) {
		return Put(from, at)
	}
	// One that is still on trial, or a try, is nothing to go back to: the version before
	// it is.
	k, err := s.read()
	if err != nil {
		return err
	}
	passes := k.Trial != nil && k.Trial.Item == at || k.originOf(Commit(at.Program())).Is == Try
	if _, err := s.Before(at); err != nil || !passes {
		if err := Put(at, s.before(at)); err != nil {
			return fmt.Errorf("keep the version before: %w", err)
		}
	}
	// The mark comes first: a new version with no mark would have no way back.
	if err := s.change(func(k *kept) { k.Trial = &trial{Item: at} }); err != nil {
		return err
	}
	if err := Put(from, at); err != nil {
		return err
	}
	return s.change(func(k *kept) { k.News = newsOf(Came) })
}

// Fall is Back for a version that did not hold, with its number and the reason.
func (s Store) Fall(at Item, number string, why error) error {
	news := newsOf(Fell)
	news.Number, news.Why = number, why.Error()
	return s.goBack(at, news)
}

// News is the last change of the installed version; nil for none that is known.
func (s Store) News() (*News, error) {
	k, err := s.read()
	return k.News, err
}

// Back exchanges the item and the version before. That one ran here already, so it needs
// no trial, unless it was left: then it may be one that fell.
func (s Store) Back(at Item) error { return s.goBack(at, newsOf(WentBack)) }

func (s Store) goBack(at Item, news *News) error {
	before, err := s.Before(at)
	if err != nil {
		return err
	}
	left, comes := Commit(at.Program()), Commit(before.Program())
	aside := Item(filepath.Join(s.dir, "left", filepath.Base(string(at))))
	if err := Put(at, aside); err != nil {
		return err
	}
	defer os.RemoveAll(filepath.Dir(string(aside)))
	if err := Put(before, at); err != nil {
		return err
	}
	if err := Put(aside, before); err != nil {
		return err
	}
	news.Commit = left
	return s.change(func(k *kept) {
		k.Trial, k.News = nil, news
		if comes != "" && slices.Contains(k.TakenBack, comes) {
			k.TakenBack = slices.DeleteFunc(k.TakenBack, func(c string) bool { return c == comes })
			if news.Is == WentBack {
				k.Trial = &trial{Item: at}
			}
		}
		if left != "" && !slices.Contains(k.TakenBack, left) {
			k.TakenBack = append(k.TakenBack, left)
		}
	})
}

// Trial is the one of a core that runs now.
type Trial struct {
	store Store
	begun time.Time
}

// Begin is for a core that starts from the item. It gives its trial, nil when the
// item is on none, and says whether the item fell: a core of it started before and
// got neither to Pass nor to Pause.
func (s Store) Begin(item Item) (_ *Trial, fell bool, err error) {
	k, err := s.read()
	if err != nil || k.Trial == nil || k.Trial.Item != item {
		return nil, false, err
	}
	if !k.Trial.Begun.IsZero() {
		return nil, true, nil
	}
	t := &Trial{store: s, begun: time.Now().Round(0)}
	return t, false, s.change(func(k *kept) { k.Trial.Begun = t.begun })
}

// Pass ends the trial: the version stays.
func (t *Trial) Pass() error { return t.change(func(k *kept) { k.Trial = nil }) }

// Pause is for a core that was told to stop, which is no fall. The next one begins
// the trial again.
func (t *Trial) Pause() error {
	return t.change(func(k *kept) { k.Trial.Begun = time.Time{} })
}

// change is for this trial alone: another version may be installed already, with a
// trial of its own.
func (t *Trial) change(f func(*kept)) error {
	if t == nil {
		return nil
	}
	return t.store.change(func(k *kept) {
		if k.Trial != nil && k.Trial.Begun.Equal(t.begun) {
			f(k)
		}
	})
}

// TakenBack says whether the Operator, or a fall, left that commit for the version
// before it.
func (s Store) TakenBack(commit string) (bool, error) {
	k, err := s.read()
	return slices.Contains(k.TakenBack, commit), err
}

// Room is a new empty folder for a version that comes from elsewhere, until it is
// installed. The temporary folder of a system can forbid that a program in it runs.
func (s Store) Room() (string, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return "", err
	}
	return os.MkdirTemp(s.dir, "new-")
}

// Next is the empty folder for the version that the core gets by itself, until it takes
// over. It is one for all, so what an earlier core left there goes; only the core that
// has the instance's lock uses it.
func (s Store) Next() (string, error) {
	dir := filepath.Join(s.dir, "next")
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	return dir, os.MkdirAll(dir, 0o700)
}

// Put makes to a copy of from. What is there is replaced as a whole, so a program
// that runs from it keeps its file, and nobody finds half of the new one.
func Put(from, to Item) error {
	dir := filepath.Dir(string(to))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(dir, ".booster-new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	fresh, old := filepath.Join(tmp, "new"), filepath.Join(tmp, "old")
	info, err := os.Stat(string(from))
	if err != nil {
		return err
	}
	if !info.IsDir() {
		if err := errors.Join(copyFile(string(from), fresh), sameTime(from, Item(fresh), "")); err != nil {
			return err
		}
		return os.Rename(fresh, string(to))
	}
	if err := errors.Join(os.CopyFS(fresh, os.DirFS(string(from))), sameTime(from, Item(fresh), inApp)); err != nil {
		return err
	}
	// A folder with files in it cannot be renamed over.
	if err := os.Rename(string(to), old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(fresh, string(to)); err != nil {
		return errors.Join(err, os.Rename(old, string(to)))
	}
	return nil
}

// sameTime gives the copy of a program the time of the first one: an open window
// tells by it whether the core became another build.
func sameTime(from, to Item, program string) error {
	info, err := os.Stat(filepath.Join(string(from), program))
	if err != nil {
		return err
	}
	return os.Chtimes(filepath.Join(string(to), program), time.Time{}, info.ModTime())
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	return errors.Join(err, out.Close())
}

// CanRead says whether this booster can read what another one keeps here.
func (s Store) CanRead() error {
	var k kept
	return form.CanRead(s.file(), &k, &k.Version)
}
