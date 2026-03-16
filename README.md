# CyberD - All-in-One Toolkit for Quectel RM5xxx Modems

A unified minimal daemon that integrates **wantasticd** (AT queue), **OpenSSH**, **CFUN fix**, **Entware**, and the **CyberAntennas** web panel into a single binary.

## Features

| Component | Description |
|-----------|-------------|
| **wantasticd** | Lock-free AT command queue via Unix socket (`/tmp/cyberd.sock`) |
| **Web Panel** | CyberAntennas-style responsive web UI on port 8080 |
| **OpenSSH** | Automated OpenSSH server installation with keygen |
| **CFUN Fix** | Automatic AT+CFUN=1 fix applied at boot |
| **Entware** | opkg repository setup for additional packages |
| **Wantastic** | SMS sending and AT command helper tool |
| **Tailscale** | Zero-config VPN mesh networking |

## Memory Usage

- **Binary size**: ~2-3MB (static, stripped)
- **Runtime RAM**: <2MB including web server
- **Zero external dependencies**: Uses Go stdlib only

## Quick Start

```bash
# Build for ARMv7 (cross-compile)
./build.sh

# Or manual build
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build \
  -trimpath -ldflags='-s -w -extldflags=-static' \
  -o cyberd-armhf ./cmd/cyberd

# Copy to modem and install
scp cyberd-armhf root@192.168.225.1:/tmp/
ssh root@192.168.225.1
chmod +x /tmp/cyberd-armhf
/tmp/cyberd-armhf install
```

## Commands

### Installation

```bash
cyberd install                    # Full installation
cyberd install -ssh=false         # Without OpenSSH
cyberd install -entware=true      # With Entware
cyberd install -wantastic=true    # With wantastic SMS tool
cyberd install -tailscale=true    # With Tailscale VPN
cyberd uninstall                  # Remove everything
```

### AT Queue Daemon (Service Management)

The daemon runs as a systemd service for persistence across reboots:

```bash
# Install and manage the daemon service
cyberd daemon install             # Install daemon systemd service
cyberd daemon start               # Start the daemon
cyberd daemon stop                # Stop the daemon
cyberd daemon restart             # Restart the daemon
cyberd daemon enable              # Enable auto-start on boot
cyberd daemon disable             # Disable auto-start on boot
cyberd daemon status              # Check service status
cyberd daemon logs                # View logs (journalctl -f)
```

The daemon uses `/dev/ttyOUT2` by default and creates a Unix socket at `/tmp/cyberd.sock`.

### Interactive CLI (Recommended)

Launch the interactive TUI menu for easy navigation:

```bash
cyberd interactive                # Launch interactive menu
# OR simply:
cyberd                            # Auto-detects terminal
```

The interactive CLI provides:
- **📦 Installation Menu** - Full, quick, or custom installs
- **🔄 Service Management** - Start/stop/check services
- **📡 AT Commands** - Quick commands and interactive terminal
- **🌐 Network Settings** - Mode selection, band/cell lock
- **🛠️ Tools** - Install SSH, Entware, Tailscale, etc.
- **ℹ️ System Info** - View installed components and status

### AT Commands

```bash
# Direct command
cyberd at "AT+CSQ"

# With options
cyberd at -u "AT+CFUN=1,1"        # Urgent priority
cyberd at -H "AT+QENG=..."        # High priority
cyberd at -t 10000 "AT+QPING=..." # 10s timeout

# Interactive mode
cyberd at -i
AT> AT+CSQ
AT> AT+QTEMP
AT> quit

# Pipe commands
echo "AT+CSQ" | cyberd at
```

### Web Panel

```bash
cyberd web start                  # Start on :8080
cyberd web stop
cyberd web status
```

Access at: `http://192.168.225.1:8080`

Features:
- **Dashboard**: Signal, temperature, cell info
- **SMS**: Send/receive SMS messages
- **USSD**: USSD code support
- **AT Terminal**: Interactive AT command interface
- **Band Lock**: LTE/5G band selection
- **Cell Lock**: Lock to specific cell by EARFCN/PCI
- **Settings**: System info, service status

### OpenSSH

```bash
cyberd ssh install                # Install and configure OpenSSH
cyberd ssh start
cyberd ssh stop
cyberd ssh status
```

### Wantastic (SMS/AT Tool)

```bash
cyberd wantastic setup            # Install wantastic
cyberd wantastic remove           # Remove wantastic
cyberd wantastic enable           # Enable and start service
cyberd wantastic disable          # Stop and disable service

# Usage after install:
wantastic sms <number> <message>  # Send SMS
wantastic at <command>            # Send AT command
wantastic listen                  # Listen for incoming SMS
```

### Tailscale VPN

