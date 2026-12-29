# The macOS part of the Makefile. The window is Cocoa and WKWebView, so there are
# no headers to choose between, and the build needs only Xcode's command line
# tools.
TAGS ?=
APPDIR ?= $(HOME)/Applications
APP := $(APPDIR)/booster.app
STAGED := bin/booster.app

# The oldest macOS that the Go version of go.mod runs on; Info.plist has it too.
# Wails names an older one to the linker, which then warns of each object file,
# so it is said here again. -O2 -g are the flags cgo takes when none are set.
OLDEST := 12.0
export MACOSX_DEPLOYMENT_TARGET := $(OLDEST)
export CGO_LDFLAGS := -O2 -g -mmacosx-version-min=$(OLDEST)

.PHONY: app

# The signature is ad hoc: it needs no Apple account and holds on the machine
# that made it, which is the one that runs it.
app: page
	rm -rf $(STAGED)
	mkdir -p $(STAGED)/Contents/MacOS $(STAGED)/Contents/Resources
	cp packaging/macos/Info.plist $(STAGED)/Contents/Info.plist
	$(if $(NUMBER),plutil -replace CFBundleShortVersionString -string $(NUMBER) $(STAGED)/Contents/Info.plist)
	$(if $(NUMBER),plutil -replace CFBundleVersion -string $(NUMBER) $(STAGED)/Contents/Info.plist)
	cp packaging/macos/booster.icns $(STAGED)/Contents/Resources/booster.icns
	go build -tags '$(TAGS),production' -trimpath $(STAMP_MAIN) -o $(STAGED)/Contents/MacOS/booster .
	codesign --force --sign - $(STAGED)
	codesign --verify --strict $(STAGED)

# Without the variable, tar adds a second file for each one that has attributes.
release: number app
	mkdir -p $(dir $(PACKED))
	COPYFILE_DISABLE=1 tar -C $(dir $(STAGED)) -czf $(PACKED) $(notdir $(STAGED))

# The new app puts itself in the old one's place as a whole, and lets a core that
# runs become it. A window that runs keeps the files it has open; the system ends a
# program whose signed binary is written over.
#
# The command is a script and no link: started through a link, the program would
# not find that it is in an app.
install: app
	mkdir -p $(PREFIX)/bin
	rm -f $(PREFIX)/bin/booster
	printf '#!/bin/sh\nexec "%s" "$$@"\n' '$(APP)/Contents/MacOS/booster' > $(PREFIX)/bin/booster
	chmod 755 $(PREFIX)/bin/booster
	$(STAGED)/Contents/MacOS/booster install $(APP)
	@case ":$$PATH:" in *":$(PREFIX)/bin:"*) ;; *) echo "$(PREFIX)/bin is not on your PATH: add it in ~/.zprofile" ;; esac
