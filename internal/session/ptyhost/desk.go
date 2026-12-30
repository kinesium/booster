package ptyhost

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/stevetosak/booster/internal/session"
)

func checkTab(spec session.Spec) error {
	switch {
	case spec.KalfaAgent != "" || spec.KalfaRole != "":
		return fmt.Errorf("%w: it works for no Agent and has no role", session.ErrBadTab)
	case !filepath.IsAbs(spec.Dir):
		return fmt.Errorf("%w: its folder %q is no absolute path", session.ErrBadTab, spec.Dir)
	case strings.TrimSpace(spec.Prompt) == "":
		return fmt.Errorf("%w: it begins with a first prompt", session.ErrBadTab)
	}
	return nil
}
