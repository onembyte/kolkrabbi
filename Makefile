# kolkrabbi
#
# Every target that walks the repo enumerates ALL go.mod directories. A bare
# `go test ./...` does not see a nested module: it prints ok and exits 0 while
# that module's tests never run. Use these targets, or scripts/test.sh.

GO      ?= go
BIN     ?= kolk
DIST    ?= dist
MODULE  := github.com/onembyte/kolkrabbi
# Every go.mod in the repo. A bare ./... does not see the ones below the root.
# bench/tasks/*/repo are benchmark fixtures, not modules of this project: several
# do not compile and most fail their tests on purpose. bench/validate-tasks.sh
# is what holds them to account.
GOMODS  := $(shell find . -name go.mod -not -path './.git/*' -not -path '*/node_modules/*' -not -path './bench/*' -exec dirname {} \;)
LDFLAGS := -s -w \
  -X $(MODULE)/internal/buildinfo.version=$(shell git describe --tags --always --dirty 2>/dev/null || echo dev) \
  -X $(MODULE)/internal/buildinfo.commit=$(shell git rev-parse --short=12 HEAD 2>/dev/null || echo unknown) \
  -X $(MODULE)/internal/buildinfo.date=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)

.DEFAULT_GOAL := check

.PHONY: help
help: ## show this help
	@grep -hE '^[a-z-]+:.*?## ' $(MAKEFILE_LIST) | sort | \
	  awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[1m%-14s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## build ./cmd/kolk into ./kolk
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/kolk

.PHONY: install
install: ## install kolk into $$GOBIN
	CGO_ENABLED=0 $(GO) install -trimpath -ldflags "$(LDFLAGS)" ./cmd/kolk

.PHONY: test
test: ## run the tests of every module in the repo
	./scripts/test.sh

.PHONY: bench
bench: ## the OPTIMIZATION_PLAN.md O0 baseline (bench/baseline.txt)
	./scripts/bench.sh

.PHONY: vet
vet: ## go vet, every module
	@for d in $(GOMODS); do echo "── $$d ──"; (cd "$$d" && $(GO) vet ./...) || exit 1; done

.PHONY: fmt
fmt: ## gofmt the tree
	gofmt -w .

.PHONY: fmt-check
fmt-check: ## fail if anything needs gofmt
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then echo "these files need gofmt:"; echo "$$unformatted"; exit 1; fi

.PHONY: arch purity buildtags platforms budgets site surface installer spec release-check release-workflow-check release-verifier-check smoke-workflow-check vulnerability-workflow-check plan-check workflow-pin-check
arch: ## layering, dependency and naming rules
	./scripts/check-arch.sh
purity: ## the engine touches no OS
	./scripts/check-purity.sh
buildtags: ## every OS-divergent file declares its constraint
	./scripts/check-buildtags.sh
platforms: ## compile the root module for every CLI release target
	./scripts/check-platforms.sh
budgets: ## binary size, cold start, test floor, dependency count
	./scripts/check-budgets.sh
site: ## static landing-page content, safety and deployment contract
	./scripts/test-site.sh
surface: ## exposes chat, code and agent, with code as the default
	./scripts/test-v01-surface.sh
installer: ## offline installer platform, integrity, extraction and replacement matrix
	./scripts/test-installer.sh
spec: ## language-neutral protocol contract and changelog guard tests
	$(GO) test ./protocol
	./scripts/test-spec-change.sh
release-check: ## static archive, checksum and signing contract
	./scripts/test-release.sh
release-workflow-check: ## immutable tag-only release workflow and SemVer guard
	./scripts/test-release-workflow.sh

vulnerability-workflow-check: ## the weekly question about the published release stays weekly and read-only
	./scripts/test-vulnerability-workflow.sh

smoke-workflow-check: ## the weekly live smoke workflow stays opt-in, free and fork-proof
	./scripts/test-smoke-workflow.sh

plan-check: ## a ticked plan item has the document it claims, and vice versa
	./scripts/test-plan.sh
workflow-pin-check: ## every GitHub Actions uses entry is pinned to a commit SHA
	./scripts/test-workflow-pins.sh
release-verifier-check: ## signed public assets, exact manifest, archives and host identity
	./scripts/test-release-verifier.sh

.PHONY: model-names
model-names: ## ask OpenRouter whether every model named in the source is still listed (online, no key, not in check)
	KOLK_LIVE_MODEL_NAMES=1 $(GO) test -count=1 -run '^TestEveryModelNameIsStillListed$$' ./internal/provider

.PHONY: vulnerabilities
vulnerabilities: ## ask vuln.go.dev whether kolk calls code with a known vulnerability (online, no key, not in check)
	./scripts/check-vulnerabilities.sh

.PHONY: oldest-go
oldest-go: ## build kolk with the oldest Go that go.mod allows (fetches that Go once, not in check)
	GOTOOLCHAIN=go$$(awk '$$1 == "go" {print $$2}' go.mod) CGO_ENABLED=0 $(GO) build -o /dev/null ./cmd/kolk

# The version CI pins in .github/workflows/ci.yml. Keep the two in step:
# scripts/test-workflow-pins.sh fails if the workflow stops naming an exact
# version, and the install hint below should not send anyone to a different one.
GOLANGCI_LINT_VERSION := v2.13.2

.PHONY: lint
lint: ## golangci-lint, if it is installed
	@if command -v golangci-lint >/dev/null 2>&1; then \
	  golangci-lint run ./...; \
	elif [ -x "$$(go env GOPATH)/bin/golangci-lint" ]; then \
	  "$$(go env GOPATH)/bin/golangci-lint" run ./...; \
	else \
	  echo "golangci-lint not installed — skipping (CI runs it)"; \
	  echo "  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)"; \
	fi

# One suite run for `make check`, not two: scripts/test.sh tees its verbose log
# here and scripts/check-budgets.sh reads the test-count floor and the
# sandbox-overhead line out of it instead of running the suite again
# (OPTIMIZATION_PLAN.md O9). Outside `check` the variable is empty, so
# `make budgets` on its own still takes its own run.
check: KOLK_TEST_LOG := $(CURDIR)/.kolk-test.log
export KOLK_TEST_LOG

.PHONY: check
check: fmt-check vet test arch purity buildtags platforms lint budgets site surface installer spec release-check release-workflow-check release-verifier-check smoke-workflow-check vulnerability-workflow-check plan-check workflow-pin-check ## everything CI runs

.PHONY: workspace
workspace: ## write a gitignored go.work so gopls sees every module
	./scripts/dev-workspace.sh

.PHONY: mock
mock: ## run the scripted OpenRouter mock (no network, no key, no cost)
	$(GO) run ./cmd/kolk-mock

.PHONY: clean
clean: ## remove build output
	rm -f $(BIN) kolkd kolk-mock .kolk-test.log
	rm -rf $(DIST)
