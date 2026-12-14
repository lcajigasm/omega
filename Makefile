VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
REPO    := lcajigasm/omega
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build build-signed install test lint clean formula cross capture gui gui-app gui-dmg gui-bridge gui-native gui-linux gui-windows gui-wails-app site audit-binary benchmark

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/omega ./cmd/omega

# macOS only: build the CLI binary and sign it with Developer ID Application
# (hardened runtime + secure timestamp). Override SIGN_IDENTITY if needed.
SIGN_IDENTITY ?= Developer ID Application
build-signed: build
	codesign --force --options runtime --timestamp --sign "$(SIGN_IDENTITY)" bin/omega
	codesign --verify --deep --strict --verbose=2 bin/omega

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/omega

test:
	go test ./...

lint:
	gofmt -l . | (! grep .) && go vet ./...

clean:
	rm -rf bin

# The desktop app. On macOS the shipping window is native SwiftUI
# (make gui-app / gui-dmg). Wails (make gui / gui-wails-app) remains for
# Linux and Windows, and as an optional webview build on macOS.
GUI_TAGS    := gui,production
GUI_LDFLAGS := $(LDFLAGS)
GUI_EXT     :=
ifeq ($(OS),Windows_NT)
GUI_LDFLAGS += -H windowsgui
GUI_EXT     := .exe
endif
ifeq ($(shell uname -s 2>/dev/null),Darwin)
export MACOSX_DEPLOYMENT_TARGET := 13.0
export CGO_CFLAGS  := -mmacosx-version-min=13.0
export CGO_LDFLAGS := -mmacosx-version-min=13.0
endif

# Wails webview binary (Linux/Windows release path; optional on macOS).
gui:
	go build -trimpath -tags "$(GUI_TAGS)" -ldflags "$(GUI_LDFLAGS)" -o bin/omega-gui$(GUI_EXT) ./cmd/omega-gui

# Deprecated on macOS: Wails .app. Prefer `make gui-app` (native). Kept for
# comparing the webview UI and for scripts that still call omega-gui.
gui-wails-app: gui
	@rm -rf bin/OmegaWails.app && mkdir -p bin/OmegaWails.app/Contents/MacOS bin/OmegaWails.app/Contents/Resources
	@cp bin/omega-gui bin/OmegaWails.app/Contents/MacOS/omega-gui
	@cp cmd/omega-gui/omega.icns bin/OmegaWails.app/Contents/Resources/omega.icns
	@sed "s/@VERSION@/$(patsubst v%,%,$(VERSION))/g" cmd/omega-gui/Info.plist > bin/OmegaWails.app/Contents/Info.plist
	@/usr/libexec/PlistBuddy -c 'Set :CFBundleIdentifier io.github.lcajigasm.omega.wails' bin/OmegaWails.app/Contents/Info.plist 2>/dev/null || true
	@codesign --force --sign - bin/OmegaWails.app
	@echo bin/OmegaWails.app

# Headless JSON bridge used by the native SwiftUI app (no webview / no cgo).
gui-bridge:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/omega-gui-bridge ./cmd/omega-gui-bridge

# macOS only: native SwiftUI Omega.app (replaces the Wails bundle on Darwin).
gui-app gui-native: gui-bridge
	scripts/bundle_native_macos.sh "$(patsubst v%,%,$(VERSION))" "$(CURDIR)/bin/Omega.app"

# Linux only: native GTK 4 + libadwaita omega-gui + Go bridge.
gui-linux:
	scripts/bundle_native_linux.sh "$(patsubst v%,%,$(VERSION))" "$(CURDIR)/bin"

# Windows only: native WinUI 3 omega-gui.exe + Go bridge.
gui-windows:
	pwsh -NoProfile -File scripts/package_windows.ps1 -Version "$(patsubst v%,%,$(VERSION))" -Arch amd64 -OutDir "$(CURDIR)/bin"

# macOS only: the (preferably universal) native app in a disk image.
gui-dmg:
	scripts/package_macos.sh "$(VERSION)" bin

# Local cross-compile of the release targets (no archives).
cross:
	@mkdir -p bin
	@for pair in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do \
		os=$${pair%/*}; arch=$${pair#*/}; ext=; \
		if [ "$$os" = windows ]; then ext=.exe; fi; \
		echo "$$os/$$arch"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/omega-$$os-$$arch$$ext ./cmd/omega || exit 1; \
	done

# Write the website under docs/ from the templates and the string tables
# under site/: one page per language the app speaks. docs/*.html are built
# files; a test fails when they are not what site/ builds. The page's risk
# classifier is internal/safety itself, compiled to WebAssembly, with the
# loader that Go ships for it.
site:
	go run ./internal/site/cmd
	GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o docs/classify.wasm ./internal/site/wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" docs/wasm_exec.js

# Record README and Pages captures from the binary built in this checkout.
capture:
	scripts/capture.sh

# Size of bin/omega plus the Charm TUI packages linked into the CLI.
audit-binary: build
	scripts/binary_audit.sh

# Synthetic dirty-tree micro-benchmark (disk large + plan). See docs/manual/benchmark.md.
benchmark: build
	scripts/benchmark_dirty.sh

# Rewrite the Formula/omega.rb template from a SHA256SUMS file. The release
# workflow does this when a tag is published. brew install uses
# lcajigasm/homebrew-tap; the release starts its update workflow there.
formula:
	@test -n "$(VERSION)" && test -n "$(SUMS)" || (echo "usage: make formula VERSION=0.10.0 SUMS=dist/SHA256SUMS" && exit 1)
	go run ./internal/formula/cmd -version "$(VERSION)" -sums "$(SUMS)" -file Formula/omega.rb
