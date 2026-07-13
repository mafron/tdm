.PHONY: build test lint fmt check ci coverage-gate lint-adr mutation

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
	golangci-lint run --enable staticcheck,gosec,errcheck,revive,govet ./...

fmt:
	gofumpt -w .

check:
	go run ./cmd/tdm check

lint-adr:
	go run ./cmd/tdm lint-adr

ci: lint test coverage-gate

coverage-gate:
	go run ./cmd/tdm coverage --profile coverage.out --gate
	go run ./cmd/tdm coverage --profile coverage.out --by-design --gate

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
