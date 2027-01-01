# Makefile for the go/ast tutorial project.
# Go 1.27, stdlib only (no golang.org/x/tools, no go/types).
#
# Usage:
#   make            # show help (default target)
#   make all        # build everything and run go vet
#   make test       # run golden-output tests for all lessons
#   make update-golden # regenerate testdata/*.golden
#   make run-NN     # run a specific lesson (NN = 01..11)
#   make run-all    # run all lessons in sequence (with default args)
#   make clean      # remove built binaries
#   make help       # show this help

.DEFAULT_GOAL := help

GO      ?= go
MODULE  := github.com/schmidh/go-ast-tutorial

# Discover lesson directories automatically and derive run/exercise targets.
LESSONS := $(sort $(notdir $(wildcard lessons/*)))
RUN_TARGETS := $(addprefix run-,$(LESSONS))
EXERCISE_TARGETS := $(addprefix exercise-,$(LESSONS))

# Default arguments for lessons that take command-line arguments.
LESSON_ARGS_09-combined-tool-rename := examples/input.go debug verbose
LESSON_ARGS_10-combined-tool-deadcode := examples/multi
LESSON_ARGS_11-combined-tool-codegen := examples/input.go Circle

.PHONY: all build test update-golden exercises vet fmt clean run-all help $(RUN_TARGETS) $(EXERCISE_TARGETS)

# ---------------------------------------------------------------------------
# Build all and vet
# ---------------------------------------------------------------------------
all: build vet

# ---------------------------------------------------------------------------
# Build
# ---------------------------------------------------------------------------
build:
	$(GO) build ./...

# ---------------------------------------------------------------------------
# Test (golden-output tests for every lesson)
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
# Run each lesson (targets generated with define/foreach/eval)
# ---------------------------------------------------------------------------
define RUN_LESSON_RULE
run-$(1):
	$$(GO) run ./lessons/$(1) $$(LESSON_ARGS_$(1))
endef

$(foreach lesson,$(LESSONS),$(eval $(call RUN_LESSON_RULE,$(lesson))))

# ---------------------------------------------------------------------------
# Run all lessons in sequence (sanity check)
# ---------------------------------------------------------------------------
run-all: $(RUN_TARGETS)

# ---------------------------------------------------------------------------
# Exercise tests (build tag "exercise"; excluded from make test until solved)
# ---------------------------------------------------------------------------
define EXERCISE_LESSON_RULE
exercise-$(1):
	$$(GO) test -tags exercise ./lessons/$(1)
endef

$(foreach lesson,$(LESSONS),$(eval $(call EXERCISE_LESSON_RULE,$(lesson))))

exercises: $(EXERCISE_TARGETS)

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------
help:
	@echo "go/ast tutorial Makefile"
	@echo ""
	@echo "Common targets:"
	@echo "  make help       show this help (default target)"
	@echo "  make all        build all lessons and run go vet"
	@echo "  make build      compile all packages"
	@echo "  make test       run golden-output tests for all lessons"
	@echo "  make exercises  run all exercise tests in lessons/*/exercise_test.go"
	@echo "  make update-golden  regenerate testdata/*.golden"
	@echo "  make vet        run go vet"
	@echo "  make fmt        run go fmt"
	@echo "  make clean      clean build cache and artifacts"
	@echo ""
	@echo "Lesson targets:"
	@$(foreach lesson,$(LESSONS),echo "  make run-$(lesson)   make exercise-$(lesson)";)
	@echo ""
	@echo "  make run-all    run all lessons in sequence"
	@echo ""
	@echo "Lesson defaults:"
	@echo "  09-combined-tool-rename: examples/input.go debug verbose"
	@echo "  10-combined-tool-deadcode: examples/multi"
	@echo "  11-combined-tool-codegen: examples/input.go Circle"
