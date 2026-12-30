#!/bin/sh
# Build script for a Linux golang container (see the README). It tests the internal packages, then
# cross-builds the Windows program without cgo. The Windows program itself is not run here.
set -eu

cd "$(dirname "$0")"

# go.sum is written from go.mod by tidy (the dependencies are downloaded in the container).
go mod tidy

# Tests of the internal packages. The main package needs the Wails GUI packages, so it is not tested here.
go test ./internal/...

# Cross-build the Windows program.
# Tags: "desktop" selects Wails' desktop build, "production" turns off dev features.
# -H windowsgui: no console window.
mkdir -p build
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -tags "desktop,production" \
  -ldflags "-H windowsgui -s -w" \
  -o build/CalimeHV.exe .

echo "Build finished: build/CalimeHV.exe"
