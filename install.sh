#!/bin/sh
set -eu

REPO="eliasLoker/lightlaunchpad"
BINARY="lightlaunchpad"
INSTALL_DIR="${INSTALL_DIR:-${HOME}/.local/bin}"

os="$(uname -s)"
arch="$(uname -m)"

case "${os}-${arch}" in
  Darwin-arm64)
    asset_os="darwin"
    asset_arch="arm64"
    ;;
  Linux-x86_64|Linux-amd64)
    asset_os="linux"
    asset_arch="amd64"
    ;;
  Linux-aarch64|Linux-arm64)
    asset_os="linux"
    asset_arch="arm64"
    ;;
  *)
    echo "lightlaunchpad: unsupported platform ${os} ${arch} (supported: macOS arm64, Linux x86_64/arm64)" >&2
    exit 1
    ;;
esac

api_url="https://api.github.com/repos/${REPO}/releases/latest"
tag="$(curl -fsSL -H "Accept: application/vnd.github+json" -H "User-Agent: lightlaunchpad-installer" "$api_url" \
  | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' \
  | head -n 1)"

if [ -z "$tag" ]; then
  echo "lightlaunchpad: could not determine the latest release" >&2
  exit 1
fi

version="${tag#v}"
name="${BINARY}_${version}_${asset_os}_${asset_arch}"
archive="${name}.tar.gz"
base_url="https://github.com/${REPO}/releases/download/${tag}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

curl -fsSL -o "${tmp}/${archive}" "${base_url}/${archive}"
curl -fsSL -o "${tmp}/checksums.txt" "${base_url}/checksums.txt"

expected="$(awk -v file="$archive" '$2 == file { print $1 }' "${tmp}/checksums.txt")"
if [ -z "$expected" ]; then
  echo "lightlaunchpad: checksum for ${archive} is missing" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "${tmp}/${archive}" | awk '{ print $1 }')"
else
  actual="$(shasum -a 256 "${tmp}/${archive}" | awk '{ print $1 }')"
fi

if [ "$actual" != "$expected" ]; then
  echo "lightlaunchpad: checksum mismatch for ${archive}" >&2
  exit 1
fi

tar -xzf "${tmp}/${archive}" -C "$tmp"
mkdir -p "$INSTALL_DIR"
install -m 0755 "${tmp}/${BINARY}" "${INSTALL_DIR}/${BINARY}"

echo "Installed lightlaunchpad ${version} to ${INSTALL_DIR}/${BINARY}"

case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo "Add ${INSTALL_DIR} to PATH:"
    echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    ;;
esac
