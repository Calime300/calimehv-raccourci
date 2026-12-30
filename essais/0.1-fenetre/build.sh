#!/bin/sh
# Build script for a Linux golang container.
# Not run yet: written on Windows, to be tested later in the container.
set -eu

cd "$(dirname "$0")"

# go.sum is not in the repo yet: tidy writes it from go.mod.
go mod tidy

# Tests for the settings block and the command. The main package is not tested
# here because it needs the Wails GUI packages.
go test ./internal/... ./cmd/...

# Cross-build the Windows program without cgo.
# Tags: "desktop" selects Wails' desktop build, "production" turns off dev features.
# -H windowsgui: no console window.
mkdir -p build
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -tags "desktop,production" \
  -ldflags "-H windowsgui -s -w" \
  -o build/calimehv-essai.exe .

echo "Build finished: build/calimehv-essai.exe"
