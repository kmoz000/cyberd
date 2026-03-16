#!/bin/bash
# E2E Test Entrypoint - Sets up mock environment and runs tests

set -e

echo "============================================"
echo "CyberD E2E Test Environment"
echo "============================================"

# Start mock serial device server in background
echo "🔧 Setting up mock serial devices..."

# Create pseudo terminal pairs using socat
# ttyOUT -> TCP:12345 (secondary AT port)
# ttyOUT2 -> TCP:12346 (primary AT port)

# Create PTY and link to predictable names
socat -d -d PTY,link=/dev/ttyOUT,raw,echo=0 TCP-LISTEN:12345,reuseaddr,fork &
SOCAT_PID1=$!
sleep 1

socat -d -d PTY,link=/dev/ttyOUT2,raw,echo=0 TCP-LISTEN:12346,reuseaddr,fork &
SOCAT_PID2=$!
sleep 1

# Create smd7 and smd11 symlinks for compatibility
ln -sf /dev/ttyOUT /dev/smd7 2>/dev/null || true
ln -sf /dev/ttyOUT2 /dev/smd11 2>/dev/null || true

echo "✅ Mock serial devices created:"
echo "  /dev/ttyOUT (smd7)  -> TCP:12345"
echo "  /dev/ttyOUT2 (smd11) -> TCP:12346"
echo ""

# Function to cleanup on exit
cleanup() {
    echo ""
    echo "🧹 Cleaning up..."
    kill $SOCAT_PID1 $SOCAT_PID2 2>/dev/null || true
    rm -f /dev/ttyOUT /dev/ttyOUT2 /dev/smd7 /dev/smd11
}
trap cleanup EXIT

# Run mock modem server in background
echo "📡 Starting mock modem server..."
python3 /usrdata/cyberd/fixtures/mock_modem.py &
MOCK_PID=$!
sleep 2

# Check command
if [ "$1" = "shell" ]; then
    echo "🐚 Dropping to shell..."
    /bin/bash
elif [ "$1" = "test" ]; then
    echo "🧪 Running E2E tests..."
    echo "============================================"
    bash /usrdata/cyberd/tests/run_tests.sh
    TEST_EXIT=$?
    
    if [ $TEST_EXIT -eq 0 ]; then
        echo ""
        echo "✅ All tests passed!"
        exit 0
    else
        echo ""
        echo "❌ Tests failed!"
        exit 1
    fi
else
    exec "$@"
fi
