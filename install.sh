#!/bin/sh
set -e

REPO="imjoe-dev/candela"
BIN="candela"
INSTALL_DIR="${CANDELA_INSTALL_DIR:-/usr/local/bin}"

# Detect OS and arch
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

if [ "$OS" != "darwin" ]; then
  echo "error: candela only supports macOS at this time." >&2
  exit 1
fi

case "$ARCH" in
  arm64)  ARCH="arm64" ;;
  x86_64) ARCH="amd64" ;;
  *)
    echo "error: unsupported architecture: $ARCH" >&2
    exit 1
    ;;
esac

# Resolve latest version
VERSION=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
  | grep '"tag_name"' \
  | sed 's/.*"tag_name": *"\(.*\)".*/\1/')

if [ -z "$VERSION" ]; then
  echo "error: could not determine latest release version." >&2
  exit 1
fi

ARCHIVE="${BIN}_${VERSION#v}_darwin_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${VERSION}/${ARCHIVE}"

echo "Installing candela ${VERSION} (darwin/${ARCH})..."

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

curl -fsSL "$URL" -o "${TMP}/${ARCHIVE}"
tar -xzf "${TMP}/${ARCHIVE}" -C "$TMP"

if [ -w "$INSTALL_DIR" ]; then
  install -d "$INSTALL_DIR"
  install -m 755 "${TMP}/${BIN}" "${INSTALL_DIR}/${BIN}"
else
  echo "Permission required to install to ${INSTALL_DIR} (sudo)."
  sudo install -d "$INSTALL_DIR"
  sudo install -m 755 "${TMP}/${BIN}" "${INSTALL_DIR}/${BIN}"
fi

echo "candela ${VERSION} installed to ${INSTALL_DIR}/${BIN}"
echo "Run 'candela --help' to get started."
