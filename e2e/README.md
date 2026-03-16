# CyberD E2E Testing Framework

End-to-end testing framework for CyberD using Docker to simulate the OpenWrt/ARM Linux environment.

## Overview

This framework:
- Builds CyberD for ARMv7 (cross-compile)
- Creates a Docker container that simulates the target environment
- Uses `socat` to create mock serial devices
- Runs a Python-based mock Quectel modem server
- Executes comprehensive test suites
- Generates test reports

## Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for building)
- Make (optional)

## Quick Start

```bash
# Run all tests
make

# Or step by step
cd e2e
make build      # Build the binary
make test       # Run E2E tests

# Debug with interactive shell
make shell
```

## Test Structure

```
e2e/
├── docker/
│   ├── entrypoint.sh          # Container setup
│   └── mock-modem.Dockerfile  # Mock modem image
├── fixtures/
│   └── mock_modem.py          # Python mock modem
├── tests/
│   └── run_tests.sh           # Test suite runner
├── Dockerfile                 # Main test image
├── docker-compose.yml         # Orchestration
├── Makefile                   # Test commands
└── README.md                  # This file
```

## Test Suites

1. **Binary Validation** - Verify binary exists, executable, version works
2. **Daemon Service** - Install, start, stop daemon service
3. **AT Commands** - Test various AT commands via queue
4. **Web Panel** - Test HTTP endpoints and web UI
5. **Status Command** - Verify status reporting
6. **Service Management** - Restart, stop, start operations

## Running Tests

### Run All Tests
```bash
make test
```

### Interactive Shell (Debug)
```bash
make shell
# Inside container:
#   cyberd daemon start
#   cyberd at "AT+CSQ"
#   curl http://localhost:8080/api/status
```

### Specific Test
```bash
make test-specific TEST="cyberd version"
```

### Clean Up
```bash
make clean
```

## Mock Modem

The mock modem (`fixtures/mock_modem.py`) simulates:
- AT command responses
- Signal quality reports
- Temperature readings
- Cell information
- SMS handling

It listens on TCP ports 12345 and 12346, connected via `socat` to PTYs at `/dev/ttyOUT` and `/dev/ttyOUT2`.

## CI/CD Integration

```yaml
# Example GitHub Actions
- name: Run E2E Tests
  run: |
    cd e2e
    make ci-test
```

## Test Results

Test results are saved to `e2e/results/` directory:
- `test.log` - Full test output
- Exit code 0 = All tests passed
- Exit code 1 = Some tests failed

## Troubleshooting

### Build fails on macOS
The build script cross-compiles for Linux ARM. Ensure you have Go installed.

### Docker issues
```bash
# Reset everything
docker-compose down -v
docker system prune -f
make clean
make
```

### Serial port permission denied
The container runs with `--privileged` flag for serial device access.

## Extending Tests

Add new tests to `tests/run_tests.sh`:

```bash
run_test "My New Test" "my_command | grep -q 'expected'"
```

## License

Same as CyberD project (MIT)
