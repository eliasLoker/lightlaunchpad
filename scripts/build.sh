#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

TAG="$(git describe --tags --exact-match 2>/dev/null || true)"
VERSION="${VERSION:-${TAG#v}}"

if [ -z "$VERSION" ]; then
  echo "build: HEAD must be tagged vX.Y.Z (or pass VERSION=X.Y.Z)" >&2
  exit 1
fi

VERSION="${VERSION#v}"
CODE="$(git rev-list --count HEAD)"
LDFLAGS="-s -w -X lightlaunchpad/internal/version.VersionName=${VERSION} -X lightlaunchpad/internal/version.VersionCode=${CODE}"

rm -rf dist
mkdir -p dist

for target in darwin/arm64 linux/amd64; do
  goos="${target%/*}"
  goarch="${target#*/}"
  name="lightlaunchpad_${VERSION}_${goos}_${goarch}"
  stage="dist/${name}"
  mkdir -p "$stage"
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 go build -trimpath -ldflags "$LDFLAGS" -o "$stage/lightlaunchpad" ./cmd/lightlaunchpad
  tar -czf "dist/${name}.tar.gz" -C "$stage" lightlaunchpad
  rm -rf "$stage"
done

if command -v sha256sum >/dev/null 2>&1; then
  (cd dist && sha256sum *.tar.gz > checksums.txt)
else
  (cd dist && shasum -a 256 *.tar.gz > checksums.txt)
fi

echo "Built lightlaunchpad ${VERSION}:"
ls -l dist
