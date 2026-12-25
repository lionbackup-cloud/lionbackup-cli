ROOT_DIR              ?= $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
SCRIPTS_BASE          ?= $(ROOT_DIR)scripts
GOLANG_CI_YAML_PATH   ?= $(ROOT_DIR)golang-ci.yaml
GOLANG_CI_ARGS        ?= --allow-parallel-runners --config=$(GOLANG_CI_YAML_PATH)
VERSION               ?= $(shell cat $(ROOT_DIR)VERSION)

# Build
build:
	@CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=$(VERSION)" -o ./bin/lionbackup-cli

fmt:
	@gofmt -s -w .

# Lint
lint-golangci-lint:
	@echo ">> Linting with golangci-lint"
	@golangci-lint run $(GOLANG_CI_ARGS)

lint: lint-golangci-lint

# Test: the tests write configuration profiles, so they get a home of their own
test:
	@echo ">> Running tests for the CLI application"
	@home=$$(mktemp -d) && HOME=$$home XDG_CONFIG_HOME=$$home/.config go test ./... -count=1 -coverprofile=coverage.out; status=$$?; rm -rf $$home; exit $$status

# Test coverage
coverage: test
	@go tool cover -html=coverage.out -o coverage.html

# Generate docs
generate-docs:
	@echo ">> Generating docs..."
	@cd $(ROOT_DIR) && go run ./scripts/generate.go

check-docs:
	@$(SCRIPTS_BASE)/check-docs.sh

.PHONY: build fmt lint-golangci-lint lint test coverage generate-docs check-docs
