# renovate: datasource=github-releases depName=mvdan/gofumpt
GOFUMPT_PACKAGE_VERSION := v0.12.0
# renovate: datasource=github-releases depName=golangci/golangci-lint
GOLANGCI_LINT_PACKAGE_VERSION := v2.16.0
# renovate: datasource=github-releases depName=goreleaser/goreleaser
GORELEASER_PACKAGE_VERSION := v2.20.7
# renovate: datasource=go depName=gotest.tools/gotestsum
GOTESTSUM_PACKAGE_VERSION := v1.13.0

EXECUTABLE := terraform-provider-gitea

DIST := dist
DIST_DIRS := $(DIST)

GO ?= go
CWD ?= $(shell pwd)
PACKAGES ?= $(shell go list ./...)
SOURCES ?= $(shell find . -name "*.go" -type f)

LOCALBIN ?= $(CWD)/bin

GOFUMPT_BIN ?= $(LOCALBIN)/gofumpt
GOLANGCI_LINT_BIN ?= $(LOCALBIN)/golangci-lint
GOTESTSUM_BIN ?= $(LOCALBIN)/gotestsum
GORELEASER_BIN ?= $(LOCALBIN)/goreleaser

GOFUMPT_PACKAGE ?= mvdan.cc/gofumpt
GOLANGCI_LINT_PACKAGE ?= github.com/golangci/golangci-lint/v2/cmd/golangci-lint
GOTESTSUM_PACKAGE ?= gotest.tools/gotestsum
GORELEASER_PACKAGE ?= github.com/goreleaser/goreleaser/v2

define go-install-tool
@[ -f "$(1)-$(3)" ] || { \
set -e; \
package=$(2)@$(3); \
echo "Downloading $${package}"; \
tmpdir=$$(mktemp -d); \
GOBIN=$${tmpdir} $(GO) install $${package}; \
binary_name=$$(basename $(1)); \
mv $${tmpdir}/$${binary_name} $(1)-$(3); \
rm -rf $${tmpdir}; \
}; \
ln -sf $(1)-$(3) $(1)
endef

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
fmt: gofumpt-bin
	$(GOFUMPT_BIN) -extra -w $(SOURCES)

.PHONY: golangci-lint
golangci-lint: golangci-lint-bin
	$(GOLANGCI_LINT_BIN) run

.PHONY: lint
lint: golangci-lint

.PHONY: generate
generate:
	$(GO) generate $(GENERATE)

.PHONY: test
test: gotestsum-bin
	$(GOTESTSUM_BIN) --no-color=false -- -skip '^TestAcc' -coverprofile=coverage.out $(PACKAGES)
	@$(GO) tool cover -html coverage.out -o coverage.html

.PHONY: testacc
testacc: gotestsum-bin
	TF_ACC=1 $(GOTESTSUM_BIN) --no-color=false -- -run '^TestAcc' $(PACKAGES)

.PHONY: build
build: $(DIST)/$(EXECUTABLE)

$(DIST)/$(EXECUTABLE): $(SOURCES)
	GOOS=$(TARGETOS) GOARCH=$(TARGETARCH) GOARM=$(GOARM) $(GO) build -v -tags '$(TAGS)' -ldflags '-extldflags "-static" $(LDFLAGS)' -o $@ .

$(DIST_DIRS):
	mkdir -p $(DIST_DIRS)

.PHONY: release
release: goreleaser

.PHONY: goreleaser
goreleaser: goreleaser-bin
	$(GORELEASER_BIN) release --clean --skip=validate

.PHONY: deps
deps: golangci-lint-bin gofumpt-bin gotestsum-bin goreleaser-bin
	$(GO) mod download

$(LOCALBIN):
	mkdir -p $(LOCALBIN)

.PHONY: gofumpt-bin
gofumpt-bin: | $(LOCALBIN)
	$(call go-install-tool,$(GOFUMPT_BIN),$(GOFUMPT_PACKAGE),$(GOFUMPT_PACKAGE_VERSION))

.PHONY: golangci-lint-bin
golangci-lint-bin: | $(LOCALBIN)
	$(call go-install-tool,$(GOLANGCI_LINT_BIN),$(GOLANGCI_LINT_PACKAGE),$(GOLANGCI_LINT_PACKAGE_VERSION))

.PHONY: gotestsum-bin
gotestsum-bin: | $(LOCALBIN)
	$(call go-install-tool,$(GOTESTSUM_BIN),$(GOTESTSUM_PACKAGE),$(GOTESTSUM_PACKAGE_VERSION))

.PHONY: goreleaser-bin
goreleaser-bin: | $(LOCALBIN)
	$(call go-install-tool,$(GORELEASER_BIN),$(GORELEASER_PACKAGE),$(GORELEASER_PACKAGE_VERSION))
