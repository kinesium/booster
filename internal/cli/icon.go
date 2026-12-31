package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/icon"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/project"
)

const iconsDir = "icons"

const iconGuide = `The icon of a Project, for agents. It stands in the place of the Project's two
letters wherever booster's window names the Project. booster has it drawn by a
run of its own, so draw one only when the Operator asks you for it in your
session. Then write the SVG to a file, check it, look at the picture, and hand it
in with set. The one before stays, and the Operator can go back to it or to the
letters. A new Project keeps its letters.

`

func iconCommands() []command {
	return []command{
		{"check", "[-picture out.png] <file.svg>", "say what is wrong with a drawing, or nothing; -picture writes how the window shows it", runIconCheck},
		{"set", "[-project P] <file.svg>", "give the Project around the folder this icon", runIconSet},
		{"show", "[-project P]", "print the icon that the Project keeps, as the SVG that set takes", runIconShow},
	}
}

func runIcon(e env, args []string) error {
	const prog = "booster icon"
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		to, err := io.Writer(os.Stdout), error(nil)
		if len(args) == 0 {
			to, err = os.Stderr, errUsage
		}
		fmt.Fprint(to, iconGuide, icon.Style, "\n")
		usage(to, prog, iconCommands())
		return err
	}
	return dispatch(prog, iconCommands(), e, args[0], args[1:])
}

func readIcon(path string) ([]byte, error) {
	in := io.Reader(os.Stdin)
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		in = f
	}
	return io.ReadAll(io.LimitReader(in, 1<<20))
}

func runIconCheck(e env, args []string) error {
	flags := flag.NewFlagSet("icon check", flag.ContinueOnError)
	picture := flags.String("picture", "", "write how the window shows it to this PNG file")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return usageError("usage: booster icon check [-picture out.png] <file.svg>")
	}
	svg, err := readIcon(flags.Arg(0))
	if err != nil {
		return err
	}
	i, err := icon.Parse(svg)
	if err != nil || *picture == "" {
		return err
	}
	png, err := i.Picture()
	if err != nil {
		return err
	}
	return os.WriteFile(*picture, png, 0o644)
}

func runIconSet(e env, args []string) error {
	flags := flag.NewFlagSet("icon set", flag.ContinueOnError)
	name := flags.String("project", "", "the Project (the one around the folder)")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return usageError("usage: booster icon set [-project P] <file.svg>")
	}
	svg, err := readIcon(flags.Arg(0))
	if err != nil {
		return err
	}
	if _, err := icon.Parse(svg); err != nil {
		return err
	}
	c := e.client()
	of, err := projectAround(c, *name)
	if err != nil {
		return err
	}
	return c.HandIcon(of, string(svg))
}

func runIconShow(e env, args []string) error {
	flags := flag.NewFlagSet("icon show", flag.ContinueOnError)
	name := flags.String("project", "", "the Project (the one around the folder)")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return usageError("usage: booster icon show [-project P]")
	}
	c := e.client()
	of, err := projectAround(c, *name)
	if err != nil {
		return err
	}
	v, err := c.Icon(of)
	if err != nil {
		return err
	}
	if v.SVG == "" {
		return fmt.Errorf("%s has no icon", of)
	}
	fmt.Print(v.SVG)
	return nil
}

func projectAround(c *core.Client, name string) (string, error) {
	if name != "" {
		return name, nil
	}
	here, err := os.Getwd()
	if err != nil {
		return "", err
	}
	main, err := project.MainCheckout(here)
	if err != nil {
		return "", err
	}
	all, err := c.Projects()
	if err != nil {
		return "", err
	}
	for _, p := range all.Projects {
		if p.Dir == main {
			return p.Name, nil
		}
	}
	return "", fmt.Errorf("%s is no Project of booster", main)
}

type iconHand struct {
	wake     chan struct{}
	on       func() bool
	limits   func() *agentwork.Limits
	projects func() (project.Overview, error)
	agents   func() []kalfa.Agent
	icons    *icon.Maker
	kept     func(name string) (project.KeptIcon, []icon.Icon, error)
	draw     func(name, words string) error
}

const iconEvery = 2 * time.Minute

func (h iconHand) run(ctx context.Context) {
	tick := time.NewTicker(iconEvery)
	defer tick.Stop()
	for {
		h.next()
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-h.wake:
		}
	}
}

func (h iconHand) changed() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

func (h iconHand) next() {
	if !h.on() || h.icons.Drawing() || h.limits().NearlyUsed() {
		return
	}
	all, err := h.projects()
	if err != nil {
		return
	}
	agents := h.agents()
	for _, p := range all.Projects {
		if p.Mark == nil || p.Icon != nil || overview.Owner(p, agents) == "" || h.icons.Of(p.Name).State != "none" {
			continue
		}
		if kept, _, err := h.kept(p.Name); err != nil || kept.Letters {
			continue
		}
		if h.draw(p.Name, "") == nil {
			return
		}
	}
}
