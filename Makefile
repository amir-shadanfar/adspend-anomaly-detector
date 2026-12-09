BIN_DIR := bin

.DEFAULT_GOAL := help

.PHONY: help build test lint fmt check run-detector run-mockplatform clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-18s %s\n", $$1, $$2}'

build: ## Build all commands into bin/
	go build -o $(BIN_DIR)/ ./cmd/...

test: ## Run tests with the race detector
	go test -race ./...

lint: ## Run linters and check formatting
	golangci-lint run

fmt: ## Format the code
	golangci-lint fmt

check: lint test build ## Run lint, tests and build

run-detector: ## Run the detector
	go run ./cmd/detector

run-mockplatform: ## Run the mock ad platform server (ARGS="-rate-limit=0.2")
	go run ./cmd/mockplatform $(ARGS)

clean: ## Remove build output
	rm -rf $(BIN_DIR)
