# ============================================================
# Makefile — Redis-Golang REST API
# ============================================================

APP_NAME  := redis-golang
MAIN_PKG  := ./cmd/server
BUILD_DIR := bin
BINARY    := $(BUILD_DIR)/$(APP_NAME)

.PHONY: all run build test lint clean tidy env

all: build

## run: Start the server (requires a running Redis instance)
run:
	go run $(MAIN_PKG)/main.go

## build: Compile a production binary into ./bin/
build:
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BINARY) $(MAIN_PKG)/main.go
	@echo "Binary written to $(BINARY)"

## test: Run the full test suite
test:
	go test ./... -v -race -count=1

## lint: Run staticcheck (install with: go install honnef.co/go/tools/cmd/staticcheck@latest)
lint:
	staticcheck ./...

## tidy: Tidy and vendor Go modules
tidy:
	go mod tidy

## clean: Remove build artefacts
clean:
	rm -rf $(BUILD_DIR)

## env: Copy .env.example to .env if not present
env:
	@if [ ! -f .env ]; then cp .env.example .env && echo ".env created"; else echo ".env already exists"; fi
