.PHONY: help setup dev dev-backend dev-frontend build build-frontend sync-frontend build-backend build-linux lint lint-backend lint-frontend fmt test test-backend test-frontend clean

BINARY_NAME := cloudfolio
RELEASE_NAME := local
BIN_DIR := bin
BACKEND_DIR := backend
FRONTEND_DIR := frontend
EMBED_DIST_DIR := $(BACKEND_DIR)/internal/web/dist

help: ## Show available make targets
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  %-16s %s\n", $$1, $$2 } END { printf "\n" }' $(MAKEFILE_LIST)

setup: ## Install frontend and backend dependencies
	cd $(FRONTEND_DIR) && npm ci
	cd $(BACKEND_DIR) && go mod download

dev: ## Run Go backend and Vite frontend concurrently for local development
	@echo "Starting CloudFolio backend (:8080) and frontend (:5173)..."
	@trap 'kill 0' INT TERM EXIT; \
	(cd $(BACKEND_DIR) && go run ./cmd/server) & \
	(cd $(FRONTEND_DIR) && npm run dev) & \
	wait

dev-backend: ## Run only the Go HTTP server locally
	cd $(BACKEND_DIR) && go run ./cmd/server

dev-frontend: ## Run only the Vite dev server locally
	cd $(FRONTEND_DIR) && npm run dev

build-frontend: ## Compile the React + TypeScript frontend
	cd $(FRONTEND_DIR) && npm run build

sync-frontend: ## Copy compiled frontend assets into the Go embed directory
	@find $(EMBED_DIST_DIR) -mindepth 1 ! -name '.gitkeep' -delete
	@cp -R $(FRONTEND_DIR)/dist/. $(EMBED_DIST_DIR)/

build-backend: ## Build the Go server binary (with any synced frontend assets embedded)
	@mkdir -p $(BIN_DIR)
	cd $(BACKEND_DIR) && go build -o ../$(BIN_DIR)/$(BINARY_NAME) ./cmd/server

build: build-frontend sync-frontend build-backend ## Build full production binary with embedded React assets

build-linux: build-frontend sync-frontend ## Cross-compile Linux amd64 binary for AWS EC2 t3.micro
	@mkdir -p $(BIN_DIR)
	cd $(BACKEND_DIR) && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X github.com/jaedentyy/cloudfolio/backend/internal/server.release=$(RELEASE_NAME)" -o ../$(BIN_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/server

lint: lint-backend lint-frontend ## Run all backend and frontend linters and checks

lint-backend: ## Run Go formatting check, go vet, and golangci-lint
	@echo "Checking Go formatting..."
	@unformatted=$$(cd $(BACKEND_DIR) && gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	cd $(BACKEND_DIR) && go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && golangci-lint run ./...; \
	else \
		echo "Warning: golangci-lint is not installed; skipping golangci-lint check."; \
	fi

lint-frontend: ## Run Prettier check, ESLint, and TypeScript typecheck
	cd $(FRONTEND_DIR) && npm run format:check
	cd $(FRONTEND_DIR) && npm run lint
	cd $(FRONTEND_DIR) && npm run typecheck

fmt: ## Format Go and frontend source files
	cd $(BACKEND_DIR) && gofmt -w .
	cd $(FRONTEND_DIR) && npm run format

test: test-backend test-frontend ## Run all backend and frontend unit tests

test-backend: ## Run Go unit tests with race detector
	cd $(BACKEND_DIR) && go test -race -v ./...

test-frontend: ## Run frontend Vitest unit tests
	cd $(FRONTEND_DIR) && npm run test

clean: ## Remove generated build artifacts and synced embedded assets
	rm -rf $(BIN_DIR) $(FRONTEND_DIR)/dist
	@find $(EMBED_DIST_DIR) -mindepth 1 ! -name '.gitkeep' -delete
