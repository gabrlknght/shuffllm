# Release builds: static, pure-Go binaries (no C toolchain needed)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

.PHONY: build run release icons smoke clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o shuffllm .

run: build
	./shuffllm

# Archives keep the executable bit (a bare binary downloaded from GitHub loses
# it). Each holds a folder with the program and the README:
#   Linux    shuffllm           (`./shuffllm --install` adds it to the app menu)
#   Windows  shuffllm.exe       (icon and version details built in: scripts/winres.py)
#   macOS    ShuffLLM.app       (double-click; quits when its last tab is closed)
#            shuffllm           → shortcut to the program inside the .app, for Terminal
# The .app is ad-hoc signed with `codesign` (macOS) or `rcodesign` when either
# is installed; CI builds the Mac archives on macOS for this reason.
# A tag's version must match sourceVersion in update.go, which builds without
# a version from git (Docker, `go run .`) use for the update check.
SHORT_VERSION = $(shell echo "$(VERSION)" | sed -nE 's/^v?([0-9]+(\.[0-9]+){0,2}).*/\1/p' | grep . || echo 0.0.0)
APP := ShuffLLM.app
# Archive entries owned by root rather than whoever built them
TAROWN := $(shell tar --version 2>/dev/null | grep -q GNU && echo --owner=0 --group=0 --numeric-owner || echo --uid 0 --gid 0 --uname root --gname wheel)

release: clean
	@src=$$(sed -nE 's/^const sourceVersion = "(.*)"/\1/p' update.go); \
	if echo "$(VERSION)" | grep -qE '^v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$$' && \
	   [ "$$(echo "$(VERSION)" | sed -E 's/^v?([0-9.]+).*/\1/')" != "$$src" ]; then \
		echo "VERSION $(VERSION) doesn't match sourceVersion $$src in update.go: bump it in the commit you tag"; exit 1; fi
	@mkdir -p dist/stage
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=; [ $$os = windows ] && ext=.exe; \
		name=shuffllm-$(VERSION)-$$os-$$arch; dir=dist/stage/$$name; out=$$dir/shuffllm$$ext; \
		mkdir -p $$dir; \
		if [ $$os = darwin ]; then \
			app="$$dir/$(APP)"; mkdir -p "$$app/Contents/MacOS" "$$app/Contents/Resources"; \
			out="$$app/Contents/MacOS/shuffllm"; \
			sed 's/@SHORT_VERSION@/$(SHORT_VERSION)/g' assets/macos/Info.plist > "$$app/Contents/Info.plist"; \
			cp assets/icons/AppIcon.icns "$$app/Contents/Resources/"; \
		fi; \
		[ $$os = windows ] && { python3 scripts/winres.py "$(VERSION)" $$arch >/dev/null || exit 1; }; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags="$(LDFLAGS)" -o "$$out" .; st=$$?; \
		rm -f rsrc_windows_*.syso; [ $$st = 0 ] || exit 1; \
		if [ $$os = darwin ]; then \
			ln -s "$(APP)/Contents/MacOS/shuffllm" $$dir/shuffllm; \
			if command -v codesign >/dev/null; then codesign --force --sign - "$$app" || exit 1; \
			elif command -v rcodesign >/dev/null; then rcodesign sign "$$app" >/dev/null || exit 1; \
			else echo "   note: $$name .app left unsigned (no codesign/rcodesign here; CI signs it)"; fi; \
		fi; \
		cp README.md $$dir/; \
		if [ $$os = windows ]; then \
			(cd dist/stage && zip -qrX ../$$name.zip $$name) || exit 1; echo "→ dist/$$name.zip"; \
		else \
			tar $(TAROWN) -C dist/stage -czf dist/$$name.tar.gz $$name || exit 1; echo "→ dist/$$name.tar.gz"; \
		fi; \
	done
	@rm -rf dist/stage
	@cd dist && { command -v sha256sum >/dev/null && sha256sum shuffllm-* || shasum -a 256 shuffllm-*; } > SHA256SUMS

# Redo the app icons after changing static/icon.svg or static/favicon.svg
# (needs Inkscape and Pillow; the results are committed)
icons:
	python3 assets/icons/generate.py

# Smoke-test the archive for this machine (run `make release` first)
smoke:
	@os=$$(go env GOOS); arch=$$(go env GOARCH); ext=tar.gz; [ $$os = windows ] && ext=zip; \
	scripts/smoke.sh dist/shuffllm-$(VERSION)-$$os-$$arch.$$ext $(VERSION)

clean:
	rm -rf dist

# Rebuild and restart the Docker app with the version from git in its footer
# (VERSION=v1.0.0-rc19 make docker to set one by hand).
docker:
	SHUFFLLM_VERSION=$(VERSION) docker compose up --build -d
.PHONY: docker
