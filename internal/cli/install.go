package cli

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime/pprof"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/devbuild"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/realpath"
	"github.com/stevetosak/booster/internal/session/ptyhost"
	"github.com/stevetosak/booster/internal/takeover"
	"github.com/stevetosak/booster/internal/updates"
	"github.com/stevetosak/booster/internal/versions"
)

// runInstall puts the build that runs it in the place of the installed booster, and
// lets it take the place of the core that runs.
func runInstall(e env, args []string) error {
	if len(args) != 1 {
		return usageError("usage: booster install <path>")
	}
	at, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	from, to := itemOf(self), itemOf(at)
	if from == to {
		return fmt.Errorf("this is the booster at %s already", at)
	}
	return replace(e, from, to, func(s versions.Store) error {
		if err := installEntry(e.inst, to); err != nil {
			return err
		}
		return s.Install(from, to)
	})
}

var (
	thisBuild = versions.Self()
	releases  = updates.GitHub() // where an update comes from
)

func runUpdate(e env, args []string) error {
	flags := flag.NewFlagSet("update", flag.ContinueOnError)
	back := flags.Bool("back", false, "go back to the version before")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return usageError("usage: booster update [-back]")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	state, err := e.inst.StateDir()
	if err != nil {
		return err
	}
	store, at := versions.In(state), itemOf(self)
	if !*back {
		return update(e, store, at)
	}
	before, err := store.Before(at)
	if err != nil {
		return err
	}
	return replace(e, before, at, func(s versions.Store) error { return s.Back(at) })
}

