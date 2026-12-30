#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

if [ -n "$(git status --porcelain)" ]; then
  echo "release: working tree is not clean; commit or stash changes first" >&2
  exit 1
fi

TAG="$(git describe --tags --exact-match 2>/dev/null || true)"
case "$TAG" in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  *)
    echo "release: HEAD must be tagged vX.Y.Z (for example: git tag v0.0.2)" >&2
    exit 1
    ;;
esac

if ! git ls-remote --exit-code --tags origin "refs/tags/${TAG}" >/dev/null 2>&1; then
  echo "release: tag ${TAG} is not pushed to origin (run: git push origin ${TAG})" >&2
  exit 1
fi

scripts/build.sh

if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
  VERSION="${TAG#v}"
  gh release create "$TAG" dist/*.tar.gz dist/*.zip dist/checksums.txt \
    --title "LightLaunchpad ${TAG}" \
    --notes "LightLaunchpad ${VERSION} for macOS arm64, Linux x86_64/arm64, and Windows x64/ARM64.

Install or update:

macOS and Linux:
    curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh

Windows PowerShell:
    powershell -NoProfile -ExecutionPolicy Bypass -Command \"irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex\""
  echo "Published release ${TAG}."
else
  echo "release: gh CLI is missing or not authenticated." >&2
  echo "Upload these files to a GitHub Release for tag ${TAG}:" >&2
  ls -1 dist >&2
  exit 1
fi
