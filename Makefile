.PHONY: run run-dev run-prod build test tidy sqlc migrate-up migrate-down up down fmt vet

# --- Local run ---------------------------------------------------------------
run: run-dev       ## Run the API locally (alias for run-dev)

run-dev:           ## Run the API with dev env (internal/config/dev/.env)
	APP_ENV=local go run ./cmd/api

run-prod:          ## Run the API with prod env (internal/config/prod/.env)
	APP_ENV=production go run ./cmd/api

build:             ## Build the API binary
	go build -o bin/api ./cmd/api

test:              ## Run tests
	go test ./...

tidy:              ## Sync go.mod/go.sum
	go mod tidy

fmt:               ## Format code
	go fmt ./...

vet:               ## Static checks
	go vet ./...

# --- Code generation ---------------------------------------------------------
sqlc:              ## Generate type-safe query code (requires sqlc installed)
	sqlc generate

# --- Migrations (requires golang-migrate) ------------------------------------
DATABASE_URL ?= postgres://kinderos:kinderos@localhost:5432/kinderos?sslmode=disable

migrate-up:        ## Apply all up migrations
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:      ## Roll back the last migration
	migrate -path migrations -database "$(DATABASE_URL)" down 1

# --- Docker Compose ----------------------------------------------------------
up:                ## Start local stack (postgres, redis, api)
	docker compose up --build

down:              ## Stop local stack
	docker compose down
