#!/bin/sh
# Build script for the Mac program. Run it on a Mac: there is no macOS build runner (CI) for this project.
#
# Needs, once on the Mac:
#   - Xcode command line tools (xcode-select --install)
#   - Go (the same major version as go.mod)
#   - the Wails CLI: go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.7
#
# Usage: ./build-mac.sh <version>      (for example: ./build-mac.sh 1.2.0)
#
# The version is written into the program (main.Version) and shown in its window.
#
# NOT VERIFIED YET: the Mac program has never been built or opened on a real Mac (task 5.2 of the change).
# Check the output on the Mac before publishing it. The file to publish must be the program binary
# (the file inside the .app, Contents/MacOS): the server serves one file per system, without a settings block.
set -eu

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
  echo "usage: ./build-mac.sh <version>   (for example: ./build-mac.sh 1.2.0)" >&2
  exit 2
fi
VERSION="$1"
case "$VERSION" in
  *[!A-Za-z0-9._-]*) echo "version refusée : lettres, chiffres, points, tirets et soulignés seulement" >&2; exit 2 ;;
esac

cd "$(dirname "$0")"

# Tests of the internal packages.
go test ./internal/...

# Universal program (Intel and Apple Silicon), with the version in the linker flags.
wails build -platform darwin/universal -clean -ldflags "-s -w -X main.Version=$VERSION"

APP="build/bin/CalimeHV.app"
if [ ! -f "$APP/Contents/MacOS/CalimeHV" ]; then
  echo "Program not found in $APP : check the Wails output above." >&2
  exit 1
fi

# The binary to publish (the server stores it as the Mac program).
cp "$APP/Contents/MacOS/CalimeHV" "build/CalimeHV-mac-$VERSION"
echo "Build finished: build/CalimeHV-mac-$VERSION (version $VERSION). Check it on a real Mac before publishing."
