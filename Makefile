# iberdrola-cli Makefile, adapted from trafico-cli (github.com/aam9063/trafico-cli,
# commit 4e5d19d). All checking logic lives in scripts/check.sh: it is the single
# source of truth for "green", so this file never duplicates the linter list.
#
# Note (docs/adr/0001-workflow.md AO-2): `make` is NOT installed on the owner's
# Windows machine. The local loop therefore calls `bash scripts/check.sh`
# directly; every target below is a one-line command so it also works that way.

BIN_DIR := bin

.PHONY: help build test check golden bench live fmt tidy

## help: list available targets (default)
help:
	@echo "iberdrola-cli targets:"
	@echo "  build          build the iberdrola binary into ./bin"
	@echo "  test           run the test suite"
	@echo "  check          full quality gate (delegates to scripts/check.sh)"
	@echo "  golden         run golden-file contract tests"
	@echo "  bench          run benchmarks (parser and hot paths)"
	@echo "  live           LIVE SOURCE ACCESS, HUMAN ONLY (see below)"
	@echo "  fmt            format all Go sources"
	@echo "  tidy           run go mod tidy"
	@echo ""
	@echo "Without make (Windows, ADR 0001 AO-2): run the same one-line"
	@echo "commands directly, e.g. \`bash scripts/check.sh\`."

## build: build the iberdrola binary
build:
	go build -o $(BIN_DIR)/ ./cmd/iberdrola

## test: run the test suite
test:
	go test ./...

## check: full quality gate; the logic lives in scripts/check.sh
check:
	bash scripts/check.sh $(STRICT)

## golden: run golden-file contract tests
golden:
	go test ./... -run Golden

## bench: run benchmarks
bench:
	go test ./... -run '^$$' -bench . -benchmem

## live: live source access. Human only, local only, with the owner's own
## accounts (docs/ARRANQUE.md section 9 and AGENTS.md section 2). No CI job and
## no agent ever runs this: no nightly job holds personal credentials (D-05).
live:
	IBERDROLA_LIVE=1 go test -tags live ./...

## fmt: format all Go sources
fmt:
	gofmt -w .

## tidy: tidy the Go module files
tidy:
	go mod tidy
