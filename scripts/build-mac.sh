#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p .build
export GOCACHE="${GOCACHE:-$PWD/.build/cache}"
export CGO_ENABLED=1
app=dist/macos-$(go env GOARCH)/LearnMind.app
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp cmd/desktop/build/darwin/iconfile.icns "$app/Contents/Resources/iconfile.icns"
cp cmd/desktop/build/darwin/App.plist "$app/Contents/Info.plist"
go build -trimpath -tags "desktop production sqlite_fts5" -ldflags="-s -w" -o "$app/Contents/MacOS/LearnMind" ./cmd/desktop
go build -trimpath -tags sqlite_fts5 -ldflags="-s -w" -o "$(dirname "$app")/learnmind-server" ./cmd/server
sh scripts/check-entry.sh "$app/Contents/MacOS/LearnMind" desktop
sh scripts/check-entry.sh "$(dirname "$app")/learnmind-server" server
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"

python3 scripts/package_licenses.py "$(dirname "$app")"
