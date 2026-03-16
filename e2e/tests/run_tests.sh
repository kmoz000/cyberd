#!/bin/bash
# CyberD E2E Test Runner
# Runs all test suites

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FAILED=0
TOTAL=0

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

info() { echo -e "${YELLOW}[TEST]${NC} $1"; }
pass() { echo -e "${GREEN}[PASS]${NC} $1"; }
fail() { echo -e "${RED}[FAIL]${NC} $1"; }

# Test result tracking
run_test() {
    local name="$1"
    local cmd="$2"
    
    TOTAL=$((TOTAL + 1))
    info "Running: $name"
    
    if eval "$cmd" > /tmp/test_output_${TOTAL}.log 2>&1; then
        pass "$name"
        return 0
    else
        fail "$name"
        cat /tmp/test_output_${TOTAL}.log
        FAILED=$((FAILED + 1))
        return 1
    fi
}

echo "============================================"
echo "CyberD E2E Test Suite"
echo "============================================"
echo ""

# Wait for mock modem to be ready
info "Waiting for mock modem..."
sleep 2

# ============================================
# TEST SUITE 1: Binary Validation
# ============================================
echo ""
echo "📦 TEST SUITE 1: Binary Validation"
echo "--------------------------------------------"

run_test "Binary exists and is executable" "test -x /usrdata/cyberd/cyberd"
run_test "Binary can show version" "/usrdata/cyberd/cyberd version"
run_test "Binary can show help" "/usrdata/cyberd/cyberd help"

# ============================================
# TEST SUITE 2: Daemon Service Tests
# ============================================
echo ""
echo "🔧 TEST SUITE 2: Daemon Service"
echo "--------------------------------------------"

run_test "Daemon service can be installed" "/usrdata/cyberd/cyberd daemon install"
run_test "Daemon can be started" "/usrdata/cyberd/cyberd daemon start"

# Wait for daemon to start
sleep 2

run_test "Socket file created" "test -S /tmp/cyberd.sock"
run_test "Daemon process running" "pgrep -f 'cyberd run-daemon'"

# ============================================
# TEST SUITE 3: AT Command Tests
# ============================================
echo ""
echo "📡 TEST SUITE 3: AT Commands"
echo "--------------------------------------------"

run_test "AT command - Basic (AT)" "/usrdata/cyberd/cyberd at 'AT' | grep -q 'OK'"
run_test "AT command - Signal (AT+CSQ)" "/usrdata/cyberd/cyberd at 'AT+CSQ' | grep -q '+CSQ:'"
run_test "AT command - Temperature (AT+QTEMP)" "/usrdata/cyberd/cyberd at 'AT+QTEMP' | grep -q '+QTEMP:'"
run_test "AT command - Modem Info (ATI)" "/usrdata/cyberd/cyberd at 'ATI' | grep -q 'Quectel'"
run_test "AT command - Cell Info (AT+QENG)" "/usrdata/cyberd/cyberd at 'AT+QENG=\"servingcell\"' | grep -q '+QENG:'"

# ============================================
# TEST SUITE 4: Web Panel Tests
# ============================================
echo ""
echo "🌐 TEST SUITE 4: Web Panel"
echo "--------------------------------------------"

# Start web panel in background
/usrdata/cyberd/cyberd web start &
WEB_PID=$!
sleep 2

run_test "Web server responds on :8080" "curl -s http://localhost:8080 | grep -q 'CyberAntennas'"
run_test "API /api/status responds" "curl -s http://localhost:8080/api/status | grep -q 'Dashboard'"
run_test "API /api/signal responds" "curl -s http://localhost:8080/api/signal | grep -q 'raw'"
run_test "API /api/cell/info responds" "curl -s http://localhost:8080/api/cell/info | grep -q 'cell'"

kill $WEB_PID 2>/dev/null || true

# ============================================
# TEST SUITE 5: Status Command
# ============================================
echo ""
echo "📊 TEST SUITE 5: Status Command"
echo "--------------------------------------------"

run_test "Status command works" "/usrdata/cyberd/cyberd status 2>&1 | grep -q 'AT+'"

# ============================================
# TEST SUITE 6: Service Management
# ============================================
echo ""
echo "🔄 TEST SUITE 6: Service Management"
echo "--------------------------------------------"

run_test "Daemon can be restarted" "/usrdata/cyberd/cyberd daemon restart"
sleep 2
run_test "Daemon still running after restart" "pgrep -f 'cyberd run-daemon'"
run_test "Daemon can be stopped" "/usrdata/cyberd/cyberd daemon stop"
run_test "Daemon process stopped" "! pgrep -f 'cyberd run-daemon'"

# ============================================
# Summary
# ============================================
echo ""
echo "============================================"
if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}✅ All ${TOTAL} tests passed!${NC}"
    echo "============================================"
    exit 0
else
    echo -e "${RED}❌ ${FAILED}/${TOTAL} tests failed!${NC}"
    echo "============================================"
    exit 1
fi
