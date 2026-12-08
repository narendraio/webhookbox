# Common development tasks. Run `make help` for a list.
.PHONY: help up down logs build cli test test-go test-integration lint

TEST_DATABASE_URL ?= postgres://localhost:5432/webhookbox_test?sslmode=disable

help: ## Show this help
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-18s %s\n", $$1, $$2}'

up: ## Build and start the full stack
	docker compose up -d --build

down: ## Stop the stack (data volumes are kept)
	docker compose down

logs: ## Follow logs from all services
	docker compose logs -f

build: ## Build Go binaries and the dashboard
	cd backend && go build -o bin/ ./cmd/...
	cd dashboard && npm run build

cli: ## Build the webhookbox CLI into backend/bin/
	cd backend && go build -o bin/webhookbox ./cmd/webhookbox

test: test-go lint ## Run unit tests and linters

test-go: ## Go unit tests (integration tests skip without TEST_DATABASE_URL)
	cd backend && go test ./...

test-integration: ## Go tests including Postgres integration tests (DESTROYS data in TEST_DATABASE_URL)
	cd backend && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -p 1 ./...

lint: ## go vet, eslint and TypeScript checks
	cd backend && go vet ./...
	cd dashboard && npm run lint && npx tsc --noEmit
