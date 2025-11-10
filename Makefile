.PHONY: generate build run test clean install-tools

install-tools:
	@echo "Installing oapi-codegen..."
	@go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest

generate:
	@echo "Generating types from OpenAPI specification..."
	@go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest -generate types -package api -o api/types.gen.go openapi.yaml
	@echo "Generating Echo server from OpenAPI specification..."
	@go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest -generate echo-server -package api -o api/server.gen.go openapi.yaml

build:
	@echo "Building application..."
	@go build -o bin/server cmd/app/main.go

run: build
	@echo "Running server..."
	@./bin/server

test:
	@echo "Running tests..."
	@go test ./...

test-verbose:
	@echo "Running tests with verbose output..."
	@go test ./... -v

test-coverage:
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	@echo "Cleaning generated files..."
	@rm -rf bin/
	@rm -f api/*.gen.go

