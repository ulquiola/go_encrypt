#!/usr/bin/env bash

# Build script for go_encrypt
# Generates binaries for:
#   - Windows x64   (GOOS=windows GOARCH=amd64)
#   - Linux   x64   (GOOS=linux   GOARCH=amd64)
#   - macOS   ARM   (GOOS=darwin  GOARCH=arm64)
#   - Linux   ARM   (GOOS=linux   GOARCH=arm64)
#
# The version string is injected via ldflags. It defaults to "dev" if not
# supplied. You can set it from git tags, a CI pipeline, or manually.

set -euo pipefail

# Resolve the directory of this script correctly
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUTPUT_DIR="$PROJECT_ROOT/bin"
mkdir -p "$OUTPUT_DIR"

# Determine version – fallback to "dev"
if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    VERSION=$(git describe --tags --always || echo "dev")
else
    VERSION="dev"
fi

LD_FLAGS="-X main.Version=${VERSION}"

declare -a TARGETS=(
    "windows/amd64"
    "linux/amd64"
    "darwin/arm64"
    "linux/arm64"
)

for target in "${TARGETS[@]}"; do
    IFS="/" read -r GOOS GOARCH <<< "$target"
    echo "Building for $GOOS/$GOARCH (version=${VERSION})"
    OUTPUT_NAME="go_encrypt-${VERSION}-${GOOS}-${GOARCH}"
    if [[ "$GOOS" == "windows" ]]; then
        OUTPUT_NAME+=".exe"
    fi
    env GOOS="$GOOS" GOARCH="$GOARCH" go build -ldflags "$LD_FLAGS" -o "$OUTPUT_DIR/$OUTPUT_NAME" "$PROJECT_ROOT/go_encrypt.go"
done

echo "All binaries are placed under $OUTPUT_DIR"