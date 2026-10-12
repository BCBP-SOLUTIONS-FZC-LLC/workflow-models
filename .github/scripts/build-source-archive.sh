#!/usr/bin/env bash
# Release "Build source archive" job (the library's counterpart of
# platform-pgcommon's "Build binaries"): writes the source archive of
# RELEASE_TAG — the tree the Go module proxy serves for the tag — and its
# .sha256, and records the asset name for the publish job.
set -euo pipefail

: "${RELEASE_TAG:?RELEASE_TAG is required}"

SOURCE_ARCHIVE="workflow-models_${RELEASE_TAG}_source.tar.gz"
# tools/ is a separate module (golangci-lint): the module proxy leaves it out
# of the module zip, so the archive does too.
git archive --format=tar.gz --prefix="workflow-models-${RELEASE_TAG#v}/" -o "$SOURCE_ARCHIVE" "$RELEASE_TAG" -- . ':(exclude)tools'

sha256sum "$SOURCE_ARCHIVE" > "${SOURCE_ARCHIVE}.sha256"
echo "$SOURCE_ARCHIVE" > release-asset.name
echo "  ✔  ${SOURCE_ARCHIVE}"
cat "${SOURCE_ARCHIVE}.sha256"
