# go-http-bench — Makefile
#
# AIDEV-NOTE: All bench targets use GOPATH/GOMODCACHE overrides because the
# system GOPATH (/Users/*/go) may not be writable in sandboxed environments.

GOPATH_LOCAL := $(CURDIR)/.gopath
export GOPATH := $(GOPATH_LOCAL)
export GOMODCACHE := $(GOPATH_LOCAL)/pkg/mod

BENCH_FLAGS ?= -benchmem -count=5 -benchtime=1s
BENCH_PKG   := ./bench/
BENCH_OUT   := bench/results
RESULTS_DIR := results

# Detect current Go version for bench-save target (e.g. go1.26.1)
GO_VERSION  := $(shell go version | awk '{print $$3}')

.PHONY: help bench bench-get bench-post bench-routers bench-frameworks bench-save compare test build clean tidy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

bench: ## Run all benchmarks
	@mkdir -p $(BENCH_OUT)
	go test -bench=. $(BENCH_FLAGS) $(BENCH_PKG) | tee $(BENCH_OUT)/all.txt

bench-save: ## Run benchmarks and archive results under results/$(GO_VERSION)/
	@mkdir -p $(RESULTS_DIR)/$(GO_VERSION)
	go test -bench=. $(BENCH_FLAGS) $(BENCH_PKG) | tee $(RESULTS_DIR)/$(GO_VERSION)/run.txt
	@echo ""
	@echo "Saved to $(RESULTS_DIR)/$(GO_VERSION)/run.txt"
	@if ls $(RESULTS_DIR)/*/run.txt 2>/dev/null | grep -v $(GO_VERSION) | head -1 | grep -q .; then \
		prev=$$(ls $(RESULTS_DIR)/*/run.txt 2>/dev/null | grep -v $(GO_VERSION) | tail -1); \
		echo "Comparing against $$prev ..."; \
		benchstat $$prev $(RESULTS_DIR)/$(GO_VERSION)/run.txt | tee $(RESULTS_DIR)/$(GO_VERSION)/diff.txt; \
	fi

bench-get: ## Run only GET benchmarks
	@mkdir -p $(BENCH_OUT)
	go test -bench=BenchmarkGET $(BENCH_FLAGS) $(BENCH_PKG) | tee $(BENCH_OUT)/get.txt

bench-post: ## Run only POST benchmarks
	@mkdir -p $(BENCH_OUT)
	go test -bench=BenchmarkPOST $(BENCH_FLAGS) $(BENCH_PKG) | tee $(BENCH_OUT)/post.txt

bench-routers: ## Run benchmarks for simple routers only
	@mkdir -p $(BENCH_OUT)
	go test -bench='router/' $(BENCH_FLAGS) $(BENCH_PKG) | tee $(BENCH_OUT)/routers.txt

bench-frameworks: ## Run benchmarks for frameworks only
	@mkdir -p $(BENCH_OUT)
	go test -bench='framework/' $(BENCH_FLAGS) $(BENCH_PKG) | tee $(BENCH_OUT)/frameworks.txt

bench-short: ## Run quick benchmarks (100ms per test)
	go test -bench=. -benchmem -count=1 -benchtime=100ms $(BENCH_PKG)

compare: ## Run benchmarks (5 runs) and summarise with benchstat
	@command -v benchstat >/dev/null 2>&1 || { echo "Install benchstat: go install golang.org/x/perf/cmd/benchstat@latest"; exit 1; }
	@mkdir -p $(BENCH_OUT)
	go test -bench=. $(BENCH_FLAGS) $(BENCH_PKG) | tee $(BENCH_OUT)/run.txt
	benchstat $(BENCH_OUT)/run.txt

build: ## Build all packages (verify compilation)
	go build ./...

test: ## Run correctness tests for all framework adapters
	go test -v -count=1 ./router/

clean: ## Remove benchmark results
	rm -rf $(BENCH_OUT)/*.txt

tidy: ## Run go mod tidy
	go mod tidy
