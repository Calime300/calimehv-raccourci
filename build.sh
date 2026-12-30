#!/bin/sh
# Build script for a Linux golang container (see the README). It tests the internal packages, then
# cross-builds the Windows program without cgo. The Windows program itself is not run here.
#
# Usage: ./build.sh <version>      (for example: ./build.sh 1.2.0)
# The version is written into the program (main.Version) and shown in its window.
set -eu

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
  echo "usage: ./build.sh <version>   (for example: ./build.sh 1.2.0)" >&2
  exit 2
fi
VERSION="$1"
# Only letters, digits, dots, dashes and underscores: the version goes into a linker flag.
case "$VERSION" in
  *[!A-Za-z0-9._-]*) echo "version refusée : lettres, chiffres, points, tirets et soulignés seulement" >&2; exit 2 ;;
esac

cd "$(dirname "$0")"

# go.sum is written from go.mod by tidy (the dependencies are downloaded in the container).
go mod tidy

# Tests of the internal packages. The main package needs the Wails GUI packages, so it is not tested here.
go test ./internal/...

# Cross-build the Windows program.
# Tags: "desktop" selects Wails' desktop build, "production" turns off dev features.
# -H windowsgui: no console window.
# -X main.Version: the version shown in the window.
mkdir -p build
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -tags "desktop,production" \
  -ldflags "-H windowsgui -s -w -X main.Version=$VERSION" \
  -o build/CalimeHV.exe .

echo "Build finished: build/CalimeHV.exe (version $VERSION)"
