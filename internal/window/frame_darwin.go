package window

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework QuartzCore
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <WebKit/WebKit.h>

@interface CABackdropLayer : CALayer
@end
@interface CAFilter : NSObject
+ (instancetype)filterWithType:(NSString *)type;
@end

static const CGFloat beyond = 60; // the blur at the window's edge has what lies outside too
static const CGFloat tile = 640;
static NSString *const surface = @"water";
static NSView *tone;
static CALayer *behind, *water;
static NSMutableArray<CALayer *> *lights;

// The layer that shows what lies behind the window and its filters are the
// system's own and not in its headers. They were tried from macOS 26 on.
static bool has_glass(void) {
	if (@available(macOS 26.0, *)) {
		Class filter = NSClassFromString(@"CAFilter");
		return NSClassFromString(@"CABackdropLayer") != nil && [filter respondsToSelector:@selector(filterWithType:)] && [filter filterWithType:@"displacementMap"] != nil;
	}
	return false;
}

static NSDictionary *at_once(void) { return @{@"bounds" : NSNull.null, @"position" : NSNull.null, @"filters" : NSNull.null, @"hidden" : NSNull.null, @"opacity" : NSNull.null}; }

// flow lays a picture as tiles over the whole screen, from the given place on, and
// lets them drift by a tile in the given time. A slow drift needs few pictures a second.
static CALayer *flow(CGImageRef picture, CGFloat from, CGPoint way, double seconds) {
	CALayer *one = [CALayer layer];
	one.contents = (__bridge id)picture;
	one.frame = CGRectMake(0, 0, tile, tile);
	CAReplicatorLayer *row = [CAReplicatorLayer layer], *all = [CAReplicatorLayer layer];
	row.instanceCount = all.instanceCount = 14;
	row.instanceTransform = CATransform3DMakeTranslation(tile, 0, 0);
	all.instanceTransform = CATransform3DMakeTranslation(0, tile, 0);
	[row addSublayer:one];
	[all addSublayer:row];
	all.actions = at_once();
	all.position = CGPointMake(from - tile, from - tile);
	if (seconds > 0) {
		CABasicAnimation *drift = [CABasicAnimation animationWithKeyPath:@"position"];
		drift.byValue = [NSValue valueWithPoint:NSMakePoint(way.x * tile, way.y * tile)];
		drift.duration = seconds;
		drift.repeatCount = HUGE_VALF;
		drift.preferredFrameRateRange = CAFrameRateRangeMake(10, 30, 20);
		[all addAnimation:drift forKey:@"drift"];
	}
	return all;
}

static CGImageRef picture_of(const void *px, int size) {
	CFDataRef data = CFDataCreate(NULL, px, (CFIndex)size * size * 4);
	CGDataProviderRef from = CGDataProviderCreateWithCFData(data);
	CGColorSpaceRef space = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
	CGImageRef picture = CGImageCreate(size, size, 8, 32, size * 4, space, (CGBitmapInfo)kCGImageAlphaNoneSkipLast, from, NULL, true, kCGRenderingIntentDefault);
	CGColorSpaceRelease(space);
	CGDataProviderRelease(from);
	CFRelease(data);
	return picture;
}

// lay_on_glass puts what lies behind the window and the tone below the page. The
// switch that makes the page clear is WebKit's own and not in its headers, so a
// version without it returns false.
static bool lay_on_glass(void *window) {
	NSWindow *host = (__bridge NSWindow *)window;
	WKWebView *page = [host valueForKey:@"webView"];
	@try {
		[page setValue:@NO forKey:@"drawsBackground"];
	} @catch (NSException *without) {
		return false;
	}
	NSView *content = host.contentView, *glass = [[NSView alloc] initWithFrame:content.bounds];
	tone = [[NSView alloc] initWithFrame:content.bounds];
	for (NSView *below in @[ glass, tone ]) {
		below.wantsLayer = YES;
		below.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
		[content addSubview:below positioned:NSWindowBelow relativeTo:page];
	}
	glass.layer.masksToBounds = YES;
	behind = [NSClassFromString(@"CABackdropLayer") layer];
	behind.actions = at_once();
	behind.frame = CGRectInset(glass.layer.bounds, -beyond, -beyond);
	behind.autoresizingMask = kCALayerWidthSizable | kCALayerHeightSizable;
	[behind setValue:@0.5 forKey:@"scale"];
	water = [CALayer layer];
	water.name = surface;
	water.actions = at_once();
	water.frame = behind.bounds;
	water.autoresizingMask = behind.autoresizingMask;
	water.masksToBounds = YES;
	lights = [NSMutableArray array];
	[behind addSublayer:water];
	[glass.layer addSublayer:behind];
	host.opaque = NO;
	host.backgroundColor = NSColor.clearColor;
	return true;
}

