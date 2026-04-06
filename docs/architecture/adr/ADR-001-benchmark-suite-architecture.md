# ADR-001: Benchmark Suite Architecture

**Status:** accepted
**Date:** 2026-04-06 (retroactive — original decision in commit `34c4646`)

## Context

We needed a way to benchmark 10+ Go HTTP frameworks and routers with a
consistent harness so results are directly comparable. The frameworks fall
into two categories with fundamentally different networking stacks:

1. **net/http-based** (stdlib, Chi, Gorilla, httprouter, Echo, Gin, Huma) —
   all implement or wrap `http.Handler`.
2. **Custom networking** (Fiber on fasthttp, Hertz on Netpoll) —
   cannot serve as `http.Handler` at all.

A single `http.Handler`-only interface would force Fiber and Hertz through
an adaptation layer that does not represent their real-world performance.

## Decision

Introduce a `router.Framework` struct with a **dual-mode** interface:

```go
type Framework struct {
    Name       string
    Category   Category          // "router" | "framework"
    Handler    func() http.Handler  // nil for non-net/http frameworks
    NativeGET  func(path string) (int, []byte, error)
    NativePOST func(path string, contentType string, body []byte) (int, []byte, error)
}
```

- Frameworks that use net/http populate `Handler`; those are benchmarked via
  `httptest.NewRequest` + `httptest.NewRecorder`.
- Frameworks with custom networking leave `Handler` nil and provide
  `NativeGET`/`NativePOST` that call their own test utilities.
- The `IsNative()` method lets the benchmark harness branch once per sub-benchmark.

Registration uses the **self-registering init() pattern**: each adapter file
calls `router.Register()` in its `init()` function, so adding a new framework
is a single file with zero changes to existing code.

The benchmark harness (`bench/bench_test.go`) iterates `router.All()` and
dispatches to the appropriate helper based on `IsNative()`.

## Consequences

### Positive

- **Zero-touch extensibility** — adding a framework is one file + `init()`.
- **Fair benchmarking** — each framework uses its own optimal test path.
- **Shared payloads** — the `payload` package ensures identical JSON work.
- **Category filtering** — `ByCategory()` enables targeted benchmark runs
  (e.g. `make bench-routers` vs `make bench-frameworks`).

### Negative

- **Cross-category numbers are not directly comparable** — httptest overhead
  differs from fasthttp direct calls. The README caveat addresses this.
- **Dual-mode complexity** — the benchmark harness has two code paths
  (`benchHTTP*` and `benchNative*`) that must stay in sync.

### Neutral

- The global registry is simple but not safe for concurrent mutation.
  This is fine because `init()` runs sequentially at startup.
