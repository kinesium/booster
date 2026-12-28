# The Linux part of the Makefile.
#
# Wails' default GTK4 backend needs GTK 4.10+, and Ubuntu 22.04 has 4.6, so
# the window builds on GTK3 (WebKitGTK 4.1, libwebkit2gtk-4.1-dev) by
# default; `make TAGS=` builds the GTK4 backend.
TAGS ?= gtk3

.PHONY: program

# The program that `make install` puts in place and a release has.
program: page
	go build -tags '$(TAGS),production' -trimpath $(STAMP_MAIN) -o bin/install/booster .

release: number program
	mkdir -p $(dir $(PACKED))
	tar -C bin/install -czf $(PACKED) booster

# The new build puts itself in place, with its desktop entry and its icons, and lets
# a core that runs become it (docs/stack.md, "Another build takes over").
install: program
	bin/install/booster install $(PREFIX)/bin/booster
