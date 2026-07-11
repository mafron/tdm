.PHONY: build test lint fmt check ci coverage-gate lint-adr

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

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
