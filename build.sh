#!/usr/bin/env bash
set -euo pipefail

rm -rf ./dist/
mkdir -p ./dist/

# WASM bundle
cp -L ./magewars.data ./dist/magewars.data
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" ./dist/
cp ./index.html ./dist/
GOOS=js GOARCH=wasm go build -o ./dist/magewars.wasm ./cmd/magewars

# Desktop builds
GOOS=windows GOARCH=amd64 go build -ldflags="-H=windowsgui" -o ./dist/magewars-windows-amd64.exe ./cmd/magewars
GOOS=darwin GOARCH=arm64 go build -o ./dist/magewars-darwin-arm64 ./cmd/magewars
GOOS=darwin GOARCH=amd64 go build -o ./dist/magewars-darwin-amd64 ./cmd/magewars
GOOS=linux GOARCH=amd64 go build -o ./dist/magewars-linux-amd64 ./cmd/magewars
