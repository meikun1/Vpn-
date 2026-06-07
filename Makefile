.DEFAULT_GOAL := help
DB_URL ?= postgres://aurora:aurora@localhost:5432/aurora?sslmode=disable

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: deps
deps: ## Download Go module dependencies
	cd backend && go mod tidy

.PHONY: build
build: ## Build the API and node-agent binaries
	cd backend && go build -o bin/api ./cmd/api && go build -o bin/node-agent ./cmd/node-agent

.PHONY: run
run: ## Run the API server locally (needs DATABASE_URL/REDIS_URL)
	cd backend && go run ./cmd/api

.PHONY: test
test: ## Run unit tests
	cd backend && go test ./...

.PHONY: vet
vet: ## Run go vet
	cd backend && go vet ./...

.PHONY: up
up: ## Start the full dev stack (db + redis + api)
	docker compose up -d --build

.PHONY: down
down: ## Stop the dev stack
	docker compose down

.PHONY: migrate
migrate: ## Apply database migrations (uses the api binary's migrate subcommand)
	cd backend && go run ./cmd/api migrate up

.PHONY: seed
seed: ## Insert demo plans + a demo VPN server
	cd backend && go run ./cmd/api seed

.PHONY: logs
logs: ## Tail api logs from docker-compose
	docker compose logs -f api
