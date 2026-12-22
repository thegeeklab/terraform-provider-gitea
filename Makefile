# renovate: datasource=github-releases depName=mvdan/gofumpt
GOFUMPT_PACKAGE_VERSION := v0.12.0
# renovate: datasource=github-releases depName=golangci/golangci-lint
GOLANGCI_LINT_PACKAGE_VERSION := v2.16.0
# renovate: datasource=github-releases depName=goreleaser/goreleaser
GORELEASER_PACKAGE_VERSION := v2.20.6

EXECUTABLE := terraform-provider-gitea

DIST := dist
DIST_DIRS := $(DIST)

GO ?= go
CWD ?= $(shell pwd)
PACKAGES ?= $(shell go list ./...)
SOURCES ?= $(shell find . -name "*.go" -type f)

GOFUMPT_PACKAGE ?= mvdan.cc/gofumpt@$(GOFUMPT_PACKAGE_VERSION)
GOTESTSUM_PACKAGE ?= gotest.tools/gotestsum@latest
GORELEASER_PACKAGE ?= github.com/goreleaser/goreleaser/v2@$(GORELEASER_PACKAGE_VERSION)

TARGETOS ?= linux
TARGETARCH ?= amd64
ifneq ("$(TARGETVARIANT)","")
GOARM ?= $(subst v,,$(TARGETVARIANT))
endif
TAGS ?= netgo

GENERATE ?= ./...

ifndef VERSION
	ifneq ($(CI_COMMIT_TAG),)
		VERSION ?= $(subst v,,$(CI_COMMIT_TAG))
	else
		VERSION ?= $(shell git rev-parse --short HEAD)
	endif
endif

ifndef DATE
	DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%S%z")
endif

LDFLAGS += -s -w -X "main.version=$(VERSION)"

.PHONY: all
all: clean build

.PHONY: clean
clean:
	$(GO) clean -i ./...
	rm -rf $(DIST_DIRS)

.PHONY: fmt
fmt:
	$(shell go env GOPATH)/bin/gofumpt -extra -w $(SOURCES)

.PHONY: golangci-lint
golangci-lint:
	$(shell go env GOPATH)/bin/golangci-lint run

.PHONY: lint
lint: golangci-lint

.PHONY: generate
generate:
	$(GO) generate $(GENERATE)

.PHONY: test
test:
	$(shell go env GOPATH)/bin/gotestsum --no-color=false -- -skip '^TestAcc' -coverprofile=coverage.out $(PACKAGES)
	@$(GO) tool cover -html coverage.out -o coverage.html

.PHONY: testacc
testacc:
	TF_ACC=1 $(shell go env GOPATH)/bin/gotestsum --no-color=false -- -run '^TestAcc' $(PACKAGES)

.PHONY: build
build: $(DIST)/$(EXECUTABLE)

$(DIST)/$(EXECUTABLE): $(SOURCES)
	GOOS=$(TARGETOS) GOARCH=$(TARGETARCH) GOARM=$(GOARM) $(GO) build -v -tags '$(TAGS)' -ldflags '-extldflags "-static" $(LDFLAGS)' -o $@ .

$(DIST_DIRS):
	mkdir -p $(DIST_DIRS)

.PHONY: release
release: goreleaser

.PHONY: goreleaser
goreleaser:
	$(GO) run $(GORELEASER_PACKAGE) release --clean --skip=validate

.PHONY: deps
deps:
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(shell go env GOPATH)/bin $(GOLANGCI_LINT_PACKAGE_VERSION)
	$(GO) mod download
	$(GO) install $(GOFUMPT_PACKAGE)
	$(GO) install $(GOTESTSUM_PACKAGE)
	$(GO) install $(GORELEASER_PACKAGE)
