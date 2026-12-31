package memsync

import (
	"log"
	"slices"

	"github.com/stevetosak/booster/internal/jsonfile"
)

// known is the file of the names of the other machines.
type known struct {
	Machines []string `json:"machines"`
}

func readNames(file string) []string {
	if file == "" {
		return nil
	}
	var k known
	if _, err := jsonfile.Read(file, &k); err != nil {
		log.Printf("memory sync: the names of the other machines from before: %v; kalfa is asked for them", err)
		return nil
	}
	return k.Machines
}

// keepNames takes the names that kalfa said, also for the next core. The lock is held.
func (r *Runner) keepNames(names []string) {
	if slices.Equal(r.others, names) {
		return
	}
	r.others = slices.Clone(names)
	if r.opts.Names == "" {
		return
	}
	if err := jsonfile.Write(r.opts.Names, known{Machines: append([]string{}, names...)}); err != nil {
		log.Printf("memory sync: keep the names of the other machines: %v", err)
	}
}

// machinesAt are the names for a View with that stand; none where there is no sync to tell
// of. The lock is held.
func (r *Runner) machinesAt(stand Stand) []string {
	names := []string{}
	if stand == Off || stand == Missing {
		return names
	}
	return append(names, r.others...)
}
