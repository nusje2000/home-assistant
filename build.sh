#!/usr/bin/env bash

set -e

# Get directory of the script, not the cwd
PROJECT_DIR="$(dirname "${BASH_SOURCE[0]}")"

cd "$PROJECT_DIR/src"

GOOS=windows GOARCH=amd64 go build -o ../build/monitor_win_amd64.exe
GOOS=darwin GOARCH=arm64 go build -o ../build/monitor_darwin_amd64

chmod +x ../build/monitor_darwin_amd64
chmod +x ../build/monitor_win_amd64.exe
