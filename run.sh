#!/usr/bin/env bash

set -e

PROJECT_DIR="$(dirname "${BASH_SOURCE[0]}")"

cd "$PROJECT_DIR/src"
go run main.go
