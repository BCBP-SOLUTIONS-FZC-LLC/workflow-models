# -----------------------------
# CONFIG
# -----------------------------
# Same layout as the platform service Makefiles (iam-org-membership): CONFIG,
# SETUP, GO BASICS, LINT, TESTS, BUILD, CI, COVERAGE, CLEAN. A types library
# has no .env, Docker stack, server, database, events or HTTP API, so the
# service-only sections (RUN, DOCKER, SCHEMA GOVERNANCE, DOCS/swag) and
# targets (pin-base-images, mock-servers, test-postgres/-integration/-e2e/
# -smoke) have no counterpart here.

APP_NAME      ?= workflow-models
GO            ?= go
BUILD_VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# Private modules — resolved via SSH (git@github.com:) using the global URL
# rewrite. The module itself has no private dependency; these let a consumer
# checkout or a Go workspace resolve sibling BCBP-SOLUTIONS-FZC-LLC modules.
export GOPRIVATE  ?= github.com/BCBP-SOLUTIONS-FZC-LLC/*
export GONOSUMDB  ?= github.com/BCBP-SOLUTIONS-FZC-LLC/*

export APP_NAME BUILD_VERSION

# golangci-lint lives in its own module (tools/go.mod), as in platform-pgcommon:
# a `tool` line in the root go.mod would add its ~200 requirements to the
# module graph of every service that imports this library.
LINT := $(GO) tool -modfile=$(CURDIR)/tools/go.mod golangci-lint

# Test package group. Tests stay co-located with source (package dsl_test /
# enums_test) — idiomatic Go, not the services' test/unit/ layout. There are
# no build-tagged suites: no I/O, so nothing to integration-test.
TEST_PKGS := ./pkg/...

# Every package measured for coverage, across package boundaries.
COVER_PKG_LIST := $(shell $(GO) list ./pkg/... 2>/dev/null | tr '\n' ',' | sed 's/,$$//')

# Tool versions pinned for CI reproducibility. To upgrade, bump here.
GOVULNCHECK_VERSION ?= v1.11.0
APIDIFF_VERSION     ?= v0.0.0-20260908205506-85c1c2202aba

# api-compat: empty = informational (CI); vX.Y.Z = blocking (release.yml).
API_NEW_VERSION ?=

# test-fuzz: how long `make test-fuzz` searches.
FUZZTIME ?= 60s

# -----------------------------
# SETUP
# -----------------------------

.PHONY: setup
setup: install-hooks
	$(GO) mod download
	cd tools && $(GO) mod download
	@echo "Modules downloaded (root and tools/) and git hooks installed — no .env: this module has no runtime config"

.PHONY: install-hooks
install-hooks:
	@mkdir -p .git/hooks
	@cp .githooks/pre-commit .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "Installed git hooks"

# godoc: serve package documentation locally using pkgsite.
# Opens http://localhost:8080 — browse to the module path in the UI.
.PHONY: godoc
godoc:
	@echo "Starting pkgsite at http://localhost:8080 — press Ctrl-C to stop"
	$(GO) run golang.org/x/pkgsite/cmd/pkgsite@latest -open .

.PHONY: help
help:
	@echo "Available commands:"
	@echo "  make setup           - go mod download (root + tools/) and install git hooks"
	@echo "  make install-hooks   - install .githooks/pre-commit into .git/hooks"
	@echo "  make tidy            - go mod tidy (root + tools/)"
	@echo "  make tidy-check      - fail if either go.mod is not tidy (CI, pre-commit)"
	@echo "  make fmt             - gofmt -w"
	@echo "  make fmt-check       - verify gofmt formatting (mirrors CI)"
	@echo "  make vet             - go vet"
	@echo "  make lint            - run golangci-lint (from tools/; doc comments enforced)"
	@echo "  make arch-lint       - run go-arch-lint against .go-arch-lint.yml"
	@echo "  make ci-scripts-test - regression tests for the CI scripts (detect-changes.sh)"
	@echo "  make docs-check      - fail if a docs/architecture/mermaid/*.mmd differs from its block in ARCHITECTURE.md"
	@echo "  make api-compat      - apidiff vs the last release tag (API_NEW_VERSION=vX.Y.Z: fail unless compatible or a major bump)"
	@echo "  make test            - all tests, verbose"
	@echo "  make test-ci         - tests with race detector + coverage.out (used in CI)"
	@echo "  make test-unit       - all tests, no race detector (fast)"
	@echo "  make test-fuzz       - fuzz ExpandCalls/ExternalWaits for FUZZTIME (default 60s)"
	@echo "  make race            - all tests with -race flag"
	@echo "  make coverage-gate   - fail if coverage.out (from test-ci) is below the CI threshold (97%)"
	@echo "  make build           - compile-check all packages (no binary ships from this module)"
	@echo "  make cover           - coverage HTML report"
	@echo "  make cover-func      - coverage summary by function"
	@echo "  make ci              - every CI gate: tidy-check + fmt-check + vet + lint + arch-lint + ci-scripts-test + docs-check + vuln-check + test-ci + coverage-gate + build"
	@echo "  make mod-verify      - go mod verify (root + tools/)"
	@echo "  make vuln-check      - govulncheck on pkg/..."
	@echo "  make godoc           - serve local godoc/pkgsite at http://localhost:8080"
	@echo "  make clean           - remove test/coverage artefacts"

# -----------------------------
# GO BASICS
# -----------------------------

.PHONY: tidy
tidy:
	$(GO) mod tidy
	cd tools && $(GO) mod tidy

.PHONY: tidy-check
tidy-check:
	@$(GO) mod tidy -diff || { echo "go.mod/go.sum not tidy — run 'make tidy'"; exit 1; }
	@cd tools && $(GO) mod tidy -diff || { echo "tools/go.mod/go.sum not tidy — run 'make tidy'"; exit 1; }
	@echo "go.mod and tools/go.mod are tidy"

.PHONY: fmt
fmt:
	@gofmt -l -w .

# vet: one pass — the module declares no build tags (the services add a second
# pass with their test tags).
.PHONY: vet
vet:
	$(GO) vet ./...

.PHONY: fmt-check
fmt-check:
	@unformatted=$$(gofmt -l . 2>/dev/null); \
	if [ -n "$$unformatted" ]; then \
		echo "FAIL: unformatted files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	@echo "gofmt: all files formatted"

.PHONY: mod-verify
mod-verify:
	$(GO) mod verify
	cd tools && $(GO) mod verify

# vuln-check: library packages only (tools/ never ships). Pinned, unlike the
# services' @latest, so a CI run is reproducible; bump GOVULNCHECK_VERSION.
.PHONY: vuln-check
vuln-check:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./pkg/...

# -----------------------------
# LINT
# -----------------------------

.PHONY: lint
lint:
	@echo "Running linter..."
	$(LINT) run ./...

# arch-lint: enforce .go-arch-lint.yml component boundaries — the same script
# CI's validate-test.yml runs.
.PHONY: arch-lint
arch-lint:
	bash .github/scripts/arch-lint.sh

# ci-scripts-test: regression tests for detect-changes.sh (docs-only decision
# and log sanitising); validate-quality.yml runs the same target.
.PHONY: ci-scripts-test
ci-scripts-test:
	bash .github/scripts/detect-changes_test.sh

# docs-check: every docs/architecture/mermaid/*.mmd is embedded verbatim in
# ARCHITECTURE.md under its "> Source:" link (validate-quality.yml and docs.yml
# run the same script).
.PHONY: docs-check
docs-check:
	bash .github/scripts/docs-mermaid-sync.sh

# api-compat: exported-API diff (golang.org/x/exp/cmd/apidiff, pinned) of the
# module against the previous stable release tag. Without API_NEW_VERSION it
# only warns (CI); with API_NEW_VERSION=vX.Y.Z it fails on an incompatible
# change unless vX.Y.Z bumps the major version (release.yml).
.PHONY: api-compat
api-compat:
	APIDIFF_VERSION=$(APIDIFF_VERSION) bash .github/scripts/api-compat.sh $(API_NEW_VERSION)

# -----------------------------
# TESTS
# -----------------------------

.PHONY: test
test:
	$(GO) test $(TEST_PKGS) -count=1 -timeout 60s -v

# test-ci: -race + coverage in one pass; writes coverage.out, which
# validate-test.yml's coverage gate (.github/scripts/coverage-gate.sh) reads.
.PHONY: test-ci
test-ci:
	$(GO) test $(TEST_PKGS) \
	  -race -count=1 -timeout 60s \
	  -coverpkg=$(COVER_PKG_LIST) \
	  -coverprofile=coverage.out

.PHONY: test-unit
test-unit:
	$(GO) test $(TEST_PKGS) -count=1 -timeout 60s

# test-fuzz: search beyond FuzzExpandCalls's seeds (plain `go test` replays the
# seeds only). A failing input is written under pkg/dsl/testdata/fuzz/ — keep
# it as a regression seed.
.PHONY: test-fuzz
test-fuzz:
	$(GO) test ./pkg/dsl -run '^$$' -fuzz FuzzExpandCalls -fuzztime $(FUZZTIME)

.PHONY: race
race:
	$(GO) test $(TEST_PKGS) -race -count=1 -timeout 60s

# coverage-gate: the CI threshold check on the coverage.out test-ci writes.
.PHONY: coverage-gate
coverage-gate:
	@GITHUB_OUTPUT=/dev/null bash .github/scripts/coverage-gate.sh

# -----------------------------
# BUILD
# -----------------------------
# No cmd/ binary exists in this module — this is a compile-check only.

.PHONY: build
build:
	@echo "Verifying library packages compile ($(APP_NAME) $(BUILD_VERSION))..."
	$(GO) build ./...

# -----------------------------
# CI
# -----------------------------
# Same gates as CI (validate-quality.yml + validate-test.yml), so a green
# `make ci` means a green pipeline.

.PHONY: ci
ci: design-sync-check-test tidy-check fmt-check vet lint arch-lint ci-scripts-test docs-check vuln-check test-ci coverage-gate build

# -----------------------------
# COVERAGE
# -----------------------------

.PHONY: cover
cover: test-ci
	$(GO) tool cover -html=coverage.out

.PHONY: cover-func
cover-func: test-ci
	$(GO) tool cover -func=coverage.out

# -----------------------------
# CLEAN
# -----------------------------

.PHONY: clean
clean:
	rm -f coverage.out coverage.html coverage_*.out *.coverprofile profile.cov

.PHONY: design-sync-check design-sync-check-test

## design-sync-check: Fail if a document kept in the design repository too differs (DESIGN_DIR=<checkout> reads it locally, else GH_TOKEN reads Haroon-BCBP/design)
design-sync-check:
	@scripts/design-sync-check.sh

## design-sync-check-test: Test the design-sync-check script against throwaway directories
design-sync-check-test:
	@scripts/design-sync-check_test.sh
