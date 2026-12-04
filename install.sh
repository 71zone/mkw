#!/usr/bin/env bash
# Symlink mkw into ~/.local/bin (or $PREFIX/bin).
set -euo pipefail
bin="${PREFIX:-$HOME/.local}/bin"
mkdir -p "$bin"
ln -sf "$(cd "$(dirname "$0")" && pwd)/mkw" "$bin/mkw"
echo "Installed $bin/mkw"
