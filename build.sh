#!/bin/bash
# CyberD build script for Quectel RM5xxx modems
# Targets: ARMv7 little-endian (armhf)

set -e

VERSION="1.0.0"
APP="cyberd"

echo "============================================"
echo "CyberD Builder v${VERSION}"
echo "Target: ARMv7 Linux (Quectel RM5xxx)"
echo "============================================"

# Check Go installation
if ! command -v go &> /dev/null; then
    echo "ERROR: Go not found. Install Go 1.21+"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}')
echo "Go version: ${GO_VERSION}"

# Clean previous builds
echo "Cleaning previous builds..."
rm -rf build/
mkdir -p build

# Build flags for minimal embedded binary
# -s -w: Strip debug info
# -extldflags=-static: Static linking
# -trimpath: Remove path info
echo "Building CyberD..."

# Build for ARMv7
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
    go build -trimpath -ldflags="-s -w -extldflags=-static" \
    -o build/${APP}-armhf ./cmd/${APP}

# Check if UPX is available for compression
if command -v upx &> /dev/null; then
    echo "Compressing with UPX..."
    upx --best --lzma build/${APP}-armhf || echo "UPX compression skipped"
fi

# Show result
SIZE=$(ls -lh build/${APP}-armhf | awk '{print $5}')
echo ""
echo "============================================"
echo "Build complete!"
echo "Output: build/${APP}-armhf"
echo "Size:   ${SIZE}"
echo "============================================"
echo ""
echo "Installation on modem:"
echo "  1. Copy build/${APP}-armhf to modem"
echo "  2. Run: chmod +x ${APP}-armhf"
echo "  3. Run: ./${APP}-armhf install"
echo ""
echo "Usage:"
echo "  ./${APP}-armhf daemon          # Start AT queue"
echo "  ./${APP}-armhf at \"AT+CSQ\"     # Send AT command"
echo "  ./${APP}-armhf web start       # Start web panel"
echo "  ./${APP}-armhf ssh install     # Install OpenSSH"
echo "  ./${APP}-armhf entware setup   # Setup Entware"
echo "============================================"
