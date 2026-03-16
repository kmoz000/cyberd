# CyberD Root Makefile
# Delegates to e2e/Makefile for testing

.PHONY: all build test clean e2e e2e-shell e2e-clean ci-test

# Default: build and test
all: build test

# Build the binary
build:
	@echo "🔨 Building CyberD..."
	@./build.sh

# Run E2E tests
test: e2e

e2e:
	@echo "🧪 Running E2E tests..."
	@cd e2e && make test

# CI/CD test target
ci-test:
	@echo "🔧 Running CI tests..."
	@cd e2e && make ci-test

# Interactive E2E shell
e2e-shell:
	@cd e2e && make shell

# Clean everything
clean:
	@echo "🧹 Cleaning..."
	@rm -rf build/
	@cd e2e && make clean

# Quick build only
quick:
	@./build.sh

# Install locally (for testing on build machine)
install:
	@./build.sh
	@echo "📦 Binary at: build/cyberd-armhf"

# Show help
help:
	@echo "CyberD Makefile Targets:"
	@echo ""
	@echo "  make build      - Build the binary"
	@echo "  make test       - Run E2E tests"
	@echo "  make ci-test    - Run CI/CD tests"
	@echo "  make e2e-shell  - Interactive test shell"
	@echo "  make clean      - Clean all build artifacts"
	@echo "  make all        - Build and test"
	@echo ""
