.PHONY: run build clean test jwk env list

# Default target
run:
	go run .

# Build the binary
build:
	go build -o oidc-provider .

# Show JWK public key
jwk:
	go run . -jwk

# Show environment configuration
env:
	go run . -env

# List S3 bucket contents
list:
	go run . -list

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f oidc-provider

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Run with sample environment
run-sample:
	@echo "Loading sample environment..."
	@set -a && source .envrc.sample && set +a && go run .