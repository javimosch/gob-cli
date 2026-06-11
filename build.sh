#!/bin/bash
# Build script for gob-cli
set -e

APP_NAME="gob-cli"
VERSION="${VERSION:-$(grep 'const Version' main.go | cut -d'"' -f2)}"

echo "==> Building ${APP_NAME} v${VERSION}..."

GOOS=${GOOS:-linux}
GOARCH=${GOARCH:-amd64}

go build -ldflags="-s -w" -o ${APP_NAME} .

echo "==> Built: ${APP_NAME} ($(ls -lh ${APP_NAME} | awk '{print $5}'))"
echo ""
echo "Usage:"
echo "  ./${APP_NAME} start                   # Run in foreground"
echo "  ./${APP_NAME} start -daemon            # Run as daemon"
echo "  ./${APP_NAME} start -port 8080         # With HTTP status UI"
echo "  ./${APP_NAME} start -password '...'    # With master password"
echo "  ./${APP_NAME} stop                     # Stop daemon"
echo "  ./${APP_NAME} status                   # Check status"
