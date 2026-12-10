#!/bin/sh
# Install mkw.
#   curl -fsSL https://raw.githubusercontent.com/71zone/mkw/main/install.sh | sh
#
# Env:
#   PREFIX         install under $PREFIX/bin          (default: $HOME/.local)
#   MKW_VERSION    release tag, e.g. v0.1.0           (default: latest)
#   MKW_REPO       GitHub owner/repo                  (default: 71zone/mkw)
#   MKW_BASE_URL   override the release download URL (mirrors, testing)
#
# From a checkout (./install.sh) it builds from source when Go is installed.
set -eu

repo="${MKW_REPO:-71zone/mkw}"
version="${MKW_VERSION:-latest}"
bin="${PREFIX:-$HOME/.local}/bin"

say() { printf '%s\n' "$*"; }
die() { printf 'install: %s\n' "$*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }

mkdir -p "$bin"

# 1. Checkout with Go: build from source.
# Only when run as a file: piped (curl | sh) $0 is "sh", and dirname of that is
# the current directory, which must not count as a checkout.
here=
if [ "$(basename "$0")" = install.sh ] && [ -f "$0" ]; then
  here=$(cd "$(dirname "$0")" 2>/dev/null && pwd || true)
fi
if [ -n "$here" ] && [ -f "$here/cmd/mkw/main.go" ] && have go; then
  say "Building mkw from $here"
  (cd "$here" && go build -o "$bin/mkw" ./cmd/mkw)
  src=source
else
  # 2. Prebuilt release binary.
  case "$(uname -s)" in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) die "unsupported OS $(uname -s); install Go and run: go install github.com/$repo/cmd/mkw@latest" ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) die "unsupported CPU $(uname -m)" ;;
  esac

  if [ -n "${MKW_BASE_URL:-}" ]; then
    base="$MKW_BASE_URL"
  elif [ "$version" = latest ]; then
    base="https://github.com/$repo/releases/latest/download"
  else
    base="https://github.com/$repo/releases/download/$version"
  fi

  if have curl; then fetch() { curl -fsSL "$1" -o "$2"; }
  elif have wget; then fetch() { wget -q "$1" -O "$2"; }
  else die "need curl or wget"; fi

  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  asset="mkw_${os}_${arch}.tar.gz"

  say "Downloading $asset ($version)"
  if fetch "$base/$asset" "$tmp/$asset" && fetch "$base/checksums.txt" "$tmp/checksums.txt"; then
    want=$(grep " $asset\$" "$tmp/checksums.txt" | cut -d' ' -f1)
    if have sha256sum; then got=$(sha256sum "$tmp/$asset" | cut -d' ' -f1)
    elif have shasum; then got=$(shasum -a 256 "$tmp/$asset" | cut -d' ' -f1)
    else die "need sha256sum or shasum to verify the download"; fi
    [ -n "$want" ] && [ "$want" = "$got" ] || die "checksum mismatch for $asset"
    tar -xzf "$tmp/$asset" -C "$tmp" mkw
    install -m 0755 "$tmp/mkw" "$bin/mkw"
    src=release
  elif have go; then
    say "No release found; falling back to go install"
    ver="$version"
    GOBIN="$bin" go install "github.com/$repo/cmd/mkw@$ver"
    src=source
  else
    die "no release asset at $base/$asset and Go is not installed"
  fi
fi

say "Installed $bin/mkw ($src)"
have git || say "warning: git not found; mkw needs it for 'git init'"
case ":$PATH:" in
  *":$bin:"*) ;;
  *) say "Add $bin to your PATH, e.g.: export PATH=\"$bin:\$PATH\"" ;;
esac
