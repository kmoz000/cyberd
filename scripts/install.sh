#!/bin/bash
# CyberD Remote Installer Script
# Downloads and installs CyberD on Quectel RM5xxx modems

set -e

CYBERD_VERSION="1.0.0"
CYBERD_URL="https://github.com/kmoz000/cyberd/releases/download/v${CYBERD_VERSION}/cyberd-armhf"
INSTALL_DIR="/usrdata/cyberd"

echo "============================================"
echo "CyberD Remote Installer v${CYBERD_VERSION}"
echo "============================================"
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo "❌ Please run as root"
    exit 1
fi

# Remount root filesystem as rw
echo "🔧 Remounting filesystem..."
mount -o remount,rw /

# Create installation directory
echo "📁 Creating directories..."
mkdir -p "${INSTALL_DIR}"
mkdir -p "/tmp/cyberd"

# Download binary
echo "⬇️  Downloading CyberD..."
if command -v curl &> /dev/null; then
    curl -L -o "${INSTALL_DIR}/cyberd" "${CYBERD_URL}"
elif command -v wget &> /dev/null; then
    wget -O "${INSTALL_DIR}/cyberd" "${CYBERD_URL}"
else
    echo "❌ curl or wget required"
    exit 1
fi

# Make executable
chmod +x "${INSTALL_DIR}/cyberd"

# Create symlink
ln -sf "${INSTALL_DIR}/cyberd" /usr/bin/cyberd

# Run installer
echo "🔧 Running CyberD installer..."
/usr/bin/cyberd install

# Enable and start services
echo "🚀 Enabling services..."
systemctl daemon-reload
systemctl enable cyberd cyberd-web
systemctl start cyberd cyberd-web

echo ""
echo "============================================"
echo "✅ CyberD installed successfully!"
echo "============================================"
echo ""
echo "Access:"
echo "  Web Panel: http://192.168.225.1:8080"
echo "  CLI:       cyberd interactive"
echo ""
echo "Services:"
echo "  systemctl status cyberd      # AT Queue Daemon"
echo "  systemctl status cyberd-web  # Web Panel"
echo ""
echo "Quick Start:"
echo "  cyberd daemon status         # Check daemon status"
echo "  cyberd at \"AT+CSQ\"         # Send AT command"
echo "  cyberd status                # Show modem info"
echo "============================================"
