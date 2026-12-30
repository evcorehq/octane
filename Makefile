# OCTANE — Makefile
#
# Contributors and CI use these targets by name. Keep the surface stable;
# any change requires updating AGENTS.md and CONTRIBUTING.md.

GO            ?= go
GOLANGCI_LINT ?= golangci-lint
# Keep in step with the version pinned in .github/workflows/ci.yml.
GOLANGCI_LINT_VERSION ?= v2.15.0
DOCS_HOST     ?= 127.0.0.1
DOCS_PORT     ?= 3000
# A count of inputs, not a time: Go can end a target at a time limit with
# "context deadline exceeded", with no input that fails.
FUZZ_TIME     ?= 20000x
FUZZPROCS     ?= 4
BENCH_TIME    ?= 1s
# Coverage floors of docs/testing.md section 8, per package, all levels.
COVER_FLOOR     ?= 70
COVER_FLOOR_CMD ?= 50
# Packages held to no floor: test helpers, scripts and generated code.
COVER_SKIP      ?= /internal/testutil$$|/scripts(/|$$)|/gen(/|$$)
# Test tooling from github.com/evcorehq/testkit, at one version. It runs
# with go run, so it is not a dependency in go.mod.
TESTKIT_VERSION ?= latest
COVERFLOOR      ?= $(GO) run github.com/evcorehq/testkit/cmd/coverfloor@$(TESTKIT_VERSION)
TESTLEVELS      ?= $(GO) run github.com/evcorehq/testkit/cmd/testlevels@$(TESTKIT_VERSION)
# pkgreadme writes and checks the README of each package.
PKGREADME_VERSION ?= v0.0.0-20261228165904-3610375fbf4c
PKGREADME       ?= $(GO) run github.com/evcorehq/testkit/cmd/pkgreadme@$(PKGREADME_VERSION)

# Bash with pipefail, so a test run piped to tee still fails the target.
SHELL       := /bin/bash
.SHELLFLAGS := -o pipefail -c

PKG := ./...
STRICTNESS := ./test/strictness
BIN := ./bin/octane

.DEFAULT_GOAL := help

.PHONY: help
help: ## Display this help message, listing all available targets and their descriptions.
	@awk 'BEGIN {FS = ":.*##"; printf "\n\033[1;34moctane\033[0m\n\n\033[1;32mUsage:\033[0m\n  make \033[1;34m<target>\033[0m\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[1;34m%-18s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1;33m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

# ----------------------------------------------------------------------
# Format / lint
# ----------------------------------------------------------------------

##@ Format / lint
.PHONY: format
format: ## Format code with the formatters configured in golangci.yml (gci, gofumpt, golines).
	$(GOLANGCI_LINT) fmt --config golangci.yml

# The e2e build tag adds the end-to-end files; the plain build holds every
# other level, so lint and vet see every test file.
.PHONY: lint
lint: ## Run golangci-lint (it includes staticcheck), go vet, the test-levels check and the README check.
	$(GOLANGCI_LINT) run --config golangci.yml --build-tags=e2e --timeout 5m
	$(GO) vet -tags=e2e $(PKG)
	$(TESTLEVELS) .
	$(PKGREADME) -check .

.PHONY: readmes
readmes: ## Write the README of each package inside the module from its Go comments and examples.
	$(PKGREADME) .

.PHONY: lint-readmes
lint-readmes: ## Check that the README of each package matches its Go comments and examples.
	$(PKGREADME) -check .

.PHONY: lint-levels
lint-levels: ## Check that each test file belongs to one test level (docs/testing.md section 4).
	$(TESTLEVELS) .

# ----------------------------------------------------------------------
# Testing (docs/testing.md)
# ----------------------------------------------------------------------

##@ Testing (docs/testing.md)
.PHONY: test
test: test-coverage test-fuzz ## Every level but bench and e2e: the coverage run, then the fuzzers.

.PHONY: check
check: lint test-unit test-functional test-integration test-scripts build ## Lint, unit, functional, integration and script tests, and build: what CI checks.

.PHONY: test-unit
test-unit: ## Unit tests only (*_test.go, -tags=unit). No Docker.
	$(GO) test -mod=readonly -count=1 -tags=unit $(PKG)

.PHONY: test-functional
test-functional: ## Functional tests only (*_functional_test.go, -tags=functional). No Docker.
	$(GO) test -mod=readonly -count=1 -tags=functional $(PKG)

.PHONY: test-integration
test-integration: ## Integration tests only (*_integration_test.go, -tags=integration). Needs Docker.
	TESTDB_REQUIRE_DOCKER=1 $(GO) test -mod=readonly -count=1 -tags=integration $(PKG)

.PHONY: test-race
test-race: ## Every level under the race detector. Integration tests skip without Docker.
	$(GO) test -mod=readonly -race -count=1 $(PKG)

.PHONY: test-coverage
test-coverage: ## Every level once, under -race, each package held to COVER_FLOOR (cmd/* to COVER_FLOOR_CMD). Needs Docker and xmllint.
	mkdir -p reports
	TESTDB_REQUIRE_DOCKER=1 OCTANE_REQUIRE_XMLLINT=1 $(GO) test -mod=readonly -race -count=1 -covermode=atomic \
		-coverprofile=reports/coverage.out $(PKG) | tee reports/test.txt
	$(COVERFLOOR) -floor $(COVER_FLOOR) -cmd-floor $(COVER_FLOOR_CMD) -skip '$(COVER_SKIP)' reports/test.txt

