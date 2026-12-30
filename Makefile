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

##@ Release

# GitHub Actions sets this to the tag
VERSION ?= v0.0.0

BUNDLE := dist/stoodio-linux-amd64.tar
TEMPLATE := dist/stoodio-lxc-amd64.tar
LXC_BUILD := docker buildx build . --file deploy/lxc/Dockerfile --platform linux/amd64 --build-arg VERSION=$(VERSION)

.PHONY: lxc
lxc: ## Build the Proxmox container template and its updates to ./dist
	rm -rf dist && mkdir dist
	$(LXC_BUILD) --target bundle --output type=tar,dest=$(BUNDLE)
	$(LXC_BUILD) --target template --output type=tar,dest=$(TEMPLATE)
	gzip $(BUNDLE) $(TEMPLATE)
	cd dist && sha256sum *.tar.gz > SHA256SUMS

.PHONY: lxc-test
lxc-test: ## Start and update the container that lxc built
	./deploy/lxc/smoke-test $(TEMPLATE).gz $(BUNDLE).gz
