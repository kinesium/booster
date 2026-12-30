package window

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework QuartzCore
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <WebKit/WebKit.h>

static NSView *tone;

// The glass is asked for by its name, so an older SDK builds this too.
static Class glass_class(void) { return NSClassFromString(@"NSGlassEffectView"); }

static bool has_glass(void) { return glass_class() != nil; }

// lay_on_glass puts the system's glass and the tone below the page. The switch
// that makes the page clear is WebKit's own and not in its headers, so a version
// without it returns false.
static bool lay_on_glass(void *window) {
	NSWindow *host = (__bridge NSWindow *)window;
	WKWebView *page = [host valueForKey:@"webView"];
	@try {
		[page setValue:@NO forKey:@"drawsBackground"];
	} @catch (NSException *without) {
		return false;
	}
	NSView *content = host.contentView;
	NSView *glass = [[glass_class() alloc] initWithFrame:content.bounds];
	tone = [[NSView alloc] initWithFrame:content.bounds];
	tone.wantsLayer = YES;
	for (NSView *below in @[ glass, tone ]) {
		below.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
		[content addSubview:below positioned:NSWindowBelow relativeTo:page];
	}
	host.opaque = NO;
	host.backgroundColor = NSColor.clearColor;
	return true;
}

static void set_tone(void *window, double red, double green, double blue, double alpha, bool bright, double seconds) {
	if (tone == nil) return;
	NSWindow *host = (__bridge NSWindow *)window;
	NSAppearanceName name = bright ? NSAppearanceNameAqua : NSAppearanceNameDarkAqua;
	if (![host.appearance.name isEqualToString:name]) host.appearance = [NSAppearance appearanceNamed:name];
	CABasicAnimation *change = [CABasicAnimation animationWithKeyPath:@"backgroundColor"];
	change.fromValue = (__bridge id)((CALayer *)tone.layer.presentationLayer).backgroundColor;
	change.duration = seconds;
	tone.layer.backgroundColor = [NSColor colorWithSRGBRed:red green:green blue:blue alpha:alpha].CGColor;
	[tone.layer addAnimation:change forKey:@"tone"];
}

static int keys_reach(void *window) {
	NSButton *last = [(__bridge NSWindow *)window standardWindowButton:NSWindowZoomButton];
	return last == nil ? 0 : (int)ceil(NSMaxX([last convertRect:last.bounds toView:nil]));
}
*/
import "C"

import (
	"image/color"
	"log"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/stevetosak/booster/internal/glass"
)

// ownFrame lays the page on the system's glass, from edge to edge, with the
// system's three buttons in the page's strip. macOS before 26 has no such glass,
// and there the window keeps its title bar.
func ownFrame(app *application.App, f *frame, options *application.WebviewWindowOptions, at *point, _ *Stands) func(*application.WebviewWindow) {
	hasGlass := bool(C.has_glass())
	if hasGlass {
		options.Mac.TitleBar = application.MacTitleBarHiddenInsetUnified
	}
	return func(win *application.WebviewWindow) {
		standAt(win, at)
		if !hasGlass {
			return
		}
		var tone atomic.Pointer[glass.Tone]
		tone.Store(glass.NewTone(false, color.NRGBA{}, glass.Standard))
		app.Event.On(toneEvent, func(e *application.CustomEvent) {
			next, _, err := toneOf(e.Data)
			if err != nil {
				log.Printf("the glass keeps its tone: %v", err)
				return
			}
			last := tone.Swap(next)
			melt := melts
			if !next.OneTheme(last) {
				melt = themeMelts
			}
			application.InvokeAsync(func() { setTone(win, next, melt.Seconds()) })
		})
		keysOnThePage := func(s *frameState) { s.Round, s.SystemKeys = true, int(C.keys_reach(win.NativeWindow())) }
		dress := sync.OnceFunc(func() {
			application.InvokeSync(func() {
				laid := bool(C.lay_on_glass(win.NativeWindow()))
				if !laid {
					log.Print("this WebKit has no switch for a clear page: the window has a plain ground")
				}
				setTone(win, tone.Load(), 0)
				f.change(func(s *frameState) { s.Glass = laid; keysOnThePage(s) })
			})
		})
		win.OnWindowEvent(events.Mac.WebViewDidStartProvisionalNavigation, func(*application.WindowEvent) { dress() })
		win.OnWindowEvent(events.Mac.WindowWillEnterFullScreen, func(*application.WindowEvent) {
			f.change(func(s *frameState) { s.Round, s.SystemKeys = false, 0 })
		})
		win.OnWindowEvent(events.Mac.WindowDidExitFullScreen, func(*application.WindowEvent) {
			application.InvokeSync(func() { f.change(keysOnThePage) })
		})
	}
}

// setTone gives the glass its tone, on the main thread.
func setTone(win *application.WebviewWindow, tone *glass.Tone, seconds float64) {
	c := tone.OverMacOS()
	part := func(v uint8) C.double { return C.double(v) / 255 }
	C.set_tone(win.NativeWindow(), part(c.R), part(c.G), part(c.B), part(c.A), C.bool(tone.Bright()), C.double(seconds))
}

func howItStands(win *application.WebviewWindow) (Stands, bool) { return standing(win) }
