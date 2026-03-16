# CyberD E2E Testing Makefile

.PHONY: all build test clean shell report

# Default target
all: build test

# Build the binary for testing
build:
	@echo "🔨 Building CyberD binary..."
	cd .. && ./build.sh
	@echo "✅ Build complete"

# Build Docker test image
docker-build:
	@echo "🐳 Building Docker test image..."
	docker-compose -f docker-compose.yml build
	@echo "✅ Docker image built"

# Run E2E tests
test: build docker-build
	@echo "🧪 Running E2E tests..."
	docker-compose -f docker-compose.yml run --rm cyberd-test
	@echo "✅ Tests complete"

# Run tests with verbose output
test-verbose: build docker-build
	@echo "🧪 Running E2E tests (verbose)..."
	docker-compose -f docker-compose.yml run --rm cyberd-test bash -c "bash /usrdata/cyberd/tests/run_tests.sh -v"

# Drop into test shell for debugging
shell: build docker-build
	@echo "🐚 Starting test shell..."
	docker-compose -f docker-compose.yml run --rm cyberd-test shell

# Run specific test
test-specific: build docker-build
	@echo "🧪 Running specific test: $(TEST)"
	docker-compose -f docker-compose.yml run --rm cyberd-test bash -c "$(TEST)"

# Generate test report
report:
	@echo "📊 Generating test report..."
	@mkdir -p results
	@docker-compose -f docker-compose.yml logs cyberd-test > results/test.log 2>&1 || true
	@echo "Report saved to results/test.log"

# Clean up
clean:
	@echo "🧹 Cleaning up..."
	docker-compose -f docker-compose.yml down -v --remove-orphans 2>/dev/null || true
	docker rmi cyberd-e2e 2>/dev/null || true
	rm -rf results/
	@echo "✅ Cleanup complete"

# Quick test (without rebuilding)
test-quick:
	@echo "🧪 Running quick tests..."
	docker-compose -f docker-compose.yml run --rm cyberd-test

# CI/CD test target (non-interactive)
ci-test: build
	@echo "🔧 CI/CD test mode..."
	docker-compose -f docker-compose.yml run --rm cyberd-test bash -c "bash /usrdata/cyberd/tests/run_tests.sh"
