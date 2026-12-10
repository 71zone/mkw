#!/bin/sh
# Build every release asset: scripts/dist.sh VERSION
# Writes dist/mkw_<os>_<arch>.tar.gz and dist/checksums.txt. install.sh and
# `mkw update` download these names.
set -eu

VERSION=${1:?usage: scripts/dist.sh VERSION}
VERSION=${VERSION#v}
cd "$(dirname "$0")/.."

export CGO_ENABLED=0
rm -rf dist
mkdir dist

for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
	os=${target%/*}
	arch=${target#*/}
	stage=$(mktemp -d)
	GOOS=$os GOARCH=$arch go build -trimpath -buildvcs=false \
		-ldflags "-s -w -X main.version=$VERSION" -o "$stage/mkw" ./cmd/mkw
	tar -C "$stage" -cf - mkw | gzip -n >"dist/mkw_${os}_${arch}.tar.gz"
	rm -rf "$stage"
done

cd dist
if command -v sha256sum >/dev/null 2>&1; then
	sha256sum ./*.tar.gz | sed 's# \./# #' >checksums.txt
else
	shasum -a 256 ./*.tar.gz | sed 's# \./# #' >checksums.txt
fi
cat checksums.txt
