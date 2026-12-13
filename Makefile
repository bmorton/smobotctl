# Setting SHELL to bash allows bash commands to be executed by recipes.
# Options are set to exit when a recipe line exits non-zero or a piped command fails.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS = -X main.version=$(VERSION) -X main.commit=$(COMMIT)

.PHONY: all
all: build

##@ General

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: test
test: fmt vet ## Run tests.
	go test ./... -race -coverprofile cover.out

.PHONY: lint
lint: golangci-lint ## Run golangci-lint linter
	"$(GOLANGCI_LINT)" run

.PHONY: lint-fix
lint-fix: golangci-lint ## Run golangci-lint linter and perform fixes
	"$(GOLANGCI_LINT)" run --fix

.PHONY: lint-config
lint-config: golangci-lint ## Verify golangci-lint linter configuration
	"$(GOLANGCI_LINT)" config verify

.PHONY: docs
docs: ## Regenerate the command reference (docs/reference.md and the website's copy) from the CLI definition.
	go run ./cmd/smobotctl docs > docs/reference.md
	hack/site-reference.sh docs/reference.md > site/content/docs/reference.md

HUGO ?= hugo

.PHONY: site
site: ## Build the website into site/public (requires Hugo extended).
	sh -n site/static/install.sh
	cp llms.txt site/static/llms.txt
	cd site && "$(HUGO)" --minify

.PHONY: site-serve
site-serve: ## Serve the website locally with live reload (requires Hugo extended).
	cp llms.txt site/static/llms.txt
	cd site && "$(HUGO)" server

##@ Build

.PHONY: build
build: fmt vet ## Build the smobotctl binary into bin/.
	go build -ldflags "$(LDFLAGS)" -o bin/smobotctl ./cmd/smobotctl

.PHONY: install
install: ## Install smobotctl into GOBIN.
	go install -ldflags "$(LDFLAGS)" ./cmd/smobotctl

.PHONY: snapshot
snapshot: ## Build a local GoReleaser snapshot (requires goreleaser).
	goreleaser release --snapshot --clean --skip=sign,sbom

##@ Dependencies

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p "$(LOCALBIN)"

GOLANGCI_LINT = $(LOCALBIN)/golangci-lint

.PHONY: install-tools
install-tools: golangci-lint ## Install pinned dev tooling into bin/.

.PHONY: golangci-lint
golangci-lint: $(GOLANGCI_LINT) ## Build golangci-lint locally if necessary.
$(GOLANGCI_LINT): hack/tools/golangci-lint/go.mod hack/tools/golangci-lint/go.sum | $(LOCALBIN)
	$(call go-build-tool,golangci-lint,github.com/golangci/golangci-lint/v2/cmd/golangci-lint)

# go-build-tool builds a dev tool from the Go module that pins it
# (hack/tools/<tool>/go.mod, bumped by Dependabot).
# $1 - tool name (directory under hack/tools and binary name)
# $2 - package to build
define go-build-tool
@echo "Building $(1) (pinned in hack/tools/$(1)/go.mod)"
@cd "hack/tools/$(1)" && GOTOOLCHAIN=auto go build -o "$(LOCALBIN)/$(1).tmp" $(2)
@mv -f "$(LOCALBIN)/$(1).tmp" "$(LOCALBIN)/$(1)"
endef
