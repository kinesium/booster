package cli

import (
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/versions"
	"github.com/stevetosak/booster/packaging"
)

// installEntry brings what the desktop shows of the main instance.
func installEntry(inst instance.Instance, at versions.Item) error {
	if inst.Name != instance.Main {
		return nil
	}
	return packaging.InstallEntry(at.Program())
}
