# Mini Redis - Distributed Key-Value Store
# Makefile for easy management

.PHONY: build clean test start-cluster stop-cluster test-cluster fault-test help

# Default target
all: build

# Build the application
build:
	@echo "Building Mini Redis..."
	go build -o mini-redis
	@echo "Build complete!"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f mini-redis
	rm -rf data/
	rm -rf logs/
	@echo "Clean complete!"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download
	@echo "Dependencies installed!"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Create necessary directories
setup:
	@echo "Setting up directories..."
	mkdir -p data/node1 data/node2 data/node3 logs
	@echo "Setup complete!"

# Start a 3-node cluster
start-cluster: build setup
	@echo "Starting 3-node cluster..."
	./scripts/start-cluster.sh

# Stop the cluster
stop-cluster:
	@echo "Stopping cluster..."
	./scripts/stop-cluster.sh

# Test the cluster
test-cluster:
	@echo "Testing cluster..."
	./scripts/test-cluster.sh

# Test fault tolerance
fault-test:
	@echo "Testing fault tolerance..."
	./scripts/fault-tolerance-test.sh

# Run a single node (for development)
run-single: build setup
	@echo "Starting single node..."
	./mini-redis \
		--node-id=dev-node \
		--bind=127.0.0.1:8080 \
		--api=127.0.0.1:8081 \
		--bootstrap=true \
		--data-dir=./data/dev-node \
		--log-level=debug

# Show help
help:
	@echo "Mini Redis - Distributed Key-Value Store"
	@echo ""
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  clean          - Clean build artifacts and data"
	@echo "  deps           - Install dependencies"
	@echo "  test           - Run tests"
	@echo "  setup          - Create necessary directories"
	@echo "  start-cluster  - Start a 3-node cluster"
	@echo "  stop-cluster   - Stop the cluster"
	@echo "  test-cluster   - Test cluster functionality"
	@echo "  fault-test     - Test fault tolerance"
	@echo "  run-single     - Run a single node for development"
	@echo "  help           - Show this help message"
	@echo ""
	@echo "Quick start:"
	@echo "  make start-cluster    # Start cluster"
	@echo "  make test-cluster     # Test cluster"
	@echo "  make stop-cluster     # Stop cluster"
