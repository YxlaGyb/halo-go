.PHONY: all build run test clean wire dev fmt lint help

APP_NAME = halo-go
MAIN_FILE = cmd/server/main.go
TANTIVY_LIB = /tmp/tantivy-lib

all: wire build

wire:
	wire gen ./internal/di

build:
	CGO_LDFLAGS="-L$(TANTIVY_LIB)" go build -o bin/$(APP_NAME) $(MAIN_FILE)

run: build
	./bin/$(APP_NAME)

dev: build
	rm -f data/.tantivy-writer.lock
	./bin/$(APP_NAME)

test:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

fmt:
	go fmt ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/
	rm -f coverage.out
	rm -f data/.tantivy-writer.lock

help:
	@echo "Available commands:"
	@echo "  make build  - Build the application"
	@echo "  make run    - Build and run the application"
	@echo "  make dev    - Build and run (clean tantivy lock)"
	@echo "  make test   - Run tests"
	@echo "  make fmt    - Format code"
	@echo "  make lint   - Run linter"
	@echo "  make clean  - Clean build artifacts"
	@echo "  make wire   - Generate wire dependencies"
