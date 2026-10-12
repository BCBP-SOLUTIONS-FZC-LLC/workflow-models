# -----------------------------
# CONFIG
# -----------------------------
GO            ?= go
# golangci-lint lives in its own module (tools/go.mod), as in platform-pgcommon:
# a `tool` line in the root go.mod would add its ~200 requirements to the
# module graph of every service that imports this library.
LINT          := $(GO) tool -modfile=$(CURDIR)/tools/go.mod golangci-lint
BUILD_VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

export BUILD_VERSION

# Source packages measured for coverage (test-ci, cover, cover-func).
COVER_PKG_LIST := $(shell $(GO) list ./pkg/... | tr '\n' ',' | sed 's/,$$//')

.PHONY: setup install-hooks help tidy tidy-check fmt fmt-check vet lint arch-lint ci-scripts-test api-compat test test-ci coverage-gate build ci \
        cover cover-func godoc mod-verify vuln-check clean

# -----------------------------
# SETUP
# -----------------------------

setup: install-hooks
	$(GO) mod download
	cd tools && $(GO) mod download
	@echo "Modules downloaded and git hooks installed (no .env needed: this module has no runtime config)"

install-hooks:
	@mkdir -p .git/hooks
	@cp .githooks/pre-commit .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "Installed git hooks"

help:
	@echo "Available commands:"
	@echo "  make setup           - go mod download and install git hooks"
	@echo "  make install-hooks   - install .githooks/pre-commit"
	@echo "  make tidy            - go mod tidy (library and tools/ modules)"
	@echo "  make tidy-check      - fail if either go.mod is not tidy (CI, pre-commit)"
	@echo "  make arch-lint       - run go-arch-lint against .go-arch-lint.yml"
	@echo "  make ci-scripts-test - regression tests for the CI scripts (detect-changes.sh)"
	@echo "  make api-compat      - apidiff vs the last release tag (API_NEW_VERSION=vX.Y.Z: fail unless compatible or a major bump)"
	@echo "  make fmt             - go fmt ./..."
	@echo "  make vet             - go vet all packages"
	@echo "  make lint            - run golangci-lint"
	@echo "  make test            - run all tests"
	@echo "  make test-ci         - run all tests with race detector (used in CI)"
	@echo "  make build           - compile-check all packages (no runnable binary ships from this module)"
	@echo "  make cover           - coverage profile + open HTML report"
	@echo "  make cover-func      - coverage summary by function"
	@echo "  make coverage-gate   - fail if coverage.out (from test-ci) is below the CI threshold"
	@echo "  make ci              - tidy-check + fmt-check + vet + lint + arch-lint + ci-scripts-test + vuln-check + test-ci + coverage-gate + build"
	@echo "  make godoc           - serve docs locally via pkgsite (http://localhost:8080)"
	@echo "  make fmt-check       - verify gofmt formatting (no changes applied)"
	@echo "  make mod-verify      - go mod verify, both modules (check module download integrity)"
	@echo "  make vuln-check      - govulncheck on library packages"
	@echo "  make clean           - remove test/coverage artefacts"

# -----------------------------
# GO BASICS
# -----------------------------

tidy:
	$(GO) mod tidy
	cd tools && $(GO) mod tidy

tidy-check:
	@$(GO) mod tidy -diff || { echo "go.mod/go.sum not tidy — run 'make tidy'"; exit 1; }
	@cd tools && $(GO) mod tidy -diff || { echo "tools/go.mod/go.sum not tidy — run 'make tidy'"; exit 1; }
	@echo "go.mod and tools/go.mod are tidy"

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

# -----------------------------
# LINT
# -----------------------------

lint:
	@echo "Running linter..."
	$(LINT) run

arch-lint:
	bash .github/scripts/arch-lint.sh

# ci-scripts-test: regression tests for detect-changes.sh (docs-only decision
# and log sanitising); validate-quality.yml runs the same target.
ci-scripts-test:
	bash .github/scripts/detect-changes_test.sh

# api-compat: exported-API diff (golang.org/x/exp/cmd/apidiff, pinned) of the
# module against the previous stable release tag. Without API_NEW_VERSION it
# only warns (CI); with API_NEW_VERSION=vX.Y.Z it fails on an incompatible
# change unless vX.Y.Z bumps the major version (release.yml).
APIDIFF_VERSION ?= v0.0.0-20260908205506-85c1c2202aba
API_NEW_VERSION ?=

api-compat:
	APIDIFF_VERSION=$(APIDIFF_VERSION) bash .github/scripts/api-compat.sh $(API_NEW_VERSION)

# -----------------------------
# TESTS
# -----------------------------
# Tests stay co-located with source (pkg/dsl, pkg/events use package
# `dsl_test`/`events_test`) — idiomatic Go convention, not the siblings'
# test/unit/ layout. Do not move these files.

test:
	$(GO) test ./pkg/... -count=1 -timeout 60s -v

# test-ci: -race + coverage in one pass; writes coverage.out, which
# validate-test.yml's coverage gate (.github/scripts/coverage-gate.sh) reads.
test-ci:
	$(GO) test ./pkg/... -race -count=1 -timeout 60s -coverpkg=$(COVER_PKG_LIST) -coverprofile=coverage.out

# -----------------------------
# BUILD
# -----------------------------
# No cmd/ binary exists in this module — this is a compile-check only.

build:
	@echo "Verifying library packages compile..."
	$(GO) build ./...

# -----------------------------
# CI
# -----------------------------

# Same gates as CI (validate-quality.yml + validate-test.yml), so a green
# `make ci` means a green pipeline.
ci: tidy-check fmt-check vet lint arch-lint ci-scripts-test vuln-check test-ci coverage-gate build

# -----------------------------
# COVERAGE
# -----------------------------
# CI gates total coverage at 97% (.github/scripts/coverage-gate.sh, on the
# profile test-ci writes); cover / cover-func are the local views of it.

# coverage-gate: the CI threshold check on the coverage.out test-ci writes.
coverage-gate:
	@GITHUB_OUTPUT=/dev/null bash .github/scripts/coverage-gate.sh

cover:
	$(GO) test ./pkg/... -race -count=1 -timeout 60s -coverpkg=$(COVER_PKG_LIST) -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out

cover-func:
	$(GO) test ./pkg/... -race -count=1 -timeout 60s -coverpkg=$(COVER_PKG_LIST) -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out

# -----------------------------
# GODOC
# -----------------------------

godoc:
	@echo "Starting pkgsite at http://localhost:8080 — press Ctrl-C to stop"
	$(GO) run golang.org/x/pkgsite/cmd/pkgsite@latest -open .

# -----------------------------
# CHECKS (mirror what CI runs; safe to call locally before pushing)
# -----------------------------

fmt-check:
	@unformatted=$$(gofmt -l pkg/); \
	if [ -n "$$unformatted" ]; then \
		echo "FAIL: unformatted files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	@echo "gofmt: all files formatted"

mod-verify:
	$(GO) mod verify
	cd tools && $(GO) mod verify

# vuln-check: scan library packages. Version pinned for CI reproducibility
# (matches platform-events' pattern). To upgrade: bump GOVULNCHECK_VERSION.
GOVULNCHECK_VERSION ?= v1.1.4
vuln-check:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./pkg/...

# -----------------------------
# CLEAN
# -----------------------------

clean:
	rm -f coverage.out coverage.html coverage_*.out *.coverprofile profile.cov
