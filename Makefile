# floatilla-core: run from the repo root.
GO_PKGS := ./...

.PHONY: help build test lint fmt fmt-check check

help: ## list the targets
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-10s %s\n", $$1, $$2}'

build: ## compile every package
	go build $(GO_PKGS)

test: ## run the unit tests
	go test -race $(GO_PKGS)

lint: ## static checks
	go vet $(GO_PKGS)

fmt: ## rewrite Go files with gofmt
	gofmt -w .

fmt-check: ## fail if any Go file needs gofmt
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

check: fmt-check lint build test ## everything CI runs
