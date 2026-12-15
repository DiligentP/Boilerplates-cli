#!/bin/sh
# Installs the latest boil release (private repo: requires `gh auth login`).
# Usage: gh api repos/DiligentP/Boilerplates/contents/scripts/install.sh -H "Accept: application/vnd.github.raw" | sh
set -eu

repo="DiligentP/Boilerplates"
dir="${BOIL_INSTALL_DIR:-$HOME/.local/bin}"

command -v gh >/dev/null 2>&1 || { echo "gh CLI is required (https://cli.github.com). Run 'gh auth login' after installing." >&2; exit 1; }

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

mkdir -p "$dir"
gh release download --repo "$repo" --pattern "$asset" --dir "$dir" --clobber
mv -f "$dir/$asset" "$dir/$bin"
chmod +x "$dir/$bin"

echo "Installed: $dir/$bin"
case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "Add $dir to your PATH." ;;
esac
