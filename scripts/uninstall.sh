#!/bin/bash
# CyberD Uninstall Script

set -e

echo "============================================"
echo "CyberD Uninstaller"
echo "============================================"
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo "❌ Please run as root"
    exit 1
fi

# Confirm
read -p "⚠️  Are you sure you want to remove CyberD? (yes/no): " confirm
if [ "$confirm" != "yes" ]; then
    echo "❌ Cancelled"
    exit 0
fi

echo "🛑 Stopping services..."
systemctl stop cyberd cyberd-web cyberd-cfun-fix 2>/dev/null || true
systemctl disable cyberd cyberd-web cyberd-cfun-fix 2>/dev/null || true

echo "🗑️  Removing files..."
mount -o remount,rw /

rm -rf /usrdata/cyberd
rm -f /usr/bin/cyberd
rm -f /lib/systemd/system/cyberd.service
rm -f /lib/systemd/system/cyberd-web.service
rm -f /lib/systemd/system/cyberd-cfun-fix.service
rm -f /lib/systemd/system/socat-ttyout.service
rm -f /lib/systemd/system/socat-ttyout2.service

echo "🔄 Reloading systemd..."
systemctl daemon-reload

echo ""
echo "============================================"
echo "✅ CyberD uninstalled"
echo "============================================"
echo "Note: Optional components remain installed:"
echo "  - OpenSSH (if installed)"
echo "  - Entware (if installed)"
echo "  - Tailscale (if installed)"
echo "  - Wantastic (if installed)"
echo ""
echo "Reboot recommended."
echo "============================================"
