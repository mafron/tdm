.PHONY: build test lint fmt check ci

build:
	go build -o bin/tdm ./cmd/tdm

test:
	go test -race -cover ./...

lint:
	golangci-lint run --enable staticcheck,gosec,errcheck,revive,govet ./...

fmt:
	gofumpt -w .

check:
	go run ./cmd/tdm check

lint-adr:
	go run ./cmd/tdm lint-adr

ci: lint test