```bash
cyberd tailscale setup            # Install Tailscale
cyberd tailscale remove           # Remove Tailscale

# After installation:
systemctl start tailscaled        # Start daemon
tailscale up                      # Authenticate
tailscale status                  # Check status
```

### Entware

```bash
cyberd entware setup              # Install Entware base
cyberd entware update             # opkg update
cyberd entware install htop       # Install package
```

### CFUN Fix

```bash
cyberd cfun-fix                   # Apply CFUN=0 fix
```

Creates a systemd service that sends `AT+CFUN=1` 30 seconds after boot.

### Status

```bash
cyberd status                     # Show modem info
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        CyberD Binary                          │
├──────────────┬──────────────┬──────────────┬────────────────┤
│   wantasticd │  Web Server  │   Installers │  System Utils  │
│   (AT Queue) │  (:8080)     │   (SSH/etc)  │  (CFUN/entware)│
├──────────────┴──────────────┴──────────────┴────────────────┤
│                    Unix Socket (/tmp/cyberd.sock)             │
├─────────────────────────────────────────────────────────────┤
│                 Serial Port (/dev/ttyOUT2)                    │
└─────────────────────────────────────────────────────────────┘
```

### AT Queue System

The queue uses a lock-free ring buffer for minimal overhead:

```
CLI Commands ──► Unix Socket ──► Ring Buffer ──► Serial Port
                                    │
Web API ─────────► Socket ─────────►│
                                    ▼
                              Priority Queue
                              - URGENT: Immediate
                              - HIGH: Before normal
                              - NORMAL: Default
                              - BACKGROUND: When idle
```

### Priority Levels

| Level | Use Case | Example |
|-------|----------|---------|
| `URGENT` | Critical commands | `AT+CFUN=1,1` (reboot) |
| `HIGH` | User-initiated | Web UI clicks |
| `NORMAL` | Regular operations | Status polling |
| `BACKGROUND` | Maintenance | Signal logging |

## File Structure

```
/usrdata/cyberd/
├── cyberd                    # Main binary
├── cfun-fix.sh              # CFUN fix script
├── web/                     # Web assets (if extracted)
└── config/
    └── state                # Runtime state cache

/tmp/cyberd/
└── cyberd.sock              # Unix socket for AT queue

/lib/systemd/system/
├── cyberd.service           # AT queue daemon
├── cyberd-web.service       # Web panel
├── cyberd-cfun-fix.service  # CFUN fix
├── socat-ttyout.service     # Serial bridge 1
└── socat-ttyout2.service    # Serial bridge 2
```

## Web API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/status` | GET | Dashboard data |
| `/api/signal` | GET | Signal strength |
| `/api/at` | POST | Send AT command |
| `/api/sms/list` | GET | List SMS |
| `/api/sms/send` | POST | Send SMS |
| `/api/sms/delete` | POST | Delete SMS |
| `/api/ussd/send` | POST | Send USSD |
| `/api/cell/info` | GET | Cell information |
| `/api/cell/lock` | POST | Lock to cell |
| `/api/cell/unlock` | POST | Unlock cell |

## Building

### Requirements

- Go 1.21+
- (Optional) UPX for compression

### Cross-Compile

```bash
# Linux/Mac host → ARMv7 target
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build \
  -trimpath -ldflags='-s -w -extldflags=-static' \
  -o cyberd-armhf ./cmd/cyberd
```

### With Build Script

```bash
./build.sh
# Output: build/cyberd-armhf
```

## E2E Testing

Run end-to-end tests using Docker to validate the binary:

```bash
# Run all E2E tests
./test.sh

# Or with Make
cd e2e && make

# Debug with interactive shell
./test.sh shell
```

The E2E framework:
- Cross-compiles for ARMv7
- Spins up a Docker container with mock serial devices
- Runs a Python-based mock Quectel modem
- Tests all major functionality

### Test Coverage

- Binary validation (version, help, executable)
- Daemon service (install, start, stop, restart)
- AT commands (CSQ, TEMP, QENG, etc.)
- Web panel (HTTP endpoints, API)
- Status reporting
- Service management

See `e2e/README.md` for more details.

## Security Notes

- Web panel runs on local network interface (192.168.225.1)
- AT socket accessible to all users on device (Unix permissions)
- OpenSSH configured with root login enabled (change password!)
- No HTTPS by default (add reverse proxy for SSL)

## Troubleshooting

```bash
# Check daemon status
cyberd status

# View logs
logread -f | grep cyberd

# Restart services
systemctl restart cyberd
systemctl restart cyberd-web

# Check socket
ls -la /tmp/cyberd.sock

# Test AT queue directly
echo "AT" | nc -U /tmp/cyberd.sock
```

## License

MIT License - See LICENSE file
# cyberd