.PHONY: test-strictness
test-strictness: ## The strictness suite only, under -race: each story against right and wrong CSMSs.
	$(GO) test -mod=readonly -race -count=1 $(STRICTNESS)

.PHONY: test-coverage-html
test-coverage-html: test-coverage ## Write the coverage report to reports/coverage.html.
	$(GO) tool cover -html=reports/coverage.out -o reports/coverage.html

.PHONY: test-example
test-example: ## Run the runnable examples (Example functions) only.
	$(GO) test -mod=readonly -count=1 -run '^Example' $(PKG)

.PHONY: test-fuzz
test-fuzz: ## Run each fuzz target for FUZZ_TIME (default 20000x, inputs), one at a time.
	@for pkg in $$($(GO) list $(PKG)); do \
		for target in $$($(GO) test -list '^Fuzz' "$$pkg" | grep '^Fuzz'); do \
			echo ">>> $$pkg $$target"; \
			GOMAXPROCS=$(FUZZPROCS) $(GO) test -run '^$$' -fuzz="^$$target\$$" -fuzztime=$(FUZZ_TIME) -parallel=2 "$$pkg" || exit $$?; \
		done; \
	done

.PHONY: test-bench
test-bench: ## Run the benchmarks for BENCH_TIME (default 1s) into reports/bench.txt. Never part of test.
	mkdir -p reports
	$(GO) test -mod=readonly -run '^$$' -bench=. -benchtime=$(BENCH_TIME) -benchmem $(PKG) | tee reports/bench.txt

.PHONY: test-e2e
test-e2e: ## End-to-end: OCTANE against the pinned CitrineOS (*_e2e_test.go, -tags=e2e). Needs Docker.
	@echo "Starting CitrineOS at the pinned version..."
	cd test/reference && docker compose up -d --wait || { docker compose logs --tail=100; docker compose down -v; exit 1; }
	$(GO) test -mod=readonly -race -count=1 -tags=e2e -timeout 600s ./test/e2e/...; \
		status=$$?; cd test/reference && docker compose down -v; exit $$status

.PHONY: test-scripts
test-scripts: ## Run the bats tests of the shell scripts (scripts, action). Needs bats.
	bats scripts action

# ----------------------------------------------------------------------
# Build
# ----------------------------------------------------------------------

##@ Build
.PHONY: build
build: ## Build the octane CLI.
	mkdir -p bin
	$(GO) build -o $(BIN) ./cmd/octane

.PHONY: build-static
build-static: ## Build a static linux/amd64 binary.
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		$(GO) build -trimpath -ldflags='-s -w' -o $(BIN) ./cmd/octane

# ----------------------------------------------------------------------
# Spec helpers
# ----------------------------------------------------------------------

##@ Spec helpers
.PHONY: install-tools
install-tools: ## Install development tooling.
	$(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	$(GO) install github.com/goreleaser/goreleaser/v2@latest

.PHONY: dev-setup
dev-setup: install-tools ## One-time dev environment setup (runs install-tools).

# ----------------------------------------------------------------------
# Documentation: man pages, shell completions, web site
# ----------------------------------------------------------------------

##@ Documentation: man pages, shell completions, web site
.PHONY: man
man: build ## Generate man pages (Section 1 from cobra, 5 and 7 from scdoc).
	bash ./scripts/gen-manpages.sh

.PHONY: completions
completions: build ## Generate shell completion scripts (bash, zsh).
	bash ./scripts/gen-completions.sh

.PHONY: docs-html
docs-html: ## Build the Docusaurus website into website/build.
	cd website && pnpm install && pnpm run build

.PHONY: docs-serve
docs-serve: ## Run the Docusaurus dev server on http://127.0.0.1:3000.
	cd website && pnpm install && pnpm run start --host $(DOCS_HOST) --port $(DOCS_PORT) --no-open

# ----------------------------------------------------------------------
# Packaging
# ----------------------------------------------------------------------

##@ Packaging
.PHONY: recordings
recordings: build ## Record docs/assets/*.gif with vhs (docs/recordings/README.md). Needs a CSMS and OCTANE_DEMO_DIR.
	@test -n "$(OCTANE_DEMO_DIR)" || { echo "set OCTANE_DEMO_DIR, see docs/recordings/README.md"; exit 64; }
	for tape in docs/recordings/*.tape; do \
		PATH="$(CURDIR)/bin:$$PATH" OCTANE_DEMO_DIR="$(OCTANE_DEMO_DIR)" vhs "$$tape" || exit 1; \
	done
	gifsicle --batch -O3 --lossy=40 docs/assets/*.gif

.PHONY: package
package: build man completions ## Snapshot release: binaries + .deb + .rpm + Homebrew formula.
	goreleaser release --snapshot --clean

.PHONY: clean
clean: ## Remove build artefacts.
	rm -rf bin/ build/ dist/ website/build/ website/.docusaurus/
