.PHONY: build run test clean proto help

# Build all services
build:
	go build -o bin/user-service ./services/user-service/cmd
	go build -o bin/order-service ./services/order-service/cmd
	go build -o bin/payment-service ./services/payment-service/cmd

# Run with docker-compose
run:
	docker-compose up --build

# Run services locally (for development)
run-local:
	go run ./services/user-service/cmd &
	go run ./services/order-service/cmd &
	go run ./services/payment-service/cmd &

# Generate protobuf code
proto:
	./scripts/generate-proto.sh

# Run tests
test:
	go test ./...

# Run integration tests
test-integration:
	go test ./tests/integration/...

# Clean build artifacts
clean:
	rm -rf bin/
	docker-compose down --volumes

# Install dependencies
deps:
	go mod tidy
	go mod download

# Help
help:
	@echo "Available commands:"
	@echo "  build           - Build all services"
	@echo "  run             - Run with docker-compose"
	@echo "  run-local       - Run services locally"
	@echo "  proto           - Generate protobuf code"
	@echo "  test            - Run unit tests"
	@echo "  test-integration - Run integration tests"
	@echo "  clean           - Clean build artifacts"
	@echo "  deps            - Install dependencies"
