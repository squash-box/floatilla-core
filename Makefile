# floatilla-core: run from the repo root.
BUF     := go tool -modfile=tools/buf.mod buf
MODULES := . gen/go

.PHONY: help build test lint fmt fmt-check generate check-generated proto-lint proto-breaking check

help: ## list the targets
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-16s %s\n", $$1, $$2}'

build: ## compile every package in both modules
	@for m in $(MODULES); do (cd $$m && go build ./...) || exit 1; done

test: ## run the unit tests in both modules
	@for m in $(MODULES); do (cd $$m && go test -race ./...) || exit 1; done

lint: proto-lint ## static checks: buf lint and go vet
	@for m in $(MODULES); do (cd $$m && go vet ./...) || exit 1; done

fmt: ## rewrite Go files with gofmt
	gofmt -w .

fmt-check: ## fail if any Go file needs gofmt
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

generate: ## regenerate gen/go from proto/ (clears gen/go/floatilla first)
	rm -rf gen/go/floatilla
	$(BUF) generate

check-generated: generate ## fail if gen/go is out of date with proto/
	@if [ -n "$$(git status --porcelain -- gen/go)" ]; then git status --short -- gen/go; git diff --stat -- gen/go; echo "generated code is stale: run make generate and commit"; exit 1; fi

proto-lint: ## buf lint
	$(BUF) lint

proto-breaking: ## buf breaking against the latest contract tag (gen/go/v*)
	scripts/buf-breaking.sh

check: fmt-check check-generated lint proto-breaking build test ## everything CI runs
