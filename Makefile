# Makefile for the go/ast tutorial project.
# Go 1.27, stdlib only (no golang.org/x/tools, no go/types).
#
# Usage:
#   make            # build everything and run go vet
#   make test       # run golden-output tests for all steps
#   make update-golden # regenerate testdata/*.golden
#   make run-NN     # run a specific step (NN = 01..11)
#   make run-all    # run all steps in sequence (with default args)
#   make clean      # remove built binaries
#   make help       # show this help

GO      ?= go
MODULE  := github.com/schmidh/go-ast-tutorial
STEPS   := $(wildcard steps/*/)
STEP_NAMES := $(notdir $(STEPS))

.PHONY: all build test update-golden vet fmt clean run-all help $(STEP_NAMES)

# ---------------------------------------------------------------------------
# Default target
# ---------------------------------------------------------------------------
all: build vet

# ---------------------------------------------------------------------------
# Build
# ---------------------------------------------------------------------------
build:
	$(GO) build ./...

# ---------------------------------------------------------------------------
# Test (golden-output tests for every step)
# ---------------------------------------------------------------------------
test:
	$(GO) test ./...

update-golden:
	$(GO) test ./... -update

# ---------------------------------------------------------------------------
# Vet & fmt
# ---------------------------------------------------------------------------
vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

# ---------------------------------------------------------------------------
# Clean
# ---------------------------------------------------------------------------
clean:
	$(GO) clean -cache
	rm -f ./*_test.main *.test
	find . -name '*.exe' -delete
	@echo "cleaned"

# ---------------------------------------------------------------------------
# Run each step
# ---------------------------------------------------------------------------
run-01-setup-and-parsing:
	$(GO) run ./steps/01-setup-and-parsing

run-02-parsing-directories:
	$(GO) run ./steps/02-parsing-directories

run-03-walking-and-inspecting:
	$(GO) run ./steps/03-walking-and-inspecting

run-04-printing-and-formatting:
	$(GO) run ./steps/04-printing-and-formatting

run-05-building-from-scratch:
	$(GO) run ./steps/05-building-from-scratch

run-06-modifying-existing-ast:
	$(GO) run ./steps/06-modifying-existing-ast

run-07-comments-and-comment-map:
	$(GO) run ./steps/07-comments-and-comment-map

run-08-ast-objects-and-scopes:
	$(GO) run ./steps/08-ast-objects-and-scopes

run-09-combined-tool-rename:
	$(GO) run ./steps/09-combined-tool-rename examples/input.go debug verbose

run-10-combined-tool-deadcode:
	$(GO) run ./steps/10-combined-tool-deadcode examples/multi

run-11-combined-tool-codegen:
	$(GO) run ./steps/11-combined-tool-codegen examples/input.go Circle

# ---------------------------------------------------------------------------
# Run all steps in sequence (sanity check)
# ---------------------------------------------------------------------------
run-all: run-01-setup-and-parsing run-02-parsing-directories \
	run-03-walking-and-inspecting run-04-printing-and-formatting \
	run-05-building-from-scratch run-06-modifying-existing-ast \
	run-07-comments-and-comment-map run-08-ast-objects-and-scopes \
	run-09-combined-tool-rename run-10-combined-tool-deadcode \
	run-11-combined-tool-codegen

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------
help:
	@echo "go/ast tutorial Makefile"
	@echo ""
	@echo "Common targets:"
	@echo "  make            build all steps and run go vet"
	@echo "  make build      compile all packages"
	@echo "  make test       run golden-output tests for all steps"
	@echo "  make update-golden  regenerate testdata/*.golden"
	@echo "  make vet        run go vet"
	@echo "  make fmt        run go fmt"
	@echo "  make clean      clean build cache and artifacts"
	@echo ""
	@echo "Step targets:"
	@echo "  make run-01-setup-and-parsing"
	@echo "  make run-02-parsing-directories"
	@echo "  make run-03-walking-and-inspecting"
	@echo "  make run-04-printing-and-formatting"
	@echo "  make run-05-building-from-scratch"
	@echo "  make run-06-modifying-existing-ast"
	@echo "  make run-07-comments-and-comment-map"
	@echo "  make run-08-ast-objects-and-scopes"
	@echo "  make run-09-combined-tool-rename"
	@echo "  make run-10-combined-tool-deadcode"
	@echo "  make run-11-combined-tool-codegen"
	@echo ""
	@echo "  make run-all    run all steps in sequence"
	@echo ""
	@echo "Examples:"
	@echo "  go run ./steps/09-combined-tool-rename examples/input.go debug verbose"
	@echo "  go run ./steps/11-combined-tool-codegen examples/input.go Circle"
