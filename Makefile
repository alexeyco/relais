.DEFAULT_GOAL := help

LUA ?= lua
LUAC ?= luac

.PHONY: help
help: ## Show available targets
	@awk 'BEGIN { FS = "## " } /^[a-zA-Z0-9_-]+:.* ##/ \
	{ sub(/:.*/, "", $$1); printf "  %-16s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.PHONY: build
build: ## Build the Relais executable
	go build -o bin/relais ./cmd/relais

.PHONY: lint
lint: ## Check Go, Lua, and the release installer
	golangci-lint run
	$(LUAC) -p lua/relais.lua tests/test_relais.lua
	sh -n scripts/download-release.sh

.PHONY: test
test: ## Run Go and Rex action tests
	go test -race ./...
	$(LUA) tests/test_relais.lua

.PHONY: generate
generate: ## Regenerate GoMock mocks
	go generate ./...

.PHONY: cover
cover: ## Run Go tests and show statement coverage
	go test -coverprofile=coverage.out $$(go list ./internal/... | awk '!/\/mocks$$/')
	go tool cover -func=coverage.out

.PHONY: format
format: ## Format Go and Markdown files
	golangci-lint fmt
	prettier --write "**/*.md"

.PHONY: format-check
format-check: ## Check Go and Markdown formatting
	golangci-lint fmt --diff
	prettier --check "**/*.md"

.PHONY: check
check: build lint test format-check ## Run all repository checks
