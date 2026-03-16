#!/bin/bash
# One-liner remote installation script
# Usage: curl -sSL https://yourdomain.com/install.sh | bash

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Detect architecture
ARCH=$(uname -m)
CASE_ARCH="arm"

log_info "Detected architecture: ${ARCH}"

# Download URL (modify for your release hosting)
BASE_URL="https://github.com/kmoz0000/cyberd/releases/latest/download"
BINARY_NAME="cyberd-${CASE_ARCH}"

# Temp download location
TMP_FILE="/tmp/cyberd-download"

# Download
echo ""
log_info "Downloading CyberD..."
if command -v curl &> /dev/null; then
    curl -sSL "${BASE_URL}/${BINARY_NAME}" -o "${TMP_FILE}"
elif command -v wget &> /dev/null; then
    wget -q "${BASE_URL}/${BINARY_NAME}" -O "${TMP_FILE}"
else
    log_error "curl or wget is required"
    exit 1
fi

# Check download
if [ ! -f "${TMP_FILE}" ]; then
    log_error "Download failed"
    exit 1
fi

# Make executable
chmod +x "${TMP_FILE}"

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    log_warn "Not running as root, attempting sudo..."
    sudo "${TMP_FILE}" install
else
    "${TMP_FILE}" install
fi

# Cleanup
rm -f "${TMP_FILE}"

echo ""
log_info "Installation complete!"
echo ""
echo "Run 'cyberd' to start the interactive menu"
