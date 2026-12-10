#!/bin/sh
# Install s247cli from GitHub releases into a user directory (no root needed).
#
#   curl -fsSL https://raw.githubusercontent.com/JoanathanPS/s247cli/main/scripts/install.sh | sh
#   sh install.sh v0.1.0          # a specific version
#
# Environment:
#   S247_VERSION      version to install (same as the first argument), default: latest
#   S247_INSTALL_DIR  target directory, default: $HOME/.local/bin
set -eu

REPO="JoanathanPS/s247cli"
VERSION="${1:-${S247_VERSION:-}}"
DEST="${S247_INSTALL_DIR:-$HOME/.local/bin}"

die() { echo "install: $*" >&2; exit 1; }

# fetch URL FILE
if command -v curl >/dev/null 2>&1; then
  fetch() { curl -fsSL -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
  fetch() { wget -q -O "$2" "$1"; }
else
  die "need curl or wget"
fi

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) die "unsupported OS $(uname -s); on Windows use scripts/install.ps1" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) die "unsupported CPU $(uname -m)" ;;
esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

if [ -z "$VERSION" ] || [ "$VERSION" = "latest" ]; then
  fetch "https://api.github.com/repos/$REPO/releases/latest" "$tmp/latest.json" ||
    die "could not read the latest release (none published yet, or GitHub is unreachable)"
  VERSION="$(sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' "$tmp/latest.json" | head -n 1)"
  [ -n "$VERSION" ] || die "could not find a release tag"
fi
tag="v${VERSION#v}"   # release tags have a leading v
num="${tag#v}"        # archive names do not

# Must match name_template in .goreleaser.yaml.
asset="s247cli_${num}_${os}_${arch}.tar.gz"
base="https://github.com/$REPO/releases/download/$tag"

echo "Downloading $asset ($tag)"
fetch "$base/$asset" "$tmp/$asset" || die "download failed: $base/$asset"
fetch "$base/checksums.txt" "$tmp/checksums.txt" || die "download failed: $base/checksums.txt"

want="$(awk -v f="$asset" '$2 == f { print $1 }' "$tmp/checksums.txt")"
[ -n "$want" ] || die "$asset is not listed in checksums.txt"
if command -v sha256sum >/dev/null 2>&1; then
  got="$(sha256sum "$tmp/$asset" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
  got="$(shasum -a 256 "$tmp/$asset" | awk '{ print $1 }')"
else
  die "need sha256sum or shasum to verify the download"
fi
[ "$got" = "$want" ] || die "SHA-256 mismatch for $asset (expected $want, got $got)"
echo "SHA-256 verified"

tar -xzf "$tmp/$asset" -C "$tmp" s247cli || die "could not unpack $asset"
mkdir -p "$DEST"
cp "$tmp/s247cli" "$DEST/s247cli.new"
chmod 755 "$DEST/s247cli.new"
mv -f "$DEST/s247cli.new" "$DEST/s247cli"
echo "Installed $DEST/s247cli"

case ":$PATH:" in
  *":$DEST:"*) ;;
  *)
    echo
    echo "$DEST is not on your PATH. Add it:"
    echo "  export PATH=\"$DEST:\$PATH\""
    echo "Put that line in ~/.profile, ~/.bashrc or ~/.zshrc to keep it."
    ;;
esac
echo
echo "Next: s247cli version && s247cli auth login --dc <dc>"
