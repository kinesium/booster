//go:build !darwin && !(linux && gtk3)

package window

import "github.com/wailsapp/wails/v3/pkg/application"

// ownFrame leaves the window's frame to the system, and the page draws none.
func ownFrame(_ *application.App, _ *frame, _ *application.WebviewWindowOptions, at *point, _ *Stands) func(*application.WebviewWindow) {
	return func(win *application.WebviewWindow) { standAt(win, at) }
}

func howItStands(win *application.WebviewWindow) (Stands, bool) { return standing(win) }
