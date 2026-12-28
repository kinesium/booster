//go:build !linux

package cli

import (
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/versions"
)

// installEntry has nothing to do: an app of macOS has its icon and its name inside.
func installEntry(instance.Instance, versions.Item) error { return nil }
