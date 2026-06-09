.PHONY: all dev build clean install test lint fmt backend frontend deps-go deps-node

BACKEND_DIR := apps/backend
FRONTEND_DIR := apps/frontend
BINARY_NAME := android-lab-server
DATA_DIR := data

all: build

# ─── Development ────────────────────────────────────────────────────────────

dev: deps-go
	@echo "Starting Android Lab..."
	@mkdir -p $(DATA_DIR)/uploads $(DATA_DIR)/screenshots $(DATA_DIR)/recordings
	@npx concurrently \
		--names "backend,frontend" \
		--prefix-colors "cyan,magenta" \
		"make dev-backend" \
		"make dev-frontend"

dev-backend:
	@if command -v air > /dev/null 2>&1; then \
		cd $(BACKEND_DIR) && air -c .air.toml; \
	else \
		echo "air not found — running without hot reload (install: go install github.com/air-verse/air@latest)"; \
		cd $(BACKEND_DIR) && go run ./cmd/server; \
	fi

dev-frontend:
	@npm run dev --workspace=$(FRONTEND_DIR)

# ─── Build ──────────────────────────────────────────────────────────────────

build: build-backend build-frontend

build-backend:
	@echo "Building backend..."
	@cd $(BACKEND_DIR) && CGO_ENABLED=1 go build -ldflags="-s -w" -o bin/$(BINARY_NAME) ./cmd/server

build-frontend:
	@echo "Building frontend..."
	@npm run build --workspace=$(FRONTEND_DIR)

# ─── Run (production) ───────────────────────────────────────────────────────

run: build
	@mkdir -p $(DATA_DIR)/uploads $(DATA_DIR)/screenshots $(DATA_DIR)/recordings
	@./$(BACKEND_DIR)/bin/$(BINARY_NAME)

# ─── Dependencies ───────────────────────────────────────────────────────────

install: deps-go deps-node

deps-go:
	@echo "Installing Go dependencies..."
	@cd $(BACKEND_DIR) && go mod download && go mod tidy

deps-node:
	@echo "Installing Node dependencies..."
	@npm install

# ─── Testing ────────────────────────────────────────────────────────────────

test: test-backend

test-backend:
	@echo "Running backend tests..."
	@cd $(BACKEND_DIR) && go test ./... -v -race -coverprofile=coverage.out
	@cd $(BACKEND_DIR) && go tool cover -html=coverage.out -o coverage.html

test-coverage:
	@cd $(BACKEND_DIR) && go tool cover -func=coverage.out

# ─── Quality ────────────────────────────────────────────────────────────────

lint: lint-backend lint-frontend

lint-backend:
	@cd $(BACKEND_DIR) && golangci-lint run ./...

lint-frontend:
	@npm run lint --workspace=$(FRONTEND_DIR)

fmt:
	@cd $(BACKEND_DIR) && gofmt -w .
	@cd $(BACKEND_DIR) && goimports -w .

type-check:
	@npm run type-check --workspace=$(FRONTEND_DIR)

# ─── Database ───────────────────────────────────────────────────────────────

db-reset:
	@echo "Resetting database..."
	@rm -f $(DATA_DIR)/android-lab.db
	@echo "Database reset. Restart the server to recreate."

# ─── Docker ─────────────────────────────────────────────────────────────────

docker-build:
	@docker-compose -f docker/docker-compose.yml build

docker-up:
	@docker-compose -f docker/docker-compose.yml up -d

docker-down:
	@docker-compose -f docker/docker-compose.yml down

# ─── Tools ──────────────────────────────────────────────────────────────────

install-tools:
	@echo "Installing development tools..."
	@go install github.com/air-verse/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "Tools installed."

# ─── Clean ──────────────────────────────────────────────────────────────────

clean:
	@rm -rf $(BACKEND_DIR)/bin $(BACKEND_DIR)/tmp $(BACKEND_DIR)/coverage.*
	@rm -rf $(FRONTEND_DIR)/.next $(FRONTEND_DIR)/out
	@rm -rf node_modules
	@echo "Cleaned."

# ─── Info ───────────────────────────────────────────────────────────────────

check-android-sdk:
	@echo "Checking Android SDK tools..."
	@which adb && adb version || echo "❌ adb not found"
	@which emulator && emulator -version 2>&1 | head -1 || echo "❌ emulator not found"
	@which avdmanager && avdmanager --version 2>&1 | head -1 || echo "❌ avdmanager not found"
	@which sdkmanager && sdkmanager --version 2>&1 | head -1 || echo "❌ sdkmanager not found"

help:
	@echo "Android Lab - Local Android Emulator Platform"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  dev            Start development servers (backend + frontend)"
	@echo "  build          Build production binaries"
	@echo "  install        Install all dependencies"
	@echo "  test           Run all tests"
	@echo "  lint           Run linters"
	@echo "  fmt            Format code"
	@echo "  clean          Remove build artifacts"
	@echo "  install-tools  Install development tools (air, golangci-lint)"
	@echo "  check-android-sdk  Verify Android SDK tools are available"
	@echo "  db-reset       Reset the SQLite database"
