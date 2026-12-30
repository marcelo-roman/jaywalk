#!/bin/bash
# Builds the .tar.gz files of this system into dist, for x64 and ARM64. The ones of macOS need a Mac.
#
#   ./scripts/build-archives.sh 1.0.1
set -euo pipefail
cd "$(dirname "$0")/.."
version=$1

case $(uname -s) in
Darwin) system=macos goos=darwin cgo=1 ;;
Linux) system=linux goos=linux cgo=0 ;;
*) echo "only for macOS and Linux" >&2; exit 1 ;;
esac
export MACOSX_DEPLOYMENT_TARGET=13.0 # the oldest one that Go supports

mkdir -p dist
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp LICENSE "$work/"
for arch in x64 arm64; do
	GOOS=$goos GOARCH=${arch/x64/amd64} CGO_ENABLED=$cgo go build -trimpath -ldflags "-s -w -X main.stamped=v$version" -o "$work/jaywalk" ./cmd/jaywalk
	# macOS links the Accessibility permission to the signature. See docs/permissions.md.
	if [ "$system" = macos ]; then codesign -f -s - --identifier com.criarch.jaywalk "$work/jaywalk"; fi
	tar -czf "dist/Jaywalk-$version-$system-$arch.tar.gz" -C "$work" jaywalk LICENSE
	echo "dist/Jaywalk-$version-$system-$arch.tar.gz"
done
