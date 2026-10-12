#!/usr/bin/env bash
# Installs go-arch-lint if missing, then enforces .go-arch-lint.yml rules
# (pkg/dsl may depend on pkg/enums; pkg/dsl/dsltest on pkg/dsl; see
# ARCHITECTURE.md).
set -euo pipefail

VERSION="${GO_ARCH_LINT_VERSION:-v1.19.0}"
if ! command -v go-arch-lint >/dev/null; then
  go install "github.com/fe3dback/go-arch-lint@${VERSION}"
fi
go-arch-lint check --project-path .