// update gets the newest release, which then puts itself in the place of this
// booster. A local build gives way too, since the Operator asks for it here.
func update(e env, store versions.Store, at versions.Item) error {
	if e.inst.Name == instance.Dev {
		return errNotInstalled
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	newest, err := releases.Newest(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("this version: %v\nnewest release: %v, %d MB\n", thisBuild, newest.Number, newest.Size/1e6)
	if !thisBuild.Before(newest.Number) {
		fmt.Println("there is nothing newer to get")
		return nil
	}
	room, err := store.Room()
	if err != nil {
		return err
	}
	defer os.RemoveAll(room)
	item, err := newest.Get(ctx, room)
	if err != nil {
		return fmt.Errorf("nothing is changed: %w", err)
	}
	return installs(e, item, at)
}

var errNotInstalled = errors.New("this booster is a build of a checkout, and another version takes the place of an installed one: run the one that `make install` put in place")

// installs has the version at the item put itself in place, in this terminal.
func installs(e env, item, at versions.Item) error {
	install := byItself(e.inst, item, "install", string(at))
	install.Stdout, install.Stderr = os.Stdout, os.Stderr
	if err := install.Run(); err != nil {
		return fmt.Errorf("the install of the new version: %w", err)
	}
	return nil
}

// runTry builds a branch and lets it take over, before its merge.
func runTry(e env, args []string) error {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return usageError("usage: booster try <branch>")
	}
	branch := args[0]
	if e.inst.Name == instance.Dev {
		return errNotInstalled
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	state, err := e.inst.StateDir()
	if err != nil {
		return err
	}
	if updates.ReadFollows(state) != updates.Dev {
		return errors.New("this machine follows the releases, and a try ends when develop has the branch: `booster follow dev` has it follow develop")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	source := devbuild.New(sourceIn(state), os.Environ(), time.Minute)
	commit, inDevelop, err := source.Branch(ctx, branch)
	if err != nil {
		return fmt.Errorf("nothing is changed: %w", err)
	}
	name := updates.Name("", commit.Hash, "")
	switch {
	case inDevelop:
		fmt.Printf("develop has %s already, so this machine gets it by itself\n", branch)
		return nil
	case commit.Hash == thisBuild.Commit:
		fmt.Printf("%s of %s runs already\n", name, branch)
		return nil
	}
	fmt.Printf("builds %s of %s: %s\n", name, branch, commit.Title)
	store := versions.In(state)
	room, err := store.Room()
	if err != nil {
		return err
	}
	defer os.RemoveAll(room)
	item, err := source.Build(ctx, commit.Hash, room)
	if err != nil {
		return fmt.Errorf("nothing is changed: %w", err)
	}
	if err := store.Comes(versions.Origin{Is: versions.Try, Commit: commit.Hash, Branch: branch}); err != nil {
		return err
	}
	if err := installs(e, item, itemOf(self)); err != nil {
		return err
	}
	fmt.Println("the try ends once develop has the branch, with a click in Settings, Updates, or with `booster update -back`")
	return nil
}

// updaterOf has the core of the installed program self update it.
func updaterOf(inst instance.Instance, state, self string, environ []string, o updates.Options) (*updates.Updater, error) {
	built, err := os.Stat(self)
	if err != nil {
		return nil, err
	}
	at := itemOf(self)
	o.Source, o.Own, o.Item, o.Built = releases, thisBuild, at, built.ModTime()
	o.Store, o.File = versions.In(state), filepath.Join(state, "update-told.json")
	o.Follows = func() updates.Follows { return updates.ReadFollows(state) }
	o.Develop = devbuild.New(sourceIn(state), environ, min(time.Minute, max(o.Every, time.Second)))
	o.Install = func(item versions.Item) error { return fromCore(byItself(inst, item, "install", string(at))) }
	o.Back = func() error { return fromCore(byItself(inst, at, "update", "-back")) }
	return updates.New(o), nil
}

// sourceIn is the folder of the builds that this machine makes for itself.
func sourceIn(state string) string { return filepath.Join(state, "devbuild") }

func runFollow(e env, args []string) error {
	if len(args) > 1 {
		return usageError("usage: booster follow [dev|release]")
	}
	state, err := e.inst.StateDir()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		fmt.Println(updates.ReadFollows(state))
		return nil
	}
	follows, err := updates.ParseFollows(args[0])
	if err != nil {
		return usageError("%v", err)
	}
	if err := updates.SetFollows(state, follows); err != nil {
		return err
	}
	fmt.Println(map[updates.Follows]string{
		updates.Dev:      "this machine follows develop: each good commit is built here and takes over at your click, or by itself once you are away",
		updates.Releases: "this machine follows the releases: a build of develop stays until you take a release, in the window or with `booster update`",
	}[follows])
	if err := e.client().Follows(); err != nil && !errors.Is(err, core.ErrNoCore) {
		return fmt.Errorf("the core that runs sees it at its next look: %w", err)
	}
	return nil
}

// byItself is a command of the booster at the item, as the Operator gives it in a
// terminal. Named, the instance's own core is the one that it reaches, also from a
// session of another one.
func byItself(inst instance.Instance, item versions.Item, args ...string) *exec.Cmd {
	cmd := exec.Command(item.Program(), args...)
	cmd.Env = append(os.Environ(), instance.EnvName+"="+inst.Name)
	return cmd
}

// fromCore runs such a command for the core, whose log has what it says. The fault that
// the command ends with is the error.
func fromCore(cmd *exec.Cmd) error {
	var said bytes.Buffer
	cmd.Stdout, cmd.Stderr = os.Stderr, io.MultiWriter(os.Stderr, &said)
	err := cmd.Run()
	if err == nil {
		return nil
	}
	lines := logTime.Split(said.String(), -1)
	return errors.New(cmp.Or(strings.TrimSpace(lines[len(lines)-1]), err.Error()))
}

// logTime begins each line that a command logs.
var logTime = regexp.MustCompile(`(?m)^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d `)

func runVersion(_ env, args []string) error {
	if len(args) != 0 {
		return usageError("usage: booster version")
	}
	fmt.Println("booster", thisBuild)
	return nil
}

// itemOf is the item of a program or an app by its real folder, since a program
// that runs knows itself by that. The file itself can be missing yet.
func itemOf(path string) versions.Item {
	item := string(versions.ItemOf(path))
	return versions.Item(filepath.Join(realpath.Or(filepath.Dir(item)), filepath.Base(item)))
}

// replace changes the installed booster at the place to into the one at from, and
// lets it take over. A core that runs is asked first, so a version that it cannot
// give its place to changes nothing.
func replace(e env, from, to versions.Item, change func(versions.Store) error) error {
	state, err := e.inst.StateDir()
	if err != nil {
		return err
	}
	store, client := versions.In(state), e.client()
	free, err := store.Alone()
	if err != nil {
		return fmt.Errorf("nothing is changed: %w", err)
	}
	defer free()
	asked := client.MayTakeOver(from.Program())
	if asked != nil && !errors.Is(asked, core.ErrNoCore) && !errors.Is(asked, core.ErrNoTakeover) {
		return fmt.Errorf("nothing is changed: %w", asked)
	}
	if err := change(store); err != nil {
		return err
	}
	fmt.Printf("installed: %s\n", to)
	switch {
	case errors.Is(asked, core.ErrNoCore):
		return nil
	case asked != nil:
		fmt.Printf("%v: `booster stop` starts the new one, and it ends the programs of all sessions\n", asked)
		return nil
	}
	if err := client.TakeOver(to.Program(), sayWait); err != nil {
		return err
	}
	if news, err := store.News(); err != nil || news != nil && news.Is == versions.Fell {
		return errors.Join(errors.New("the new version fell, and the version before runs again; the reason is in "+e.paths().Log), err)
	}
	fmt.Println("it runs, and the programs of all sessions run on")
	return nil
}

// trial is that of the version whose core this is.
type trial struct {
	store   versions.Store
	item    versions.Item
	running *versions.Trial // nil when the version is not on trial
	fell    bool
	// kept is what this core took from the version before, once more: that version gets
	// it back whatever became of the first one. Nil when it took nothing.
	kept     *takeover.Taken
	sessions string // the path of the saved list
	host     atomic.Pointer[ptyhost.Host]

	mu   sync.Mutex // held for good by a watch that gives this core's place away
	left bool       // the core ends as it was told to
}

var errFell = errors.New("this version fell in its trial")

const (
	// silentTime is how long a version on trial may give no answer. The slowest takeover
	// that was measured was silent for 2.4 s.
	silentTime = 30 * time.Second
	askEvery   = 500 * time.Millisecond
	agentsWait = 3 * time.Second
)

// coreAnswers is the question to a core on trial; a test has one that goes silent.
var coreAnswers = (*core.Client).Answers

// begin is for the one core of the instance.
func (t *trial) begin(state, self string, taken *takenCore) error {
	t.store, t.item, t.sessions = versions.In(state), itemOf(self), filepath.Join(state, sessionsFile)
	var err error
	t.running, t.fell, err = t.store.Begin(t.item)
	if t.fell {
		return errFell
	}
	if err == nil && t.running != nil && taken != nil {
		t.kept, err = taken.files.Copy()
	}
	return err
}

// watch ends the trial. The version stays once its core has answered for the time stays,
// and falls once it was silent for the time silent: it then becomes the version before,
// which goes on with the sessions. Nothing outside of this process could do that, since
// the terminals of the sessions are open in it alone.
func (t *trial) watch(e env, args []string, stays, silent time.Duration) {
	if t.running == nil {
		return
	}
	client := core.NewClient(e.paths())
	var first time.Time
	for heard := time.Now(); ; time.Sleep(min(askEvery, stays, silent)) {
		ctx, stop := context.WithDeadline(context.Background(), heard.Add(silent))
		answers := coreAnswers(client, ctx)
		stop()
		now := time.Now()
		switch {
		case answers:
			heard = now
			if first.IsZero() {
				first = now
			}
			if now.Sub(first) >= stays {
				t.pass(stays)
				return
			}
		case now.Sub(heard) >= silent:
			t.falls(e, args, fmt.Errorf("it gave no answer for %v", silent))
			return
		}
	}
}

func (t *trial) pass(d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.left {
		return
	}
	if err := t.running.Pass(); err != nil {
		log.Printf("the end of the trial: %v", err)
		return
	}
	log.Printf("this version held for %v and stays", d)
	if t.kept != nil {
		t.kept.Close()
		t.kept = nil
	}
}

// falls gives this core's place to the version before, from beside a core that hangs. It
// returns only when that is not possible.
func (t *trial) falls(e env, args []string, why error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.left {
		return
	}
	log.Printf("%v; what the core does:", why)
	_ = pprof.Lookup("goroutine").WriteTo(log.Writer(), 1)
	log.Print(t.back(e, args, nil, why))
}

// leaves is for a core that ends as it was told to, or that could not begin: the watch
// changes nothing from then on. It does not return while the watch gives the place away.
func (t *trial) leaves() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.left = true
}

// failed says whether the core could not begin, on a version that is on trial.
func (t *trial) failed(err error) bool { return t.fell || err != nil && t.running != nil }

// back puts the version before in place and makes this process its core. With what
// this core took and could not use the programs of the sessions run on; without it
// their conversations come back.
func (t *trial) back(e env, args []string, taken *takenCore, why error) error {
	log.Printf("%v; the version before takes its place", why)
	if err := t.store.Fall(t.item, thisBuild.Number, why); err != nil {
		return errors.Join(why, err)
	}
	next := takeover.Next{Program: t.item.Program(), Args: append([]string{"core"}, args...), Env: originalEnviron(), Dir: e.paths().Dir}
	files := t.kept
	if files == nil && taken != nil {
		files = taken.files
	}
	if files != nil {
		log.Print(takeover.Exec(t.withWhatItDid(files.GiveOn(next), files)))
	}
	return errors.Join(why, takeover.Become(next.Program, append([]string{next.Program}, next.Args...), next.Env))
}

func (t *trial) withWhatItDid(next takeover.Next, files *takeover.Taken) takeover.Next {
	var given map[string]json.RawMessage
	if err := files.State(&given); err != nil {
		log.Printf("the version before gets all as it was at the takeover: %v", err)
		return next
	}
	sessions, err := ptyhost.UpToDate(given["host"], t.sessions)
	if host := t.host.Load(); host != nil {
		var unsaid error
		sessions, unsaid = host.WithAgentsNow(sessions, agentsWait)
		err = errors.Join(err, unsaid)
	}
	if err != nil {
		log.Printf("the version before gets some of the sessions as they were at the takeover: %v", err)
	}
	given["host"] = sessions
	next.State = given
	return next
}
