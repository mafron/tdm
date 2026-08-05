.PHONY: build test lint fmt fmt-check check check-strict ci coverage-gate snapshot-gate lint-adr lint-work lint-commits lint-docs mutation

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# ADR-0008: periodic mutation testing (not a CI gate). Pinned version;
# requires network on first run. Review lived mutants per SPEC-047's
# manual procedure.
GREMLINS ?= github.com/go-gremlins/gremlins/cmd/gremlins@v0.5.0
MUTATION_PKGS ?= ./internal/checker ./internal/worklint ./internal/commitlint ./internal/work ./internal/coverage \
	./internal/refs ./internal/model ./internal/ledger ./internal/impact ./internal/config ./internal/mutation \
	./internal/adr ./internal/adrlint ./internal/doclint ./internal/progress ./internal/scanner ./internal/snapshot \
	./internal/web ./cmd/tdm

build:
	go build -ldflags '-X main.version=$(VERSION)' -o bin/tdm ./cmd/tdm

test:
	go test -race -coverprofile=coverage.out ./...

lint:
	golangci-lint run ./...

fmt:
	gofumpt -w .

fmt-check:
	gofumpt -l . | tee /dev/stderr | (! read)

check:
	go run ./cmd/tdm check

check-strict:
	go run ./cmd/tdm check --strict

lint-adr:
	go run ./cmd/tdm lint-adr

lint-work:
	go run ./cmd/tdm lint-work

lint-commits:
	go run ./cmd/tdm lint-commits --range origin/main..HEAD

lint-docs:
	go run ./cmd/tdm lint-docs

ci: fmt-check lint test coverage-gate snapshot-gate check-strict lint-adr lint-work lint-commits lint-docs

coverage-gate:
	go run ./cmd/tdm coverage --profile coverage.out --gate
	go run ./cmd/tdm coverage --profile coverage.out --by-design --gate

# SKIPs until a baseline line is committed to docs/tdm-metrics.jsonl
# (ADR-0022: activation is a deliberate act).
snapshot-gate:
	go run ./cmd/tdm snapshot --gate

# --workers 1: parallel workers starve mutant test runs and misreport
# them as TIMED OUT (observed with gremlins v0.5.0 / go1.26).
# Output is captured and diffed against the accepted-mutant baseline
# (ADR-0014): only NEW lived mutants fail.
# SHELL by PATH lookup: /bin/bash does not exist on NixOS.
mutation: SHELL := bash
mutation:
	@set -euo pipefail; : > mutation.log; for pkg in $(MUTATION_PKGS); do \
		echo "==> gremlins unleash $$pkg"; \
		go run $(GREMLINS) unleash --workers 1 --timeout-coefficient 20 $$pkg 2>&1 | tee -a mutation.log; \
	done; go run ./cmd/tdm mutation-diff mutation.log
