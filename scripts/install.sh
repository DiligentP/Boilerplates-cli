#!/bin/sh
# Installs the latest boil release from GitHub Releases.
# Usage: curl -fsSL https://github.com/DiligentP/Boilerplates-cli/releases/latest/download/install.sh | sh
# Env:   BOIL_VERSION      release tag to install (default: latest), e.g. v0.3.2
#        BOIL_INSTALL_DIR  install directory (default: ~/.local/bin)
set -eu

repo="DiligentP/Boilerplates-cli"
dir="${BOIL_INSTALL_DIR:-$HOME/.local/bin}"

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  MINGW*|MSYS*|CYGWIN*) os=windows ;;
  *) echo "unsupported OS: $(uname -s)" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "unsupported arch: $(uname -m)" >&2; exit 1 ;;
esac

ext=""
bin="boil"
if [ "$os" = "windows" ]; then ext=".exe"; bin="boil.exe"; fi
asset="boil_${os}_${arch}${ext}"

if [ -n "${BOIL_VERSION:-}" ]; then
  url="https://github.com/$repo/releases/download/$BOIL_VERSION/$asset"
else
  url="https://github.com/$repo/releases/latest/download/$asset"
fi

if command -v curl >/dev/null 2>&1; then
  download() { curl -fsSL -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
  download() { wget -qO "$2" "$1"; }
else
  echo "curl or wget is required" >&2
  exit 1
fi

mkdir -p "$dir"
tmp="$(mktemp "$dir/.boil.XXXXXX")"
trap 'rm -f "$tmp"' EXIT
download "$url" "$tmp" || { echo "download failed: $url" >&2; exit 1; }
chmod +x "$tmp"
mv -f "$tmp" "$dir/$bin"
trap - EXIT

echo "Installed: $dir/$bin"
case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "Add $dir to your PATH." ;;
esac
