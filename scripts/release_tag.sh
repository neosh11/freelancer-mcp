#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

VERSION="${1:-}"
if [[ -z "${VERSION}" ]]; then
  echo "Usage: ./scripts/release_tag.sh <version>" >&2
  exit 1
fi

TAG="v${VERSION}"

if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "Working tree is not clean. Commit/stash changes before tagging." >&2
  exit 1
fi

if git rev-parse --verify --quiet "${TAG}" >/dev/null; then
  echo "Tag ${TAG} already exists." >&2
  exit 1
fi

go test ./...

git push origin main
git tag -a "${TAG}" -m "Release ${TAG}"
git push origin "${TAG}"

echo "Pushed ${TAG}."
echo "GitHub Actions will build release artifacts, publish assets, and update homebrew-taps." 
