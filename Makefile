# goose and the API both read their settings from .env. See .env.example.

# Not ./..., which also matches Go files inside ui/node_modules
GO_PACKAGES := ./cmd/... ./internal/...

SEED := goose -dir ./sql/seeds -no-versioning

.DEFAULT_GOAL := help

.PHONY: help
help: ## List the commands
	@awk 'BEGIN { FS = ":.*## " } \
		/^##@ / { printf "\n%s\n", substr($$0, 5) } \
		/^[a-z0-9-]+:.*## / { printf "  %-18s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

##@ Setup

.PHONY: tools
tools: ## Install goose and sqlc (the dev container already has them)
	go install github.com/pressly/goose/v3/cmd/goose@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

.PHONY: install
install: ## Install Go and UI dependencies
	go mod download
	cd ui && bun install

##@ API

.PHONY: run
run: ## Start the API on port 8080
	go run ./cmd/api

.PHONY: build
build: ## Build the API binary to ./api
	go build ./cmd/api

.PHONY: test
test: ## Run the Go tests
	go test $(GO_PACKAGES)

.PHONY: vet
vet: ## Check the Go code for mistakes
	go vet $(GO_PACKAGES)

.PHONY: fmt
fmt: ## Format the Go code
	go fmt $(GO_PACKAGES)

##@ Database

.PHONY: migrate
migrate: ## Apply all pending migrations
	goose up

.PHONY: migrate-down
migrate-down: ## Roll back the last migration
	goose down

.PHONY: migrate-status
migrate-status: ## Show which migrations have been applied
	goose status

.PHONY: migration
migration: ## Create a migration: make migration name=add_rooms
	$(if $(name),,$(error name is required, e.g. make migration name=add_rooms))
	goose -s create $(name) sql

.PHONY: seed
seed: ## Reset the database to fresh seed data (development only)
	$(SEED) redo

.PHONY: seed-clear
seed-clear: ## Clear the seed data; run before migrate-down
	$(SEED) down

.PHONY: generate
generate: ## Regenerate the sqlc code
	sqlc generate

##@ UI

.PHONY: ui-dev
ui-dev: ## Start the UI dev server on port 5173
	cd ui && bun run dev --host

.PHONY: ui-build
ui-build: ## Type-check and build the UI
	cd ui && bun run build

.PHONY: ui-preview
ui-preview: ## Serve the built UI on port 4173
	cd ui && bun run preview

.PHONY: ui-type-check
ui-type-check: ## Type-check the UI
	cd ui && bun run type-check

.PHONY: ui-test
ui-test: ## Run the UI unit tests once
	cd ui && bun run test:unit --run $(ARGS)

.PHONY: ui-test-watch
ui-test-watch: ## Rerun the UI unit tests on every change
	cd ui && bun run test:unit $(ARGS)

.PHONY: ui-e2e-install
ui-e2e-install: ## Install the browsers for the end-to-end tests
	cd ui && bunx playwright install

.PHONY: ui-e2e
ui-e2e: ## Run the end-to-end tests: make ui-e2e ARGS=--project=chromium
	cd ui && bun run test:e2e $(ARGS)

.PHONY: ui-lint
ui-lint: ## Lint the UI and fix what it can
	cd ui && bun run lint

.PHONY: ui-format
ui-format: ## Format the UI code
	cd ui && bun run format
