# =============================================================================
# bwenv Makefile — build, install, test, and release targets
#
# Usage:
#   make              Build the binary for the current platform
#   make install      Build and install to ~/.local/bin
#   make test         Run all Go tests
#   make lint         Run the Go linter
#   make clean        Remove build artifacts
#   make release      Build and verify unpublished release packages
#   make checksums    Verify release contents and SHA256 checksums
#   make help         Show this help message
# =============================================================================

# -- Configuration --

# Application name and module path.
APP_NAME    := bwenv
MODULE      := github.com/s1ks1/bwenv/v3

# Version detection strategy:
#   1. If the checkout is clean and exactly on a tag, use that tag
#   2. Otherwise use the shared development fallback (keep in sync with the
#      fallback in internal/buildinfo.Resolve)
# GoReleaser and CI override this via ldflags for real releases.
VERSION     := $(shell git diff --quiet HEAD -- 2>/dev/null && git describe --tags --exact-match 2>/dev/null || echo "v3.1.0-dev")
COMMIT      := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE  := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

# Go build flags — inject version info at compile time via ldflags.
LDFLAGS     := -s -w \
               -X 'main.Version=$(VERSION)'

# Output directories.
BUILD_DIR   := dist
INSTALL_DIR := $(HOME)/.local/bin

# -- Default target --

.PHONY: all
all: build

# -- Help --

.PHONY: help
help:
	@echo ""
	@echo "  $(APP_NAME) $(VERSION) — Makefile targets"
	@echo "  ─────────────────────────────────────────"
	@echo ""
	@echo "  Development:"
	@echo "    make build        Build binary for current platform"
	@echo "    make run          Build and run the binary"
	@echo "    make test         Run Go tests"
	@echo "    make lint         Run Go vet and staticcheck"
	@echo "    make fmt          Format all Go source files"
	@echo "    make tidy         Run go mod tidy"
	@echo "    make clean        Remove build artifacts"
	@echo ""
	@echo "  Installation:"
	@echo "    make install      Install binary to $(INSTALL_DIR)"
	@echo "    make uninstall    Remove binary from $(INSTALL_DIR)"
	@echo ""
	@echo "  Release:"
	@echo "    make release      Build and verify unpublished packages"
	@echo "    make checksums    Verify packages and SHA256 checksums"
	@echo ""

# -- Build --
# Detects Windows via the OS environment variable and appends .exe.

# Binary extension: .exe on Windows, empty on Unix.
ifeq ($(OS),Windows_NT)
    EXE := .exe
else
    EXE :=
endif

.PHONY: build
build:
	@echo "Building $(APP_NAME) $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME)$(EXE) ./cmd/bwenv
	@echo "  ✓ $(BUILD_DIR)/$(APP_NAME)$(EXE)"

# -- Run (build + execute) --

.PHONY: run
run: build
	@$(BUILD_DIR)/$(APP_NAME) $(ARGS)

# -- Install --
# Cross-platform install: handles Windows (.exe), macOS, and Linux.
# On Windows (detected via OS env var), installs to %USERPROFILE%\.local\bin.

.PHONY: install
install: build
ifeq ($(OS),Windows_NT)
	@echo "Installing $(APP_NAME) to $(subst /,\,$(INSTALL_DIR))..."
	@if not exist "$(subst /,\,$(INSTALL_DIR))" mkdir "$(subst /,\,$(INSTALL_DIR))"
	@copy /Y "$(subst /,\,$(BUILD_DIR))\$(APP_NAME).exe" "$(subst /,\,$(INSTALL_DIR))\$(APP_NAME).exe" >nul
	@copy /Y "packaging\windows\bwenv.cmd" "$(subst /,\,$(INSTALL_DIR))\bwenv.cmd" >nul
	@echo   ✓ Installed to $(INSTALL_DIR)\$(APP_NAME).exe
else
	@echo "Installing $(APP_NAME) to $(INSTALL_DIR)..."
	@mkdir -p $(INSTALL_DIR)
	@cp $(BUILD_DIR)/$(APP_NAME) $(INSTALL_DIR)/$(APP_NAME)
	@chmod +x $(INSTALL_DIR)/$(APP_NAME)
	@echo "  ✓ Installed to $(INSTALL_DIR)/$(APP_NAME)"
	@echo ""
	@# Check if the install directory is in PATH.
	@if echo "$$PATH" | tr ':' '\n' | grep -qx "$(INSTALL_DIR)"; then \
		echo "  ✓ $(INSTALL_DIR) is in your PATH"; \
	else \
		echo "  ! $(INSTALL_DIR) is NOT in your PATH"; \
		echo "    Add it with: export PATH=\"$(INSTALL_DIR):$$PATH\""; \
	fi
endif
	@echo ""
	@echo "  Run '$(APP_NAME) status' to verify your setup."

# -- Uninstall --

.PHONY: uninstall
uninstall:
	@echo "Uninstalling $(APP_NAME)..."
	@rm -f $(INSTALL_DIR)/$(APP_NAME)
	@echo "  ✓ Removed $(INSTALL_DIR)/$(APP_NAME)"

# -- Test --

.PHONY: test
test:
	@echo "Running tests..."
	go test -v -race -count=1 ./...

# -- Lint --

.PHONY: lint
lint:
	@echo "Running linters..."
	go vet ./...
	@if command -v staticcheck >/dev/null 2>&1; then \
		staticcheck ./...; \
	else \
		echo "  (staticcheck not installed — skipping, install with: go install honnef.co/go/tools/cmd/staticcheck@latest)"; \
	fi

# -- Format --

.PHONY: fmt
fmt:
	@echo "Formatting Go files..."
	gofmt -s -w .
	@echo "  ✓ Done"

# -- Tidy --

.PHONY: tidy
tidy:
	@echo "Tidying Go modules..."
	go mod tidy
	@echo "  ✓ Done"

# -- Clean --

.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@echo "  ✓ Removed $(BUILD_DIR)/"

# -- Canonical unpublished release rehearsal --
# Use the same packaging configuration as CI; never publish from this target.

.PHONY: release
release:
	goreleaser check
	goreleaser release --snapshot --clean --skip=publish
	$(MAKE) checksums --no-print-directory

# Checksums are generated by GoReleaser, including packages and SBOMs.
# Verify them without replacing the canonical manifest.
.PHONY: checksums
checksums:
	python3 scripts/verify-release.py $(BUILD_DIR)
