#!/usr/bin/env bash

# GitHub Release upload script for go_encrypt
# Usage: ./release.sh <tag> [release_notes_file]
# Example: ./release.sh v1.0.0 RELEASE_NOTES.md

set -euo pipefail

if [[ $# -lt 1 ]]; then
    echo "Usage: $0 <tag> [release_notes_file]"
    echo "Example: $0 v1.0.0 RELEASE_NOTES.md"
    exit 1
fi

TAG="$1"
RELEASE_NOTES_FILE="${2:-}"
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN_DIR="$PROJECT_ROOT/bin"

# Check if gh CLI is installed
if ! command -v gh &> /dev/null; then
    echo "Error: GitHub CLI (gh) is not installed."
    echo "Install it from: https://cli.github.com/"
    exit 1
fi

# Check if user is authenticated
if ! gh auth status &> /dev/null; then
    echo "Error: Not authenticated with GitHub."
    echo "Run: gh auth login"
    exit 1
fi

# Build binaries first
echo "Building binaries for release: $TAG"
cd "$PROJECT_ROOT"
git tag "$TAG" || echo "Tag $TAG already exists"
VERSION="$TAG" ./build.sh

# Get release notes
if [[ -n "$RELEASE_NOTES_FILE" && -f "$RELEASE_NOTES_FILE" ]]; then
    RELEASE_NOTES=$(cat "$RELEASE_NOTES_FILE")
else
    RELEASE_NOTES="Release $TAG"
fi

# Create GitHub Release
echo "Creating GitHub Release: $TAG"
if gh release view "$TAG" &> /dev/null; then
    echo "Release $TAG already exists, updating..."
    gh release edit "$TAG" --notes "$RELEASE_NOTES"
else
    echo "Creating new release..."
    gh release create "$TAG" --title "$TAG" --notes "$RELEASE_NOTES"
fi

# Upload binaries
echo "Uploading binaries..."
for binary in "$BIN_DIR"/go_encrypt-*; do
    if [[ -f "$binary" ]]; then
        echo "Uploading: $(basename "$binary")"
        gh release upload "$TAG" "$binary" --clobber
    fi
done

echo "✅ Release $TAG created successfully!"
echo "View at: $(gh repo view --json url -q .url)/releases/tag/$TAG"
