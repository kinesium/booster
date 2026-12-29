package cli

import (
	"bytes"
	"cmp"
	"context"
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
	"strings"
	"syscall"
	"time"

	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/realpath"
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
		return errors.New("this booster is a build of a checkout, and a release takes the place of an installed one: run the one that `make install` put in place")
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
	install := byItself(e.inst, item, "install", string(at))
	install.Stdout, install.Stderr = os.Stdout, os.Stderr
	if err := install.Run(); err != nil {
		return fmt.Errorf("the install of booster %v: %w", newest.Number, err)
	}
	return nil
}

// updaterOf has the core of the installed program self update it.
func updaterOf(inst instance.Instance, state, self string, o updates.Options) (*updates.Updater, error) {
	built, err := os.Stat(self)
	if err != nil {
		return nil, err
	}
	at := itemOf(self)
	o.Source, o.Own, o.Item, o.Built = releases, thisBuild, at, built.ModTime()
	o.Store, o.File = versions.In(state), filepath.Join(state, "update-told.json")
	o.Install = func(item versions.Item) error { return fromCore(byItself(inst, item, "install", string(at))) }
	o.Back = func() error { return fromCore(byItself(inst, at, "update", "-back")) }
	return updates.New(o), nil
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
}

var errFell = errors.New("this version fell in its trial")

// begin is for the one core of the instance.
func (t *trial) begin(state, self string) error {
	t.store, t.item = versions.In(state), itemOf(self)
	var err error
	t.running, t.fell, err = t.store.Begin(t.item)
	if t.fell {
		return errFell
	}
	return err
}

// passAfter lets the version stay once it ran for that long.
func (t *trial) passAfter(d time.Duration) {
	if t.running == nil {
		return
	}
	time.AfterFunc(d, func() {
		if err := t.running.Pass(); err != nil {
			log.Printf("the end of the trial: %v", err)
			return
		}
		log.Printf("this version held for %v and stays", d)
	})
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
	if taken != nil {
		log.Print(takeover.Exec(taken.files.GiveOn(next)))
	}
	return errors.Join(why, takeover.Become(next.Program, append([]string{next.Program}, next.Args...), next.Env))
}
