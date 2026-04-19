.PHONY: all build run test clean wire

APP_NAME = halo-go
MAIN_FILE = cmd/server/main.go

all: wire build

wire:
	wire gen ./internal/di

build:
	go build -o bin/$(APP_NAME) $(MAIN_FILE)

run: build
	./bin/$(APP_NAME)

test:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/
	rm -f coverage.out