// pour adds one water: how it bends what lies behind, and the light that it gathers,
// which makes that brighter or darker and adds nothing where it is black. With the
// system's setting for less motion the water stands still.
static void pour(const void *bends, const void *gathers, int size, double across, double down, double seconds, double strength) {
	if (NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion) seconds = 0;
	CGImageRef bend = picture_of(bends, size), light = picture_of(gathers, size);
	CALayer *below = flow(bend, 0, CGPointMake(across, down), seconds), *above = flow(light, -beyond, CGPointMake(across, down), seconds);
	CGImageRelease(bend);
	CGImageRelease(light);
	below.opacity = strength;
	above.compositingFilter = @"overlayBlendMode";
	[above setValue:@(strength) forKey:@"strength"];
	[water addSublayer:below];
	[behind.superlayer addSublayer:above];
	[lights addObject:above];
}

static CAFilter *blurred(double radius) {
	CAFilter *f = [NSClassFromString(@"CAFilter") filterWithType:@"gaussianBlur"];
	[f setValue:@(radius) forKey:@"inputRadius"];
	[f setValue:@YES forKey:@"inputNormalizeEdges"];
	return f;
}

// set_water blurs what lies behind the window and bends it, both in points, and shows
// a share of the light. A last soft blur hides what the bend leaves unbent.
static void set_water(double blur, double bend, double light) {
	if (behind == nil) return;
	NSMutableArray *filters = [NSMutableArray array];
	if (blur > 0) [filters addObject:blurred(blur)];
	if (bend > 0) {
		CAFilter *f = [NSClassFromString(@"CAFilter") filterWithType:@"displacementMap"];
		[f setValue:surface forKey:@"inputSourceSublayerName"];
		[f setValue:@(bend) forKey:@"inputAmount"];
		[f setValue:[NSValue valueWithPoint:NSMakePoint(0.5, 0.5)] forKey:@"inputOffset"];
		[filters addObject:f];
		if (blur > 0) [filters addObject:blurred(MIN(blur, 4))];
	}
	water.hidden = bend <= 0;
	for (CALayer *each in lights) {
		each.hidden = light <= 0;
		each.opacity = light * [[each valueForKey:@"strength"] doubleValue];
	}
	behind.filters = filters;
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
	"image"
	"image/color"
	"log"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/stevetosak/booster/internal/glass"
)

const waterSize = 512

// waters are the ways that the waters go, in tiles across and down in their time, and how strong each is.
var waters = []struct {
	across, down float64
	takes        time.Duration
	strength     float64
}{{1, 0, 60 * time.Second, 1}, {-1, 1, 78 * time.Second, 0.6}}

// surface is one water as pictures: how it bends the light, and where it gathers it.
type surface struct{ bends, gathers *image.RGBA }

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
		var water atomic.Pointer[pageTone]
		tone.Store(glass.NewTone(false, color.NRGBA{}, glass.Standard))
		water.Store(&standardTone)
		app.Event.On(toneEvent, func(e *application.CustomEvent) {
			next, said, err := toneOf(e.Data)
			if err != nil {
				log.Printf("the glass keeps its tone: %v", err)
				return
			}
			water.Store(&said)
			last := tone.Swap(next)
			melt := melts
			if !next.OneTheme(last) {
				melt = themeMelts
			}
			application.InvokeAsync(func() {
				setTone(win, next, melt.Seconds())
				setWater(said)
			})
		})
		keysOnThePage := func(s *frameState) { s.Round, s.SystemKeys = true, int(C.keys_reach(win.NativeWindow())) }
		dress := sync.OnceFunc(func() {
			application.InvokeSync(func() {
				laid := bool(C.lay_on_glass(win.NativeWindow()))
				if !laid {
					log.Print("this WebKit has no switch for a clear page: the window has a plain ground")
				}
				setTone(win, tone.Load(), 0)
				setWater(*water.Load())
				f.change(func(s *frameState) { s.Glass, s.Water = laid, laid; keysOnThePage(s) })
				if laid {
					go pour(func() { setWater(*water.Load()) })
				}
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
	c := tone.Over()
	part := func(v uint8) C.double { return C.double(v) / 255 }
	C.set_tone(win.NativeWindow(), part(c.R), part(c.G), part(c.B), part(c.A), C.bool(tone.Bright()), C.double(seconds))
}

// setWater blurs and bends what lies behind the window, on the main thread.
func setWater(t pageTone) {
	sea := glass.SeaOf(t.Blur, t.Refraction)
	C.set_water(C.double(sea.Blur), C.double(sea.Bend), C.double(sea.Light))
}

// pour makes the pictures of the waters, which the window does not wait for, and lays them on the glass.
func pour(then func()) {
	made := make([]surface, len(waters))
	var all sync.WaitGroup
	for kind := range waters {
		all.Go(func() { made[kind] = surface{glass.Water(kind, waterSize), glass.Light(kind, waterSize)} })
	}
	all.Wait()
	application.InvokeSync(func() {
		for kind, w := range waters {
			C.pour(unsafe.Pointer(&made[kind].bends.Pix[0]), unsafe.Pointer(&made[kind].gathers.Pix[0]), waterSize, C.double(w.across), C.double(w.down), C.double(w.takes.Seconds()), C.double(w.strength))
		}
		then()
	})
}

func howItStands(win *application.WebviewWindow) (Stands, bool) { return standing(win) }
